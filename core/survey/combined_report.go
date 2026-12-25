package survey

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

const (
	// Hatching swatches, on paper in mm and as an image in pixels.
	hatchSwatch   = 6.0
	hatchSwatchPx = 24
	// pdfNoteLine is the height of a line of small print.
	pdfNoteLine = 4.5
)

// GenerateCombinedReport creates a PDF report about a combined map.
func (m *Manager) GenerateCombinedReport(id string, options ReportOptions) ([]byte, error) {
	opened, err := m.openCombinedMap(id)
	if err != nil {
		return nil, err
	}
	generator := &ReportGenerator{combined: opened, options: options.withDefaults()}
	return generator.Generate()
}

// addCombinedMap prints the report about a combined map. Two adapters do not
// read a signal on one scale, so what is worked out from the size of readings
// is given for each of them, and only places are counted across them.
func (g *ReportGenerator) addCombinedMap() {
	report := g.combined
	g.addCoverTitle(g.words.Say("cover.title"), report.stored.Name, "")
	size := g.words.Say("combined.size",
		"walks", g.words.Int(len(report.walks)-len(report.leftOut)), "points", g.words.Int(len(report.floor.Points())))
	g.pdf.CellFormat(0, pdfSpacingLarge, size, "", 1, "C", false, 0, "")

	if g.options.IncludeExecutiveSummary {
		g.addCombinedSummary()
	}
	g.addCombinedAdapters()
	if g.options.IncludeHeatmaps {
		g.addLayers(
			&Floor{ID: report.stored.ID, Name: report.stored.Name},
			func(config HeatmapConfig) (*HeatmapResult, error) { return report.floor.Heatmap(config, "") },
		)
	}
	if g.options.IncludeRecommendations {
		g.addRecommendations()
	}
	if g.options.IncludeRawData {
		for i, adapter := range report.floor.Adapters {
			g.pdf.AddPage()
			g.addSectionHeader(g.words.Say("combined.rawData", "adapter", g.adapterTitle(i, adapter)))
			g.addRawDataTable(adapter.Points)
		}
	}
}

// addCombinedSummary judges the map by the readings it is drawn from.
func (g *ReportGenerator) addCombinedSummary() {
	g.pdf.AddPage()
	g.addSectionHeader(g.words.Say("summary.title"))

	g.pdf.Ln(pdfSpacingSmall)
	signal, err := g.combined.floor.layerOf(HeatmapRSSI, "")
	if err != nil {
		g.addNoSignal()
		return
	}
	used, taken := signal.used(), 0
	for _, points := range signal.points {
		taken += len(points)
	}
	stats := calculateSurveyStats(used)
	g.addStatCard(
		g.words.Say("summary.score"), g.words.Percent(stats.CoverageScore, 0), getCoverageGrade(stats.CoverageScore),
	)
	g.addNote(g.words.Say("combined.averages"))
	if len(used) < taken {
		g.addNote(g.words.Say("combined.fewerPoints"))
	}

	g.pdf.Ln(pdfSpacingSmall)
	g.pdf.SetFont("", pdfFontSizeSmall)
	g.addMetricRow(g.words.Say("combined.pointsOnMap"), g.words.Int(stats.SignalSamples))
	g.addMetricRow(g.words.Say("summary.weak"), g.words.Int(stats.WeakAreas))
	g.addMetricRow(g.words.Say("summary.dead"), g.words.Int(stats.DeadZones))
	g.addSignalDistribution(stats)
}

// addCombinedAdapters says whose readings the map shows, how the adapters
// differ, and which walks they come from.
func (g *ReportGenerator) addCombinedAdapters() {
	report := g.combined
	g.pdf.AddPage()
	g.addSectionHeader(g.words.Say("combined.walks"))
	for _, walk := range report.walks {
		g.addCombinedWalk(walk)
	}

	for i, adapter := range report.floor.Adapters {
		if i > 0 {
			g.pdf.AddPage()
		} else {
			g.pdf.Ln(pdfSpacingSection)
		}
		g.addSectionHeader(g.words.Say("combined.adapter", "adapter", g.adapterTitle(i, adapter)))
		g.addAdapterNotes(i, adapter)
		stats := calculateSurveyStats(adapter.Points)
		g.pdf.Ln(pdfSpacingTiny)
		g.pdf.SetFont("", pdfFontSizeSmall)
		g.addMetricRow(g.words.Say("combined.points"), g.words.Int(stats.TotalSamples))
		if stats.SignalSamples == 0 {
			g.addNoSignal()
			continue
		}
		g.addMetricRow(g.words.Say("floor.average"), g.dbm(stats.AvgRSSI))
		g.addMetricRow(g.words.Say("floor.range"), g.words.Say(
			"floor.rangeValue", "min", g.words.Int(stats.MinRSSI), "max", g.words.Int(stats.MaxRSSI)))
		g.addFloorAPTable(adapter.Points)
	}
}

func (g *ReportGenerator) addCombinedWalk(walk Walk) {
	points := walk.Floor.MeasuredSamples()
	var last time.Time
	for _, point := range points {
		if point.Timestamp.After(last) {
			last = point.Timestamp
		}
	}
	text := g.words.Count("combined.walk", len(points), "walk", walk.Name, "floor", walk.Floor.Name)
	if !last.IsZero() {
		text = g.words.Count("combined.walkOn", len(points),
			"walk", walk.Name, "floor", walk.Floor.Name, "date", g.words.Date(last))
	}
	for _, out := range g.combined.leftOut {
		if out.Walk.Floor.ID != walk.Floor.ID {
			continue
		}
		if errors.Is(out.Reason, ErrDifferentScales) {
			text += " " + g.words.Say("combined.otherScale")
		} else {
			text += " " + g.words.Say("combined.otherPlan")
		}
	}
	g.pdf.SetFont("", pdfFontSizeSmall)
	g.pdf.SetTextColor(0, 0, 0)
	g.pdf.MultiCell(0, pdfSpacingMedium, text, "", "L", false)
}

// addAdapterNotes prints what the reader has to know to judge the readings of
// adapter i.
func (g *ReportGenerator) addAdapterNotes(i int, adapter *AdapterReadings) {
	var names []string
	for _, walk := range g.combined.walks {
		if slices.Contains(adapter.Walks, walk.Floor.ID) {
			names = append(names, walk.Name)
		}
	}
	g.addNote(g.words.Say("combined.walkedIn", "walks", strings.Join(names, ", ")))
	if i == 0 {
		g.addNote(g.words.Say("combined.mainPart"))
	} else {
		g.addNote(g.words.Say("combined.otherPart"))
		g.addNote(g.differenceNote(g.combined.floor.Difference(i)))
	}
	if adapter.Receiver != nil && adapter.Receiver.HardwareAddr == "" {
		g.addNote(g.words.Say("combined.unitUnknown"))
	}
	if versions := adapter.Versions(); len(versions) > 1 {
		listed := make([]string, len(versions))
		for j, v := range versions {
			listed[j] = strings.Join(strings.Fields(v.Driver+" "+v.Version+" "+v.Firmware), " ")
			if listed[j] == "" {
				listed[j] = g.words.Say("combined.versionUnknown")
			}
		}
		g.addNote(g.words.Say("combined.versions", "versions", strings.Join(listed, "; ")))
	}
}

// differenceNote is d in words. The difference is told and not corrected.
func (g *ReportGenerator) differenceNote(d AdapterDifference) string {
	if !d.Known {
		return g.words.Say("combined.tooFewPlaces")
	}
	db, places := roundToInt(d.MedianDB), g.words.Int(d.Places)
	switch {
	case db < 0:
		return g.words.Say("combined.readLower", "db", g.words.Int(-db), "places", places)
	case db > 0:
		return g.words.Say("combined.readHigher", "db", g.words.Int(db), "places", places)
	}
	return g.words.Say("combined.readSame", "places", places)
}

func (g *ReportGenerator) addNote(text string) {
	g.pdf.SetFont("", pdfFontSizePriority)
	g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
	g.pdf.MultiCell(0, pdfNoteLine, text, "", "L", false)
}

// addHatchingKey names the adapter that each hatching of the map stands for.
func (g *ReportGenerator) addHatchingKey() {
	g.pdf.Ln(pdfSpacingTiny)
	left, _, _, _ := g.pdf.GetMargins()
	for i, adapter := range g.combined.floor.Adapters {
		text := g.adapterTitle(i, adapter)
		if i == 0 {
			text = g.words.Say("combined.main", "adapter", text)
		}
		name := "hatching-" + strconv.Itoa(i)
		options := fpdf.ImageOptions{ImageType: "PNG"}
		g.pdf.RegisterImageOptionsReader(name, options, bytes.NewReader(hatchingSwatch(i)))
		// Placed in the flow, so that a swatch that does not fit on the page
		// takes its text to the next one.
		g.pdf.ImageOptions(name, left, g.pdf.GetY(), hatchSwatch, hatchSwatch, true, options, 0, "")
		top := g.pdf.GetY() - hatchSwatch
		g.pdf.SetDrawColor(pdfColorGrayLight, pdfColorGrayLight, pdfColorGrayLight)
		g.pdf.Rect(left, top, hatchSwatch, hatchSwatch, "D")
		g.pdf.SetXY(left+hatchSwatch+pdfSpacingTiny, top)
		g.pdf.SetFont("", pdfFontSizePriority)
		g.pdf.SetTextColor(pdfColorGrayMedium, pdfColorGrayMedium, pdfColorGrayMedium)
		g.pdf.CellFormat(0, hatchSwatch, text, "", 1, "L", false, 0, "")
		g.pdf.Ln(1)
	}
}

// hatchingSwatch is a piece of the map's own hatching for the adapter at index
// i, as a PNG.
func hatchingSwatch(i int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, hatchSwatchPx, hatchSwatchPx))
	for p := range img.Pix {
		img.Pix[p] = 255
	}
	hatchOtherAdapters(img, [][]int{{i}}, hatchSwatchPx)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

// adapterTitle is numbered, because two units of one model have the same name.
func (g *ReportGenerator) adapterTitle(i int, adapter *AdapterReadings) string {
	name := g.words.Say("combined.unrecorded")
	if r := adapter.Receiver; r != nil {
		name = r.Model
		if name == "" {
			name = r.Name
		}
		if r.Mode == "monitor" {
			name = g.words.Say("combined.monitor", "adapter", name)
		}
	}
	return strconv.Itoa(i+1) + ". " + name
}
