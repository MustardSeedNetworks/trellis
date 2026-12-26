// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"math"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/internal/api"

	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
)

// fromTheFile stands for whatever a refused file says; no refusal repeats it.
const fromTheFile = "SECRET-FROM-THE-FILE"

func archive(t *testing.T, members ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, m := range members {
		f, err := w.Create(m[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(m[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// pngOf is the header of a PNG that declares its size.
func pngOf(width, height uint32) []byte {
	header := make([]byte, 0, 17)
	header = append(header, "IHDR"...)
	header = binary.BigEndian.AppendUint32(header, width)
	header = binary.BigEndian.AppendUint32(header, height)
	header = append(header, 8, 2, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	out = append(out, header...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(header))
}

// checkRefusal holds err to the code and to every value its text names.
func checkRefusal(t *testing.T, err error, code string, values apierr.Values) {
	t.Helper()
	e, ok := apierr.As(err)
	if !ok || e.Text == nil {
		t.Fatalf("got %v, want a refusal with a text code", err)
	}
	if e.Text.Code != code {
		t.Errorf("code = %q, want %q", e.Text.Code, code)
	}
	for name, want := range values {
		if got := e.Text.Values[name]; got != want {
			t.Errorf("%s = %v (%T), want %v (%T)", name, got, got, want, want)
		}
	}
	if shown := e.Message + e.Hint; strings.Contains(shown, "{{") || strings.Contains(shown, fromTheFile) {
		t.Errorf("refusal = %q / %q, want its values in it and nothing the file says", e.Message, e.Hint)
	}
	for name, value := range e.Text.Values {
		if text, isText := value.(string); isText && strings.Contains(text, fromTheFile) {
			t.Errorf("the value %s carries what the file says", name)
		}
	}
}

func TestARefusedFileNamesThePlace(t *testing.T) {
	t.Parallel()
	plan := string(pngOf(100, 100))
	named := fromTheFile + "/walk"
	svd := func(lines ...string) []byte { return []byte(strings.Join(lines, "\n") + "\n") }
	head, columns := "@AirMagnet Survey "+fromTheFile, "#Time,Xpos,Ypos,Channel,SSID,AP,SignalDBM"
	tests := map[string]struct {
		airMapper, airMagnet []byte
		code                 string
		values               apierr.Values
	}{
		"nothing":              {airMapper: []byte{}, code: "file_empty"},
		"not a zip":            {airMapper: []byte(fromTheFile), code: "airmapper_not_archive"},
		"no plan":              {airMapper: archive(t, [2]string{named, ""}), code: "airmapper_no_plan"},
		"a plan that is none":  {airMapper: archive(t, [2]string{named + ".png", fromTheFile}), code: "airmapper_plan_unreadable"},
		"metadata not JSON":    {airMapper: archive(t, [2]string{named + ".serial", `{"` + fromTheFile + `" 1}`}, [2]string{"a.png", plan}), code: "airmapper_part_damaged", values: apierr.Values{"part": ".serial", "byte": int64(25)}},
		"measurements cut off": {airMapper: archive(t, [2]string{named + ".SurveyResult", "\x0a\x7fabc"}, [2]string{"a.png", plan}), code: "airmapper_part_damaged", values: apierr.Values{"part": ".SurveyResult", "byte": int64(2)}},
		"another format":       {airMagnet: []byte(fromTheFile), code: "airmagnet_not_export"},
		"not text":             {airMagnet: []byte{0xc3, 0x28}, code: "airmagnet_not_export"},
		"half a character":     {airMagnet: []byte{0xff, 0xfe, 'A'}, code: "airmagnet_cut_off"},
		"no type":              {airMagnet: svd(head, columns), code: "airmagnet_no_type"},
		"a simulation":         {airMagnet: svd(head, "#Type: virtual", columns), code: "airmagnet_planner_survey"},
		"no header":            {airMagnet: svd(head, "#Type: passive", "#App Version: "+fromTheFile), code: "airmagnet_no_header"},
		"a column missing": {airMagnet: svd(head, "#Type: passive", "#App Version: "+fromTheFile, "#Time,Xpos,Channel,SSID,AP,SignalDBM"),
			code: "airmagnet_column_missing", values: apierr.Values{"column": "Ypos"}},
		"a point too far out": {airMagnet: svd(head, "#Type: passive", columns, "1,2000000000,2000000000,36,a,00:11:22:33:44:55,-50"),
			code: "airmagnet_point_too_far", values: apierr.Values{"line": 4}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			mgr := mustManager(t, t.TempDir(), nil, nil, nil, nil)
			handler := api.NewSurveyServiceHandler(mgr)
			var err error
			if tc.airMapper != nil {
				_, err = handler.ImportAirMapper(context.Background(),
					&surveyv1.ImportAirMapperRequest{Name: "walk", AmpData: tc.airMapper})
			} else {
				_, err = handler.ImportAirMagnet(context.Background(),
					&surveyv1.ImportAirMagnetRequest{Name: "walk", SvdData: tc.airMagnet})
			}
			checkRefusal(t, err, tc.code, tc.values)
			if left := mgr.ListSurveys(); len(left) != 0 {
				t.Errorf("a refused file left %d surveys behind", len(left))
			}
		})
	}
}

func TestARefusedPlanSaysWhy(t *testing.T) {
	t.Parallel()
	handler, id := walkedSurvey(t, scriptedScanner{})
	for name, tc := range map[string]struct {
		image  []byte
		code   string
		values apierr.Values
	}{
		"empty":           {nil, "file_empty", nil},
		"too large":       {make([]byte, 32<<20+1), "plan_image_too_large", apierr.Values{"limit": 32}},
		"not an image":    {[]byte(fromTheFile), "plan_image_unreadable", nil},
		"too many pixels": {pngOf(20000, 20000), "plan_image_too_many_pixels", apierr.Values{"width": 20000, "height": 20000, "limit": 64}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := handler.SetFloorPlan(context.Background(), &surveyv1.SetFloorPlanRequest{SurveyId: id, Image: tc.image})
			checkRefusal(t, err, tc.code, tc.values)
		})
	}
	for name, tc := range map[string]struct {
		x2     int32
		metres float64
		code   string
	}{
		"the same point": {0, 5, "calibration_same_point"},
		"no distance":    {10, 0, "calibration_distance_invalid"},
		"not a number":   {10, math.NaN(), "calibration_distance_invalid"},
		"without end":    {10, math.Inf(1), "calibration_distance_invalid"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := handler.CalibrateFloorPlan(context.Background(),
				&surveyv1.CalibrateFloorPlanRequest{SurveyId: id, X2: tc.x2, Metres: tc.metres})
			checkRefusal(t, err, tc.code, nil)
		})
	}
}
