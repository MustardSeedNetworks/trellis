package survey

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
)

// The Coverage page and the report write their advice from the finding, each
// from its own texts. Every finding has to have one, and the two have to be the
// same, or a customer reads one judgement on the page and another in the PDF.
func TestEveryFindingHasItsAdvice(t *testing.T) {
	t.Parallel()
	zone := func(severity string) DeadZone { return DeadZone{Severity: severity} }
	zones := []DeadZone{zone(SeveritySevere), zone(SeverityModerate), zone(SeverityMinor)}

	for _, language := range []reporttext.Language{reporttext.English, reporttext.Spanish} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "i18n", "locales", string(language), "pages.json"))
		if err != nil {
			t.Fatal(err)
		}
		var page struct {
			Coverage struct {
				Advice map[string]map[string]string `json:"advice"`
			} `json:"coverage"`
		}
		if err = json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		raw, err = locales.ReadFile("locales/" + string(language) + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			Advice map[string]map[string]string `json:"advice"`
		}
		if err = json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}
		if !maps.EqualFunc(page.Coverage.Advice, report.Advice, maps.Equal[map[string]string]) {
			t.Errorf("%s: the page and the report give different advice", language)
		}

		words, err := reportWords(language)
		if err != nil {
			t.Fatal(err)
		}
		for _, metric := range []HeatmapType{HeatmapRSSI, HeatmapSNR} {
			edges := edgesFor(DefaultThresholdFor(metric))
			var recs []Recommendation
			for score := range 101 {
				recs = append(recs, generateRecommendations(zones, float64(score), 1, edges)...)
				recs = append(recs, generateRecommendations(slices.Repeat(zones, 2), float64(score), 1, edges)...)
				recs = append(recs, generateRecommendations(nil, float64(score), 1, edges)...)
			}
			found := map[Finding]bool{}
			for _, rec := range recs {
				found[rec.Finding] = true
				advice(words, metric, rec)
			}
			if len(found) != 10 {
				t.Errorf("the analysis gave %d different findings, want all 10: %v", len(found), found)
			}
		}
		if err = words.Err(); err != nil {
			t.Error(err)
		}
	}
}
