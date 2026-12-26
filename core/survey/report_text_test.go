package survey_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/pdfdoc/pdfdoctest"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// printedReport is the text of a report with every section, whose names are
// all name.
func printedReport(t *testing.T, name string) []string {
	t.Helper()
	network := &wifi.ScannedNetwork{
		BSSID: "aa:bb:cc:00:00:01", SSID: name, Signal: -50, Channel: 6, Frequency: 2437, ChannelWidth: 20,
	}
	s := &survey.Survey{
		ID: "s", Name: name, Description: "first line\n" + name, Status: survey.StatusCompleted, CreatedAt: time.Now(),
		Floors: []*survey.Floor{{
			ID: "f", Name: name,
			Samples: []*survey.SamplePoint{passivePoint(10, network), passivePoint(20, network)},
		}},
	}
	options := englishReport()
	options.IncludeRawData = true
	options.CompanyName = name
	pdf, err := survey.NewReportGenerator(s, options).Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return pdfdoctest.Text(t, pdf)
}

func TestReportPrintsNamesAsTheyAreWritten(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"Edificio Núñez": "Edificio Núñez",
		"Café ñ":         "Café ñ",
		"Сеть":           "Сеть",
		"家📶":             `\u{5bb6}\u{1f4f6}`,
		"Caf\xe9":        `Caf\x{e9}`,
	} {
		t.Run(want, func(t *testing.T) {
			t.Parallel()
			text := printedReport(t, name)
			printed := 0
			for _, line := range text {
				if line == want {
					printed++
				}
			}
			// Company, survey, description, access point table and two samples.
			if printed != 6 {
				t.Errorf("%q is printed %d times, want 6:\n%s", want, printed, strings.Join(text, "\n"))
			}
			if !slices.Contains(text, "Floor Analysis: "+want) {
				t.Errorf("the floor's name is not printed as %q:\n%s", want, strings.Join(text, "\n"))
			}
		})
	}
}

// A long name ends in an ellipsis where its column ends, and not inside the
// code of a character. The headings print all of it, on several lines.
func TestReportCutsALongNameToItsColumn(t *testing.T) {
	t.Parallel()
	t.Run("a name of several words", func(t *testing.T) {
		t.Parallel()
		name := strings.Repeat("Ñandú wide ", 12)
		text := printedReport(t, name)
		cut := slices.DeleteFunc(slices.Clone(text), func(line string) bool { return !strings.HasSuffix(line, "…") })
		if len(cut) != 4 { // company, access point table, two samples
			t.Fatalf("%d texts are cut, want 4: %q", len(cut), cut)
		}
		for _, line := range cut {
			if !strings.HasPrefix(name, strings.TrimSuffix(line, "…")) || len(line) < 20 {
				t.Errorf("%q is not the start of the name", line)
			}
		}
		if whole := strings.Join(text, " "); strings.Count(whole, "Ñandú") < 3*12 {
			t.Errorf("the headings do not print the whole name:\n%s", whole)
		}
	})
	t.Run("codes", func(t *testing.T) {
		t.Parallel()
		const code = `\u{5bb6}`
		cut := 0
		for _, line := range printedReport(t, strings.Repeat("家", 32)) {
			codes, isCut := strings.CutSuffix(line, "…")
			if !isCut {
				continue
			}
			cut++
			if n := strings.Count(codes, code); n == 0 || codes != strings.Repeat(code, n) {
				t.Errorf("%q is cut inside a code", line)
			}
		}
		if cut == 0 {
			t.Error("nothing is cut")
		}
	})
}

// An emoji that reached fpdf would end the program, so one is in every text
// that comes from outside.
func TestReportSurvivesAnEmojiInEveryName(t *testing.T) {
	t.Parallel()
	const emoji = "📶"
	floor := comparedFloor()
	floor.ID, floor.Name = emoji, emoji
	for i := range floor.APLocations {
		ap := &floor.APLocations[i]
		ap.Label, ap.Vendor, ap.Notes = emoji, emoji, emoji
	}
	floor.ClientLocations = []survey.ClientLocation{{ID: emoji, Label: emoji, MAC: emoji}}
	for _, sample := range floor.Samples {
		for _, network := range sample.SampleData.(*survey.PassiveSample).Networks {
			network.SSID = emoji
		}
	}
	unnamed := &wifi.ScannedNetwork{SSID: emoji, BSSID: emoji, Signal: -85, Channel: 6, Frequency: 2437}
	floor.Samples = append(floor.Samples, passivePoint(90, unnamed))
	s := &survey.Survey{
		ID: emoji, Name: emoji, Description: emoji, Interface: emoji, Status: emoji, CreatedAt: time.Now(),
		Floors: []*survey.Floor{floor, {ID: "f2", Name: emoji}},
	}
	options := englishReport()
	options.IncludeRawData = true
	options.CompanyName = emoji
	pdf, err := survey.NewReportGenerator(s, options).Generate()
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	text := strings.Join(pdfdoctest.Text(t, pdf), "\n")
	if strings.Contains(text, emoji) || strings.Count(text, `\u{1f4f6}`) < 10 {
		t.Errorf("the emoji are not printed as codes:\n%s", text)
	}
	for _, want := range []string{`Predicted Signal 5 GHz: \u{1f4f6}`, `Status: \u{1f4f6}`} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q", want)
		}
	}
}

// The report's own words fit their cells.
func TestReportCutsNoneOfItsOwnText(t *testing.T) {
	t.Parallel()
	for _, line := range printedReport(t, "Lobby") {
		if strings.HasSuffix(line, "…") {
			t.Errorf("%q does not fit its cell", line)
		}
	}
}

// A heading is on the page of the lines it is about, wherever the text above it
// ends. The floor's name wraps, so a longer one moves the rest down the page.
func TestReportLeavesNoHeadingAlone(t *testing.T) {
	t.Parallel()
	headings := []string{
		"Key Metrics", "Signal Quality Distribution", "Coverage Statistics", "Wi-Fi Channels Detected",
		"Access Points Heard", "Median RSSI", "Implementation Notes",
	}
	moved := false
	for words := range 40 {
		s := &survey.Survey{ID: "s", Name: "Pages", CreatedAt: time.Now(), Floors: []*survey.Floor{{
			ID: "f", Name: strings.Repeat("Headquarters ", 3*words+1),
			Samples: []*survey.SamplePoint{passivePoint(10, &wifi.ScannedNetwork{
				BSSID: "aa:bb:cc:00:00:01", Signal: -50, Channel: 36, Frequency: 5180,
			})},
		}}}
		pdf, err := survey.NewReportGenerator(s, survey.ReportOptions{IncludeRecommendations: true, Language: reporttext.English}).Generate()
		if err != nil {
			t.Fatal(err)
		}
		for _, page := range pdfdoctest.Pages(t, pdf) {
			if last := page[len(page)-1]; slices.Contains(headings, last) {
				t.Fatalf("with a name of %d words a page ends with the heading %q", 3*words+1, last)
			}
			moved = moved || page[0] == "Access Points Heard"
		}
	}
	if !moved {
		t.Error("no name was long enough to move a heading, so this proves nothing")
	}
}
