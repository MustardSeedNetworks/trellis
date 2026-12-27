package survey_test

import (
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/pdfdoc/pdfdoctest"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext/reporttexttest"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func TestBothLanguagesHaveTheSameReportTexts(t *testing.T) {
	t.Parallel()
	english, err := os.ReadFile("locales/en.json")
	if err != nil {
		t.Fatal(err)
	}
	spanish, err := os.ReadFile("locales/es.json")
	if err != nil {
		t.Fatal(err)
	}
	reporttexttest.SameTexts(t, english, spanish)
}

// englishReport is the report a survey gets by default, in English.
func englishReport() survey.ReportOptions {
	options := survey.DefaultReportOptions()
	options.Language = reporttext.English
	return options
}

// everySection is a survey whose reports print every text but those of another
// outcome: a floor with a prediction, weak zones and more points than the
// appendix lists, a floor no signal was measured on, and one nobody walked.
func everySection(status survey.Status) *survey.Survey {
	walked := comparedFloor()
	walked.Name = "Zyx"
	walked.FloorPlan.ScaleM = 0.05
	for i := range 60 {
		walked.Samples = append(walked.Samples, passivePoint(i%10, &wifi.ScannedNetwork{
			SSID: "Zyx", BSSID: "aa:bb:cc:00:00:09", Signal: -60 - i/2, SNR: 35 - i/2,
			Channel: 6, Frequency: 2437, ChannelWidth: 20,
		}))
	}
	walked.Samples = append(walked.Samples, passivePoint(5, &wifi.ScannedNetwork{
		SSID: "Zyx", BSSID: "aa:bb:cc:00:00:0a", Signal: -70, Channel: 44, // from a scan that gave no frequency
	}))
	throughput := &survey.Floor{ID: "f2", Name: "Zyx", Level: 2, Samples: []*survey.SamplePoint{
		{X: 10, Y: 10, Timestamp: time.Now(), SampleData: &survey.ThroughputSample{DownloadMbps: 80, UploadMbps: 12.5}},
		{X: 90, Y: 90, Timestamp: time.Now(), SampleData: &survey.ThroughputSample{DownloadMbps: 90, UploadMbps: 14}},
	}}
	return &survey.Survey{
		ID: "s", Name: "Zyx", Status: status, CreatedAt: time.Date(2026, time.March, 9, 8, 0, 0, 0, time.UTC),
		Floors: []*survey.Floor{walked, throughput, {ID: "f3", Name: "Zyx", Level: 3}},
	}
}

func reportIn(t *testing.T, language reporttext.Language, s *survey.Survey, metric survey.HeatmapType) []string {
	t.Helper()
	options := survey.DefaultReportOptions()
	options.IncludeRawData = true
	options.Metric, options.Threshold = metric, survey.DefaultThresholdFor(metric)
	options.Language = language
	pdf, err := survey.NewReportGenerator(s, options).Generate()
	if err != nil {
		t.Fatalf("%s: %v", language, err)
	}
	return pdfdoctest.Text(t, pdf)
}

// The Spanish report shares no word with the English one but names, units,
// codes and the words that both languages have.
func TestASpanishReportHasNoEnglishInIt(t *testing.T) {
	t.Parallel()
	both := []string{
		"ap", "bssid", "db", "dbm", "error", "fi", "ghz", "mbps", "no", "px", "rssi", "snr", "ssid", "total", "wi",
		"aa", "bb", "cc", "lab", "zyx", // what the survey names
	}
	for _, status := range []survey.Status{
		survey.StatusCreated, survey.StatusInProgress, survey.StatusPaused, survey.StatusCompleted,
	} {
		for _, metric := range []survey.HeatmapType{survey.HeatmapRSSI, survey.HeatmapSNR} {
			s := everySection(status)
			english, spanish := reportIn(t, reporttext.English, s, metric), reportIn(t, reporttext.Spanish, s, metric)
			for _, word := range reporttexttest.SharedWords(english, spanish) {
				if !slices.Contains(both, word) {
					t.Errorf("%s, %s: the Spanish report says %q, as the English one does", status, metric, word)
				}
			}
			for _, line := range slices.Concat(english, spanish) {
				if strings.HasSuffix(line, "…") {
					t.Errorf("%q does not fit its cell", line)
				}
			}
		}
	}
}

func TestAReportWritesNumbersAndDatesAsItsLanguageDoes(t *testing.T) {
	t.Parallel()
	s := everySection(survey.StatusCompleted)
	for _, floor := range s.Floors {
		for _, point := range floor.Samples {
			point.Timestamp = time.Date(2026, time.March, 11, 12, 0, 0, 0, time.Local)
		}
	}
	for language, want := range map[reporttext.Language][]string{
		reporttext.English: {"Survey Date: March 11, 2026", "Scale: 0.05 m/px", "Status: completed", "Channel 6 (2.4 GHz): 1 access point"},
		reporttext.Spanish: {"Fecha del estudio: 11 de marzo de 2026", "Escala: 0,05 m/px", "Estado: completado", "Canal 6 (2,4 GHz): 1 punto de acceso"},
	} {
		text := reportIn(t, language, s, survey.HeatmapRSSI)
		for _, line := range want {
			if !slices.Contains(text, line) {
				t.Errorf("the report in %s does not say %q:\n%s", language, line, strings.Join(text, "\n"))
			}
		}
	}
}

func TestABandIsWrittenAsItsLanguageWritesNumbers(t *testing.T) {
	t.Parallel()
	for _, line := range reportIn(t, reporttext.Spanish, everySection(survey.StatusCompleted), survey.HeatmapRSSI) {
		if strings.Contains(line, "2.4") {
			t.Errorf("the Spanish report says %q", line)
		}
	}
}

func TestAReportInNoLanguageOfOursIsRefused(t *testing.T) {
	t.Parallel()
	for _, language := range []reporttext.Language{"", "fr", "../en"} {
		options := survey.DefaultReportOptions()
		options.Language = language
		_, err := survey.NewReportGenerator(everySection(survey.StatusCreated), options).Generate()
		if !errors.Is(err, reporttext.ErrLanguage) {
			t.Errorf("%q: got %v, want %v", language, err, reporttext.ErrLanguage)
		}
	}
}

// A walk that measured no signal has no score. "0 %" and the worst grade would
// be a judgement that nobody made.
func TestAReportWithoutASignalGivesNoGrade(t *testing.T) {
	t.Parallel()
	floor := &survey.Floor{ID: "f", Name: "Zyx", Samples: []*survey.SamplePoint{throughputPoint(10, 0), throughputPoint(20, 0)}}
	s := &survey.Survey{ID: "s", Name: "Zyx", Status: survey.StatusCompleted, Floors: []*survey.Floor{floor}}
	text := reportIn(t, reporttext.English, s, survey.HeatmapRSSI)
	said := 0
	for _, line := range text {
		if line == "Coverage could not be judged: no RSSI was measured." {
			said++
		}
		if slices.ContainsFunc([]string{"Score", "Average", "Distribution", "Dead", "standards"}, func(judgement string) bool {
			return strings.Contains(line, judgement)
		}) {
			t.Errorf("the report judges coverage: %q", line)
		}
	}
	if said != 3 {
		t.Errorf("the reason is given %d times, want in the summary, for the floor and in place of advice:\n%s", said, strings.Join(text, "\n"))
	}
}

func TestAnUnknownChannelIsADash(t *testing.T) {
	t.Parallel()
	heard := passivePoint(10, &wifi.ScannedNetwork{SSID: "Zyx", BSSID: "aa:bb:cc:00:00:01", Signal: -50, SNR: 30})
	s := &survey.Survey{ID: "s", Name: "Zyx", Floors: []*survey.Floor{{ID: "f", Samples: []*survey.SamplePoint{heard}}}}
	text := strings.Join(reportIn(t, reporttext.English, s, survey.HeatmapRSSI), "|")
	// Band, channel and width of the access point, and the channel of the sample.
	for _, want := range []string{"|Zyx|-|-|-|1|", "|30|Zyx|-|"} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q: %s", want, text)
		}
	}
}
