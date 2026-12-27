package survey

import (
	"strconv"
	"time"
)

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

	g.addRawDataTable(g.survey.GetAllMeasuredSamples())
}

// addRawDataTable lists the first of samples, one to a row.
func (g *ReportGenerator) addRawDataTable(allSamples []*SamplePoint) {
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
		} else if isSilent(sample) {
			ssid = g.words.Say("silent.key")
		}

		taken := "-"
		if !sample.Timestamp.IsZero() {
			taken = sample.Timestamp.Local().Format(time.TimeOnly)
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
			taken,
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
