package survey

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/pdfdoc/pdfdoctest"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext/reporttexttest"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

var hatchImage = regexp.MustCompile(`/Subtype /Image\s+/Width 24\s+/Height 24`)

// printed is what the pages of the report say, without its line breaks.
func printed(t *testing.T, pdf []byte) string {
	t.Helper()
	return strings.Join(strings.Fields(strings.Join(pdfdoctest.Text(t, pdf), " ")), " ")
}

// twoAdapters is a map of a laptop's walk of the west and a USB adapter's walk
// of the whole floor, which read 7 dB less and changed its firmware on the way.
func twoAdapters(t *testing.T) (*Manager, *CombinedMap, []CombinedWalk) {
	t.Helper()
	mgr, walks := storedWalks(t, 2)
	laptop := &wifi.Receiver{Name: "wlan0", Model: "Laptop card", Mode: "scan", HardwareAddr: "00:00:5e:00:53:01"}
	read := func(walk CombinedWalk, x, signal int, receiver *wifi.Receiver) {
		sample := passiveSample([]wifi.ScannedNetwork{{BSSID: "aa:bb:cc:00:00:01", SSID: "corp", Signal: signal, SNR: 90 + signal}})
		if err := mgr.addReading(walk.SurveyID, x, 50, sample, receiver); err != nil {
			t.Fatal(err)
		}
	}
	for _, walk := range walks {
		mgr.surveys[walk.SurveyID].Floors[0].Samples = nil
	}
	for x := 0; x <= 200; x += 20 {
		read(walks[0], x, -50, laptop)
	}
	for x := 0; x <= 380; x += 20 {
		usb := &wifi.Receiver{Name: "wlan1", Model: "USB adapter", Mode: "monitor", Driver: "mt76", Firmware: "1.0"}
		if x > 200 {
			usb.Firmware = "2.0"
		}
		read(walks[1], x, -57, usb)
	}
	return mgr, storedMap(t, mgr, walks), walks
}

func TestTheReportOfACombinedMap(t *testing.T) {
	t.Parallel()
	mgr, stored, _ := twoAdapters(t)
	options := DefaultReportOptions()
	options.CompanyName, options.IncludeRawData, options.Language = "Survey Co", true, reporttext.English
	pdf, err := mgr.GenerateCombinedReport(stored.ID, options)
	if err != nil {
		t.Fatal(err)
	}
	text := printed(t, pdf)
	for _, want := range []string{
		"Survey Co", "North wing", "Walks Combined: 2 | Sample Points Taken: 31",
		"Walk A, Floor 1: 11 sample points, " + time.Now().Format("January 2, 2006"),
		"Sample Points on the Map: 18", "fewer sample points are on the map than were taken",
		"Adapter 1. Laptop card", "Adapter 2. USB adapter (monitor mode)",
		"it read 7 dB lower than the main adapter, the middle value of 11 places.",
		"The maps do not correct for this.",
		"which can shift them: mt76 1.0; mt76 2.0.",
		"The system does not say which unit of this model it was.",
		"Average Signal: -50 dBm", "Average Signal: -57 dBm",
		"Coverage Map: North wing", "Signal to Noise: North wing",
		"1. Laptop card (main) 2. USB adapter (monitor mode)",
		"Recommendations", "Appendix: Raw Sample Data, 2. USB adapter (monitor mode)",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
	// No figure is a mixture of the two adapters, and neither's hardware address
	// leaves the host.
	for _, never := range []string{"Average Signal Strength", "-54 dBm", "00:00:5e", "00:00:5E", "Predicted"} {
		if strings.Contains(text, never) {
			t.Errorf("the report says %q", never)
		}
	}
	if found := len(hatchImage.FindAll(pdf, -1)); found != 2 {
		t.Errorf("the key has %d swatches, want one for each adapter", found)
	}
	if t.Failed() {
		t.Log(text)
	}
}

func TestTheReportNamesAWalkThatNoLongerFits(t *testing.T) {
	t.Parallel()
	mgr, stored, walks := twoAdapters(t)
	mgr.surveys[walks[1].SurveyID].Floors[0].FloorPlan.ScaleM = 0.1
	pdf, err := mgr.GenerateCombinedReport(stored.ID, ReportOptions{Language: reporttext.English})
	if err != nil {
		t.Fatal(err)
	}
	text := printed(t, pdf)
	for _, want := range []string{"Walks Combined: 1 |", "Not on this map: its floor plan now has another scale."} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q in %s", want, text)
		}
	}
	if strings.Contains(text, "USB adapter") || strings.Contains(text, "Executive Summary") {
		t.Errorf("the report says too much: %s", text)
	}
}

// Readings without a noise floor have no margin to judge. Neither report may
// take that for good coverage.
func TestAReportSaysThatCoverageWasNotJudged(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 2)
	options := ReportOptions{IncludeRecommendations: true, Metric: HeatmapSNR, Language: reporttext.English}
	combined, err := mgr.GenerateCombinedReport(storedMap(t, mgr, walks).ID, options)
	if err != nil {
		t.Fatal(err)
	}
	single, err := mgr.GenerateReport(walks[0].SurveyID, options)
	if err != nil {
		t.Fatal(err)
	}
	for name, pdf := range map[string][]byte{"combined map": combined, "survey": single} {
		text := printed(t, pdf)
		if !strings.Contains(text, "Coverage could not be judged: no SNR was measured.") ||
			strings.Contains(text, "meets quality standards") {
			t.Errorf("the report of a %s: %s", name, text)
		}
	}
}

// Throughput tests on a host that names no connection have no signal. A score of
// 0 % and "0 dBm" would be a judgement that nobody made.
func TestTheReportOfACombinedMapGivesNoGradeWithoutASignal(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		withoutSignal []int
		want, never   []string
		said          int
	}{
		"no walk has a signal": {
			[]int{0, 1}, []string{"Executive Summary Coverage could not be judged"},
			[]string{"Score", "Average Signal", "Distribution", "Points on the Map", "standards"}, 4,
		},
		"one adapter has none": {
			[]int{1}, []string{"Sample Points on the Map: 11", "Average Signal: -50 dBm"},
			[]string{" 0 dBm", "fewer sample points"}, 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mgr, stored, walks := twoAdapters(t)
			for _, i := range test.withoutSignal {
				for _, point := range mgr.surveys[walks[i].SurveyID].Floors[0].Samples {
					point.SampleData = &ThroughputSample{DownloadMbps: 90}
				}
			}
			options := DefaultReportOptions()
			options.Language = reporttext.English
			pdf, err := mgr.GenerateCombinedReport(stored.ID, options)
			if err != nil {
				t.Fatal(err)
			}
			text := printed(t, pdf)
			for _, want := range test.want {
				if !strings.Contains(text, want) {
					t.Errorf("the report does not say %q", want)
				}
			}
			for _, never := range test.never {
				if strings.Contains(text, never) {
					t.Errorf("the report says %q", never)
				}
			}
			// In the summary, for each such adapter and in place of advice.
			if said := strings.Count(text, "could not be judged: no RSSI was measured."); said != test.said {
				t.Errorf("the reason is given %d times, want %d", said, test.said)
			}
			if t.Failed() {
				t.Log(text)
			}
		})
	}
}

// A walk is measured, given another plan and at last deleted while reports are
// made. Each report must tell of one moment only.
func TestAReportIsOfOneMoment(t *testing.T) {
	t.Parallel()
	mgr, walks := storedWalks(t, 3)
	id := storedMap(t, mgr, walks).ID
	taken := regexp.MustCompile(`Walks Combined: (\d+) \| Sample Points Taken: (\d+)`)
	walked := regexp.MustCompile(`Walk [ABC], Floor 1: (\d+) sample points`)

	changed := make(chan error, 1)
	go func() {
		last := walks[2].SurveyID
		for x := range 40 {
			sample := passiveSample([]wifi.ScannedNetwork{{BSSID: "aa:bb:cc:00:00:01", Signal: -60}})
			if err := mgr.addReading(last, x*5, 20, sample, unit("", "scan")); err != nil {
				changed <- err
				return
			}
		}
		changed <- mgr.DeleteSurvey(last)
	}()

	for done := false; !done; {
		select {
		case err := <-changed:
			if err != nil {
				t.Fatal(err)
			}
			done = true
		default:
		}
		pdf, err := mgr.GenerateCombinedReport(id, ReportOptions{Language: reporttext.English})
		if err != nil {
			t.Fatal(err)
		}
		text := printed(t, pdf)
		cover, listed := taken.FindStringSubmatch(text), walked.FindAllStringSubmatch(text, -1)
		if cover == nil {
			t.Fatalf("no counts on the cover: %s", text)
		}
		sum := 0
		for _, walk := range listed {
			points, _ := strconv.Atoi(walk[1])
			sum += points
		}
		if cover[1] != strconv.Itoa(len(listed)) || cover[2] != strconv.Itoa(sum) {
			t.Fatalf("the cover says %s walks and %s points, the list %d and %d", cover[1], cover[2], len(listed), sum)
		}
	}
}

// Names, models, drivers and versions come from users and from the system, and
// any of them may hold a character that the fonts lack.
func TestTheReportOfACombinedMapPrintsAnyName(t *testing.T) {
	t.Parallel()
	const name, code = "x📶", `x\u{1f4f6}`
	mgr, _, walks := twoAdapters(t)
	for i, walk := range walks {
		s := mgr.surveys[walk.SurveyID]
		s.Name, s.Floors[0].Name = name, name
		for j, sample := range s.Floors[0].Samples {
			r := *sample.Receiver
			r.Name, r.Driver, r.DriverVersion, r.Firmware = name, name, name, name+strconv.Itoa(j%2)
			r.Model = ""
			if i == 0 {
				r.Model = name + " card"
			}
			sample.Receiver = &r
			for n := range sample.SampleData.(*PassiveSample).Networks {
				sample.SampleData.(*PassiveSample).Networks[n].SSID = name
			}
		}
	}
	stored, err := mgr.CreateCombinedMap(name, walks)
	if err != nil {
		t.Fatal(err)
	}
	options := DefaultReportOptions()
	options.CompanyName, options.IncludeRawData, options.Language = name, true, reporttext.English
	pdf, err := mgr.GenerateCombinedReport(stored.ID, options)
	if err != nil {
		t.Fatal(err)
	}
	text := printed(t, pdf)
	for _, want := range []string{
		code + " Wi-Fi Site Survey Report " + code, "Coverage Map: " + code,
		code + ", " + code + ": 11 sample points", "Walks: " + code + ".",
		"Adapter 1. " + code + " card", "Adapter 2. " + code + " (monitor mode)",
		"1. " + code + " card (main)",
		"shift them: " + strings.Join([]string{code, code, code}, " ") + "0; ",
		"aa:bb:cc:00:00:01 " + code,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
	if t.Failed() {
		t.Log(text)
	}
}

// The Spanish report shares no word with the English one but names, units,
// codes and the words that both languages have.
func TestASpanishReportOfACombinedMapHasNoEnglishInIt(t *testing.T) {
	t.Parallel()
	both := []string{
		"ap", "bssid", "db", "dbm", "fi", "firmware", "ghz", "monitor", "no", "rssi", "snr", "ssid", "wi",
		"aa", "bb", "cc", "zyx", // what the walks name
	}
	for name, change := range map[string]func(*Manager, []CombinedWalk){
		"two adapters": func(*Manager, []CombinedWalk) {},
		"louder than the main one": func(mgr *Manager, walks []CombinedWalk) {
			setSignals(mgr, walks[1], -40)
		},
		"as loud as the main one": func(mgr *Manager, walks []CombinedWalk) {
			setSignals(mgr, walks[1], -50)
		},
		"few common places": func(mgr *Manager, walks []CombinedWalk) {
			floor := mgr.surveys[walks[1].SurveyID].Floors[0]
			floor.Samples = floor.Samples[9:]
			for _, sample := range floor.Samples {
				sample.Receiver = nil
			}
		},
		"another scale": func(mgr *Manager, walks []CombinedWalk) {
			mgr.surveys[walks[1].SurveyID].Floors[0].FloorPlan.ScaleM = 0.1
		},
		"another plan": func(mgr *Manager, walks []CombinedWalk) {
			mgr.surveys[walks[1].SurveyID].Floors[0].FloorPlan.ImageData = "another"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mgr, _, walks := twoAdapters(t)
			for _, walk := range walks {
				s := mgr.surveys[walk.SurveyID]
				s.Name, s.Floors[0].Name = "Zyx", "Zyx"
				for _, sample := range s.Floors[0].Samples {
					r := *sample.Receiver
					r.Model, r.Driver = "Zyx", ""
					if r.Firmware == "1.0" {
						r.Firmware = ""
					}
					sample.Receiver = &r
					sample.SampleData.(*PassiveSample).Networks[0].SSID = "Zyx"
				}
			}
			stored, err := mgr.CreateCombinedMap("Zyx", walks)
			if err != nil {
				t.Fatal(err)
			}
			change(mgr, walks)
			in := map[reporttext.Language][]string{}
			for _, language := range []reporttext.Language{reporttext.English, reporttext.Spanish} {
				options := DefaultReportOptions()
				options.IncludeRawData, options.Language = true, language
				pdf, err := mgr.GenerateCombinedReport(stored.ID, options)
				if err != nil {
					t.Fatal(err)
				}
				in[language] = pdfdoctest.Text(t, pdf)
				for _, line := range in[language] {
					if strings.HasSuffix(line, "…") {
						t.Errorf("%q does not fit its cell", line)
					}
				}
			}
			for _, word := range reporttexttest.SharedWords(in[reporttext.English], in[reporttext.Spanish]) {
				if !slices.Contains(both, word) {
					t.Errorf("the Spanish report says %q, as the English one does", word)
				}
			}
		})
	}
}

func setSignals(mgr *Manager, walk CombinedWalk, signal int) {
	for _, sample := range mgr.surveys[walk.SurveyID].Floors[0].Samples {
		sample.SampleData.(*PassiveSample).Networks[0].Signal = signal
	}
}
