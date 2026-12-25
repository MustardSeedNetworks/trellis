package survey

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"time"

	"github.com/go-pdf/fpdf"
)

// addCoverPage creates the report cover page.
func (g *ReportGenerator) addCoverPage() {
	g.pdf.AddPage()

	// Header with company name if provided
	if g.options.CompanyName != "" {
		g.pdf.SetFont("Arial", "", pdfFontSizeBody)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.CellFormat(0, pdfSpacingSection, g.options.CompanyName, "", 1, "C", false, 0, "")
	}

	// Main title
	g.pdf.Ln(pdfSpacingCover)
	g.pdf.SetFont("Arial", "B", pdfFontSizeTitle)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingTitle, "Wi-Fi Site Survey Report", "", 1, "C", false, 0, "")

	// Survey name
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("Arial", "", pdfFontSizeSubtitle)
	g.pdf.SetTextColor(pdfColorGrayDark, pdfColorGrayDark, pdfColorGrayDark)
	g.pdf.CellFormat(0, pdfSpacingSection, g.survey.Name, "", 1, "C", false, 0, "")

	// Description if provided
	if g.survey.Description != "" {
		g.pdf.Ln(pdfSpacingSmall)
		g.pdf.SetFont("Arial", "I", pdfFontSizeBody)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.MultiCell(0, pdfSpacingMedium, g.survey.Description, "", "C", false)
	}

	// Date info
	g.pdf.Ln(pdfSpacingHuge)
	g.pdf.SetFont("Arial", "", pdfFontSizeBody)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)

	dateStr := time.Now().Format("January 2, 2006")
	g.pdf.CellFormat(0, pdfSpacingLarge, fmt.Sprintf("Report Generated: %s", dateStr), "", 1, "C", false, 0, "")

	surveyDate := g.survey.CreatedAt.Format("January 2, 2006")
	g.pdf.CellFormat(0, pdfSpacingLarge, fmt.Sprintf("Survey Date: %s", surveyDate), "", 1, "C", false, 0, "")

	// Status
	g.pdf.Ln(pdfSpacingSmall)
	g.pdf.SetFont("Arial", "B", pdfFontSizeBody)
	statusColor := getStatusColor(g.survey.Status)
	g.pdf.SetTextColor(statusColor[0], statusColor[1], statusColor[2])
	g.pdf.CellFormat(0, pdfSpacingLarge, fmt.Sprintf("Status: %s", g.survey.Status), "", 1, "C", false, 0, "")

	// Building info
	g.pdf.Ln(pdfSpacingMajor)
	g.pdf.SetFont("Arial", "", pdfFontSizeNormal)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)

	floorCount := len(g.survey.Floors)
	sampleCount := len(g.survey.GetAllMeasuredSamples())
	g.pdf.CellFormat(
		0,
		pdfSpacingNormal,
		fmt.Sprintf("Floors: %d | Sample Points: %d", floorCount, sampleCount),
		"",
		1,
		"C",
		false,
		0,
		"",
	)
}

// addExecutiveSummary adds the executive summary section.
func (g *ReportGenerator) addExecutiveSummary() {
	g.pdf.AddPage()
	g.addSectionHeader("Executive Summary")

	// Calculate overall statistics
	allSamples := g.survey.GetAllMeasuredSamples()
	stats := calculateSurveyStats(allSamples)

	// Coverage score card
	g.pdf.Ln(pdfSpacingSmall)
	g.addStatCard(
		"Overall Coverage Score",
		fmt.Sprintf("%.0f%%", stats.CoverageScore),
		getCoverageGrade(stats.CoverageScore),
	)

	// Key metrics table
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("Arial", "B", pdfFontSizeBody)
	g.pdf.CellFormat(0, pdfSpacingLarge, "Key Metrics", "", 1, "L", false, 0, "")

	g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
	metrics := []struct {
		label string
		value string
	}{
		{"Total Sample Points", strconv.Itoa(stats.TotalSamples)},
		{"Average Signal Strength", fmt.Sprintf("%d dBm", stats.AvgRSSI)},
		{"Minimum Signal", fmt.Sprintf("%d dBm", stats.MinRSSI)},
		{"Maximum Signal", fmt.Sprintf("%d dBm", stats.MaxRSSI)},
		{"Weak Coverage Areas", strconv.Itoa(stats.WeakAreas)},
		{"Dead Zones Detected", strconv.Itoa(stats.DeadZones)},
	}

	for _, m := range metrics {
		g.addMetricRow(m.label, m.value)
	}

	// Signal distribution breakdown
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("Arial", "B", pdfFontSizeBody)
	g.pdf.CellFormat(0, pdfSpacingLarge, "Signal Quality Distribution", "", 1, "L", false, 0, "")

	g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
	signalDist := []struct {
		label   string
		percent float64
		color   []int
	}{
		{"Excellent (> -50 dBm)", stats.ExcellentPercent, []int{40, 167, 69}},
		{"Good (-50 to -65 dBm)", stats.GoodPercent, []int{144, 238, 144}},
		{"Fair (-65 to -75 dBm)", stats.FairPercent, []int{255, 193, 7}},
		{"Poor (-75 to -85 dBm)", stats.PoorPercent, []int{255, 128, 0}},
		{"Dead (< -85 dBm)", stats.DeadPercent, []int{220, 53, 69}},
	}

	for _, dist := range signalDist {
		g.addDistributionBar(dist.label, dist.percent, dist.color)
	}
}

// addFloorAnalysis adds per-floor analysis sections.
func (g *ReportGenerator) addFloorAnalysis() {
	floors := g.survey.Floors
	if len(floors) == 0 {
		return
	}

	// Sort floors by level
	sortedFloors := make([]*Floor, len(floors))
	copy(sortedFloors, floors)
	sort.Slice(sortedFloors, func(i, j int) bool {
		return sortedFloors[i].Level < sortedFloors[j].Level
	})

	for _, floor := range sortedFloors {
		g.addFloorSection(floor)
	}
}

// addFloorSection adds analysis for a single floor.
func (g *ReportGenerator) addFloorSection(floor *Floor) {
	g.pdf.AddPage()
	g.addSectionHeader(fmt.Sprintf("Floor Analysis: %s", floor.Name))

	// Floor info
	g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(
		0,
		pdfSpacingMedium,
		fmt.Sprintf("Level: %d | Samples: %d", floor.Level, len(floor.MeasuredSamples())),
		"",
		1,
		"L",
		false,
		0,
		"",
	)

	// Floor plan dimensions if available
	if floor.FloorPlan != nil {
		g.pdf.CellFormat(
			0,
			pdfSpacingMedium,
			fmt.Sprintf("Dimensions: %d x %d px", floor.FloorPlan.Width, floor.FloorPlan.Height),
			"",
			1,
			"L",
			false,
			0,
			"",
		)
		if floor.FloorPlan.ScaleM > 0 {
			g.pdf.CellFormat(
				0,
				pdfSpacingMedium,
				fmt.Sprintf("Scale: %.2f m/px", floor.FloorPlan.ScaleM),
				"",
				1,
				"L",
				false,
				0,
				"",
			)
		}
	}

	// Floor statistics
	if measured := floor.MeasuredSamples(); len(measured) > 0 {
		g.pdf.Ln(pdfSpacingSmall)
		stats := calculateFloorStats(measured)

		g.pdf.SetFont("Arial", "B", pdfFontSizeNormal)
		g.pdf.SetTextColor(0, 0, 0)
		g.pdf.CellFormat(0, pdfSpacingLarge, "Coverage Statistics", "", 1, "L", false, 0, "")

		g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
		floorMetrics := []struct {
			label string
			value string
		}{
			{"Coverage Score", fmt.Sprintf("%.0f%%", stats.CoverageScore)},
			{"Average Signal", fmt.Sprintf("%d dBm", stats.AvgRSSI)},
			{"Signal Range", fmt.Sprintf("%d to %d dBm", stats.MinRSSI, stats.MaxRSSI)},
			{"Weak Spots", strconv.Itoa(stats.WeakAreas)},
		}

		for _, m := range floorMetrics {
			g.addMetricRow(m.label, m.value)
		}

		// Channel usage summary
		channels := channelUse(APInventory(measured))
		if len(channels) > 0 {
			g.pdf.Ln(pdfSpacingSmall)
			g.pdf.SetFont("Arial", "B", pdfFontSizeNormal)
			g.pdf.CellFormat(0, pdfSpacingLarge, "Wi-Fi Channels Detected", "", 1, "L", false, 0, "")

			g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
			for _, ch := range channels {
				g.pdf.CellFormat(
					0,
					pdfSpacingMedium,
					channelLine(ch),
					"",
					1,
					"L",
					false,
					0,
					"",
				)
			}
		}

		g.addFloorAPTable(measured)
	} else {
		g.pdf.Ln(pdfSpacingSmall)
		g.pdf.SetFont("Arial", "I", pdfFontSizeSmall)
		g.pdf.SetTextColor(pdfColorGrayMuted, pdfColorGrayMuted, pdfColorGrayMuted)
		g.pdf.CellFormat(0, pdfSpacingLarge, "No samples collected for this floor", "", 1, "L", false, 0, "")
	}

	// The maps. A plan is not required: a floor with no plan uploaded — and
	// every AirMagnet import, since an .svd carries none — still has positions,
	// and the heatmap is bounded by the measurements themselves. Requiring one
	// here meant a walk done before anyone drew a plan, and every floor after
	// the first in a multi-floor survey, got statistics and no map.
	// Measurements, not points: a floor holding nothing but failed attempts has
	// no extent to draw and no layer to draw on it (ADR-0009).
	if g.options.IncludeHeatmaps && len(floor.MeasuredSamples()) > 0 {
		g.addFloorLayers(floor)
	}
}

// channelLine is ch as the report prints it.
func channelLine(ch ChannelUse) string {
	line := fmt.Sprintf("Channel %d", ch.Channel)
	if ch.Band != "" {
		line += " (" + ch.Band + ")"
	}
	if ch.APs == 1 {
		return line + ": 1 access point"
	}
	return fmt.Sprintf("%s: %d access points", line, ch.APs)
}

// addFloorAPTable lists every access point heard on the floor.
//
// The statistics above say how good coverage is; this says who provides it,
// which is the part of a survey a customer acts on: the AP to move, re-power
// or re-channel is named here by BSSID.
func (g *ReportGenerator) addFloorAPTable(measured []*SamplePoint) {
	aps := APInventory(measured)
	if len(aps) == 0 {
		return
	}

	g.pdf.Ln(pdfSpacingSmall)
	g.pdf.SetFont("Arial", "B", pdfFontSizeNormal)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingLarge, "Access Points Heard", "", 1, "L", false, 0, "")

	g.pdf.SetFont("Arial", "B", pdfFontSizeTableHeader)
	g.pdf.SetFillColor(pdfColorGrayTableBg, pdfColorGrayTableBg, pdfColorGrayTableBg)
	headers := []struct {
		text  string
		width float64
	}{
		{"BSSID", apColBSSIDWidth},
		{"SSID", apColSSIDWidth},
		{"Band", apColBandWidth},
		{"Channel", apColChannelWidth},
		{"Width", apColWidthWidth},
		{"Samples", apColSamplesWidth},
		{"Best RSSI", apColRSSIWidth},
		{"Median RSSI", apColRSSIWidth},
	}
	for _, h := range headers {
		g.pdf.CellFormat(h.width, pdfSpacingNormal, h.text, "1", 0, "C", true, 0, "")
	}
	g.pdf.Ln(-1)

	g.pdf.SetFont("Arial", "", pdfFontSizeTiny)
	for _, ap := range aps {
		ssid := "-"
		if ap.SSID != "" {
			ssid = truncateString(ap.SSID, pdfSSIDMaxLength)
		}
		width := "-"
		if ap.Width > 0 {
			width = strconv.Itoa(ap.Width)
		}
		cells := []struct {
			text  string
			width float64
			align string
		}{
			{ap.BSSID, apColBSSIDWidth, "L"},
			{ssid, apColSSIDWidth, "L"},
			{ap.Band, apColBandWidth, "C"},
			{strconv.Itoa(ap.Channel), apColChannelWidth, "C"},
			{width, apColWidthWidth, "C"},
			{strconv.Itoa(ap.Samples), apColSamplesWidth, "C"},
			{strconv.Itoa(ap.BestRSSI), apColRSSIWidth, "C"},
			{strconv.Itoa(ap.MedianRSSI), apColRSSIWidth, "C"},
		}
		for _, c := range cells {
			g.pdf.CellFormat(c.width, pdfSpacingMedium, c.text, "1", 0, c.align, false, 0, "")
		}
		g.pdf.Ln(-1)
	}
}

// reportLayers are the maps a floor can carry, in the order a report is read.
// Signal is the baseline every passive walk has; the rest exist only if that
// walk measured them, which is why a missing one is silence rather than a note.
var reportLayers = []struct {
	kind     HeatmapType
	title    string
	unit     string
	baseline bool
}{
	{HeatmapRSSI, "Coverage Map", "dBm", true},
	{HeatmapSNR, "Signal to Noise", "dB", false},
	{HeatmapDownload, "Download Throughput", "Mbps", false},
	{HeatmapUpload, "Upload Throughput", "Mbps", false},
}

// addFloorLayers draws every layer this floor actually measured.
//
// The Coverage page has offered signal, noise ratio and both throughput
// directions since the active survey landed; the report drew only signal, so a
// walk whose whole point was "what does a client actually get here" produced a
// PDF that never said. A layer with no readings of its kind is skipped without
// comment — an operator who did not run iperf3 does not need a page telling
// them so — while the signal layer says why it is missing, because a passive
// walk that produced no map at all is a fault worth naming.
func (g *ReportGenerator) addFloorLayers(floor *Floor) {
	for _, layer := range reportLayers {
		config := DefaultHeatmapConfig()
		config.Type = layer.kind
		// The operator's floor belongs to the metric they analysed, so only
		// that layer's ramp steps at it; the others keep their own default.
		// Painting an SNR map stepped at -70 dBm is the "parallel generator
		// that never saw a threshold" defect in a second costume.
		if layer.kind == g.options.Metric {
			config.Threshold = float64(g.options.Threshold)
		}
		result, err := GenerateFloorHeatmap(floor, config)
		if err != nil {
			if layer.baseline {
				g.addFloorHeatmapUnavailable(err)
			}
			continue
		}
		g.addFloorHeatmapPage(floor, layer.title, layer.unit, result, fmt.Sprintf(
			"%s across %d measured points, %.0f to %.0f %s.",
			layer.title, result.SampleCount, result.Stats.Min, result.Stats.Max, layer.unit,
		))
	}
	g.addFloorPrediction(floor)
}

// predictionBands is the order a floor's predictions are printed in.
var predictionBands = []string{"2.4 GHz", "5 GHz", "6 GHz"}

// addFloorPrediction prints, for each band the floor's placed APs were walked
// on, the predicted map and where it disagrees with the walk, with the error
// in numbers. A band with nothing to compare is silent: a prediction nobody
// can check is the planner's view, and the report is about the floor.
func (g *ReportGenerator) addFloorPrediction(floor *Floor) {
	for _, band := range predictionBands {
		config := DefaultHeatmapConfig()
		config.Band = band
		config.Type = HeatmapPredictedDelta
		delta, err := GenerateFloorHeatmap(floor, config)
		if err != nil {
			continue
		}
		config.Type = HeatmapPredictedRSSI
		predicted, err := GenerateFloorHeatmap(floor, config)
		if err != nil {
			continue
		}
		title := "Predicted Signal " + band
		g.addFloorHeatmapPage(floor, title, "dBm", predicted, fmt.Sprintf(
			"%s from %d placed APs, %.0f to %.0f dBm.",
			title, len(predicted.Calibrations), predicted.Stats.Min, predicted.Stats.Max,
		))
		e := delta.PredictionError
		g.addFloorHeatmapPage(floor, "Prediction Error "+band, "dB", delta, fmt.Sprintf(
			"Predicted minus walked, over %d cells holding %d walked points: "+
				"mean absolute error %.1f dB, 95th percentile %.1f dB.",
			e.Cells, delta.SampleCount, e.MeanAbsDB, e.P95AbsDB,
		))
	}
}

// addFloorHeatmap draws the floor's coverage map onto its own page.
//
// This is what the report is read for — the numbers above are the caption.
// The map is rendered from this floor's samples on this floor's plan, so a
// multi-floor survey gets one map per floor rather than the same one repeated.
//
// A floor whose map will not render keeps its measurements: the section says
// so and moves on, because a page of correct statistics is worth more than a
// failed report.
func (g *ReportGenerator) addFloorHeatmapPage(
	floor *Floor, title, unit string, result *HeatmapResult, caption string,
) {
	g.pdf.AddPage()
	g.addSectionHeader(fmt.Sprintf("%s: %s", title, floor.Name))

	// fpdf keys registered images by name and reuses them, so the floor id and
	// the layer keep two maps from collapsing onto whichever was registered
	// first — the bug this naming already prevented between floors, which
	// every extra layer per floor would otherwise have reintroduced.
	name := "heatmap-" + floor.ID + "-" + title
	g.pdf.RegisterImageOptionsReader(
		name,
		fpdf.ImageOptions{ImageType: "PNG", ReadDpi: false},
		bytes.NewReader(result.Image),
	)
	if g.pdf.Err() {
		// RegisterImageOptionsReader records the failure on the document
		// itself, which would otherwise poison Output for every later section.
		g.pdf.ClearError()
		g.addFloorHeatmapUnavailable(errors.New("the map could not be embedded"))
		return
	}

	// Fit to the printable width, preserving the plan's aspect ratio. Height 0
	// tells fpdf to derive it.
	left, _, right, _ := g.pdf.GetMargins()
	pageWidth, _ := g.pdf.GetPageSize()
	g.pdf.ImageOptions(
		name, left, g.pdf.GetY(), pageWidth-left-right, 0,
		true, fpdf.ImageOptions{ImageType: "PNG"}, 0, "",
	)

	g.pdf.Ln(pdfSpacingSmall)
	g.addHeatmapKey(result.Scale, unit)

	g.pdf.Ln(pdfSpacingTiny)
	g.pdf.SetFont("Arial", "I", pdfFontSizeTiny)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.MultiCell(0, pdfSpacingMedium, caption, "", "L", false)
}

// addHeatmapKey prints the scale that painted the map above it.
//
// A printed map had no key at all: on screen the legend comes from the same
// reply as the image, and the PDF simply left it out. That was survivable
// while the ramp was a traffic light everyone could guess; a ramp that steps
// at the operator's own threshold has to say where the step is (#484).
//
// The swatches are read from the result's own scale, not from a copy, so this
// cannot drift from the pixels beside it.
func (g *ReportGenerator) addHeatmapKey(scale ColorScale, unit string) {
	const (
		swatch = 4.0 // mm
		gap    = 2.0
		label  = 22.0
	)

	g.pdf.SetFont("Arial", "", pdfFontSizeTiny)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	y := g.pdf.GetY()
	left, _, _, _ := g.pdf.GetMargins()
	x := left

	labels := heatmapKeyLabels(scale.Stops)
	for i, stop := range scale.Stops {
		g.pdf.SetFillColor(int(stop.Color.R), int(stop.Color.G), int(stop.Color.B))
		g.pdf.Rect(x, y, swatch, swatch, "F")
		g.pdf.SetXY(x+swatch+gap, y-1)
		g.pdf.CellFormat(label, swatch+2, labels[i]+" "+unit, "", 0, "L", false, 0, "")
		x += swatch + gap + label
	}
	g.pdf.SetXY(left, y+swatch+gap)
}

// heatmapKeyLabels names each stop of the key, to a tenth of a unit.
//
// The coverage ramp's step is two stops thresholdStepEpsilon apart, which no
// printed precision separates: at whole decibels the orange and teal swatches
// either side of a -60 dBm threshold both read "-60 dBm" (#571). A stop whose
// label would repeat the next one's is the top of the band below that stop, so
// it reads "< -60". A tenth, not a whole unit, because a threshold clamped
// inside the range lands on a half (-33.5 dBm) and rounding it would print a
// step that is not where the map steps.
func heatmapKeyLabels(stops []ColorStop) []string {
	labels := make([]string, len(stops))
	for i, stop := range stops {
		labels[i] = strconv.FormatFloat(math.Round(stop.Value*10)/10, 'f', -1, 64)
	}
	for i := range len(labels) - 1 {
		if labels[i] == labels[i+1] {
			labels[i] = "< " + labels[i+1]
		}
	}
	return labels
}

// addFloorHeatmapUnavailable says why the map is missing, in place of it.
func (g *ReportGenerator) addFloorHeatmapUnavailable(cause error) {
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("Arial", "I", pdfFontSizeSmall)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(
		0,
		pdfSpacingMedium,
		fmt.Sprintf("Coverage map unavailable for this floor: %s.", cause),
		"",
		1,
		"L",
		false,
		0,
		"",
	)
}

// recommendations is the findings the report prints: the same analysis the
// Coverage page shows, against the operator's metric and threshold. The report
// used to run a parallel generator of its own that never saw a threshold, so
// every PDF said "-85 dBm" however the survey had actually been analysed.
func (g *ReportGenerator) recommendations() []Recommendation {
	analysis, err := DetectDeadZones(g.survey, g.options.Metric, g.options.Threshold, nil)
	if err != nil {
		return nil
	}
	return analysis.Recommendations
}

// addRecommendations adds the recommendations section.
func (g *ReportGenerator) addRecommendations() {
	g.pdf.AddPage()
	g.addSectionHeader("Recommendations")

	recommendations := g.recommendations()

	if len(recommendations) == 0 {
		g.pdf.SetFont("Arial", "I", pdfFontSizeSmall)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.CellFormat(
			0,
			pdfSpacingLarge,
			"No specific recommendations - Wi-Fi coverage meets quality standards.",
			"",
			1,
			"L",
			false,
			0,
			"",
		)
		return
	}

	g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
	g.pdf.SetTextColor(0, 0, 0)

	for i, rec := range recommendations {
		g.pdf.Ln(pdfSpacingTiny)
		priority := getPriorityLabel(rec.Priority)

		// Priority badge
		g.pdf.SetFont("Arial", "B", pdfFontSizePriority)
		switch rec.Priority {
		case PriorityHigh:
			g.pdf.SetTextColor(priorityHighColorR, priorityHighColorG, priorityHighColorB)
		case PriorityMedium:
			g.pdf.SetTextColor(priorityMediumColorR, priorityMediumColorG, priorityMediumColorB)
		case PriorityLow:
			g.pdf.SetTextColor(priorityLowColorR, priorityLowColorG, priorityLowColorB)
		}
		g.pdf.CellFormat(pdfSpacingPriority, pdfSpacingMedium, priority, "1", 0, "C", false, 0, "")

		// Recommendation text
		g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
		g.pdf.SetTextColor(0, 0, 0)
		g.pdf.MultiCell(0, pdfSpacingMedium, fmt.Sprintf(" %d. %s", i+1, rec.Text), "", "L", false)
	}

	// Implementation notes
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("Arial", "B", pdfFontSizeNormal)
	g.pdf.CellFormat(0, pdfSpacingLarge, "Implementation Notes", "", 1, "L", false, 0, "")

	g.pdf.SetFont("Arial", "", pdfFontSizeSmall)
	notes := []string{
		"High priority items should be addressed within 1-2 weeks",
		"Consider Wi-Fi 6/6E access points for improved capacity",
		"Verify power levels and channel assignments after changes",
		"Re-survey affected areas after implementing changes",
	}

	for _, note := range notes {
		g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
		g.pdf.CellFormat(pdfSpacingSmall, pdfSpacingMedium, "-", "", 0, "L", false, 0, "")
		g.pdf.CellFormat(0, pdfSpacingMedium, note, "", 1, "L", false, 0, "")
	}
}

// addRawDataAppendix adds the raw data appendix section.
// snrCell prints a point's SNR, or "-" when its capture measured no noise
// floor and core carries the SNR as 0.
func snrCell(snr int) string {
	if snr == 0 {
		return "-"
	}
	return strconv.Itoa(snr)
}

func (g *ReportGenerator) addRawDataAppendix() {
	g.pdf.AddPage()
	g.addSectionHeader("Appendix: Raw Sample Data")

	allSamples := g.survey.GetAllMeasuredSamples()
	if len(allSamples) == 0 {
		g.pdf.SetFont("Arial", "I", pdfFontSizeSmall)
		g.pdf.CellFormat(0, pdfSpacingLarge, "No sample data collected", "", 1, "L", false, 0, "")
		return
	}

	// Table header
	g.pdf.SetFont("Arial", "B", pdfFontSizeTableHeader)
	g.pdf.SetFillColor(pdfColorGrayTableBg, pdfColorGrayTableBg, pdfColorGrayTableBg)
	headers := []struct {
		text  string
		width float64
	}{
		{"#", tableColIndexWidth},
		{"X", tableColCoordWidth},
		{"Y", tableColCoordWidth},
		{"RSSI", tableColRSSIWidth},
		{"SNR", tableColSNRWidth},
		{"SSID", tableColSSIDWidth},
		{"Channel", tableColChannelWidth},
		{"Time", tableColTimeWidth},
	}

	for _, h := range headers {
		g.pdf.CellFormat(h.width, pdfSpacingNormal, h.text, "1", 0, "C", true, 0, "")
	}
	g.pdf.Ln(-1)

	// Table rows (limit samples per page section)
	g.pdf.SetFont("Arial", "", pdfFontSizeTiny)
	maxSamples := min(len(allSamples), pdfMaxSamplesInTable)

	for i := range maxSamples {
		sample := allSamples[i]

		// Get first network from passive sample for display
		rssi := "-"
		snr := "-"
		ssid := "-"
		channel := "-"
		ps := getPassiveSampleFromPoint(sample)
		if ps != nil && len(ps.Networks) > 0 {
			net := ps.Networks[0]
			rssi = strconv.Itoa(net.Signal)
			snr = snrCell(net.SNR)
			ssid = truncateString(net.SSID, pdfSSIDMaxLength)
			channel = strconv.Itoa(net.Channel)
		}

		g.pdf.CellFormat(tableColIndexWidth, pdfSpacingMedium, strconv.Itoa(i+1), "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(tableColCoordWidth, pdfSpacingMedium, strconv.Itoa(sample.X), "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(tableColCoordWidth, pdfSpacingMedium, strconv.Itoa(sample.Y), "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(tableColRSSIWidth, pdfSpacingMedium, rssi, "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(tableColSNRWidth, pdfSpacingMedium, snr, "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(tableColSSIDWidth, pdfSpacingMedium, ssid, "1", 0, "L", false, 0, "")
		g.pdf.CellFormat(tableColChannelWidth, pdfSpacingMedium, channel, "1", 0, "C", false, 0, "")
		g.pdf.CellFormat(
			tableColTimeWidth,
			pdfSpacingMedium,
			sample.Timestamp.Format("15:04:05"),
			"1",
			0,
			"C",
			false,
			0,
			"",
		)
		g.pdf.Ln(-1)
	}

	if len(allSamples) > maxSamples {
		g.pdf.Ln(pdfSpacingSmall)
		g.pdf.SetFont("Arial", "I", pdfFontSizePriority)
		g.pdf.CellFormat(
			0,
			pdfSpacingMedium,
			fmt.Sprintf(
				"... and %d more samples (truncated for readability)",
				len(allSamples)-maxSamples,
			),
			"",
			1,
			"L",
			false,
			0,
			"",
		)
	}
}

// Helper methods

func (g *ReportGenerator) addSectionHeader(title string) {
	g.pdf.SetFont("Arial", "B", pdfFontSizeSectionHead)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingSectionTitle, title, "", 1, "L", false, 0, "")

	// Underline
	g.pdf.SetDrawColor(pdfColorGrayLine, pdfColorGrayLine, pdfColorGrayLine)
	g.pdf.Line(pdfLineStartX, g.pdf.GetY(), pdfLineEndX, g.pdf.GetY())
	g.pdf.Ln(pdfSpacingSmall)
}

func (g *ReportGenerator) addStatCard(label, value, grade string) {
	g.pdf.SetFont("Arial", "B", pdfFontSizeStatLabel)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingSection, label, "", 1, "L", false, 0, "")

	g.pdf.SetFont("Arial", "B", pdfFontSizeStatValue)
	gradeColor := getGradeColor(grade)
	g.pdf.SetTextColor(gradeColor[0], gradeColor[1], gradeColor[2])
	g.pdf.CellFormat(pdfStatValueWidth, pdfSpacingMajor, value, "", 0, "L", false, 0, "")

	g.pdf.SetFont("Arial", "B", pdfFontSizeStatGrade)
	g.pdf.CellFormat(0, pdfSpacingMajor, grade, "", 1, "L", false, 0, "")
}

func (g *ReportGenerator) addMetricRow(label, value string) {
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(pdfMetricLabelWidth, pdfSpacingMedium, label+":", "", 0, "L", false, 0, "")
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingMedium, value, "", 1, "L", false, 0, "")
}

func (g *ReportGenerator) addDistributionBar(label string, percent float64, col []int) {
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(pdfDistLabelWidth, pdfSpacingMedium, label, "", 0, "L", false, 0, "")

	// Draw bar background
	barX := g.pdf.GetX()
	barY := g.pdf.GetY()
	barWidth := float64(pdfDistBarWidth)
	barHeight := float64(pdfDistBarHeight)

	g.pdf.SetFillColor(pdfDistBarBgColor, pdfDistBarBgColor, pdfDistBarBgColor)
	g.pdf.Rect(barX, barY, barWidth, barHeight, "F")

	// Draw filled portion
	filledWidth := barWidth * (percent / percentMultiplier)
	g.pdf.SetFillColor(col[0], col[1], col[2])
	g.pdf.Rect(barX, barY, filledWidth, barHeight, "F")

	// Percentage label
	g.pdf.SetX(barX + barWidth + pdfDistBarGap)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(pdfDistPercentWidth, pdfSpacingMedium, fmt.Sprintf("%.1f%%", percent), "", 1, "L", false, 0, "")
}
