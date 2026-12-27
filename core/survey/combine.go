package survey

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const (
	// adapterReach is how far from its own points a walk speaks for the floor,
	// in multiples of the usual distance between them.
	adapterReach = 2

	// minCommonPlaces is the fewest places two adapters must both have measured
	// for the difference between them to be given as a number.
	minCommonPlaces = 10

	// minCombinedWalks is the fewest walks that make a combined map.
	minCombinedWalks = 2
)

// Reasons walks cannot be combined.
var (
	ErrNothingToCombine = errors.New("a combined map needs at least two walks")
	// ErrNoReadings is returned when none of a map's walks has a reading.
	ErrNoReadings      = errors.New("the walks have no readings")
	ErrDifferentPlans  = errors.New("the walks are not on the same floor plan")
	ErrDifferentScales = errors.New("the walks give the same floor plan a different scale")
	// ErrPredictedCombined is returned for a predicted layer of a combined map:
	// a prediction is made from one floor's placed access points.
	ErrPredictedCombined = errors.New("a combined map has measured layers only")
)

// PlanMismatchError names two walks that cannot be on one map.
type PlanMismatchError struct {
	// Reason is ErrDifferentPlans or ErrDifferentScales.
	Reason error
	First  string
	Second string
}

func (e *PlanMismatchError) Error() string {
	return fmt.Sprintf("%v: %q and %q", e.Reason, e.First, e.Second)
}

func (e *PlanMismatchError) Unwrap() error { return e.Reason }

// EmptyWalkError names a walk without a single reading. It is an ErrNoReadings.
type EmptyWalkError struct{ Name string }

func (e *EmptyWalkError) Error() string { return fmt.Sprintf("%v: %q", ErrNoReadings, e.Name) }

func (e *EmptyWalkError) Unwrap() error { return ErrNoReadings }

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

	// updatedAt is when the newest of the walks last changed.
	updatedAt time.Time
}

// Combine puts walks of one floor together. The main adapter is the one that
// took the most points of the walk whose floor is mainFloor, or of all walks
// if mainFloor is empty. The result has at least one adapter.
func Combine(walks []Walk, mainFloor string) (*CombinedFloor, error) {
	if len(walks) == 0 {
		return nil, ErrNothingToCombine
	}
	plan := walks[0].Floor.FloorPlan
	for _, walk := range walks {
		if err := samePlan(plan, walk.Floor.FloorPlan); err != nil {
			return nil, &PlanMismatchError{Reason: err, First: walks[0].Name, Second: walk.Name}
		}
	}

	byAdapter := make(map[string]*AdapterReadings)
	inMain := make(map[string]int)
	var adapters []*AdapterReadings
	var updatedAt time.Time
	for _, walk := range walks {
		if walk.Floor.UpdatedAt.After(updatedAt) {
			updatedAt = walk.Floor.UpdatedAt
		}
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

	if len(adapters) == 0 {
		return nil, ErrNoReadings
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
	return &CombinedFloor{Plan: plan, Adapters: adapters, updatedAt: updatedAt}, nil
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

// layer is who takes part in a map of one metric.
type layer struct {
	adapters []*AdapterReadings
	// index is the place of each of adapters in CombinedFloor.Adapters.
	index []int
	// points are each one's readings that the layer is made from.
	points [][]*SamplePoint
}

// field is one metric over the combined floor.
type field struct {
	grid [][]float64
	// owner is, for each cell of grid, the index in Adapters of the adapter its
	// value comes from.
	owner [][]int
	// used are the readings that count: those at a place that belongs to the
	// adapter that took them.
	used []SampleValue
}

// layerOf finds who takes part in a map of metric. An adapter that has no reading
// of it at all does not, so another one can answer where it walked. With a
// BSSID only that access point's readings count, but where each adapter went is
// still told from all of its points: a place it walked without hearing the
// access point is not one it did not reach.
func (c *CombinedFloor) layerOf(metric HeatmapType, bssid string) (*layer, error) {
	found := &layer{}
	valueType := mapHeatmapTypeToValueType(metric)
	bands := bandsOf(c.Points(), bssid)
	if bssid != "" && len(bands) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrBSSIDNotHeard, bssid)
	}
	measured := false
	for i, adapter := range c.Adapters {
		readings := adapter.Points
		if bssid != "" {
			readings = apPoints(readings, bssid, bands)
		}
		values := extractSamples(readings, valueType)
		measured = measured || measures(readings, values, valueType)
		if len(values) > 0 || len(unheardPlaces(readings, valueType)) > 0 {
			found.adapters = append(found.adapters, adapter)
			found.index = append(found.index, i)
			found.points = append(found.points, readings)
		}
	}
	if !measured {
		return nil, fmt.Errorf("%w: %s", ErrMetricUnmeasured, metric)
	}
	return found, nil
}

// used are the readings that count: those at a place that belongs to the adapter
// that took them.
func (l *layer) used() []*SamplePoint {
	var used []*SamplePoint
	buf := make([]neighbour, 0, 1)
	for i, points := range l.points {
		for _, point := range points {
			if ownerOf(l.adapters, float64(point.X), float64(point.Y), buf) == i {
				used = append(used, point)
			}
		}
	}
	return used
}

// measure works out one layer over the floor.
func (c *CombinedFloor) measure(config HeatmapConfig, bssid string) (*field, error) {
	config = withHeatmapDefaults(config)
	valueType := mapHeatmapTypeToValueType(config.Type)
	found, err := c.layerOf(config.Type, bssid)
	if err != nil {
		return nil, err
	}

	grids := make([][][]float64, len(found.points))
	for i, points := range found.points {
		interpolator := NewInterpolator(extractSamples(points, valueType))
		interpolator.Method, interpolator.Power = config.Method, config.Power
		grids[i] = interpolator.InterpolateGrid(c.Plan.Width, c.Plan.Height, config.CellSize)
		interpolator.markUnheard(grids[i], config.CellSize, unheardPlaces(points, valueType))
	}
	used := found.used()
	result := &field{
		grid:  grids[0],
		owner: make([][]int, len(grids[0])),
		used:  slices.Concat(extractSamples(used, valueType), unheardPlaces(used, valueType)),
	}
	half := float64(config.CellSize) / cellCenterDivisor
	buf := make([]neighbour, 0, 1)
	for row := range result.grid {
		result.owner[row] = make([]int, len(result.grid[row]))
		for col := range result.grid[row] {
			own := ownerOf(found.adapters, float64(col*config.CellSize)+half, float64(row*config.CellSize)+half, buf)
			result.grid[row][col] = grids[own][row][col]
			result.owner[row][col] = found.index[own]
		}
	}
	return result, nil
}

// Heatmap draws one layer of the map. What does not come from the main adapter
// is hatched.
func (c *CombinedFloor) Heatmap(config HeatmapConfig, bssid string) (*HeatmapResult, error) {
	config = withHeatmapDefaults(config)
	if config.Type == HeatmapPredictedRSSI || config.Type == HeatmapPredictedDelta {
		return nil, ErrPredictedCombined
	}
	f, err := c.measure(config, bssid)
	if err != nil {
		return nil, err
	}
	result, err := paintHeatmap(f.grid, f.used, c.Plan, c.Plan.Width, c.Plan.Height, config, f.owner)
	if err != nil {
		return nil, err
	}
	result.Owner = f.owner
	return result, nil
}

// DetectDeadZones judges the coverage of the map from the readings it is drawn
// from. id is the map's.
func (c *CombinedFloor) DetectDeadZones(
	id string, metric HeatmapType, threshold int, bssid string,
) (*DeadZoneAnalysis, error) {
	found, err := c.layerOf(metric, bssid)
	if err != nil {
		return nil, err
	}
	return analyzeCoverage(id, found.used(), c.Plan, c.updatedAt, metric, threshold, nil)
}

// Points are the readings of every adapter, whether or not they count.
func (c *CombinedFloor) Points() []*SamplePoint {
	var points []*SamplePoint
	for _, adapter := range c.Adapters {
		points = append(points, adapter.Points...)
	}
	return points
}

// Versions are the distinct driver and firmware versions the adapter's points
// were read with, in the order of the walks. More than one can shift its readings.
func (r *AdapterReadings) Versions() []AdapterVersion {
	var versions []AdapterVersion
	for _, point := range r.Points {
		if point.Receiver == nil {
			continue
		}
		version := AdapterVersion{
			Driver: point.Receiver.Driver, Version: point.Receiver.DriverVersion, Firmware: point.Receiver.Firmware,
		}
		if !slices.Contains(versions, version) {
			versions = append(versions, version)
		}
	}
	return versions
}

// AdapterVersion is the software an adapter was run by.
type AdapterVersion struct {
	Driver   string
	Version  string
	Firmware string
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
