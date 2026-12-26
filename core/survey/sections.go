package survey

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"github.com/MustardSeedNetworks/roots/pkg/reporttext"
)

// addCoverPage creates the report cover page.
func (g *ReportGenerator) addCoverPage() {
	g.pdf.AddPage()

	// Header with company name if provided
	if g.options.CompanyName != "" {
		g.pdf.SetFont("", pdfFontSizeBody)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.CellFormat(0, pdfSpacingSection, g.options.CompanyName, "", 1, "C", false, 0, "")
	}

	// Main title
	g.pdf.Ln(pdfSpacingCover)
	g.pdf.SetFont("B", pdfFontSizeTitle)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingTitle, g.words.Say("cover.title"), "", 1, "C", false, 0, "")

	// Survey name
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("", pdfFontSizeSubtitle)
	g.pdf.SetTextColor(pdfColorGrayDark, pdfColorGrayDark, pdfColorGrayDark)
	g.pdf.MultiCell(0, pdfSpacingSection, g.survey.Name, "", "C", false)

	// Description if provided
	if g.survey.Description != "" {
		g.pdf.Ln(pdfSpacingSmall)
		g.pdf.SetFont("I", pdfFontSizeBody)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.MultiCell(0, pdfSpacingMedium, g.survey.Description, "", "C", false)
	}

	// Date info
	g.pdf.Ln(pdfSpacingHuge)
	g.pdf.SetFont("", pdfFontSizeBody)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)

	generated := g.words.Say("cover.generated", "date", g.words.Date(time.Now()))
	g.pdf.CellFormat(0, pdfSpacingLarge, generated, "", 1, "C", false, 0, "")

	surveyed := g.words.Say("cover.surveyed", "date", g.words.Date(g.survey.CreatedAt))
	g.pdf.CellFormat(0, pdfSpacingLarge, surveyed, "", 1, "C", false, 0, "")

	// Status
	g.pdf.Ln(pdfSpacingSmall)
	g.pdf.SetFont("B", pdfFontSizeBody)
	statusColor := getStatusColor(g.survey.Status)
	g.pdf.SetTextColor(statusColor[0], statusColor[1], statusColor[2])
	status := g.words.Say("cover.status", "status", g.words.Code("status", string(g.survey.Status)))
	g.pdf.CellFormat(0, pdfSpacingLarge, status, "", 1, "C", false, 0, "")

	// Building info
	g.pdf.Ln(pdfSpacingMajor)
	g.pdf.SetFont("", pdfFontSizeNormal)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)

	floorCount := len(g.survey.Floors)
	sampleCount := len(g.survey.GetAllMeasuredSamples())
	g.pdf.CellFormat(
		0,
		pdfSpacingNormal,
		g.words.Say("cover.size", "floors", g.words.Int(floorCount), "points", g.words.Int(sampleCount)),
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
	g.addSectionHeader(g.words.Say("summary.title"))

	// Calculate overall statistics
	allSamples := g.survey.GetAllMeasuredSamples()
	stats := calculateSurveyStats(allSamples)

	g.pdf.Ln(pdfSpacingSmall)
	if stats.SignalSamples == 0 {
		g.pdf.SetFont("", pdfFontSizeSmall)
		g.addMetricRow(g.words.Say("summary.points"), g.words.Int(stats.TotalSamples))
		g.addNoSignal()
		return
	}

	// Coverage score card
	g.addStatCard(
		g.words.Say("summary.score"),
		g.words.Percent(stats.CoverageScore, 0),
		getCoverageGrade(stats.CoverageScore),
	)

	// Key metrics table
	g.addHeading(g.words.Say("summary.metrics"), pdfFontSizeBody, pdfSpacingSection)

	g.pdf.SetFont("", pdfFontSizeSmall)
	metrics := []struct {
		label string
		value string
	}{
		{g.words.Say("summary.points"), g.words.Int(stats.TotalSamples)},
		{g.words.Say("summary.average"), g.dbm(stats.AvgRSSI)},
		{g.words.Say("summary.minimum"), g.dbm(stats.MinRSSI)},
		{g.words.Say("summary.maximum"), g.dbm(stats.MaxRSSI)},
		{g.words.Say("summary.weak"), g.words.Int(stats.WeakAreas)},
		{g.words.Say("summary.dead"), g.words.Int(stats.DeadZones)},
	}

	for _, m := range metrics {
		g.addMetricRow(m.label, m.value)
	}

	// Signal distribution breakdown
	g.addHeading(g.words.Say("distribution.title"), pdfFontSizeBody, pdfSpacingSection)

	g.pdf.SetFont("", pdfFontSizeSmall)
	signalDist := []struct {
		label   string
		percent float64
		color   []int
	}{
		{g.words.Say("distribution.excellent"), stats.ExcellentPercent, []int{40, 167, 69}},
		{g.words.Say("distribution.good"), stats.GoodPercent, []int{144, 238, 144}},
		{g.words.Say("distribution.fair"), stats.FairPercent, []int{255, 193, 7}},
		{g.words.Say("distribution.poor"), stats.PoorPercent, []int{255, 128, 0}},
		{g.words.Say("distribution.dead"), stats.DeadPercent, []int{220, 53, 69}},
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
	g.addSectionHeader(g.words.Say("floor.title", "floor", floor.Name))

	// Floor info
	g.pdf.SetFont("", pdfFontSizeSmall)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(
		0,
		pdfSpacingMedium,
		g.words.Say(
			"floor.size", "level", g.words.Int(floor.Level), "samples", g.words.Int(len(floor.MeasuredSamples())),
		),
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
			g.words.Say(
				"floor.plan", "width", strconv.Itoa(floor.FloorPlan.Width), "height", strconv.Itoa(floor.FloorPlan.Height),
			),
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
				g.words.Say("floor.scale", "scale", g.words.Number(floor.FloorPlan.ScaleM, 2)),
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
		stats := calculateFloorStats(measured)
		g.addHeading(g.words.Say("floor.statistics"), pdfFontSizeNormal, pdfSpacingSmall)

		if stats.SignalSamples == 0 {
			g.addNoSignal()
		} else {
			g.addFloorStats(stats)
		}

		// Channel usage summary
		channels := channelUse(APInventory(measured))
		if len(channels) > 0 {
			g.addHeading(g.words.Say("channels.title"), pdfFontSizeNormal, pdfSpacingSmall)

			g.pdf.SetFont("", pdfFontSizeSmall)
			for _, ch := range channels {
				g.pdf.CellFormat(
					0,
					pdfSpacingMedium,
					g.channelLine(ch),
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
		g.pdf.SetFont("I", pdfFontSizeSmall)
		g.pdf.SetTextColor(pdfColorGrayMuted, pdfColorGrayMuted, pdfColorGrayMuted)
		g.pdf.CellFormat(0, pdfSpacingLarge, g.words.Say("floor.unwalked"), "", 1, "L", false, 0, "")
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

// addFloorStats prints how well a floor is covered.
func (g *ReportGenerator) addFloorStats(stats SurveyStats) {
	g.pdf.SetFont("", pdfFontSizeSmall)
	floorMetrics := []struct {
		label string
		value string
	}{
		{g.words.Say("floor.score"), g.words.Percent(stats.CoverageScore, 0)},
		{g.words.Say("floor.average"), g.dbm(stats.AvgRSSI)},
		{g.words.Say("floor.range"), g.words.Say(
			"floor.rangeValue", "min", g.words.Int(stats.MinRSSI), "max", g.words.Int(stats.MaxRSSI),
		)},
		{g.words.Say("floor.weak"), g.words.Int(stats.WeakAreas)},
	}

	for _, m := range floorMetrics {
		g.addMetricRow(m.label, m.value)
	}
}

// channelLine is ch as the report prints it.
func (g *ReportGenerator) channelLine(ch ChannelUse) string {
	name := g.words.Say("channels.name", "channel", strconv.Itoa(ch.Channel))
	if ch.Band != "" && ch.Band != bandUnknown {
		name = g.words.Say("channels.nameInBand", "channel", strconv.Itoa(ch.Channel), "band", g.band(ch.Band))
	}
	return g.words.Count("channels.use", ch.APs, "name", name)
}

// addNoSignal stands where the coverage of points without a signal would be
// judged: a score of nothing reads as the worst there is.
func (g *ReportGenerator) addNoSignal() {
	g.addReason(g.words.Say("notJudged.unmeasured", "metric", strings.ToUpper(string(HeatmapRSSI))))
}

// addNotJudged says why there is no advice.
func (g *ReportGenerator) addNotJudged(cause error) {
	if errors.Is(cause, ErrMetricUnmeasured) {
		g.addReason(g.words.Say("notJudged.unmeasured", "metric", strings.ToUpper(string(g.options.Metric))))
		return
	}
	g.addReason(g.words.Say("notJudged.failed"))
}

func (g *ReportGenerator) addReason(text string) {
	g.pdf.SetFont("I", pdfFontSizeSmall)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.MultiCell(0, pdfSpacingMedium, text, "", "L", false)
}

// dbm is a signal strength.
func (g *ReportGenerator) dbm(signal int) string { return g.words.Int(signal) + " dBm" }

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

	g.addHeading(g.words.Say("accessPoints.title"), pdfFontSizeNormal, pdfSpacingSmall)

	g.pdf.SetFont("B", pdfFontSizeTableHeader)
	g.pdf.SetFillColor(pdfColorGrayTableBg, pdfColorGrayTableBg, pdfColorGrayTableBg)
	headers := []struct {
		text  string
		width float64
	}{
		{"BSSID", apColBSSIDWidth},
		{"SSID", apColSSIDWidth},
		{g.words.Say("column.band"), apColBandWidth},
		{g.words.Say("column.channel"), apColChannelWidth},
		{g.words.Say("column.width"), apColWidthWidth},
		{g.words.Say("column.samples"), apColSamplesWidth},
		{g.words.Say("column.best"), apColRSSIWidth},
		{g.words.Say("column.median"), apColRSSIWidth},
	}
	for _, h := range headers {
		g.pdf.CellFormat(h.width, pdfSpacingNormal, h.text, "1", 0, "C", true, 0, "")
	}
	g.pdf.Ln(-1)

	g.pdf.SetFont("", pdfFontSizeTiny)
	for _, ap := range aps {
		ssid := "-"
		if ap.SSID != "" {
			ssid = ap.SSID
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
			{g.band(ap.Band), apColBandWidth, "C"},
			{channelCell(ap.Channel), apColChannelWidth, "C"},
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
	{HeatmapRSSI, "maps.rssi", "dBm", true},
	{HeatmapSNR, "maps.snr", "dB", false},
	{HeatmapDownload, "maps.download", "Mbps", false},
	{HeatmapUpload, "maps.upload", "Mbps", false},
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
		title := g.words.Say(layer.title)
		g.addFloorHeatmapPage(floor, title, layer.unit, result, g.words.Count(
			"maps.caption", result.SampleCount, "map", title, "unit", layer.unit,
			"min", g.words.Number(result.Stats.Min, 0), "max", g.words.Number(result.Stats.Max, 0),
		))
	}
	g.addFloorPrediction(floor)
}

// band is a radio band as the reader writes its number: "2.4 GHz", "2,4 GHz",
// or a dash for one that is not known.
func (g *ReportGenerator) band(name string) string {
	number, unit, _ := strings.Cut(name, " ")
	_, decimals, _ := strings.Cut(number, ".")
	value, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return "-"
	}
	return g.words.Number(value, len(decimals)) + " " + unit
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
		title := g.words.Say("prediction.signal", "band", g.band(band))
		g.addFloorHeatmapPage(floor, title, "dBm", predicted, g.words.Count(
			"prediction.signalCaption", len(predicted.Calibrations), "map", title,
			"min", g.words.Number(predicted.Stats.Min, 0), "max", g.words.Number(predicted.Stats.Max, 0),
		))
		e := delta.PredictionError
		g.addFloorHeatmapPage(floor, g.words.Say("prediction.error", "band", g.band(band)), "dB", delta, g.words.Say(
			"prediction.errorCaption", "cells", g.words.Int(e.Cells), "points", g.words.Int(delta.SampleCount),
			"mean", g.words.Number(e.MeanAbsDB, 1), "p95", g.words.Number(e.P95AbsDB, 1),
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
	g.addSectionHeader(g.words.Say("maps.title", "map", title, "floor", floor.Name))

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
	g.pdf.SetFont("I", pdfFontSizeTiny)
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

	g.pdf.SetFont("", pdfFontSizeTiny)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	y := g.pdf.GetY()
	left, _, _, _ := g.pdf.GetMargins()
	x := left

	labels := g.heatmapKeyLabels(scale.Stops)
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
func (g *ReportGenerator) heatmapKeyLabels(stops []ColorStop) []string {
	labels := make([]string, len(stops))
	for i, stop := range stops {
		value, decimals := math.Round(stop.Value*10)/10, 0
		if value != math.Trunc(value) {
			decimals = 1
		}
		labels[i] = g.words.Number(value, decimals)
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
	reason := "maps.unmeasured"
	if !errors.Is(cause, ErrMetricUnmeasured) {
		reason = "maps.failed"
		slog.Warn("the report has no coverage map", "error", cause)
	}
	g.pdf.Ln(pdfSpacingSection)
	g.pdf.SetFont("I", pdfFontSizeSmall)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.CellFormat(
		0,
		pdfSpacingMedium,
		g.words.Say(reason),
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
func (g *ReportGenerator) recommendations() ([]Recommendation, error) {
	analysis, err := DetectDeadZones(g.survey, g.options.Metric, g.options.Threshold, nil)
	if err != nil {
		return nil, err
	}
	return analysis.Recommendations, nil
}

// advice is what rec leads to, in words.
func advice(words *reporttext.Texts, metric HeatmapType, rec Recommendation) string {
	key := "advice." + string(metric) + "." + string(rec.Finding)
	if rec.Zones == 0 {
		return words.Say(key)
	}
	values := []string{"upTo", words.Int(rec.UpTo)}
	if rec.Above != nil {
		values = append(values, "above", words.Int(*rec.Above))
	}
	return words.Count(key, rec.Zones, values...)
}

// addRecommendations adds the recommendations section.
func (g *ReportGenerator) addRecommendations() {
	g.pdf.AddPage()
	g.addSectionHeader(g.words.Say("recommendations.title"))

	recommendations, err := g.recommendations()
	if err != nil {
		// Without a judgement there is no advice, and "nothing to recommend"
		// would read as good coverage.
		g.addNotJudged(err)
		return
	}

	if len(recommendations) == 0 {
		g.pdf.SetFont("I", pdfFontSizeSmall)
		g.pdf.SetTextColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.CellFormat(
			0,
			pdfSpacingLarge,
			g.words.Say("recommendations.none"),
			"",
			1,
			"L",
			false,
			0,
			"",
		)
		return
	}

	g.pdf.SetFont("", pdfFontSizeSmall)
	g.pdf.SetTextColor(0, 0, 0)

	for i, rec := range recommendations {
		g.pdf.Ln(pdfSpacingTiny)
		priority := g.words.Say(priorityKey(rec.Priority))

		// Priority badge
		g.pdf.SetFont("B", pdfFontSizePriority)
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
		g.pdf.SetFont("", pdfFontSizeSmall)
		g.pdf.SetTextColor(0, 0, 0)
		g.pdf.MultiCell(0, pdfSpacingMedium, fmt.Sprintf(" %d. %s", i+1, advice(g.words, g.options.Metric, rec)), "", "L", false)
	}

	// Implementation notes
	g.addHeading(g.words.Say("recommendations.notes"), pdfFontSizeNormal, pdfSpacingSection)

	g.pdf.SetFont("", pdfFontSizeSmall)
	notes := []string{
		g.words.Say("recommendations.soon"),
		g.words.Say("recommendations.wifi6"),
		g.words.Say("recommendations.verify"),
		g.words.Say("recommendations.resurvey"),
	}

	for _, note := range notes {
		g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
		g.pdf.CellFormat(pdfSpacingSmall, pdfSpacingMedium, "-", "", 0, "L", false, 0, "")
		g.pdf.CellFormat(0, pdfSpacingMedium, note, "", 1, "L", false, 0, "")
	}
}

// channelCell is a channel number, or "-" for a network that was heard without
// one.
func channelCell(channel int) string {
	if channel == 0 {
		return "-"
	}
	return strconv.Itoa(channel)
}

// snrCell prints a point's SNR, or "-" when its capture measured no noise
// floor and core carries the SNR as 0.
func snrCell(snr int) string {
	if snr == 0 {
		return "-"
	}
	return strconv.Itoa(snr)
}

// addRawDataAppendix adds the raw data appendix section.
func (g *ReportGenerator) addRawDataAppendix() {
	g.pdf.AddPage()
	g.addSectionHeader(g.words.Say("rawData.title"))

	allSamples := g.survey.GetAllMeasuredSamples()
	if len(allSamples) == 0 {
		g.pdf.SetFont("I", pdfFontSizeSmall)
		g.pdf.CellFormat(0, pdfSpacingLarge, g.words.Say("rawData.none"), "", 1, "L", false, 0, "")
		return
	}

	// Table header
	g.pdf.SetFont("B", pdfFontSizeTableHeader)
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
		{g.words.Say("column.channel"), tableColChannelWidth},
		{g.words.Say("column.time"), tableColTimeWidth},
	}

	for _, h := range headers {
		g.pdf.CellFormat(h.width, pdfSpacingNormal, h.text, "1", 0, "C", true, 0, "")
	}
	g.pdf.Ln(-1)

	// Table rows (limit samples per page section)
	g.pdf.SetFont("", pdfFontSizeTiny)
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
			ssid = net.SSID
			channel = channelCell(net.Channel)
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
		g.pdf.SetFont("I", pdfFontSizePriority)
		g.pdf.CellFormat(
			0,
			pdfSpacingMedium,
			g.words.Count("rawData.more", len(allSamples)-maxSamples),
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
	g.pdf.SetFont("B", pdfFontSizeSectionHead)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.MultiCell(0, pdfSpacingSectionTitle, title, "", "L", false)

	// Underline
	g.pdf.SetDrawColor(pdfColorGrayLine, pdfColorGrayLine, pdfColorGrayLine)
	g.pdf.Line(pdfLineStartX, g.pdf.GetY(), pdfLineEndX, g.pdf.GetY())
	g.pdf.Ln(pdfSpacingSmall)
}

// addHeading prints title below space, on the next page if this one has no room
// for it and the first lines it is about.
func (g *ReportGenerator) addHeading(title string, size, space float64) {
	const firstLines = 3
	g.pdf.KeepTogether(space + pdfSpacingLarge + firstLines*pdfSpacingNormal)
	g.pdf.Ln(space)
	g.pdf.SetFont("B", size)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingLarge, title, "", 1, "L", false, 0, "")
}

func (g *ReportGenerator) addStatCard(label, value, grade string) {
	g.pdf.SetFont("B", pdfFontSizeStatLabel)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.CellFormat(0, pdfSpacingSection, label, "", 1, "L", false, 0, "")

	g.pdf.SetFont("B", pdfFontSizeStatValue)
	gradeColor := getGradeColor(grade)
	g.pdf.SetTextColor(gradeColor[0], gradeColor[1], gradeColor[2])
	g.pdf.CellFormat(pdfStatValueWidth, pdfSpacingMajor, value, "", 0, "L", false, 0, "")

	g.pdf.SetFont("B", pdfFontSizeStatGrade)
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
	g.pdf.CellFormat(pdfDistPercentWidth, pdfSpacingMedium, g.words.Percent(percent, 1), "", 1, "L", false, 0, "")
}
