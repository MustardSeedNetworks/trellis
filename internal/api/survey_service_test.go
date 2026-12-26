// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/internal/rpcerr"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1/surveyv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/api"

	"google.golang.org/protobuf/proto"
)

// buildAMP synthesizes a minimal but valid AirMapper (.amp) archive: a JSON
// `.serial` metadata file plus a real PNG floor plan. Mirrors the fixture
// builder in core/survey/import_test.go so the API test exercises the same
// real import path, not a mock.
func buildAMP(t *testing.T, w, h int, scalePpf float64) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}

	serial := survey.SerialMetadata{
		FileName:          "floorplan.png",
		FloorPlanScalePpf: scalePpf,
		Propagation:       15,
		PropagationUnit:   "feet",
		SurveyPointCount:  0,
	}
	serialJSON, err := json.Marshal(serial)
	if err != nil {
		t.Fatalf("marshal serial: %v", err)
	}

	var ampBuf bytes.Buffer
	zw := zip.NewWriter(&ampBuf)
	writeEntry := func(name string, data []byte) {
		f, wErr := zw.Create(name)
		if wErr != nil {
			t.Fatalf("zip create %s: %v", name, wErr)
		}
		if _, wErr := f.Write(data); wErr != nil {
			t.Fatalf("zip write %s: %v", name, wErr)
		}
	}
	writeEntry("survey.serial", serialJSON)
	writeEntry("floorplan.png", pngBuf.Bytes())
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return ampBuf.Bytes()
}

// TestSurveyServiceEndToEnd proves the connectrpc API is wired to the real
// survey engine: import a real .amp archive over ImportAirMapper, add
// measured samples directly through the shared manager (the API does not yet
// expose live capture), then verify GetHeatmap and GetCoverage return
// genuine, engine-computed results.
func TestSurveyServiceEndToEnd(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := mustManager(t, dir, nil, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(mgr)

	rpc := connect.NewServer(rpcerr.Interceptor(slog.New(slog.DiscardHandler)))
	surveyv1connect.RegisterSurveyServiceHandler(rpc, handler)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := surveyv1connect.NewSurveyServiceClient(connect.NewClient(connecthttp.NewTransport(srv.Client(), srv.URL)))
	ctx := context.Background()

	// --- ImportAirMapper over the API ---------------------------------
	const (
		w, h     = 1600, 1200
		scalePpf = 20.0
	)
	amp := buildAMP(t, w, h, scalePpf)

	importResp, err := client.ImportAirMapper(ctx, &surveyv1.ImportAirMapperRequest{
		Name:    "Head office",
		AmpData: amp,
	})
	if err != nil {
		t.Fatalf("ImportAirMapper: %v", err)
	}
	summary := importResp.GetSurvey()
	if summary.GetId() == "" {
		t.Fatal("ImportAirMapper: empty survey id")
	}
	if summary.GetName() != "Head office" {
		t.Errorf("Name = %q, want Head office", summary.GetName())
	}
	if !summary.GetHasFloorPlan() {
		t.Error("HasFloorPlan = false, want true after AirMapper import")
	}
	if summary.GetFloorCount() != 1 {
		t.Errorf("FloorCount = %d, want 1", summary.GetFloorCount())
	}

	// --- Seed measured samples directly through the manager -----------
	// The API doesn't expose live capture yet, so samples are added the same
	// way core/survey's own pipeline test does: through the manager.
	surveyID := summary.GetId()
	if err := mgr.StartSurvey(surveyID); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	svy, err := mgr.GetSurvey(surveyID)
	if err != nil {
		t.Fatalf("GetSurvey: %v", err)
	}
	floor := svy.GetActiveFloor()
	if floor == nil {
		t.Fatal("no active floor after import")
	}

	points := []struct {
		x, y, rssi int
	}{
		{100, 100, -42},
		{600, 200, -55},
		{1100, 300, -68},
		{300, 700, -60},
		{900, 900, -74},
		{1500, 1100, -88}, // dead corner
	}
	for _, p := range points {
		net := &wifi.ScannedNetwork{
			SSID: "MSN-Corp", BSSID: "aa:bb:cc:00:00:01",
			Signal: p.rssi, Channel: 36, Frequency: 5180,
			ChannelWidth: 80, NoiseFloor: -95, SNR: p.rssi + 95,
		}
		sample := &survey.PassiveSample{
			Networks:     []*wifi.ScannedNetwork{net},
			UniqueSSIDs:  1,
			UniqueBSSIDs: 1,
			APCount5:     1,
		}
		if err := mgr.AddSampleToFloor(surveyID, floor.ID, p.x, p.y, sample); err != nil {
			t.Fatalf("AddSampleToFloor(%d,%d): %v", p.x, p.y, err)
		}
	}

	// --- GetHeatmap over the API ---------------------------------------
	heatmapResp, err := client.GetHeatmap(ctx, &surveyv1.GetHeatmapRequest{
		SurveyId: surveyID,
		Metric:   "rssi",
	})
	if err != nil {
		t.Fatalf("GetHeatmap: %v", err)
	}
	hm := heatmapResp
	if len(hm.GetPng()) < 8 || !strings.HasPrefix(string(hm.GetPng()[:8]), "\x89PNG") {
		t.Errorf("heatmap response is not a PNG (len=%d)", len(hm.GetPng()))
	}
	if hm.GetWidth() != w || hm.GetHeight() != h {
		t.Errorf("heatmap dims = %dx%d, want %dx%d", hm.GetWidth(), hm.GetHeight(), w, h)
	}
	if hm.GetSampleCount() != int32(len(points)) {
		t.Errorf("heatmap SampleCount = %d, want %d", hm.GetSampleCount(), len(points))
	}
	if hm.GetMax() <= hm.GetMin() {
		t.Errorf("heatmap has no gradient: min=%.1f max=%.1f", hm.GetMin(), hm.GetMax())
	}
	if hm.GetMetric() != "rssi" {
		t.Errorf("heatmap Metric = %q, want %q", hm.GetMetric(), "rssi")
	}

	// The legend has to be the scale that painted this image, not a second
	// copy of it: a client draws its key from these stops, so a legend that
	// merely resembles the renderer's scale mislabels every colour on screen
	// the first time a threshold moves.
	wantScale := survey.CoverageScale(survey.HeatmapRSSI, float64(survey.DefaultThreshold))
	if len(hm.GetLegend()) != len(wantScale.Stops) {
		t.Fatalf("legend has %d stops, want %d", len(hm.GetLegend()), len(wantScale.Stops))
	}
	for i, stop := range hm.GetLegend() {
		want := wantScale.Stops[i]
		wantColor := fmt.Sprintf("#%02x%02x%02x", want.Color.R, want.Color.G, want.Color.B)
		if stop.GetValue() != want.Value || stop.GetColor() != wantColor {
			t.Errorf("legend stop %d = (%.1f, %s), want (%.1f, %s)",
				i, stop.GetValue(), stop.GetColor(), want.Value, wantColor)
		}
	}

	// --- GetCoverage over the API ---------------------------------------
	coverageResp, err := client.GetCoverage(ctx, &surveyv1.GetCoverageRequest{
		SurveyId:  surveyID,
		Threshold: proto.Int32(-75),
	})
	if err != nil {
		t.Fatalf("GetCoverage: %v", err)
	}
	cov := coverageResp
	if cov.GetCoverageScore() < 0 || cov.GetCoverageScore() > 100 {
		t.Errorf("CoverageScore = %.1f, want 0..100", cov.GetCoverageScore())
	}
	if cov.GetDeadZoneCount() == 0 {
		t.Error("expected at least one dead zone below -75 dBm, got none")
	}

	// --- ListSurveys / GetSurvey / DeleteSurvey round trip --------------
	listResp, err := client.ListSurveys(ctx, &surveyv1.ListSurveysRequest{})
	if err != nil {
		t.Fatalf("ListSurveys: %v", err)
	}
	if len(listResp.GetSurveys()) != 1 {
		t.Errorf("ListSurveys returned %d surveys, want 1", len(listResp.GetSurveys()))
	}

	getResp, err := client.GetSurvey(ctx, &surveyv1.GetSurveyRequest{Id: surveyID})
	if err != nil {
		t.Fatalf("GetSurvey: %v", err)
	}
	if getResp.GetSurvey().GetSampleCount() != int32(len(points)) {
		t.Errorf("GetSurvey SampleCount = %d, want %d", getResp.GetSurvey().GetSampleCount(), len(points))
	}

	if _, err := client.DeleteSurvey(ctx, &surveyv1.DeleteSurveyRequest{Id: surveyID}); err != nil {
		t.Fatalf("DeleteSurvey: %v", err)
	}
	if _, err := client.GetSurvey(ctx, &surveyv1.GetSurveyRequest{Id: surveyID}); err == nil {
		t.Error("GetSurvey after delete: expected error, got nil")
	} else if wireCode(err) != connect.CodeNotFound {
		t.Errorf("GetSurvey after delete: code = %v, want CodeNotFound", wireCode(err))
	}
}

// TestGetSurveyNotFound proves unknown IDs surface as CodeNotFound, not a
// generic internal error.
func TestGetSurveyNotFound(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := mustManager(t, dir, nil, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(mgr)

	rpc := connect.NewServer(rpcerr.Interceptor(slog.New(slog.DiscardHandler)))
	surveyv1connect.RegisterSurveyServiceHandler(rpc, handler)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := surveyv1connect.NewSurveyServiceClient(connect.NewClient(connecthttp.NewTransport(srv.Client(), srv.URL)))

	_, err := client.GetSurvey(context.Background(), &surveyv1.GetSurveyRequest{Id: "nonexistent"})
	if err == nil {
		t.Fatal("expected error for unknown survey id")
	}
	if wireCode(err) != connect.CodeNotFound {
		t.Errorf("code = %v, want CodeNotFound", wireCode(err))
	}
}

// TestImportAirMapperInvalidArgument proves empty required fields surface as
// CodeInvalidArgument.
func TestImportAirMapperInvalidArgument(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	mgr := mustManager(t, dir, nil, nil, nil, nil)
	handler := api.NewSurveyServiceHandler(mgr)

	rpc := connect.NewServer(rpcerr.Interceptor(slog.New(slog.DiscardHandler)))
	surveyv1connect.RegisterSurveyServiceHandler(rpc, handler)
	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	client := surveyv1connect.NewSurveyServiceClient(connect.NewClient(connecthttp.NewTransport(srv.Client(), srv.URL)))

	_, err := client.ImportAirMapper(context.Background(), &surveyv1.ImportAirMapperRequest{
		Name:    "",
		AmpData: []byte("irrelevant"),
	})
	if err == nil {
		t.Fatal("expected error for empty name")
	}
	if wireCode(err) != connect.CodeInvalidArgument {
		t.Errorf("code = %v, want CodeInvalidArgument", wireCode(err))
	}
}

func TestGetHeatmapRendersTheMetricThatWasAskedFor(t *testing.T) {
	t.Parallel()

	handler, id := measuredSurvey(t)

	for _, tc := range []struct {
		asked string
		want  string
	}{
		{"rssi", "rssi"},
		{"signal", "rssi"},
		{"snr", "snr"},
		{"download", "download"},
		{"", "rssi"},
		// An unrecognised metric falls back rather than failing: the domain's
		// own rule, and the handler must not invent a different one.
		{"not-a-metric", "rssi"},
	} {
		got, err := handler.GetHeatmap(context.Background(),
			&surveyv1.GetHeatmapRequest{SurveyId: id, Metric: tc.asked})
		if err != nil {
			t.Fatalf("GetHeatmap(%q): %v", tc.asked, err)
		}
		// The handler used to test for "snr" and send everything else to RSSI,
		// so a download layer came back as a signal layer labelled Mbps.
		if got.GetMetric() != tc.want {
			t.Errorf("asked for %q, rendered %q, want %q", tc.asked, got.GetMetric(), tc.want)
		}
	}
}

func TestAThroughputLayerLeavesOutThePointsThatMeasuredNoThroughput(t *testing.T) {
	t.Parallel()

	handler, id := measuredSurvey(t)

	download, err := handler.GetHeatmap(context.Background(),
		&surveyv1.GetHeatmapRequest{SurveyId: id, Metric: "download"})
	if err != nil {
		t.Fatalf("GetHeatmap(download): %v", err)
	}
	// Three passive points and one active one. A passive scan measured no
	// throughput; rendering its dBm here would put a plausible number in the
	// wrong unit onto the map.
	if got := download.GetSampleCount(); got != 1 {
		t.Errorf("download layer holds %d points, want the 1 that measured a rate", got)
	}
	// Within a Mbps: the value travels through the interpolator, which is
	// float arithmetic, so pinning it exactly would be pinning the rounding.
	if got := download.GetMax(); got < 220.5 || got > 221.5 {
		t.Errorf("download layer maxes at %v Mbps, want the measured 221", got)
	}

	signal, err := handler.GetHeatmap(context.Background(),
		&surveyv1.GetHeatmapRequest{SurveyId: id, Metric: "rssi"})
	if err != nil {
		t.Fatalf("GetHeatmap(rssi): %v", err)
	}
	// The signal layer is the other way round: the active point carries the
	// association it ran over, so it belongs there too.
	if got := signal.GetSampleCount(); got != 4 {
		t.Errorf("signal layer holds %d points, want all 4", got)
	}
}

// measuredSurvey returns a completed survey holding three passive points and
// one throughput measurement, so a layer can be wrong in either direction.
func measuredSurvey(t *testing.T) (*api.SurveyServiceHandler, string) {
	t.Helper()

	manager := mustManager(t, t.TempDir(), scriptedScanner{networks: []wifi.ScannedNetwork{
		{SSID: "lab", BSSID: "aa:bb:cc:00:00:01", Signal: -50, SNR: 45, Channel: 36, Frequency: 5180, Associated: true},
	}}, nil, fixedMeter{}, nil)
	handler := api.NewSurveyServiceHandler(manager)

	created, err := handler.CreateSurvey(context.Background(),
		&surveyv1.CreateSurveyRequest{Name: "measured", Interface: "en0"})
	if err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	id := created.GetSurvey().GetId()

	if _, err := handler.SetThroughputTarget(context.Background(),
		&surveyv1.SetThroughputTargetRequest{
			SurveyId: id, Server: "10.44.10.9",
		}); err != nil {
		t.Fatalf("SetThroughputTarget: %v", err)
	}
	if _, err := handler.StartSurvey(context.Background(),
		&surveyv1.StartSurveyRequest{Id: id}); err != nil {
		t.Fatalf("StartSurvey: %v", err)
	}
	for _, at := range []struct{ x, y int32 }{{10, 10}, {200, 100}, {400, 300}} {
		if _, err := handler.CapturePoint(context.Background(),
			&surveyv1.CapturePointRequest{SurveyId: id, X: at.x, Y: at.y}); err != nil {
			t.Fatalf("CapturePoint: %v", err)
		}
	}
	if _, err := handler.MeasureThroughput(context.Background(),
		&surveyv1.MeasureThroughputRequest{SurveyId: id, X: 300, Y: 200}); err != nil {
		t.Fatalf("MeasureThroughput: %v", err)
	}
	return handler, id
}

// fixedMeter stands in for iperf3 with a rate a layer can be asserted on.
type fixedMeter struct{}

func (fixedMeter) Measure(
	context.Context, string, string, int,
) (survey.ThroughputSample, error) {
	return survey.ThroughputSample{DownloadMbps: 221, UploadMbps: 88}, nil
}
