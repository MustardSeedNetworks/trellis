package survey

import (
	"math"
	"runtime"
	"sync"
)

// Point2D represents a 2D coordinate.
type Point2D struct {
	X float64
	Y float64
}

// SampleValue represents a sample point with its measured value.
type SampleValue struct {
	Point Point2D
	Value float64
}

// unheardValue is a cell of a grid where nothing was received. It is below every
// threshold and is no level: whatever shows a value has to leave it out.
var unheardValue = math.Inf(-1)

// InterpolationMethod defines the interpolation algorithm to use.
type InterpolationMethod string

const (
	// MethodIDW uses Inverse Distance Weighting interpolation.
	MethodIDW InterpolationMethod = "idw"
	// MethodNearest uses nearest neighbor interpolation.
	MethodNearest InterpolationMethod = "nearest"
)

// Interpolation parameter constants.
const (
	// defaultIDWPower is the default power parameter for Inverse Distance Weighting.
	// A value of 2.0 provides a good balance between local and global influence.
	defaultIDWPower = 2.0

	// idwNeighbours is how many of the nearest samples weigh into a cell.
	// Weighing every sample made a heatmap O(cells × samples), 2.6–6.4 s at
	// 100k points (#691), and at power 2 the far samples' many small weights
	// pull every cell toward the floor's mean. Twelve is the common default
	// for local IDW; docs/13-PERFORMANCE.md records the deviation from
	// weighing them all.
	idwNeighbours = 12

	// distanceEpsilon is the minimum distance threshold to consider a point as coincident with a sample.
	// Points closer than this distance return the exact sample value to avoid division issues.
	distanceEpsilon = 0.0001

	// cellCenterDivisor divides cell size to find the center point for grid interpolation.
	cellCenterDivisor = 2
)

// Interpolator performs spatial interpolation of sample values.
type Interpolator struct {
	Method InterpolationMethod
	Power  float64 // Power parameter for IDW (default: 2.0)

	index *sampleIndex
}

// NewInterpolator creates a new interpolator with default settings.
func NewInterpolator(samples []SampleValue) *Interpolator {
	return &Interpolator{
		Method: MethodIDW,
		Power:  defaultIDWPower,
		index:  newSampleIndex(samples),
	}
}

// Interpolate calculates the interpolated value at a given point.
func (i *Interpolator) Interpolate(x, y float64) float64 {
	return i.interpolate(x, y, make([]neighbour, 0, idwNeighbours))
}

// interpolate takes the caller's candidate buffer, so a grid worker reuses
// one across all its cells.
func (i *Interpolator) interpolate(x, y float64, buf []neighbour) float64 {
	if len(i.index.samples) == 0 {
		return 0
	}

	switch i.Method {
	case MethodNearest:
		return i.index.samples[i.index.nearest(x, y, 1, buf)[0].index].Value
	case MethodIDW:
		return i.inverseDistanceWeighting(x, y, buf)
	default:
		return i.inverseDistanceWeighting(x, y, buf)
	}
}

// inverseDistanceWeighting implements IDW interpolation over the
// idwNeighbours nearest samples.
// IDW formula: z = Σ(wi * zi) / Σ(wi) where wi = 1 / d^p.
//
// The weights come from the squared distance: at the default power the weight
// is 1/d², its reciprocal with no call at all (#684).
func (i *Interpolator) inverseDistanceWeighting(x, y float64, buf []neighbour) float64 {
	near := i.index.nearest(x, y, idwNeighbours, buf)

	// If we're exactly on a sample point, return its value
	if near[0].distSq < distanceEpsilon*distanceEpsilon {
		return i.index.samples[near[0].index].Value
	}

	var weightedSum, weightSum float64
	halfPower := i.Power / 2
	square := i.Power == defaultIDWPower
	for _, n := range near {
		weight := 1 / n.distSq
		if !square {
			weight = 1 / math.Pow(n.distSq, halfPower)
		}
		weightedSum += weight * i.index.samples[n.index].Value
		weightSum += weight
	}
	return weightedSum / weightSum
}

// distance calculates Euclidean distance between two points.
func distance(p1, p2 Point2D) float64 {
	dx := p1.X - p2.X
	dy := p1.Y - p2.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// InterpolateGrid generates a 2D grid of interpolated values.
//
// Cells are independent, so rows are shared out across the CPUs; each worker
// writes only its own rows and the result does not depend on the split.
func (i *Interpolator) InterpolateGrid(width, height, cellSize int) [][]float64 {
	cols := (width + cellSize - 1) / cellSize
	rows := (height + cellSize - 1) / cellSize

	grid := make([][]float64, rows)
	for row := range grid {
		grid[row] = make([]float64, cols)
	}

	workers := min(runtime.GOMAXPROCS(0), rows)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			buf := make([]neighbour, 0, idwNeighbours)
			for row := w; row < rows; row += workers {
				// Calculate center of cell
				y := float64(row*cellSize) + float64(cellSize)/cellCenterDivisor
				for col := range cols {
					x := float64(col*cellSize) + float64(cellSize)/cellCenterDivisor
					grid[row][col] = i.interpolate(x, y, buf)
				}
			}
		})
	}
	wg.Wait()

	return grid
}

// markUnheard sets every cell of grid that lies nearer to one of places than to
// any reading to unheardValue. A reading at the same distance counts more. No
// cell takes a value from its neighbours across such a place.
func (i *Interpolator) markUnheard(grid [][]float64, cellSize int, places []SampleValue) {
	if len(places) == 0 {
		return
	}
	silent := newSampleIndex(places)
	buf := make([]neighbour, 0, 1)
	for row := range grid {
		y := float64(row*cellSize) + float64(cellSize)/cellCenterDivisor
		for col := range grid[row] {
			x := float64(col*cellSize) + float64(cellSize)/cellCenterDivisor
			heard := math.Inf(1)
			if buf = i.index.nearest(x, y, 1, buf); len(buf) > 0 {
				heard = buf[0].distSq
			}
			if buf = silent.nearest(x, y, 1, buf); buf[0].distSq < heard {
				grid[row][col] = unheardValue
			}
		}
	}
}

// GridStats contains statistics about an interpolated grid.
type GridStats struct {
	Min     float64
	Max     float64
	Average float64
	Count   int
}

// CalculateGridStats computes statistics for an interpolated grid.
func CalculateGridStats(grid [][]float64) GridStats {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return GridStats{}
	}

	stats := GridStats{
		Min: math.MaxFloat64,
		Max: -math.MaxFloat64,
	}

	var sum float64
	for _, row := range grid {
		for _, val := range row {
			if math.IsNaN(val) || val == unheardValue {
				continue
			}
			if val < stats.Min {
				stats.Min = val
			}
			if val > stats.Max {
				stats.Max = val
			}
			sum += val
			stats.Count++
		}
	}

	if stats.Count == 0 {
		return GridStats{}
	}
	stats.Average = sum / float64(stats.Count)
	return stats
}

// ExtractSamplesFromSurvey extracts interpolation samples from survey data.
// Supports multi-floor surveys by using GetAllSamples().
func ExtractSamplesFromSurvey(survey *Survey, valueType string) []SampleValue {
	return extractSamples(survey.GetAllSamples(), valueType)
}

// ExtractSamplesFromFloor extracts interpolation samples from a specific floor.
func ExtractSamplesFromFloor(floor *Floor, valueType string) []SampleValue {
	if floor == nil {
		return nil
	}
	return extractSamples(floor.Samples, valueType)
}

// extractSamples maps measured points onto the interpolator's input, dropping
// the ones that carry no reading of this type.
func extractSamples(points []*SamplePoint, valueType string) []SampleValue {
	samples := make([]SampleValue, 0, len(points))
	for _, sp := range points {
		value := extractValue(sp.SampleData, valueType)
		if valueType == string(HeatmapDensity) && isSilent(sp) {
			value = 0 // access points, and a measured number of them
		}
		if !math.IsNaN(value) {
			samples = append(samples, SampleValue{
				Point: Point2D{X: float64(sp.X), Y: float64(sp.Y)},
				Value: value,
			})
		}
	}
	return samples
}

// snrOrAbsent tells a measured margin from an unrecorded one. The parser
// derives SNR only when the capture carried a usable noise floor and leaves it
// at zero otherwise (see parseNetwork), and no receiver hearing a real signal
// reports zero margin — so a zero here is a field that was not there. Read as
// a value it makes every such point a severe dead zone; NaN is what the
// heatmap and the analysis both leave out.
func snrOrAbsent(snr float64) float64 {
	if snr <= 0 {
		return math.NaN()
	}
	return snr
}

// signalOrAbsent tells a received signal from an unrecorded one: a throughput
// test records none and leaves the field at zero. No radio receives at 0 dBm,
// and read as a value it makes such a point the best coverage there is.
func signalOrAbsent(signal float64) float64 {
	if signal >= 0 {
		return math.NaN()
	}
	return signal
}

// extractValue is the requested value of a sample, NaN if it has none.
func extractValue(sampleData any, valueType string) float64 {
	value := recordedValue(sampleData, valueType)
	if valueType == string(HeatmapRSSI) || valueType == HeatmapAliasSignal {
		return signalOrAbsent(value)
	}
	return value
}

// recordedValue is what a sample holds in the field of the requested value.
func recordedValue(sampleData any, valueType string) float64 {
	switch data := sampleData.(type) {
	case *PassiveSample:
		return extractPassiveValue(data, valueType)
	case PassiveSample:
		return extractPassiveValue(&data, valueType)
	case *ActiveSample:
		return extractActiveValue(data, valueType)
	case ActiveSample:
		return extractActiveValue(&data, valueType)
	case *ThroughputSample:
		return extractThroughputValue(data, valueType)
	case ThroughputSample:
		return extractThroughputValue(&data, valueType)
	case map[string]any:
		// Handle JSON-decoded data
		return extractMapValue(data, valueType)
	default:
		return math.NaN()
	}
}

func extractPassiveValue(data *PassiveSample, valueType string) float64 {
	if data == nil || len(data.Networks) == 0 {
		return math.NaN()
	}

	switch valueType {
	case string(HeatmapRSSI), HeatmapAliasSignal:
		if network := data.strongest(); network != nil {
			return float64(network.Signal)
		}
		return math.NaN()
	case string(HeatmapSNR):
		if network := data.strongest(); network != nil {
			return snrOrAbsent(float64(network.SNR))
		}
		return math.NaN()
	case "density", "ap_count":
		return float64(data.UniqueBSSIDs)
	case "interference", "cochannel":
		return float64(data.CoChannelAPs)
	case "ap_2_4":
		return float64(data.APCount2_4)
	case "ap_5":
		return float64(data.APCount5)
	case "ap_6":
		return float64(data.APCount6)
	default:
		// A metric this sample never measured is not zero and not the signal
		// strength: it is absent, and NaN is what the heatmap leaves out. The
		// three extractors used to fall through to RSSI, so asking a passive
		// point for "download" answered -50 — a plausible number in the wrong
		// unit, blended into the same interpolated field as the real ones.
		return math.NaN()
	}
}

func extractActiveValue(data *ActiveSample, valueType string) float64 {
	if data == nil {
		return math.NaN()
	}

	switch valueType {
	case string(HeatmapRSSI), HeatmapAliasSignal:
		return float64(data.RSSI)
	case "datarate", "speed":
		return data.DataRate
	default:
		// A metric this sample never measured is not zero and not the signal
		// strength: it is absent, and NaN is what the heatmap leaves out. The
		// three extractors used to fall through to RSSI, so asking a passive
		// point for "download" answered -50 — a plausible number in the wrong
		// unit, blended into the same interpolated field as the real ones.
		return math.NaN()
	}
}

func extractThroughputValue(data *ThroughputSample, valueType string) float64 {
	if data == nil {
		return math.NaN()
	}

	switch valueType {
	case string(HeatmapRSSI), HeatmapAliasSignal:
		return float64(data.RSSI)
	case "download":
		return data.DownloadMbps
	case "upload":
		return data.UploadMbps
	case "latency":
		return data.Latency
	case "jitter":
		return data.Jitter
	default:
		// A metric this sample never measured is not zero and not the signal
		// strength: it is absent, and NaN is what the heatmap leaves out. The
		// three extractors used to fall through to RSSI, so asking a passive
		// point for "download" answered -50 — a plausible number in the wrong
		// unit, blended into the same interpolated field as the real ones.
		return math.NaN()
	}
}

// extractMapValue reads a sample that has been through JSON, which is every
// stored sample: the survey file types SampleData as `any`, so a loaded survey
// hands back a map rather than a *PassiveSample. The keys are wifi.
// ScannedNetwork's own JSON tags — reading a key it does not write returns NaN
// for every point, which the caller reports as "no samples found".
func extractMapValue(data map[string]any, valueType string) float64 {
	// Handle networks array for passive samples
	if networks, networksOK := data["networks"].([]any); networksOK && len(networks) > 0 {
		if first, firstOK := networks[0].(map[string]any); firstOK {
			switch valueType {
			case string(HeatmapRSSI), HeatmapAliasSignal:
				// wifi.ScannedNetwork marshals Signal as "signal"; the metric
				// it answers is called rssi.
				if signal, signalOK := first["signal"].(float64); signalOK {
					return signal
				}
			case string(HeatmapSNR):
				if snr, snrOK := first["snr"].(float64); snrOK {
					return snrOrAbsent(snr)
				}
			}
		}
	}

	// Direct value lookup
	key := valueType
	switch valueType {
	case HeatmapAliasSignal:
		key = string(HeatmapRSSI)
	case "density":
		key = "uniqueBSSIDs"
	case "interference":
		key = "coChannelAPs"
	}

	if val, ok := data[key].(float64); ok {
		return val
	}
	if val, ok := data[key].(int); ok {
		return float64(val)
	}

	return math.NaN()
}
