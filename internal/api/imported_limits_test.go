// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/api"

	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
)

func number(field, value uint64) []byte {
	return binary.AppendUvarint(binary.AppendUvarint(nil, field<<3), value)
}

func message(field uint64, parts ...[]byte) []byte {
	body := bytes.Join(parts, nil)
	out := binary.AppendUvarint(nil, field<<3|2)
	return append(binary.AppendUvarint(out, uint64(len(body))), body...)
}

// dBm is a signed value as AirMapper writes it.
func dBm(value int64) uint64 {
	var raw [8]byte
	if _, err := binary.Encode(raw[:], binary.LittleEndian, value); err != nil {
		panic(err)
	}
	return binary.LittleEndian.Uint64(raw[:])
}

// damage changes a few bytes of data, the same ones for the same seed.
func damage(data []byte, seed string) []byte {
	sum := sha256.Sum256([]byte(seed))
	damaged := bytes.Clone(data)
	for i, value := range sum[:1+sum[0]%4] {
		at := binary.LittleEndian.Uint32(sum[4*i+4:])
		damaged[int(at)%len(damaged)] = value
	}
	return damaged
}

// airMapperWalk is an archive with a plan, metadata and the points.
func airMapperWalk(t *testing.T, serial string, points ...[]byte) []byte {
	t.Helper()
	var plan bytes.Buffer
	if err := png.Encode(&plan, image.NewGray(image.Rect(0, 0, 100, 100))); err != nil {
		t.Fatal(err)
	}
	return archive(t, [2]string{"walk.serial", serial}, [2]string{"walk.png", plan.String()},
		[2]string{"walk.SurveyResult", string(bytes.Join(points, nil))})
}

func heard(x, y uint64, ssid string, channel uint64, signal, noise int64, at uint64) []byte {
	return message(40, number(10, x), number(20, y), number(30, at),
		message(40, message(1, []byte("00:11:22:33:44:55")), message(3, []byte(ssid)),
			number(6, channel), number(21, dBm(signal)), number(22, dBm(noise)), number(24, at)))
}

func associated(signal int64) []byte {
	return message(40, number(10, 5), number(20, 5),
		message(60, message(2, message(1, []byte("corp")), message(3, []byte("00:11:22:33:44:55")), number(6, dBm(signal)))))
}

// importOf imports file into a new store. A file is taken or refused for a
// reason of its own, never answered with an internal fault, and what is taken
// can be read back from the store, sent and drawn. It returns the survey or the
// code of the refusal.
func importOf(t *testing.T, file []byte, airMagnet bool) (*survey.Survey, string) {
	t.Helper()
	dir := t.TempDir()
	mgr := mustManager(t, dir, nil, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(mgr)
	var id string
	var err error
	if airMagnet {
		var resp *surveyv1.ImportAirMagnetResponse
		resp, err = handler.ImportAirMagnet(context.Background(), &surveyv1.ImportAirMagnetRequest{Name: "walk", SvdData: file})
		id = resp.GetSurvey().GetId()
	} else {
		var resp *surveyv1.ImportAirMapperResponse
		resp, err = handler.ImportAirMapper(context.Background(), &surveyv1.ImportAirMapperRequest{Name: "walk", AmpData: file})
		id = resp.GetSurvey().GetId()
	}
	if err != nil {
		refused, ok := apierr.As(err)
		if !ok || refused.Code != apierr.InvalidInput || refused.Text == nil {
			t.Fatalf("got %v, want the file taken or a refusal with a text code", err)
		}
		if left := mgr.ListSurveys(); len(left) != 0 {
			t.Fatalf("a refused file left %d surveys behind", len(left))
		}
		return nil, refused.Text.Code
	}
	if err = mgr.Close(); err != nil {
		t.Fatal(err)
	}
	again := mustManager(t, dir, nil, nil, nil, nil)
	if err = again.LoadSurveys(); err != nil {
		t.Fatalf("the store cannot be read again: %v", err)
	}
	stored, err := again.GetSurvey(id)
	if err != nil {
		t.Fatalf("the imported survey is not in the store: %v", err)
	}
	drawn, err := api.NewSurveyServiceHandler(again).GetHeatmap(context.Background(),
		&surveyv1.GetHeatmapRequest{SurveyId: id, Metric: "rssi"})
	if _, refused := apierr.As(err); err != nil && !refused {
		t.Fatalf("the imported survey cannot be drawn: %v", err)
	}
	if _, err = proto.Marshal(drawn); err != nil {
		t.Fatalf("the drawn map cannot be sent: %v", err)
	}
	for _, p := range stored.GetAllSamples() {
		if passive, ok := p.SampleData.(*survey.PassiveSample); ok {
			for _, n := range passive.Networks {
				if _, err = proto.Marshal(&surveyv1.CreateSurveyRequest{Name: n.SSID + n.BSSID}); err != nil {
					t.Fatalf("a network's name cannot be sent: %v", err)
				}
			}
		}
	}
	return stored, ""
}

func firstNetwork(t *testing.T, s *survey.Survey) (signal, noise, snr int, found bool) {
	t.Helper()
	for _, p := range s.GetAllSamples() {
		if passive, ok := p.SampleData.(*survey.PassiveSample); ok && len(passive.Networks) > 0 {
			n := passive.Networks[0]
			return n.Signal, n.NoiseFloor, n.SNR, true
		}
	}
	return 0, 0, 0, false
}

// Every value of an AirMapper walk at and beyond what the store or a receiver
// allows: taken as it is, or left out as not measured; never changed.
func TestAirMapperValuesAtTheLimits(t *testing.T) {
	t.Parallel()
	const now = 1788004800000
	for name, tc := range map[string]struct {
		point         []byte
		signal, noise int
		snr           int
		measured      bool
	}{
		"ordinary":              {heard(5, 5, "a", 36, -50, -95, now), -50, -95, 45, true},
		"weakest signal":        {heard(5, 5, "a", 36, -110, -110, now), -110, -110, 0, true},
		"signal too weak":       {heard(5, 5, "a", 36, -111, -95, now), 0, 0, 0, false},
		"signal zero":           {heard(5, 5, "a", 36, 0, -95, now), 0, 0, 0, false},
		"signal positive":       {heard(5, 5, "a", 36, 7, -95, now), 0, 0, 0, false},
		"signal smallest":       {heard(5, 5, "a", 36, math.MinInt64, -95, now), 0, 0, 0, false},
		"noise zero":            {heard(5, 5, "a", 36, -50, 0, now), -50, 0, 0, true},
		"noise positive":        {heard(5, 5, "a", 36, -50, 7, now), -50, 0, 0, true},
		"noise too low":         {heard(5, 5, "a", 36, -50, -111, now), -50, 0, 0, true},
		"channel huge":          {heard(5, 5, "a", math.MaxUint64, -50, -95, now), -50, -95, 45, true},
		"position beyond plan":  {heard(math.MaxInt32, math.MaxInt32, "a", 36, -50, -95, now), -50, -95, 45, true},
		"position huge":         {heard(math.MaxUint64, math.MaxUint64, "a", 36, -50, -95, now), -50, -95, 45, true},
		"time beyond any year":  {heard(5, 5, "a", 36, -50, -95, math.MaxUint64), -50, -95, 45, true},
		"no name":               {heard(5, 5, "", 36, -50, -95, now), -50, -95, 45, true},
		"name with a zero byte": {heard(5, 5, "a\x00b", 36, -50, -95, now), -50, -95, 45, true},
		"name that is no text":  {heard(5, 5, "a\xff\xfe", 36, -50, -95, now), -50, -95, 45, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stored, refused := importOf(t, airMapperWalk(t, "{}", tc.point), false)
			if refused != "" {
				t.Fatalf("refused: %s", refused)
			}
			if points := stored.GetAllSamples(); len(points) != 1 {
				t.Errorf("stored %d points, want the walked one", len(points))
			}
			signal, noise, snr, measured := firstNetwork(t, stored)
			if signal != tc.signal || noise != tc.noise || snr != tc.snr || measured != tc.measured {
				t.Errorf("stored signal %d, noise %d, SNR %d, measured %t; want %d, %d, %d, %t",
					signal, noise, snr, measured, tc.signal, tc.noise, tc.snr, tc.measured)
			}
		})
	}
	for _, signal := range []int64{-111, -110, -50, 0, 7, math.MinInt64} {
		t.Run(fmt.Sprintf("associated at %d", signal), func(t *testing.T) {
			t.Parallel()
			stored, refused := importOf(t, airMapperWalk(t, "{}", associated(signal)), false)
			if refused != "" {
				t.Fatalf("refused: %s", refused)
			}
			active, ok := stored.GetAllSamples()[0].SampleData.(*survey.ActiveSample)
			if want := signal >= -110 && signal < 0; ok != want || ok && int64(active.RSSI) != signal {
				t.Errorf("stored %+v, measured %t, want measured %t", active, ok, want)
			}
		})
	}
	for name, serial := range map[string]string{
		"scale too small":     `{"floorPlanScalePpf": 1e-320}`,
		"placement far out":   `{"apLocations": [{"x": 1e300, "y": -1e300, "label": "a"}]}`,
		"criterion at limits": `{"insitesLimits": [{"option": "", "limit": -1.7e308, "ap": -1}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stored, refused := importOf(t, airMapperWalk(t, serial), false)
			if refused != "" {
				t.Fatalf("refused: %s", refused)
			}
			floor := stored.GetActiveFloor()
			if math.IsInf(floor.FloorPlan.ScaleM, 0) || len(floor.APLocations) != 0 {
				t.Errorf("stored a scale of %v and %d placements", floor.FloorPlan.ScaleM, len(floor.APLocations))
			}
		})
	}
}

// The same for the columns of an AirMagnet export.
func TestAirMagnetValuesAtTheLimits(t *testing.T) {
	t.Parallel()
	row := func(at, x, y, channel, ssid, signal, noise string) string {
		return strings.Join([]string{at, x, y, channel, ssid, "00:11:22:33:44:55", signal, noise}, ",")
	}
	for name, tc := range map[string]struct {
		row           string
		refused       string
		signal, noise int
		snr           int
		measured      bool
	}{
		"ordinary":           {row("1", "5", "5", "36", "a", "-50", "-95"), "", -50, -95, 45, true},
		"signal zero":        {row("1", "5", "5", "36", "a", "0", "-95"), "", 0, 0, 0, false},
		"weakest signal":     {row("1", "5", "5", "36", "a", "-110", "-110"), "", -110, -110, 0, true},
		"signal too weak":    {row("1", "5", "5", "36", "a", "-111", "-95"), "", 0, 0, 0, false},
		"nothing heard":      {row("1", "5", "5", "36", "a", "-127", "0"), "", 0, 0, 0, false},
		"signal positive":    {row("1", "5", "5", "36", "a", "5", "-90"), "", 0, 0, 0, false},
		"signal no number":   {row("1", "5", "5", "36", "a", "NaN", "-95"), "", 0, 0, 0, false},
		"noise positive":     {row("1", "5", "5", "36", "a", "-50", "7"), "", -50, 0, 0, true},
		"noise too low":      {row("1", "5", "5", "36", "a", "-50", "-111"), "", -50, 0, 0, true},
		"channel negative":   {row("1", "5", "5", "-1", "a", "-50", "-95"), "", -50, -95, 45, true},
		"channel huge":       {row("1", "5", "5", "9999999999999999999", "a", "-50", "-95"), "", -50, -95, 45, true},
		"position negative":  {row("1", "-5", "-5", "36", "a", "-50", "-95"), "", -50, -95, 45, true},
		"position far out":   {row("1", "100000", "100000", "36", "a", "-50", "-95"), "airmagnet_point_too_far", 0, 0, 0, false},
		"position no number": {row("1", "NaN", "Inf", "36", "a", "-50", "-95"), "", 0, 0, 0, false},
		"time huge":          {row("9e99", "5", "5", "36", "a", "-50", "-95"), "", -50, -95, 45, true},
		"time negative":      {row("-9", "5", "5", "36", "a", "-50", "-95"), "", -50, -95, 45, true},
		"no name":            {row("1", "5", "5", "36", "", "-50", "-95"), "", -50, -95, 45, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			file := "@AirMagnet Survey Data\n#Type: passive\n#Time,Xpos,Ypos,Channel,SSID,AP,SignalDBM,NoiseDBM\n" + tc.row + "\n"
			stored, refused := importOf(t, []byte(file), true)
			if tc.refused != "" {
				if refused != tc.refused {
					t.Fatalf("got %q, want %s", refused, tc.refused)
				}
				return
			}
			if refused != "" {
				t.Fatalf("refused: %s", refused)
			}
			// A row that names no place or no signal is no point.
			walked := 1
			if strings.Contains(tc.row, "NaN") {
				walked = 0
			}
			if points := stored.GetAllSamples(); len(points) != walked {
				t.Errorf("stored %d points, want %d", len(points), walked)
			}
			signal, noise, snr, measured := firstNetwork(t, stored)
			if signal != tc.signal || noise != tc.noise || snr != tc.snr || measured != tc.measured {
				t.Errorf("stored signal %d, noise %d, SNR %d, measured %t; want %d, %d, %d, %t",
					signal, noise, snr, measured, tc.signal, tc.noise, tc.snr, tc.measured)
			}
		})
	}
}

// A damaged file is taken or refused for its own fault. The damage is the same
// in every run.
func TestADamagedFileIsNeverAnInternalFault(t *testing.T) {
	t.Parallel()
	files := map[string]struct {
		data      []byte
		airMagnet bool
	}{
		"AirMapper": {data: airMapperWalk(t, `{"floorPlanScalePpf": 12.5, "apLocations": [{"x": 1, "y": 2, "label": "a"}]}`,
			heard(5, 5, "corp", 36, -50, -95, 1788004800000), associated(-60))},
	}
	for _, name := range []string{"airmagnet-passive.svd.txt", "airmagnet-sections.svd.txt"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "core", "survey", "testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = struct {
			data      []byte
			airMagnet bool
		}{data, true}
	}
	const cuts, changes = 24, 60
	for name, file := range files {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, refused := importOf(t, file.data, file.airMagnet); refused != "" {
				t.Fatalf("the undamaged file is refused: %s", refused)
			}
			for i := range cuts {
				importOf(t, file.data[:1+i*(len(file.data)-1)/cuts], file.airMagnet)
			}
			for i := range changes {
				importOf(t, damage(file.data, fmt.Sprint(name, i)), file.airMagnet)
			}
		})
	}
	// The checksum of a zip member hides most damage from the parsers, so the
	// members are damaged before they are packed as well.
	t.Run("AirMapper members", func(t *testing.T) {
		t.Parallel()
		serial := []byte(`{"floorPlanScalePpf": 12.5, "apLocations": [{"x": 1, "y": 2, "label": "a"}]}`)
		walk := append(heard(5, 5, "corp", 36, -50, -95, 1788004800000), associated(-60)...)
		for i := range changes * 2 {
			s, w := string(serial), damage(walk, fmt.Sprint("walk", i))
			if i%2 == 1 {
				s = string(damage(serial, fmt.Sprint("serial", i)))
			}
			importOf(t, airMapperWalk(t, s, w[:1+i*len(w)/(changes*2)]), false)
			importOf(t, airMapperWalk(t, s, w), false)
		}
	})
}
