// SPDX-License-Identifier: BUSL-1.1

// Package api implements the connectrpc handlers that expose Trellis's
// measured-survey engine (core/survey). It is a thin translation layer:
// validate the request, call the engine, map the result onto the proto
// reply. No survey logic lives here.
package api

import (
	"context"
	"fmt"
	"image/color"
	"sync"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/reporttext"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1/surveyv1connect"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// SurveyServiceHandler implements surveyv1connect.SurveyServiceHandler by
// wrapping a *survey.Manager.
type SurveyServiceHandler struct {
	manager *survey.Manager

	// capability is what the daemon learned about this host's radio, set once
	// at startup and again when the readiness scan reports, and read by every
	// client asking whether a walk is possible here.
	captureMu  sync.RWMutex
	capability *CaptureCapability
	// consent reads the OS location consent on every GetCaptureCapability,
	// since the operator grants it in Settings while Trellis runs.
	consent func(context.Context) capture.Consent
	// pendingAdapter reports the stored adapter choice waiting on approval.
	pendingAdapter func() (captureadapter.Pending, bool)
}

var _ surveyv1connect.SurveyServiceHandler = (*SurveyServiceHandler)(nil)

// NewSurveyServiceHandler builds a handler over the given survey manager.
func NewSurveyServiceHandler(manager *survey.Manager) *SurveyServiceHandler {
	return &SurveyServiceHandler{manager: manager}
}

// CaptureCapability is what this host can measure, and why not when it cannot.
type CaptureCapability struct {
	Available bool
	Reason    string
	Remedy    string
}

// SetCaptureCapability records what the daemon learned about the radio.
//
// The daemon owns this rather than the API because only it knows why a backend
// failed to build and what a first scan reported — the difference between "this
// machine has no Wi-Fi", "the driver refused" and "the OS has not granted
// permission yet", each of which is a different sentence to an operator. Left
// unset, the handler falls back to what the store alone can say.
func (h *SurveyServiceHandler) SetCaptureCapability(c CaptureCapability) {
	h.captureMu.Lock()
	defer h.captureMu.Unlock()
	h.capability = &c
}

// SetLocationConsent sets how the location consent is read. Unset, the
// handler reports it as not applicable.
func (h *SurveyServiceHandler) SetLocationConsent(read func(context.Context) capture.Consent) {
	h.captureMu.Lock()
	defer h.captureMu.Unlock()
	h.consent = read
}

// SetPendingAdapter installs what reports the stored adapter choice waiting
// on the administrator's approval, for the readiness report.
func (h *SurveyServiceHandler) SetPendingAdapter(read func() (captureadapter.Pending, bool)) {
	h.captureMu.Lock()
	defer h.captureMu.Unlock()
	h.pendingAdapter = read
}

// ImportAirMapper imports an AirMapper (.amp) archive into a new stored
// survey.
func (h *SurveyServiceHandler) ImportAirMapper(
	_ context.Context,
	req *surveyv1.ImportAirMapperRequest,
) (*surveyv1.ImportAirMapperResponse, error) {
	name := req.GetName()
	if name == "" {
		return nil, surveyNameRequired
	}
	data := req.GetAmpData()
	if len(data) == 0 {
		return nil, apierr.Invalid("amp_data", "No file was uploaded.",
			"Choose an AirMapper .amp file, then import it.")
	}

	svy, err := h.manager.ImportAirMapper(name, data)
	if err != nil {
		return nil, orElse(err, importFailed("an AirMapper survey",
			"Choose an .amp file exported from NetAlly AirMapper, then import it again."))
	}

	return &surveyv1.ImportAirMapperResponse{
		Survey: h.surveySummary(svy),
	}, nil
}

// ImportAirMagnet imports an AirMagnet Survey (.svd) export into a new stored
// survey.
func (h *SurveyServiceHandler) ImportAirMagnet(
	_ context.Context,
	req *surveyv1.ImportAirMagnetRequest,
) (*surveyv1.ImportAirMagnetResponse, error) {
	name := req.GetName()
	if name == "" {
		return nil, surveyNameRequired
	}
	data := req.GetSvdData()
	if len(data) == 0 {
		return nil, apierr.Invalid("svd_data", "No file was uploaded.",
			"Choose an AirMagnet Survey .svd export, then import it.")
	}

	svy, err := h.manager.ImportAirMagnet(name, data)
	if err != nil {
		// Every parse failure here is a statement about the file the caller
		// sent — the wrong format, a planner simulation, a layout with no
		// position column — so it belongs to the request, and the message
		// carries the reason to the operator uploading it.
		return nil, orElse(err, importFailed("an AirMagnet survey",
			"Export the measured survey from AirMagnet Survey as an .svd file, then import it again."))
	}

	return &surveyv1.ImportAirMagnetResponse{
		Survey: h.surveySummary(svy),
	}, nil
}

// GetCaptureCapability says whether this host can take a measurement.
func (h *SurveyServiceHandler) GetCaptureCapability(
	ctx context.Context,
	_ *surveyv1.GetCaptureCapabilityRequest,
) (*surveyv1.GetCaptureCapabilityResponse, error) {
	c := h.captureCapability()
	h.captureMu.RLock()
	read := h.consent
	h.captureMu.RUnlock()
	consent := capture.ConsentNotApplicable
	if read != nil {
		consent = read(ctx)
	}
	return &surveyv1.GetCaptureCapabilityResponse{
		Available:       c.Available,
		Reason:          c.Reason,
		Remedy:          c.Remedy,
		LocationConsent: locationConsent(consent),
	}, nil
}

func locationConsent(c capture.Consent) string {
	switch c {
	case capture.ConsentGranted:
		return "granted"
	case capture.ConsentDenied:
		return "denied"
	case capture.ConsentNotDetermined:
		return "not_determined"
	case capture.ConsentUnknown:
		return "unknown"
	default:
		return ""
	}
}

// captureCapability returns what the daemon reported, or what the store alone
// can say when nothing has reported yet — a manager with no scanner cannot
// measure whatever the reason turns out to be, and saying so is better than
// claiming a capability that will fail at the first walk.
func (h *SurveyServiceHandler) captureCapability() CaptureCapability {
	h.captureMu.RLock()
	defer h.captureMu.RUnlock()
	if h.capability != nil {
		return *h.capability
	}
	if h.manager.HasScanner() {
		return CaptureCapability{Available: true}
	}
	return CaptureCapability{Reason: survey.ErrNoScanner.Error()}
}

// ListSurveys returns summaries of every stored survey.
func (h *SurveyServiceHandler) ListSurveys(
	_ context.Context,
	_ *surveyv1.ListSurveysRequest,
) (*surveyv1.ListSurveysResponse, error) {
	surveys := h.manager.ListSurveys()
	summaries := make([]*surveyv1.SurveySummary, 0, len(surveys))
	for _, svy := range surveys {
		summaries = append(summaries, h.surveySummary(svy))
	}

	return &surveyv1.ListSurveysResponse{Surveys: summaries}, nil
}

// GetSurvey returns a single stored survey by ID.
func (h *SurveyServiceHandler) GetSurvey(
	_ context.Context,
	req *surveyv1.GetSurveyRequest,
) (*surveyv1.GetSurveyResponse, error) {
	id := req.GetId()
	if id == "" {
		return nil, missing("id")
	}

	svy, err := h.manager.GetSurvey(id)
	if err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.GetSurveyResponse{Survey: h.surveySummary(svy)}, nil
}

// DeleteSurvey removes a stored survey.
func (h *SurveyServiceHandler) DeleteSurvey(
	_ context.Context,
	req *surveyv1.DeleteSurveyRequest,
) (*surveyv1.DeleteSurveyResponse, error) {
	id := req.GetId()
	if id == "" {
		return nil, missing("id")
	}

	if err := h.manager.DeleteSurvey(id); err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.DeleteSurveyResponse{}, nil
}

// GetHeatmap renders a measured-signal heatmap for the floor a request names,
// or the survey's active floor when it names none.
func (h *SurveyServiceHandler) GetHeatmap(
	_ context.Context,
	req *surveyv1.GetHeatmapRequest,
) (*surveyv1.GetHeatmapResponse, error) {
	config := survey.DefaultHeatmapConfig()
	// The domain owns the vocabulary, including the aliases and the fallback
	// for a metric it does not know. This used to test for "snr" and send
	// everything else to RSSI, so a client asking for a download layer was
	// handed a signal one labelled Mbps — the values looked plausible and were
	// in the wrong unit.
	config.Type = survey.ParseHeatmapType(req.GetMetric())
	// Zero is "the metric's default", resolved in the domain rather than here
	// so the heatmap and the dead-zone analysis cannot disagree about it.
	config.Threshold = req.GetThreshold()
	config.Band = req.GetBand()

	if req.Bssid != nil && !survey.SupportsPerAPView(config.Type) {
		return nil, apierr.Invalid("metric",
			fmt.Sprintf("The %s layer has no per-access-point reading.", config.Type),
			fmt.Sprintf("Pick the %s or %s layer to view one access point.", survey.HeatmapRSSI, survey.HeatmapSNR))
	}
	if err := oneSubject(req.GetSurveyId(), req.GetCombinedMapId()); err != nil {
		return nil, err
	}
	if id := req.GetCombinedMapId(); id != "" {
		return h.combinedHeatmap(id, config, req.GetBssid())
	}

	surveyID := req.GetSurveyId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil, toAPIError(err)
	}
	floor, err := floorOf(svy, req.GetFloorId())
	if err != nil {
		return nil, err
	}
	// The choices for the selector come from the whole floor, so the list does
	// not shrink to one entry once an AP is picked.
	heard := survey.APInventory(floor.Samples)

	if req.Bssid != nil {
		if floor, err = apView(floor, req.GetBssid()); err != nil {
			return nil, err
		}
	}

	result, err := survey.GenerateFloorHeatmap(floor, config)
	if err != nil {
		return nil, layerError(err)
	}

	return heatmapReply(result, heard), nil
}

func heatmapReply(result *survey.HeatmapResult, heard []survey.APSighting) *surveyv1.GetHeatmapResponse {
	reply := &surveyv1.GetHeatmapResponse{
		Png:          result.Image,
		Width:        int32(result.Width),
		Height:       int32(result.Height),
		Min:          result.Stats.Min,
		Max:          result.Stats.Max,
		SampleCount:  int32(result.SampleCount),
		Metric:       result.Type,
		Legend:       legendStops(result.Scale),
		Grid:         flattenGrid(result.Grid),
		GridCols:     int32Of(gridCols(result.Grid)),
		GridRows:     int32Of(len(result.Grid)),
		CellSize:     int32Of(result.CellSize),
		AccessPoints: heardAccessPoints(heard),
		Calibrations: apCalibrations(result.Calibrations),
	}
	if result.Unheard != nil {
		reply.UnheardColor = hexColor(*result.Unheard)
	}
	return reply
}

func hexColor(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func apCalibrations(in []survey.APCalibration) []*surveyv1.APCalibration {
	out := make([]*surveyv1.APCalibration, 0, len(in))
	for _, c := range in {
		out = append(out, &surveyv1.APCalibration{
			PlacementId:    c.PlacementID,
			Label:          c.Label,
			Bssid:          c.BSSID,
			Pairs:          int32Of(c.Pairs),
			Exponent:       c.Exponent,
			FittedExponent: c.FittedExponent,
			Clamped:        c.Clamped,
			MeanAbsErrorDb: c.MeanAbsErrorDB,
			Calibrated:     c.Calibrated,
			Fallback:       c.Fallback,
		})
	}
	return out
}

// apView narrows a floor to one access point's readings. A BSSID nobody heard
// is the caller's mistake, not a floor with no coverage from that AP.
func apView(floor *survey.Floor, bssid string) (*survey.Floor, error) {
	view, err := floor.ForBSSID(bssid)
	return view, toAPIError(err)
}

func heardAccessPoints(aps []survey.APSighting) []*surveyv1.HeardAccessPoint {
	out := make([]*surveyv1.HeardAccessPoint, 0, len(aps))
	for _, ap := range aps {
		out = append(out, &surveyv1.HeardAccessPoint{
			Bssid:   ap.BSSID,
			Ssid:    ap.SSID,
			Channel: int32Of(ap.Channel),
			Samples: int32Of(ap.Samples),
		})
	}
	return out
}

// flattenGrid lays the interpolated field out row-major for the wire.
// float32 rather than float64: these are dBm and dB to a fraction of a
// decibel, and halving the payload matters more than digits no radio measures.
func flattenGrid(grid [][]float64) []float32 {
	if len(grid) == 0 {
		return nil
	}

	flat := make([]float32, 0, len(grid)*len(grid[0]))
	for _, row := range grid {
		for _, value := range row {
			flat = append(flat, float32(value))
		}
	}
	return flat
}

// gridCols reports the row width of a grid whose rows are all the same length
// by construction (InterpolateGrid builds them from one cols count).
func gridCols(grid [][]float64) int {
	if len(grid) == 0 {
		return 0
	}
	return len(grid[0])
}

// legendStops maps the colour scale that painted the image onto the reply, so
// the legend a client draws and the gradient it labels are the same scale.
func legendStops(scale survey.ColorScale) []*surveyv1.LegendStop {
	stops := make([]*surveyv1.LegendStop, 0, len(scale.Stops))
	for _, stop := range scale.Stops {
		stops = append(stops, &surveyv1.LegendStop{
			Value: stop.Value,
			Color: hexColor(stop.Color),
		})
	}
	return stops
}

// coverageMetric resolves the requested layer, and refuses one the analysis
// has no rule for. The heatmap's own metric parser falls back to RSSI for
// anything it does not know, which is right for a picture — something has to
// be drawn — and wrong here: it would answer about signal strength under a
// heading that says otherwise, which is the defect this parameter closes.
func coverageMetric(name string) (survey.HeatmapType, error) {
	if name == "" {
		return survey.HeatmapRSSI, nil
	}
	metric := survey.HeatmapType(name)
	if !survey.SupportsCoverageAnalysis(metric) {
		return "", apierr.Invalid("metric",
			fmt.Sprintf("The %s layer has no dead-zone analysis.", name),
			fmt.Sprintf("Pick the %s or %s layer.", survey.HeatmapRSSI, survey.HeatmapSNR))
	}
	return metric, nil
}

// layerError maps a failure to draw or analyse one layer of a floor. A metric
// the walk never measured — SNR from a radio that reports no noise figure — is
// a true statement about the survey, which is what a precondition is for, and
// lets a client say so without reading the message (#607). A prediction on a
// floor with no scale or no placement is the same kind of statement, and so is
// a floor with neither a plan nor a walked point to draw.
func layerError(err error) error {
	return orElse(err, func(err error) *apierr.Error {
		return apierr.Wrap(err, apierr.Precondition,
			"This floor has nothing to draw for the selected layer.",
			"Upload a floor plan or walk some points on this floor, then retry.")
	})
}

// GetCoverage runs dead-zone detection over one floor's measured samples.
func (h *SurveyServiceHandler) GetCoverage(
	_ context.Context,
	req *surveyv1.GetCoverageRequest,
) (*surveyv1.GetCoverageResponse, error) {
	metric, err := coverageMetric(req.GetMetric())
	if err != nil {
		return nil, err
	}

	// Presence, not a zero check: the two metrics have unrelated defaults, so
	// there is no one number that means "unset" under both. A caller that
	// omits the threshold gets the metric's own.
	threshold := survey.DefaultThresholdFor(metric)
	if req.Threshold != nil {
		threshold = int(req.GetThreshold())
	}
	if err := oneSubject(req.GetSurveyId(), req.GetCombinedMapId()); err != nil {
		return nil, err
	}
	if id := req.GetCombinedMapId(); id != "" {
		return h.combinedCoverage(id, metric, threshold, req.GetBssid())
	}

	surveyID := req.GetSurveyId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil, toAPIError(err)
	}
	// Coverage is scored per floor, like the heatmap beside it: a whole-survey
	// score would answer a question about the building while the picture on
	// screen shows one storey.
	floor, err := floorOf(svy, req.GetFloorId())
	if err != nil {
		return nil, err
	}
	if req.Bssid != nil {
		if floor, err = apView(floor, req.GetBssid()); err != nil {
			return nil, err
		}
	}

	analysis, err := survey.DetectFloorDeadZones(svy.ID, floor, metric, threshold, nil)
	if err != nil {
		return nil, layerError(err)
	}

	return coverageReply(analysis), nil
}

func coverageReply(analysis *survey.DeadZoneAnalysis) *surveyv1.GetCoverageResponse {
	return &surveyv1.GetCoverageResponse{
		CoverageScore:   analysis.CoverageScore,
		DeadZoneCount:   int32(len(analysis.DeadZones)),
		Recommendations: coverageAdvice(analysis.Recommendations),
		Metric:          analysis.Metric,
		Threshold:       int32(analysis.Threshold),
	}
}

// coverageAdvice is recs without the report's English sentences.
func coverageAdvice(recs []survey.Recommendation) []*surveyv1.CoverageAdvice {
	advice := make([]*surveyv1.CoverageAdvice, 0, len(recs))
	for _, rec := range recs {
		entry := &surveyv1.CoverageAdvice{
			Finding: string(rec.Finding), Zones: int32(rec.Zones), UpTo: int32(rec.UpTo),
		}
		if rec.Above != nil {
			entry.Above = new(int32(*rec.Above))
		}
		advice = append(advice, entry)
	}
	return advice
}

// GenerateReport renders a PDF report for a survey or a combined map.
func (h *SurveyServiceHandler) GenerateReport(
	_ context.Context,
	req *surveyv1.GenerateReportRequest,
) (*surveyv1.GenerateReportResponse, error) {
	if err := oneSubject(req.GetSurveyId(), req.GetCombinedMapId()); err != nil {
		return nil, err
	}

	language, err := reporttext.Parse(req.GetLanguage())
	if err != nil {
		return nil, apierr.Invalid("language",
			"The request names no language a report can be written in.", "Pick en or es.")
	}
	options, err := reportOptions(req.GetOptions())
	if err != nil {
		return nil, err
	}
	options.Language = language

	var pdf []byte
	switch {
	case req.GetCombinedMapId() != "":
		pdf, err = h.manager.GenerateCombinedReport(req.GetCombinedMapId(), options)
	case req.GetSurveyId() != "":
		pdf, err = h.manager.GenerateReport(req.GetSurveyId(), options)
	default:
		return nil, missing("survey_id")
	}
	if err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.GenerateReportResponse{Pdf: pdf}, nil
}

// reportOptions maps the request's section choices onto the generator's.
//
// A request that sends no options gets the engine's defaults, which is what
// every report got before the options could cross the wire at all. Once a
// caller does send them, they are taken literally: proto3 cannot distinguish
// an unset bool from false, so a partially-filled options message would
// otherwise silently re-enable sections the operator turned off.
//
// The metric is refused, not defaulted, when the analysis has no rule for it,
// for the reason [coverageMetric] gives.
func reportOptions(opts *surveyv1.ReportOptions) (survey.ReportOptions, error) {
	if opts == nil {
		return survey.DefaultReportOptions(), nil
	}
	metric, err := coverageMetric(opts.GetMetric())
	if err != nil {
		return survey.ReportOptions{}, err
	}
	return survey.ReportOptions{
		IncludeHeatmaps:         opts.GetIncludeHeatmaps(),
		IncludeRawData:          opts.GetIncludeRawData(),
		IncludeRecommendations:  opts.GetIncludeRecommendations(),
		IncludeExecutiveSummary: opts.GetIncludeExecutiveSummary(),
		CompanyName:             opts.GetCompanyName(),
		Metric:                  metric,
		Threshold:               int(opts.GetThreshold()),
	}, nil
}

// toSurveySummary maps a core survey.Survey onto the proto SurveySummary.
func (h *SurveyServiceHandler) surveySummary(svy *survey.Survey) *surveyv1.SurveySummary {
	hasFloorPlan := false
	if floor := svy.GetActiveFloor(); floor != nil {
		hasFloorPlan = floor.FloorPlan != nil
	}

	return &surveyv1.SurveySummary{
		Id:         svy.ID,
		Name:       svy.Name,
		Status:     string(svy.Status),
		FloorCount: int32(len(svy.Floors)),
		// Measurements, not points: a failed attempt is stored and drawn
		// (ADR-0009) but counting it here would report a measurement nobody took.
		SampleCount:  int32(len(svy.GetAllMeasuredSamples())),
		HasFloorPlan: hasFloorPlan,
		Capture:      captureStatusOf(h.manager.CapturingAt(svy.ID)),

		ScanningAgain: h.manager.RescanningAt(svy.ID),

		IperfServer:     svy.IperfServer,
		TestDurationSec: int32Of(svy.TestDuration),
	}
}

// captureStatusOf narrows a survey's continuous capture for the wire. nil stays
// nil: a survey that never had a walk must not read as one stopped at (0,0).
func captureStatusOf(status *survey.CaptureStatus) *surveyv1.CaptureStatus {
	if status == nil {
		return nil
	}
	return &surveyv1.CaptureStatus{
		Running:      status.Running,
		X:            int32Of(status.X),
		Y:            int32Of(status.Y),
		LastError:    status.LastError,
		Interruption: status.Interruption,
	}
}

// surveyNameRequired is a survey created or imported without a name.
var surveyNameRequired = apierr.Invalid("name", "The survey needs a name.", "Enter a name, then retry.")
