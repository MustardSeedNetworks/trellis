package survey

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The Coverage page writes its advice from the finding, so a finding without a
// text in one of the languages would show a key in place of a sentence.
func TestEveryFindingHasItsAdvice(t *testing.T) {
	t.Parallel()
	zone := func(severity string) DeadZone { return DeadZone{Severity: severity} }
	zones := []DeadZone{zone(SeveritySevere), zone(SeverityModerate), zone(SeverityMinor)}

	for _, language := range []string{"en", "es"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "i18n", "locales", language, "pages.json"))
		if err != nil {
			t.Fatal(err)
		}
		var pages struct {
			Coverage struct {
				Advice map[HeatmapType]map[string]string `json:"advice"`
			} `json:"coverage"`
		}
		if err = json.Unmarshal(raw, &pages); err != nil {
			t.Fatal(err)
		}
		for _, metric := range []HeatmapType{HeatmapRSSI, HeatmapSNR} {
			edges := edgesFor(DefaultThresholdFor(metric))
			var recs []Recommendation
			for score := range 101 {
				recs = append(recs, generateRecommendations(metric, zones, float64(score), 1, edges)...)
				recs = append(recs, generateRecommendations(metric, nil, float64(score), 1, edges)...)
			}
			texts := pages.Coverage.Advice[metric]
			found := map[Finding]bool{}
			for _, rec := range recs {
				found[rec.Finding] = true
				keys := []string{string(rec.Finding)}
				if rec.Zones > 0 {
					keys = []string{string(rec.Finding) + "_one", string(rec.Finding) + "_other"}
				}
				if slices.ContainsFunc(keys, func(key string) bool { return texts[key] == "" }) {
					t.Fatalf("%s: the %s advice has no text for %v", language, metric, keys)
				}
			}
			if len(found) != 10 {
				t.Errorf("the analysis gave %d different findings, want all 10: %v", len(found), found)
			}
		}
	}
}
