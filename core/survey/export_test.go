package survey

import (
	"image"
	"image/color"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
)

// ExportInterpolateColor exports interpolateColor for testing.
func ExportInterpolateColor(stop1, stop2 ColorStop, value float64) color.RGBA {
	return interpolateColor(stop1, stop2, value)
}

// ExportFilterWeakSamples exports filterWeakSamples for testing.
func ExportFilterWeakSamples(samples []SampleValue, threshold float64) []SampleValue {
	return filterWeakSamples(samples, threshold)
}

// ExportCalculateCoverageScore exports calculateCoverageScore for testing.
func ExportCalculateCoverageScore(allSamples, weakSamples []SampleValue) float64 {
	return calculateCoverageScore(allSamples, weakSamples)
}

// ExportDetermineSeverity exports determineSeverity for testing, against the
// bands the given threshold implies in that metric's unit.
func ExportDetermineSeverity(threshold int, avg float64) string {
	return determineSeverity(avg, edgesFor(threshold))
}

// ExportGenerateRecommendations exports generateRecommendations for testing.
func ExportGenerateRecommendations(
	deadZones []DeadZone,
	coverageScore float64,
	totalSamples int,
	threshold int,
) []Recommendation {
	return generateRecommendations(deadZones, coverageScore, totalSamples, edgesFor(threshold))
}

// SetSurvey sets a survey in the manager for testing.
func (m *Manager) SetSurvey(s *Survey) {
	m.surveys[s.ID] = s
}

// GetStoragePath returns the storage path for testing.
func (m *Manager) GetStoragePath() string {
	return m.storagePath
}

// GetSurveys returns the surveys map for testing.
func (m *Manager) GetSurveys() map[string]*Survey {
	return m.surveys
}

// GetScanner returns the configured Scanner for testing.
func (m *Manager) GetScanner() any {
	return m.scanner
}

// GetConnMonitor returns the configured ConnectionMonitor for testing.
func (m *Manager) GetConnMonitor() any {
	return m.connMonitor
}

// GetThroughputMeter returns the configured ThroughputMeter for testing.
func (m *Manager) GetThroughputMeter() any {
	return m.throughputMeter
}

// ExportDistance exports distance for testing.
func ExportDistance(p1, p2 Point2D) float64 {
	return distance(p1, p2)
}

// ExportExtractValue exports extractValue for testing.
func ExportExtractValue(sampleData any, valueType string) float64 {
	return extractValue(sampleData, valueType)
}

// ExportExtractPassiveValue exports extractPassiveValue for testing.
func ExportExtractPassiveValue(data *PassiveSample, valueType string) float64 {
	return extractPassiveValue(data, valueType)
}

// ExportExtractActiveValue exports extractActiveValue for testing.
func ExportExtractActiveValue(data *ActiveSample, valueType string) float64 {
	return extractActiveValue(data, valueType)
}

// ExportExtractThroughputValue exports extractThroughputValue for testing.
func ExportExtractThroughputValue(data *ThroughputSample, valueType string) float64 {
	return extractThroughputValue(data, valueType)
}

// ExportExtractMapValue exports extractMapValue for testing.
func ExportExtractMapValue(data map[string]any, valueType string) float64 {
	return extractMapValue(data, valueType)
}

// ExportGetHeatmapDimensions exports getHeatmapDimensions for testing.
func ExportGetHeatmapDimensions(s *Survey) (int, int) {
	return getHeatmapDimensions(s)
}

// ExportMapHeatmapTypeToValueType exports mapHeatmapTypeToValueType for testing.
func ExportMapHeatmapTypeToValueType(ht HeatmapType) string {
	return mapHeatmapTypeToValueType(ht)
}

// ExportGetColorScaleForType exports getColorScaleForType for testing. A zero
// threshold is the metric's own default, as it is for a caller.
func ExportGetColorScaleForType(ht HeatmapType) ColorScale {
	return getColorScaleForType(ht, 0)
}

// ExportRenderHeatmapToImage exports renderHeatmapToImage for testing.
func ExportRenderHeatmapToImage(
	img *image.RGBA,
	grid [][]float64,
	cellSize int,
	scale *ColorScale,
	opacity uint8,
) {
	renderHeatmapToImage(img, grid, cellSize, scale, opacity)
}

// ExportRenderSamplePoints exports renderSamplePoints for testing.
func ExportRenderSamplePoints(img *image.RGBA, samples []SampleValue) {
	renderSamplePoints(img, samples)
}

// ExportMarkerRadiusForSpacing exports markerRadiusForSpacing for testing.
func ExportMarkerRadiusForSpacing(spacing float64) int {
	return markerRadiusForSpacing(spacing)
}

// ExportRenderGrid exports renderGrid for testing.
func ExportRenderGrid(img *image.RGBA, cellSize int) {
	renderGrid(img, cellSize)
}

// CreateTestImage creates a test image for testing.
func CreateTestImage(width, height int) *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, width, height))
}

// ExportGetCoverageGrade exports getCoverageGrade for testing.
func ExportGetCoverageGrade(score float64) string {
	return getCoverageGrade(score)
}

// ExportGetGradeColor exports getGradeColor for testing.
func ExportGetGradeColor(grade string) []int {
	return getGradeColor(grade)
}

// ExportGetStatusColor exports getStatusColor for testing.
func ExportGetStatusColor(status Status) []int {
	return getStatusColor(status)
}

// ExportReportRecommendations exports the findings the PDF report prints, so a
// test can assert on them without decoding a compressed PDF.
func ExportReportRecommendations(s *Survey, opts ReportOptions) []Recommendation {
	advice, _ := NewReportGenerator(s, opts).recommendations()
	return advice
}

// ExportPriorityKey exports priorityKey for testing.
func ExportPriorityKey(p RecommendationPriority) string {
	return priorityKey(p)
}

// ExportAdvice is recs in English, as the report about metric prints them.
func ExportAdvice(metric HeatmapType, recs []Recommendation) ([]string, error) {
	words, err := reportWords(reporttext.English)
	if err != nil {
		return nil, err
	}
	texts := make([]string, 0, len(recs))
	for _, rec := range recs {
		texts = append(texts, advice(words, metric, rec))
	}
	return texts, words.Err()
}

// ExportCalculateSurveyStats exports calculateSurveyStats for testing.
func ExportCalculateSurveyStats(samples []*SamplePoint) SurveyStats {
	return calculateSurveyStats(samples)
}

// ExportGetPassiveSampleFromPoint exports getPassiveSampleFromPoint for testing.
func ExportGetPassiveSampleFromPoint(sp *SamplePoint) *PassiveSample {
	return getPassiveSampleFromPoint(sp)
}

// SetCaptureGap shortens the continuous-capture cadence for tests. The shipping
// cadence leaves the radio free between sweeps; a test asserting on the loop's
// output should not have to sleep out a real one.
func (m *Manager) SetCaptureGap(d time.Duration) {
	m.testCaptureGap = d
}
