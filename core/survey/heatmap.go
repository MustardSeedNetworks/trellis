package survey

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // AirMapper stores floor plans as JPEG; registered for image.Decode.
	"image/png"
	"math"
	"slices"
	"strings"
	"time"
)

// HeatmapType defines the type of heatmap to generate.
type HeatmapType string

// Heatmap type constants for different visualization modes.
const (
	HeatmapRSSI         HeatmapType = "rssi"         // Signal strength.
	HeatmapSNR          HeatmapType = "snr"          // Signal-to-noise ratio.
	HeatmapDensity      HeatmapType = "density"      // AP density.
	HeatmapInterference HeatmapType = "interference" // Co-channel interference.
	HeatmapDownload     HeatmapType = "download"     // Download speed.
	HeatmapUpload       HeatmapType = "upload"       // Upload speed.

	// HeatmapPredictedRSSI is signal predicted from the floor's placed APs
	// rather than interpolated from a walk (ADR-0011).
	HeatmapPredictedRSSI HeatmapType = "predicted_rssi"

	// HeatmapPredictedDelta is the prediction minus the walk, per cell, where
	// the floor has both: where the plan and the floor disagree.
	HeatmapPredictedDelta HeatmapType = "predicted_delta"
)

// Heatmap type alias constants for user-friendly names.
const (
	HeatmapAliasSignal    = "signal"    // Alias for RSSI.
	HeatmapAliasCochannel = "cochannel" // Alias for interference.
)

// Heatmap rendering constants.
const (
	// defaultHeatmapCellSize is the default size of each grid cell in pixels.
	defaultHeatmapCellSize = 10

	// defaultHeatmapOpacity is the default opacity for heatmap overlay (0-255).
	defaultHeatmapOpacity = 180

	// defaultIDWPowerHeatmap is the default IDW power parameter for heatmap interpolation.
	defaultIDWPowerHeatmap = 2.0

	// heatmapPaddingPixels is the padding added to calculated dimensions from sample points.
	heatmapPaddingPixels = 50
)

// Throughput color scale thresholds in Mbps.
const (
	throughputMin       = 0   // Minimum throughput (red).
	throughputSlow      = 50  // Slow throughput (orange).
	throughputModerate  = 100 // Moderate throughput (yellow).
	throughputGood      = 200 // Good throughput (light green).
	throughputExcellent = 500 // Excellent throughput (green).
)

// Sample point marker rendering constants.
const (
	// markerSizePixels is the radius of sample point markers.
	markerSizePixels = 4

	// markerCenterPixels is the radius of the center dot in sample markers.
	markerCenterPixels = 1

	// markerMinRadiusPixels is the smallest marker still visible as a point.
	markerMinRadiusPixels = 1

	// markerGapPixels is the background left between two markers so they read
	// as two readings rather than one stroke.
	markerGapPixels = 2

	// markerSpacingProbes bounds the cost of measuring how close the readings
	// lie: the median is estimated from this many evenly strided probes rather
	// than from every pair, which would be quadratic on an imported walk.
	markerSpacingProbes = 512
)

// HeatmapConfig contains configuration for heatmap generation.
type HeatmapConfig struct {
	Type          HeatmapType         // Type of heatmap to generate
	CellSize      int                 // Size of each grid cell in pixels (default: 10)
	Opacity       uint8               // Heatmap opacity 0-255 (default: 180)
	Method        InterpolationMethod // Interpolation method (default: IDW)
	Power         float64             // IDW power parameter (default: 2.0)
	ShowGrid      bool                // Overlay grid lines
	ShowSamples   bool                // Show sample point markers
	BlendWithPlan bool                // Blend with floor plan image
	// Threshold is the operator's coverage floor, in the metric's own unit,
	// and is where the ramp's step falls. Zero means the metric's default
	// (DefaultThresholdFor), which is the same number the dead-zone analysis
	// uses — so the map and the findings below it fail the same cells.
	// Ignored by the metrics that have no floor.
	Threshold float64
	// Band is the band a prediction is for, spelled as a placement states it
	// ("2.4 GHz", "5 GHz", "6 GHz"). Read by the predicted types only.
	Band string
}

// HeatmapResult contains the generated heatmap.
type HeatmapResult struct {
	Image       []byte `json:"image"`        // PNG image data
	ImageBase64 string `json:"image_base64"` // Base64-encoded PNG
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Type        string `json:"type"`
	// Scale is the colour scale this image was painted with. It travels with
	// the result so a caller drawing a legend describes the gradient in the
	// image rather than keeping a second copy of it that can drift.
	Scale       ColorScale `json:"scale"`
	Stats       GridStats  `json:"stats"`
	Generated   time.Time  `json:"generated"`
	SampleCount int        `json:"sample_count"`
	// Grid is the interpolated field the image was painted from, row-major,
	// one value per CellSize-by-CellSize block. It travels with the result so
	// a caller can report the value under a cursor from the same numbers that
	// chose the colour there, rather than inferring one from a pixel that has
	// been blended with the floor plan underneath.
	Grid [][]float64 `json:"grid"`
	// Unheard is the colour of the cells where the access point was not heard,
	// nil on a map without one. Grid has negative infinity there.
	Unheard *color.RGBA `json:"unheard,omitempty"`
	// CellSize is the block size in image pixels, which is what maps a
	// position on the image onto a cell of Grid.
	CellSize int `json:"cell_size"`
	// Owner is, on a combined map, the place in CombinedFloor.Adapters of the
	// adapter each cell of Grid comes from; nil on every other map.
	Owner [][]int `json:"owner,omitempty"`
	// Calibrations is, for a predicted map, how each placed AP drawn was
	// fitted to the floor's walk. Empty for a measured map.
	Calibrations []APCalibration `json:"calibrations,omitempty"`
	// PredictionError summarises a predicted_delta map's cells; nil otherwise.
	PredictionError *PredictionError `json:"predictionError,omitempty"`
}

// DefaultHeatmapConfig returns default configuration.
func DefaultHeatmapConfig() HeatmapConfig {
	return HeatmapConfig{
		Type:          HeatmapRSSI,
		CellSize:      defaultHeatmapCellSize,
		Opacity:       defaultHeatmapOpacity,
		Method:        MethodIDW,
		Power:         defaultIDWPowerHeatmap,
		ShowGrid:      false,
		ShowSamples:   true,
		BlendWithPlan: true,
	}
}

// GenerateHeatmap creates a heatmap from survey samples.
func GenerateHeatmap(survey *Survey, config HeatmapConfig) (*HeatmapResult, error) {
	if survey == nil {
		return nil, errors.New("survey is nil")
	}
	if config.Type == HeatmapPredictedRSSI || config.Type == HeatmapPredictedDelta {
		return nil, errors.New("a prediction is drawn per floor: use GenerateFloorHeatmap")
	}

	// Determine dimensions
	width, height := getHeatmapDimensions(survey)
	if width == 0 || height == 0 {
		return nil, errors.New("invalid dimensions: floor plan required")
	}

	samples := ExtractSamplesFromSurvey(survey, mapHeatmapTypeToValueType(config.Type))
	if len(samples) == 0 && len(survey.GetAllSamples()) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrMetricUnmeasured, config.Type)
	}
	return renderHeatmap(samples, nil, floorPlanOf(survey), width, height, config)
}

// GenerateFloorHeatmap renders one floor's coverage from that floor's own
// samples and plan. The report calls this per floor: a survey-wide heatmap
// would interpolate every floor's measurements onto whichever plan happened to
// be active, which is only right when there is one floor.
func GenerateFloorHeatmap(floor *Floor, config HeatmapConfig) (*HeatmapResult, error) {
	if floor == nil {
		return nil, errors.New("floor is nil")
	}
	switch config.Type {
	case HeatmapPredictedRSSI:
		return generatePredictedHeatmap(floor, config)
	case HeatmapPredictedDelta:
		return generatePredictedDeltaHeatmap(floor, config)
	}
	width, height := floorDimensions(floor)
	if width == 0 || height == 0 {
		return nil, errors.New("invalid dimensions: floor plan or samples required")
	}

	valueType := mapHeatmapTypeToValueType(config.Type)
	samples := ExtractSamplesFromFloor(floor, valueType)
	if len(samples) == 0 && len(floor.Samples) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrMetricUnmeasured, config.Type)
	}
	return renderHeatmap(samples, unheardPlaces(floor.Samples, valueType), floor.FloorPlan, width, height, config)
}

// renderHeatmap is the drawing itself, once both callers have decided which
// samples and which plan they mean. unheard are the places that measured that
// nothing is received there.
func renderHeatmap(
	samples, unheard []SampleValue,
	plan *FloorPlan,
	width, height int,
	config HeatmapConfig,
) (*HeatmapResult, error) {
	config = withHeatmapDefaults(config)
	if len(samples) == 0 {
		return nil, fmt.Errorf("no samples found for heatmap type: %s", config.Type)
	}

	// Create interpolator
	interpolator := NewInterpolator(samples)
	interpolator.Method = config.Method
	interpolator.Power = config.Power

	grid := interpolator.InterpolateGrid(width, height, config.CellSize)
	interpolator.markUnheard(grid, config.CellSize, unheard)
	return paintHeatmap(grid, slices.Concat(samples, unheard), plan, width, height, config, nil)
}

// withHeatmapDefaults fills the zero fields of a config with the defaults.
func withHeatmapDefaults(config HeatmapConfig) HeatmapConfig {
	if config.CellSize <= 0 {
		config.CellSize = defaultHeatmapCellSize
	}
	if config.Opacity == 0 {
		config.Opacity = defaultHeatmapOpacity
	}
	if config.Power <= 0 {
		config.Power = defaultIDWPowerHeatmap
	}
	return config
}

// paintHeatmap draws a computed grid over the plan and packages the result.
// Measured and predicted maps both end here, so a legend, the cursor read-out
// and the report treat them alike. owner is which adapter each cell of a
// combined map is from, and nil on every other map.
func paintHeatmap(
	grid [][]float64,
	samples []SampleValue,
	plan *FloorPlan,
	width, height int,
	config HeatmapConfig,
	owner [][]int,
) (*HeatmapResult, error) {
	stats := CalculateGridStats(grid)

	// Get color scale
	colorScale := getColorScaleForType(config.Type, config.Threshold)

	// Create image
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// The floor plan is the base layer. Heat is rendered at 70% alpha over it,
	// which is what makes a coverage map readable — colour alone does not say
	// which room is weak. A live scan has no plan and keeps a blank canvas.
	drawFloorPlan(img, plan)

	// Heat goes onto its own transparent layer and is composited over the
	// plan. renderHeatmapToImage writes cells with Set, which replaces a pixel
	// rather than blending it, so rendering straight onto the canvas would
	// erase the plan and quietly undo the layer above.
	heat := image.NewRGBA(image.Rect(0, 0, width, height))
	renderHeatmapToImage(heat, grid, config.CellSize, &colorScale, config.Opacity)
	draw.Draw(img, img.Bounds(), heat, image.Point{}, draw.Over)
	if owner != nil {
		hatchOtherAdapters(img, owner, config.CellSize)
	}

	// Optionally show sample points
	if config.ShowSamples {
		renderSamplePoints(img, samples)
	}

	// Optionally show grid
	if config.ShowGrid {
		renderGrid(img, config.CellSize)
	}

	// Encode to PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("failed to encode PNG: %w", err)
	}

	imageData := buf.Bytes()

	return &HeatmapResult{
		Image:       imageData,
		ImageBase64: base64.StdEncoding.EncodeToString(imageData),
		Width:       width,
		Height:      height,
		Type:        string(config.Type),
		Scale:       colorScale,
		Stats:       stats,
		Generated:   time.Now(),
		SampleCount: len(samples),
		Grid:        grid,
		CellSize:    config.CellSize,
		Unheard:     hasUnheard(grid),
	}, nil
}

// getHeatmapDimensions returns the dimensions for the heatmap.
// Uses the active floor's floor plan in multi-floor surveys.
func getHeatmapDimensions(survey *Survey) (int, int) {
	if activeFloor := survey.GetActiveFloor(); activeFloor != nil {
		if activeFloor.FloorPlan != nil && activeFloor.FloorPlan.Width > 0 &&
			activeFloor.FloorPlan.Height > 0 {
			return activeFloor.FloorPlan.Width, activeFloor.FloorPlan.Height
		}
	}

	// Fallback: calculate from sample points
	return dimensionsFromSamples(survey.GetAllSamples())
}

// floorDimensions sizes one floor's canvas: its own plan, or the extent of its
// own measurements. A floor walked before a plan was imported has no plan and
// is still worth drawing — that is every live survey until floorplan import
// exists.
func floorDimensions(floor *Floor) (int, int) {
	if floor.FloorPlan != nil && floor.FloorPlan.Width > 0 && floor.FloorPlan.Height > 0 {
		return floor.FloorPlan.Width, floor.FloorPlan.Height
	}
	return dimensionsFromSamples(floor.Samples)
}

// dimensionsFromSamples bounds the measured points, with padding so the
// outermost sample is not on the canvas edge. A failed attempt is not one of
// them: the canvas is the area a survey claims to have measured, and reaching
// out to a point that measured nothing fills the difference with interpolation
// drawn from readings metres away.
func dimensionsFromSamples(points []*SamplePoint) (int, int) {
	if len(points) == 0 {
		return 0, 0
	}

	var maxX, maxY int
	for _, s := range measuredPoints(points) {
		if s.X > maxX {
			maxX = s.X
		}
		if s.Y > maxY {
			maxY = s.Y
		}
	}

	return maxX + heatmapPaddingPixels, maxY + heatmapPaddingPixels
}

// mapHeatmapTypeToValueType converts heatmap type to value extraction key.
func mapHeatmapTypeToValueType(ht HeatmapType) string {
	switch ht {
	case HeatmapRSSI,
		HeatmapSNR,
		HeatmapDensity,
		HeatmapInterference,
		HeatmapDownload,
		HeatmapUpload:
		return string(ht)
	default:
		return string(HeatmapRSSI)
	}
}

// getColorScaleForType returns the appropriate color scale for a heatmap type.
//
// The two metrics the coverage analysis has a rule for are painted with the
// diverging ramp around the operator's threshold; the rest have no floor to
// diverge around and keep their own sequential scales.
func getColorScaleForType(ht HeatmapType, threshold float64) ColorScale {
	switch ht {
	case HeatmapRSSI, HeatmapSNR, HeatmapPredictedRSSI:
		return CoverageScale(ht, coverageThreshold(ht, threshold))
	case HeatmapPredictedDelta:
		return predictionDeltaScale()
	case HeatmapDensity:
		return GetAPDensityColorScale()
	case HeatmapInterference:
		return GetInterferenceColorScale()
	case HeatmapDownload, HeatmapUpload:
		// Create a throughput scale (0-500 Mbps).
		// Similar structure to other scales but with throughput-specific values.
		return ColorScale{
			Name:   "throughput",
			MinVal: throughputMin,
			MaxVal: throughputExcellent,
			Stops: []ColorStop{
				// Red (very slow)
				{Value: throughputMin, Color: color.RGBA{
					R: colorChannelDarkRed,
					G: colorChannelWarningOrange,
					B: colorChannelBootstrapRed,
					A: colorChannelOpaque,
				}},
				// Orange (slow)
				{Value: throughputSlow, Color: color.RGBA{
					R: colorChannelFull, G: colorChannelMidGray, B: 0, A: colorChannelOpaque,
				}},
				// Yellow (moderate)
				{Value: throughputModerate, Color: color.RGBA{
					R: colorChannelFull, G: colorChannelYellowGreen, B: colorChannelYellowBlue, A: colorChannelOpaque,
				}},
				// Light green (good)
				{Value: throughputGood, Color: color.RGBA{
					R: colorChannelMediumGreen,
					G: colorChannelLightGreen,
					B: colorChannelMediumGreen,
					A: colorChannelOpaque,
				}},
				// Green (excellent)
				{Value: throughputExcellent, Color: color.RGBA{
					R: colorChannelAccentGreen,
					G: colorChannelDarkGreen,
					B: colorChannelBootstrapRed,
					A: colorChannelOpaque,
				}},
			},
		}
	default:
		return CoverageScale(HeatmapRSSI, coverageThreshold(HeatmapRSSI, threshold))
	}
}

// coverageThreshold resolves an unset threshold to the metric's default, which
// is the one the dead-zone analysis would have used.
func coverageThreshold(ht HeatmapType, threshold float64) float64 {
	if threshold == 0 {
		return float64(DefaultThresholdFor(ht))
	}
	return threshold
}

// floorPlanOf returns the plan the heatmap is drawn on: the active floor's, if it
// has one.
func floorPlanOf(survey *Survey) *FloorPlan {
	activeFloor := survey.GetActiveFloor()
	if activeFloor == nil {
		return nil
	}
	return activeFloor.FloorPlan
}

// drawFloorPlan paints the plan across dst, scaling nothing: the canvas is
// sized from the plan, so they agree by construction.
//
// A plan that will not decode is not worth failing a heatmap over — the
// measurements are still worth seeing — so this leaves the canvas blank and
// says nothing. The formats registered above are the ones AirMapper writes.
func drawFloorPlan(dst *image.RGBA, plan *FloorPlan) {
	if plan == nil || plan.ImageData == "" {
		return
	}
	// ImageData is a data URI. The payload is what follows the first comma;
	// the media type is not consulted, image.Decode sniffs the real format.
	encoded := plan.ImageData
	if _, payload, found := strings.Cut(encoded, ","); found {
		encoded = payload
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return
	}
	// Checked again here, not only where the plan was accepted: this is the
	// call that allocates width*height*4, and a plan stored before the bound
	// existed is already in operators' databases. DecodeConfig reads the header
	// only, so the guard costs a header parse and cannot itself blow up.
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return
	}
	if checkFloorPlanPixels(cfg.Width, cfg.Height) != nil {
		return
	}
	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return
	}
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)
}

// renderHeatmapToImage fills the image with interpolated heatmap colors.
func renderHeatmapToImage(
	img *image.RGBA,
	grid [][]float64,
	cellSize int,
	scale *ColorScale,
	opacity uint8,
) {
	rows := len(grid)
	if rows == 0 {
		return
	}
	cols := len(grid[0])

	for row := range rows {
		for col := range cols {
			value := grid[row][col]
			// NaN is a cell with nothing to say (a delta where the walk did
			// not go); it stays transparent so the plan shows through.
			if math.IsNaN(value) {
				continue
			}
			base := scale.GetColor(value)
			if value == unheardValue {
				base = colorUnheard
			}
			// Set takes a straight-alpha colour here on purpose. image.RGBA
			// stores premultiplied alpha and png.Encode un-premultiplies on
			// the way out; handing it a straight-alpha color.RGBA made that
			// division overflow and shifted hues — an orange cell encoded as
			// olive, a red one as magenta — so the heatmap disagreed with the
			// scale that produced it, legend included. color.NRGBA is the
			// straight-alpha type, and RGBA's own model premultiplies it.
			c := color.NRGBA{R: base.R, G: base.G, B: base.B, A: opacity}

			// Fill the cell
			for dy := range cellSize {
				for dx := range cellSize {
					x := col*cellSize + dx
					y := row*cellSize + dy
					if x < img.Bounds().Max.X && y < img.Bounds().Max.Y {
						img.Set(x, y, c)
					}
				}
			}
		}
	}
}

// hasUnheard is the colour of the cells where nothing was received, nil if grid
// has none.
func hasUnheard(grid [][]float64) *color.RGBA {
	for _, row := range grid {
		if slices.Contains(row, unheardValue) {
			return new(colorUnheard)
		}
	}
	return nil
}

// isWithinBounds checks if a pixel coordinate is within the image bounds.
func isWithinBounds(img *image.RGBA, x, y int) bool {
	return x >= 0 && x < img.Bounds().Max.X && y >= 0 && y < img.Bounds().Max.Y
}

// setPixelSafe sets a pixel if it's within bounds.
func setPixelSafe(img *image.RGBA, x, y int, c color.Color) {
	if isWithinBounds(img, x, y) {
		img.Set(x, y, c)
	}
}

// drawFilledCircle draws a filled circle at the given center point.
func drawFilledCircle(img *image.RGBA, centerX, centerY, radius int, c color.Color) {
	radiusSq := radius * radius
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			if dx*dx+dy*dy <= radiusSq {
				setPixelSafe(img, centerX+dx, centerY+dy, c)
			}
		}
	}
}

// renderSamplePoints draws markers at sample locations.
//
// The marker is sized against how close the readings actually lie. At the
// three to thirty points a stop-and-go walk produces it is the full circle it
// has always been; a continuous walk or an import puts hundreds of readings a
// pixel or two apart, and at that spacing one marker per reading merges into a
// solid stroke over the values it measured — the map is least readable exactly
// where it is most trustworthy. Below the spacing even the smallest marker
// needs, the run is thinned so what is drawn stays countable.
func renderSamplePoints(img *image.RGBA, samples []SampleValue) {
	markerColor := color.RGBA{R: 0, G: 0, B: 0, A: colorChannelOpaque}
	centerColor := color.RGBA{R: colorChannelFull, G: colorChannelFull, B: colorChannelFull, A: colorChannelOpaque}

	spacing := medianNeighbourSpacing(samples)
	radius := markerRadiusForSpacing(spacing)
	drawn := samples
	if radius <= markerMinRadiusPixels {
		drawn = thinToSpacing(samples, float64(2*radius+markerGapPixels))
	}

	for _, sample := range drawn {
		x := int(sample.Point.X)
		y := int(sample.Point.Y)

		drawFilledCircle(img, x, y, radius, markerColor)

		// The white centre is what makes a full marker read as a ring. Inside
		// a shrunken one it would consume the marker instead of punctuating
		// it, so a dense walk is drawn as plain dots.
		if radius > markerCenterPixels {
			drawFilledCircle(img, x, y, markerCenterPixels, centerColor)
		}
	}
}

// markerRadiusForSpacing sizes the marker so two neighbours keep a background
// gap between them, never larger than the marker a sparse walk gets and never
// smaller than a single visible dot.
//
// The full-marker case is decided in float64 rather than by clamping after the
// conversion. A single reading has no neighbour and its spacing is +Inf, and
// converting +Inf to int is architecture-defined in Go: arm64 saturates to
// maxint and amd64 to minint, so a clamp afterwards would draw a full marker on
// the developer's Mac and a bare dot on the Linux runner.
func markerRadiusForSpacing(spacing float64) int {
	if spacing >= float64(2*markerSizePixels+markerGapPixels) {
		return markerSizePixels
	}
	radius := int((spacing - markerGapPixels) / 2)
	if radius < markerMinRadiusPixels {
		return markerMinRadiusPixels
	}
	return radius
}

// medianNeighbourSpacing is the median distance from a reading to its nearest
// other reading, in image pixels. Points are not in walked order — an import
// arrives in whatever order its archive held — so the neighbour is found by
// distance rather than by position in the slice.
func medianNeighbourSpacing(samples []SampleValue) float64 {
	if len(samples) < 2 {
		return math.Inf(1)
	}

	stride := 1
	if len(samples) > markerSpacingProbes {
		stride = len(samples) / markerSpacingProbes
	}

	distances := make([]float64, 0, len(samples)/stride+1)
	for i := 0; i < len(samples); i += stride {
		nearest := math.Inf(1)
		for j, other := range samples {
			if j == i {
				continue
			}
			dx := samples[i].Point.X - other.Point.X
			dy := samples[i].Point.Y - other.Point.Y
			if d := dx*dx + dy*dy; d < nearest {
				nearest = d
			}
		}
		distances = append(distances, math.Sqrt(nearest))
	}

	slices.Sort(distances)
	return distances[len(distances)/2]
}

// thinToSpacing keeps the readings that can be drawn as separate markers and
// drops the ones that would land on top of one already drawn. The heat itself
// is interpolated from every reading; this governs only the markers over it,
// so nothing measured is lost from the map.
func thinToSpacing(samples []SampleValue, spacing float64) []SampleValue {
	if spacing <= 0 {
		return samples
	}

	type cell struct{ col, row int }
	occupied := make(map[cell][]Point2D, len(samples))
	kept := make([]SampleValue, 0, len(samples))

	for _, sample := range samples {
		at := cell{col: int(sample.Point.X / spacing), row: int(sample.Point.Y / spacing)}
		crowded := false
		for dCol := -1; dCol <= 1 && !crowded; dCol++ {
			for dRow := -1; dRow <= 1 && !crowded; dRow++ {
				for _, p := range occupied[cell{col: at.col + dCol, row: at.row + dRow}] {
					dx := sample.Point.X - p.X
					dy := sample.Point.Y - p.Y
					if dx*dx+dy*dy < spacing*spacing {
						crowded = true
						break
					}
				}
			}
		}
		if crowded {
			continue
		}
		occupied[at] = append(occupied[at], sample.Point)
		kept = append(kept, sample)
	}

	return kept
}

// renderGrid draws grid lines on the image.
func renderGrid(img *image.RGBA, cellSize int) {
	gridColor := color.RGBA{
		R: colorChannelGridGray,
		G: colorChannelGridGray,
		B: colorChannelGridGray,
		A: colorChannelGridAlpha,
	}
	maxX := img.Bounds().Max.X
	maxY := img.Bounds().Max.Y

	// Vertical lines
	for x := 0; x < maxX; x += cellSize {
		for y := range maxY {
			img.Set(x, y, gridColor)
		}
	}

	// Horizontal lines
	for y := 0; y < maxY; y += cellSize {
		for x := range maxX {
			img.Set(x, y, gridColor)
		}
	}
}

// GenerateHeatmap generates a heatmap for the specified survey.
func (m *Manager) GenerateHeatmap(surveyID string, config HeatmapConfig) (*HeatmapResult, error) {
	survey, err := m.GetSurvey(surveyID)
	if err != nil {
		return nil, err
	}

	return GenerateHeatmap(survey, config)
}

// ParseHeatmapType parses a string to HeatmapType.
// Accepts both constant values and user-friendly aliases.
func ParseHeatmapType(s string) HeatmapType {
	switch strings.ToLower(s) {
	case string(HeatmapRSSI), HeatmapAliasSignal:
		return HeatmapRSSI
	case string(HeatmapSNR):
		return HeatmapSNR
	case string(HeatmapDensity), "ap_density":
		return HeatmapDensity
	case string(HeatmapInterference), HeatmapAliasCochannel:
		return HeatmapInterference
	case string(HeatmapDownload):
		return HeatmapDownload
	case string(HeatmapUpload):
		return HeatmapUpload
	case string(HeatmapPredictedRSSI):
		return HeatmapPredictedRSSI
	case string(HeatmapPredictedDelta):
		return HeatmapPredictedDelta
	default:
		return HeatmapRSSI
	}
}
