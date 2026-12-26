package survey

import (
	"bytes"
	"errors"
	"image/color"
	"image/png"
	"math"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func unit(address, mode string) *wifi.Receiver {
	return &wifi.Receiver{Name: "wlan0", Model: "Adapter", Mode: mode, HardwareAddr: address}
}

// walked is a floor on the shared plan with a point every 20 pixels from x0 to
// x1 along y = 50, each hearing one access point at signal.
func walked(id string, receiver *wifi.Receiver, x0, x1, signal int) Walk {
	floor := &Floor{ID: id, FloorPlan: &FloorPlan{ImageData: "plan", Width: 400, Height: 100, ScaleM: 0.05}}
	for x := x0; x <= x1; x += 20 {
		floor.Samples = append(floor.Samples, &SamplePoint{X: x, Y: 50, Receiver: receiver, SampleData: &PassiveSample{
			Networks: []*wifi.ScannedNetwork{{BSSID: "AA:BB:CC:00:00:01", Signal: signal, Channel: 6}},
		}})
	}
	return Walk{SurveyID: "s-" + id, Name: id, Floor: floor}
}

func combine(t *testing.T, mainFloor string, walks ...Walk) *CombinedFloor {
	t.Helper()
	combined, err := Combine(walks, mainFloor)
	if err != nil {
		t.Fatal(err)
	}
	return combined
}

func rssiOf(t *testing.T, c *CombinedFloor) *field {
	t.Helper()
	f, err := c.measure(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// The main adapter decides wherever it walked, the other one only beyond that,
// and no value on the map is a mixture of the two.
func TestAdaptersAreNeverAveraged(t *testing.T) {
	t.Parallel()
	c := combine(t, "", walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 200, -50),
		walked("b", unit("00:00:5e:00:53:02", "scan"), 140, 300, -80))
	f := rssiOf(t, c)
	for row := range f.grid {
		for col, value := range f.grid[row] {
			if want := []float64{-50, -80}[f.owner[row][col]]; math.Abs(value-want) > 1e-9 {
				t.Fatalf("cell %d,%d of adapter %d is %v, want its own %v", col, row, f.owner[row][col], value, want)
			}
		}
	}
	middleRow := f.owner[5]
	// Up to 40 pixels, twice the spacing, past the main walk's last point at 200.
	if middleRow[15] != 0 || middleRow[23] != 0 || middleRow[24] != 1 {
		t.Errorf("owners along the walk are %v, want the main adapter to end at x = 240", middleRow)
	}
	// The other adapter's points at 260, 280 and 300 count, those inside do not.
	if len(f.used) != 11+3 {
		t.Errorf("%d points count, want the main 11 and 3 of the other", len(f.used))
	}
}

func TestTheOperatorPicksTheMainAdapter(t *testing.T) {
	t.Parallel()
	long := walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 300, -50)
	short := walked("b", unit("00:00:5e:00:53:02", "scan"), 100, 200, -80)
	if c := combine(t, "", long, short); c.Adapters[0].Walks[0] != "a" {
		t.Error("the adapter with the most points is not the main one")
	}
	c := combine(t, "b", long, short)
	if c.Adapters[0].Walks[0] != "b" {
		t.Fatal("the picked walk's adapter is not the main one")
	}
	if f := rssiOf(t, c); math.Round(f.grid[5][15]) != -80 || math.Round(f.grid[5][2]) != -50 {
		t.Errorf("the map reads %v at 150 and %v at 20, want -80 and -50", f.grid[5][15], f.grid[5][2])
	}
}

func TestWhichReadingsAreOfOneAdapter(t *testing.T) {
	t.Parallel()
	const address = "00:00:5e:00:53:01"
	for name, test := range map[string]struct {
		a, b *wifi.Receiver
		want int
	}{
		"one unit":                     {unit(address, "scan"), unit("00:00:5E:00:53:01", "scan"), 1},
		"one unit with another driver": {unit(address, "scan"), &wifi.Receiver{HardwareAddr: address, Mode: "scan", Driver: "new"}, 1},
		"one unit in two modes":        {unit(address, "scan"), unit(address, "monitor"), 2},
		"one model, two units":         {unit(address, "scan"), unit("00:00:5e:00:53:02", "scan"), 2},
		"one model, unit unknown":      {unit("", "scan"), unit("", "scan"), 2},
		"not recorded":                 {nil, nil, 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := combine(t, "", walked("a", test.a, 0, 100, -50), walked("b", test.b, 0, 100, -50))
			if len(c.Adapters) != test.want {
				t.Errorf("%d adapters, want %d", len(c.Adapters), test.want)
			}
		})
	}
}

func TestWalksThatDoNotFitAreRefused(t *testing.T) {
	t.Parallel()
	a := walked("a", nil, 0, 100, -50)
	change := func(edit func(*FloorPlan)) Walk {
		b := walked("b", nil, 0, 100, -50)
		edit(b.Floor.FloorPlan)
		return b
	}
	noPlan := walked("b", nil, 0, 100, -50)
	noPlan.Floor.FloorPlan = nil
	for name, test := range map[string]struct {
		walks []Walk
		want  error
	}{
		"no walk":       {nil, ErrNothingToCombine},
		"another image": {[]Walk{a, change(func(p *FloorPlan) { p.ImageData = "other" })}, ErrDifferentPlans},
		"no plan":       {[]Walk{a, noPlan}, ErrDifferentPlans},
		"another scale": {[]Walk{a, change(func(p *FloorPlan) { p.ScaleM = 0.1 })}, ErrDifferentScales},
	} {
		if _, err := Combine(test.walks, ""); !errors.Is(err, test.want) {
			t.Errorf("%s: %v, want %v", name, err, test.want)
		}
	}
}

func TestTheDifferenceNeedsEnoughCommonPlaces(t *testing.T) {
	t.Parallel()
	main := walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 300, -50)
	enough := combine(t, "a", main, walked("b", unit("00:00:5e:00:53:02", "scan"), 5, 200, -56))
	if d := enough.Difference(1); !d.Known || d.Places != 10 || d.MedianDB != -6 {
		t.Errorf("the difference is %+v, want -6 dB from 10 places", d)
	}
	few := combine(t, "a", main, walked("b", unit("00:00:5e:00:53:02", "scan"), 5, 180, -56))
	if d := few.Difference(1); d.Known || d.Places != 9 {
		t.Errorf("the difference is %+v, want none from 9 places", d)
	}
	// Another access point was the strongest there: nothing in common to compare.
	other := walked("b", unit("00:00:5e:00:53:02", "scan"), 5, 300, -56)
	for _, point := range other.Floor.Samples {
		getPassiveSampleFromPoint(point).Networks[0].BSSID = "AA:BB:CC:00:00:02"
	}
	if d := combine(t, "a", main, other).Difference(1); d.Places != 0 {
		t.Errorf("%d places compare two different access points", d.Places)
	}
}

// An adapter that cannot measure a metric leaves the floor to one that can.
func TestAnAdapterWithoutTheMetricTakesNoPart(t *testing.T) {
	t.Parallel()
	b := walked("b", unit("00:00:5e:00:53:02", "scan"), 0, 100, -60)
	for _, point := range b.Floor.Samples {
		getPassiveSampleFromPoint(point).Networks[0].SNR = 30
	}
	c := combine(t, "", walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 200, -50), b)
	f, err := c.measure(HeatmapConfig{Type: HeatmapSNR, CellSize: 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	if f.owner[5][5] != 1 || math.Round(f.grid[5][5]) != 30 || len(f.used) != len(b.Floor.Samples) {
		t.Errorf("the noise margin is %v from adapter %d", f.grid[5][5], f.owner[5][5])
	}
	if _, err = c.measure(HeatmapConfig{Type: HeatmapDownload}, ""); !errors.Is(err, ErrMetricUnmeasured) {
		t.Errorf("a metric nobody measured: %v", err)
	}
}

// One access point's layer keeps to where each adapter went: a place the main
// one walked without hearing it is not filled from the other adapter.
func TestOneAccessPointOfACombinedMap(t *testing.T) {
	t.Parallel()
	main := walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 200, -50)
	for _, point := range main.Floor.Samples[:5] {
		getPassiveSampleFromPoint(point).Networks[0].BSSID = "AA:BB:CC:00:00:02"
	}
	c := combine(t, "a", main, walked("b", unit("00:00:5e:00:53:02", "scan"), 0, 300, -80))
	f, err := c.measure(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "aa:bb:cc:00:00:01")
	if err != nil {
		t.Fatal(err)
	}
	if f.owner[5][0] != 0 || f.grid[5][0] != unheardValue || math.Abs(f.grid[5][15]+50) > 1e-9 || f.owner[5][39] != 1 {
		t.Errorf("the ends belong to %d (%v, then %v) and %d", f.owner[5][0], f.grid[5][0], f.grid[5][15], f.owner[5][39])
	}
	drawn, err := c.Heatmap(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "aa:bb:cc:00:00:01")
	if err != nil || drawn.Unheard == nil || drawn.Stats.Min < -81 {
		t.Errorf("the picture has unheard colour %v and levels %+v: %v", drawn.Unheard, drawn.Stats, err)
	}
	judged, err := c.DetectDeadZones("m", HeatmapRSSI, -67, "aa:bb:cc:00:00:01")
	if err != nil {
		t.Fatal(err)
	}
	unheard := 0
	for _, zone := range judged.DeadZones {
		unheard += zone.UnheardCount
	}
	if unheard != 5 {
		t.Errorf("%d unheard places in the dead zones %+v, want the main adapter's 5", unheard, judged.DeadZones)
	}
	// Only the other adapter heard this one. Where the main one walked, it heard
	// others on the band and not this one, and that stands.
	getPassiveSampleFromPoint(c.Adapters[1].Points[0]).Networks[0].BSSID = "AA:BB:CC:00:00:03"
	if f, err = c.measure(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "aa:bb:cc:00:00:03"); err != nil ||
		f.owner[5][0] != 0 || f.grid[5][0] != unheardValue || f.owner[5][39] != 1 {
		t.Errorf("an access point only the other adapter heard: %v", err)
	}
	if _, err = c.measure(HeatmapConfig{Type: HeatmapRSSI}, "aa:bb:cc:00:00:09"); !errors.Is(err, ErrBSSIDNotHeard) {
		t.Errorf("an access point nobody heard: %v", err)
	}
}

// Where the map is not the main adapter's it has dark and light lines; where it
// is, the picture is the one of the main walk alone.
func TestOtherAdaptersAreHatched(t *testing.T) {
	t.Parallel()
	c := combine(t, "a", walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 100, -50),
		walked("b", unit("00:00:5e:00:53:02", "scan"), 0, 300, -50))
	result, err := c.Heatmap(HeatmapConfig{Type: HeatmapRSSI, CellSize: 10}, "")
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(result.Image))
	if err != nil {
		t.Fatal(err)
	}
	lines := func(x0, x1 int) (dark, light int) {
		for y := range 100 {
			for x := x0; x < x1; x++ {
				switch color.RGBAModel.Convert(img.At(x, y)) {
				case color.RGBA{A: 255}:
					dark++
				case color.RGBA{R: 255, G: 255, B: 255, A: 255}:
					light++
				}
			}
		}
		return dark, light
	}
	if dark, light := lines(0, 100); dark+light != 0 {
		t.Errorf("%d pixels of the main adapter's part are hatched", dark+light)
	}
	// One dark and one light pixel in every eight of a row.
	if dark, light := lines(304, 400); dark != 1200 || light != 1200 {
		t.Errorf("the other part has %d dark and %d light pixels, want 1200 of each", dark, light)
	}
	if _, err = c.Heatmap(HeatmapConfig{Type: HeatmapPredictedRSSI}, ""); !errors.Is(err, ErrPredictedCombined) {
		t.Errorf("a predicted layer: %v", err)
	}
}

// The verdict counts each place once, by the adapter it belongs to.
func TestDeadZonesOfACombinedMap(t *testing.T) {
	t.Parallel()
	c := combine(t, "a", walked("a", unit("00:00:5e:00:53:01", "scan"), 0, 200, -50),
		walked("b", unit("00:00:5e:00:53:02", "scan"), 0, 200, -90))
	analysis, err := c.DetectDeadZones("map", HeatmapRSSI, -75, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.DeadZones) != 0 {
		t.Errorf("%d dead zones where the main adapter reads -50 dBm", len(analysis.DeadZones))
	}
}

func TestAdapterVersionsAreNamedOnce(t *testing.T) {
	t.Parallel()
	older, newer := unit("00:00:5e:00:53:01", "scan"), unit("00:00:5e:00:53:01", "scan")
	older.Firmware, newer.Firmware = "98", "99"
	c := combine(t, "", walked("a", older, 0, 100, -50), walked("b", newer, 0, 100, -50))
	if len(c.Adapters) != 1 {
		t.Fatalf("%d adapters, want 1: other firmware is not another adapter", len(c.Adapters))
	}
	if got := c.Adapters[0].Versions(); len(got) != 2 || got[0].Firmware != "98" || got[1].Firmware != "99" {
		t.Errorf("versions %+v", got)
	}
}
