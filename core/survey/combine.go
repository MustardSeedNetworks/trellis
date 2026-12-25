package survey

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const (
	// adapterReach is how far from its own points a walk speaks for the floor,
	// in multiples of the usual distance between them.
	adapterReach = 2

	// minCommonPlaces is the fewest places two adapters must both have measured
	// for the difference between them to be given as a number.
	minCommonPlaces = 10
)

// Reasons walks cannot be combined.
var (
	ErrNothingToCombine = errors.New("a combined map needs at least two walks")
	ErrDifferentPlans   = errors.New("the walks are not on the same floor plan")
	ErrDifferentScales  = errors.New("the walks give the same floor plan a different scale")
)

// Walk is one survey's walk of a floor, as a combined map uses it.
type Walk struct {
	SurveyID string
	Name     string
	Floor    *Floor
}

// AdapterReadings is every point that one adapter took in one mode.
type AdapterReadings struct {
	// Receiver is nil when the walk did not record its adapter.
	Receiver *wifi.Receiver
	// Walks are the IDs of the floors the points come from.
	Walks  []string
	Points []*SamplePoint

	places *sampleIndex
	// spacing is the usual distance between neighbouring points, in pixels.
	spacing float64
}

// CombinedFloor is several walks of one floor as one map. Two radios do not
// read a signal on one scale, so readings of different adapters are never
// averaged: every place on the map belongs to one of them. The first of
// Adapters is the main one, and decides wherever its walk went. The next ones
// fill the places it did not reach.
type CombinedFloor struct {
	Plan     *FloorPlan
	Adapters []*AdapterReadings
}

// Combine puts walks of one floor together. The main adapter is the one that
// took the most points of the walk whose floor is mainFloor, or of all walks
// if mainFloor is empty.
func Combine(walks []Walk, mainFloor string) (*CombinedFloor, error) {
	if len(walks) < 2 {
		return nil, ErrNothingToCombine
	}
	plan := walks[0].Floor.FloorPlan
	for _, walk := range walks {
		if err := samePlan(plan, walk.Floor.FloorPlan); err != nil {
			return nil, fmt.Errorf("%w: %q and %q", err, walks[0].Name, walk.Name)
		}
	}

	byAdapter := make(map[string]*AdapterReadings)
	inMain := make(map[string]int)
	var adapters []*AdapterReadings
	for _, walk := range walks {
		for _, point := range measuredPoints(walk.Floor.Samples) {
			key := adapterKey(walk.Floor.ID, point.Receiver)
			readings := byAdapter[key]
			if readings == nil {
				readings = &AdapterReadings{Receiver: point.Receiver}
				byAdapter[key] = readings
				adapters = append(adapters, readings)
			}
			if !slices.Contains(readings.Walks, walk.Floor.ID) {
				readings.Walks = append(readings.Walks, walk.Floor.ID)
			}
			readings.Points = append(readings.Points, point)
			if walk.Floor.ID == mainFloor {
				inMain[key]++
			}
		}
	}

	most := func(a, b *AdapterReadings) int { return cmp.Compare(len(b.Points), len(a.Points)) }
	slices.SortStableFunc(adapters, most)
	if key, ok := mostOf(inMain); ok {
		first := byAdapter[key]
		slices.SortStableFunc(adapters, func(a, b *AdapterReadings) int {
			switch first {
			case a:
				return -1
			case b:
				return 1
			}
			return 0
		})
	}
	for _, readings := range adapters {
		readings.measureReach()
	}
	return &CombinedFloor{Plan: plan, Adapters: adapters}, nil
}

// mostOf is the key with the highest count, the first by name among equals.
func mostOf(counts map[string]int) (string, bool) {
	var best string
	for key, count := range counts {
		if count > counts[best] || (count == counts[best] && key < best) {
			best = key
		}
	}
	return best, len(counts) > 0
}

func samePlan(a, b *FloorPlan) error {
	if a == nil || b == nil || a.ImageData != b.ImageData || a.Width != b.Width || a.Height != b.Height {
		return ErrDifferentPlans
	}
	if a.ScaleM != b.ScaleM {
		return ErrDifferentScales
	}
	return nil
}

// adapterKey is equal for two points only if they are known to be from one
// adapter in one mode. Without a hardware address nothing says which unit of a
// model it was, so such an adapter is taken to be the same within one walk only.
func adapterKey(floorID string, receiver *wifi.Receiver) string {
	switch {
	case receiver == nil:
		return "walk\x00" + floorID
	case receiver.HardwareAddr == "":
		return strings.Join([]string{"unit unknown", floorID, receiver.Name, receiver.Model, receiver.Mode}, "\x00")
	default:
		return strings.Join([]string{"unit", strings.ToLower(receiver.HardwareAddr), receiver.Mode}, "\x00")
	}
}

// measureReach works out how far apart the points usually are: the middle
// value of each one's distance to the nearest point at another place.
func (r *AdapterReadings) measureReach() {
	places := make([]SampleValue, 0, len(r.Points))
	seen := make(map[Point2D]bool, len(r.Points))
	for _, point := range r.Points {
		if at := (Point2D{X: float64(point.X), Y: float64(point.Y)}); !seen[at] {
			seen[at] = true
			places = append(places, SampleValue{Point: at})
		}
	}
	r.places = newSampleIndex(places)
	if len(places) > 1 {
		r.spacing = medianNeighbourSpacing(places)
	}
}

// ownerOf is which of adapters the place (x, y) belongs to: the first one whose
// walk went there, or, where none did, the one with the nearest point.
func ownerOf(adapters []*AdapterReadings, x, y float64, buf []neighbour) int {
	nearest, nearestSq := 0, math.Inf(1)
	for i, adapter := range adapters {
		buf = adapter.places.nearest(x, y, 1, buf)
		reach := adapterReach * adapter.spacing
		if buf[0].distSq <= reach*reach {
			return i
		}
		if buf[0].distSq < nearestSq {
			nearest, nearestSq = i, buf[0].distSq
		}
	}
	return nearest
}

// field is one metric over the combined floor.
type field struct {
	grid [][]float64
	// owner is, for each cell of grid, the index in Adapters of the adapter its
	// value comes from.
	owner [][]int
	// used are the points that count: those at a place that belongs to the
	// adapter that took them.
	used []SampleValue
}

// measure works out metric over the floor. An adapter that has no reading of it
// at all takes no part, so another one can answer where it walked.
func (c *CombinedFloor) measure(metric HeatmapType, width, height, cellSize int) (*field, error) {
	var part []*AdapterReadings
	var index []int
	var samples [][]SampleValue
	for i, adapter := range c.Adapters {
		if own := extractSamples(adapter.Points, mapHeatmapTypeToValueType(metric)); len(own) > 0 {
			part, index, samples = append(part, adapter), append(index, i), append(samples, own)
		}
	}
	if len(part) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrMetricUnmeasured, metric)
	}

	result := &field{}
	grids := make([][][]float64, len(part))
	buf := make([]neighbour, 0, 1)
	for i, own := range samples {
		grids[i] = NewInterpolator(own).InterpolateGrid(width, height, cellSize)
		for _, sample := range own {
			if ownerOf(part, sample.Point.X, sample.Point.Y, buf) == i {
				result.used = append(result.used, sample)
			}
		}
	}
	result.grid = grids[0]
	result.owner = make([][]int, len(result.grid))
	half := float64(cellSize) / cellCenterDivisor
	for row := range result.grid {
		result.owner[row] = make([]int, len(result.grid[row]))
		for col := range result.grid[row] {
			own := ownerOf(part, float64(col*cellSize)+half, float64(row*cellSize)+half, buf)
			result.grid[row][col] = grids[own][row][col]
			result.owner[row][col] = index[own]
		}
	}
	return result, nil
}

// AdapterDifference is how an adapter read against the main one where both
// measured.
type AdapterDifference struct {
	// Places is how many places both measured.
	Places int
	// MedianDB is the middle value of its reading minus the main one's. It
	// means nothing if Known is false: then there are too few places.
	MedianDB float64
	Known    bool
}

// Difference compares adapter i of Adapters with the main one. A place counts
// once, and only for access points that both heard there: the strongest one
// may be another for each of them.
func (c *CombinedFloor) Difference(i int) AdapterDifference {
	main, other := c.Adapters[0], c.Adapters[i]
	at := func(r *AdapterReadings) map[Point2D][]*SamplePoint {
		points := make(map[Point2D][]*SamplePoint, len(r.Points))
		for _, p := range r.Points {
			place := Point2D{X: float64(p.X), Y: float64(p.Y)}
			points[place] = append(points[place], p)
		}
		return points
	}
	mainAt, otherAt := at(main), at(other)

	var differences []float64
	buf := make([]neighbour, 0, 1)
	for _, place := range main.places.samples {
		// The two are at one place if each is the other's nearest, and they are
		// no farther apart than the main walk's own points.
		buf = other.places.nearest(place.Point.X, place.Point.Y, 1, buf)
		if buf[0].distSq > main.spacing*main.spacing {
			continue
		}
		near := other.places.samples[buf[0].index].Point
		buf = main.places.nearest(near.X, near.Y, 1, buf)
		if main.places.samples[buf[0].index].Point != place.Point {
			continue
		}
		if d, ok := signalDifference(mainAt[place.Point], otherAt[near]); ok {
			differences = append(differences, d)
		}
	}
	result := AdapterDifference{Places: len(differences), Known: len(differences) >= minCommonPlaces}
	if result.Known {
		result.MedianDB = middle(differences)
	}
	return result
}

// signalDifference is the middle value of b minus a over the access points that
// both heard.
func signalDifference(a, b []*SamplePoint) (float64, bool) {
	heardA, heardB := signals(a), signals(b)
	var differences []float64
	for bssid, level := range heardB {
		if reference, ok := heardA[bssid]; ok {
			differences = append(differences, level-reference)
		}
	}
	if len(differences) == 0 {
		return 0, false
	}
	return middle(differences), true
}

// signals is the strongest signal of each access point heard at points.
func signals(points []*SamplePoint) map[string]float64 {
	levels := make(map[string]float64)
	for _, point := range points {
		sample := getPassiveSampleFromPoint(point)
		if sample == nil {
			continue
		}
		for _, network := range sample.Networks {
			bssid := strings.ToLower(network.BSSID)
			if level, ok := levels[bssid]; !ok || float64(network.Signal) > level {
				levels[bssid] = float64(network.Signal)
			}
		}
	}
	return levels
}

// middle is the median of values, which it sorts.
func middle(values []float64) float64 {
	slices.Sort(values)
	half := len(values) / 2
	if len(values)%2 == 1 {
		return values[half]
	}
	return (values[half-1] + values[half]) / 2
}
