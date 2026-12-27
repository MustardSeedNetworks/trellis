// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// int32Of narrows a measurement for the wire.
//
// Every value it is used on is a physical radio quantity — dBm, a channel
// number, MHz, a count of BSSs at one point — that cannot approach int32 on any
// hardware. The bound is here because the compiler cannot know that, and a
// value that trips it means the sample is already corrupt, so saturating is
// closer to the truth than wrapping.
func int32Of(v int) int32 {
	switch {
	case v > math.MaxInt32:
		return math.MaxInt32
	case v < math.MinInt32:
		return math.MinInt32
	default:
		return int32(v)
	}
}

// CreateSurvey opens a new, empty survey to walk.
func (h *SurveyServiceHandler) CreateSurvey(
	_ context.Context,
	req *surveyv1.CreateSurveyRequest,
) (*surveyv1.CreateSurveyResponse, error) {
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, surveyNameRequired
	}

	// Passive is the only type this service can gather; see CreateSurveyRequest.
	var created *survey.Survey
	var err error
	if again := req.GetSameFloorAs(); again != nil {
		created, err = h.manager.CreateSurveyOfFloor(name, req.GetDescription(), req.GetInterface(),
			survey.TypePassive, again.GetSurveyId(), again.GetFloorId())
	} else {
		created, err = h.manager.CreateSurvey(name, req.GetDescription(), req.GetInterface(), survey.TypePassive)
	}
	if err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.CreateSurveyResponse{Survey: h.surveySummary(created)}, nil
}

// StartSurvey moves a survey into the state that accepts samples.
func (h *SurveyServiceHandler) StartSurvey(
	_ context.Context,
	req *surveyv1.StartSurveyRequest,
) (*surveyv1.StartSurveyResponse, error) {
	s, err := h.transition(req.GetId(), h.manager.StartSurvey)
	if err != nil {
		return nil, err
	}
	return &surveyv1.StartSurveyResponse{Survey: h.surveySummary(s)}, nil
}

// PauseSurvey stops a survey accepting samples without completing it.
func (h *SurveyServiceHandler) PauseSurvey(
	_ context.Context,
	req *surveyv1.PauseSurveyRequest,
) (*surveyv1.PauseSurveyResponse, error) {
	s, err := h.transition(req.GetId(), h.manager.PauseSurvey)
	if err != nil {
		return nil, err
	}
	return &surveyv1.PauseSurveyResponse{Survey: h.surveySummary(s)}, nil
}

// CompleteSurvey closes a survey to further samples.
func (h *SurveyServiceHandler) CompleteSurvey(
	_ context.Context,
	req *surveyv1.CompleteSurveyRequest,
) (*surveyv1.CompleteSurveyResponse, error) {
	s, err := h.transition(req.GetId(), h.manager.CompleteSurvey)
	if err != nil {
		return nil, err
	}
	return &surveyv1.CompleteSurveyResponse{Survey: h.surveySummary(s)}, nil
}

// CapturePoint scans the airspace and records it at a position on the survey's
// active floor.
func (h *SurveyServiceHandler) CapturePoint(
	ctx context.Context,
	req *surveyv1.CapturePointRequest,
) (*surveyv1.CapturePointResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	sample, err := h.manager.CapturePoint(ctx, id, int(req.GetX()), int(req.GetY()))
	if err != nil {
		return nil, orElse(err, radioFailed)
	}

	reply := &surveyv1.CapturePointResponse{
		Networks:       make([]*surveyv1.ScannedNetwork, len(sample.Networks)),
		UniqueSsids:    int32Of(sample.UniqueSSIDs),
		UniqueBssids:   int32Of(sample.UniqueBSSIDs),
		ApCount_2_4Ghz: int32Of(sample.APCount2_4),
		ApCount_5Ghz:   int32Of(sample.APCount5),
		ApCount_6Ghz:   int32Of(sample.APCount6),
		CoChannelAps:   int32Of(sample.CoChannelAPs),
		AdjChannelAps:  int32Of(sample.AdjChannelAPs),
	}
	for i, n := range sample.Networks {
		reply.Networks[i] = scannedNetworkOf(n)
	}
	return reply, nil
}

// Scan reads the airspace and stores nothing. The live analysis view polls it.
func (h *SurveyServiceHandler) Scan(
	ctx context.Context,
	_ *surveyv1.ScanRequest,
) (*surveyv1.ScanResponse, error) {
	sweep, err := h.manager.Scan(ctx)
	if err != nil {
		return nil, orElse(err, radioFailed)
	}

	reply := &surveyv1.ScanResponse{
		Networks:  make([]*surveyv1.ScannedNetwork, len(sweep.Networks)),
		ScannedAt: timestamppb.New(time.Now().UTC()),
	}
	for i := range sweep.Networks {
		reply.Networks[i] = scannedNetworkOf(&sweep.Networks[i])
	}
	return reply, nil
}

// StartContinuousCapture begins, or moves, a survey's walking capture.
func (h *SurveyServiceHandler) StartContinuousCapture(
	_ context.Context,
	req *surveyv1.StartContinuousCaptureRequest,
) (*surveyv1.StartContinuousCaptureResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	if err := h.manager.StartContinuousCapture(id, int(req.GetX()), int(req.GetY())); err != nil {
		return nil, toAPIError(err)
	}
	return &surveyv1.StartContinuousCaptureResponse{
		Capture: captureStatusOf(h.manager.CapturingAt(id)),
	}, nil
}

// StopContinuousCapture ends a survey's walking capture. Stopping one that is
// not running is not an error: pause, complete and delete all stop the capture
// without knowing whether there was one.
func (h *SurveyServiceHandler) StopContinuousCapture(
	_ context.Context,
	req *surveyv1.StopContinuousCaptureRequest,
) (*surveyv1.StopContinuousCaptureResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	h.manager.StopContinuousCapture(id)
	return &surveyv1.StopContinuousCaptureResponse{}, nil
}

// MeasureThroughput runs an active measurement at a position and stores it.
func (h *SurveyServiceHandler) MeasureThroughput(
	ctx context.Context,
	req *surveyv1.MeasureThroughputRequest,
) (*surveyv1.MeasureThroughputResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	sample, err := h.manager.MeasureThroughput(ctx, id, int(req.GetX()), int(req.GetY()))
	if err != nil {
		return nil, throughputError(err)
	}
	return &surveyv1.MeasureThroughputResponse{
		Reading: &surveyv1.ThroughputReading{
			DownloadMbps: sample.DownloadMbps,
			UploadMbps:   sample.UploadMbps,
			Ssid:         sample.SSID,
			Bssid:        sample.BSSID,
			SignalDbm:    int32Of(sample.RSSI),
		},
	}, nil
}

// SetThroughputTarget names the server a survey's active measurements run
// against.
func (h *SurveyServiceHandler) SetThroughputTarget(
	_ context.Context,
	req *surveyv1.SetThroughputTargetRequest,
) (*surveyv1.SetThroughputTargetResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	var duration *int
	if req.DurationSec != nil {
		duration = new(int(req.GetDurationSec()))
	}
	if err := h.manager.SetThroughputTarget(id, strings.TrimSpace(req.GetServer()), duration); err != nil {
		return nil, toAPIError(err)
	}
	s, err := h.manager.GetSurvey(id)
	if err != nil {
		return nil, toAPIError(err)
	}
	return &surveyv1.SetThroughputTargetResponse{
		Survey: h.surveySummary(s),
	}, nil
}

// transition applies a state change by ID and returns the survey as it stands
// afterwards, so a caller sees the new status without a second round trip.
func (h *SurveyServiceHandler) transition(
	id string,
	apply func(string) error,
) (*survey.Survey, error) {
	if id == "" {
		return nil, missing("id")
	}
	if err := apply(id); err != nil {
		// A refused transition (already in progress) is the caller asking for
		// something the survey's state does not allow; a failure to store the
		// new state is the daemon's, and the classifier names a disk the
		// operator can fix.
		return nil, toAPIError(err)
	}
	s, err := h.manager.GetSurvey(id)
	return s, toAPIError(err)
}

// throughputError is an iperf3 run that failed. A condition the engine names
// keeps its own sentence; a network failure the classifier recognises is the
// server not answering; anything else did not complete for a reason the log
// holds. The attempt is stored as a failed point either way.
func throughputError(err error) error {
	mapped := toAPIError(err)
	if _, ok := apierr.As(mapped); ok {
		return mapped
	}
	if cause := classify.Cause(err); cause != nil && cause.Code == apierr.Unreachable {
		return i18n.Refuse(apierr.Unreachable, i18n.RefusedIperf3ServerUnreachable, nil).WithCause(err)
	}
	return i18n.Refuse(apierr.Unreachable, i18n.RefusedThroughputTestFailed, nil).WithCause(err)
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
		LastError:    failureReasonOf(status.LastError),
		Interruption: failureReasonOf(status.Interruption),
		NotStored:    status.NotStored,
	}
}

func failureReasonOf(reason survey.Reason) *surveyv1.FailureReason {
	if reason.Code == "" {
		return nil
	}
	return &surveyv1.FailureReason{Code: reason.Code, Values: reason.Values}
}

// scannedNetworkOf mirrors core/wifi.ScannedNetwork onto the wire type.
func scannedNetworkOf(n *wifi.ScannedNetwork) *surveyv1.ScannedNetwork {
	return &surveyv1.ScannedNetwork{
		Ssid:            n.SSID,
		Bssid:           n.BSSID,
		SignalDbm:       int32Of(n.Signal),
		Channel:         int32Of(n.Channel),
		FrequencyMhz:    int32Of(n.Frequency),
		Security:        n.Security,
		ChannelWidthMhz: int32Of(n.ChannelWidth),
		// Left nil when the driver measured no floor, which core carries as 0.
		NoiseFloorDbm: measuredDBOf(n.NoiseFloor),
		SnrDb:         measuredDBOf(n.SNR),
		HtMode:        n.HTMode,
		IsDfs:         n.IsDFS,
		Associated:    n.Associated,
		// Left nil when the AP advertised no BSS Load element: 0% is a real
		// reading for an idle channel, so a client has to be able to tell the
		// two apart.
		ChannelUtilizationPercent: utilizationOf(n.ChannelUtilization),
	}
}

// measuredDBOf narrows a noise floor or SNR for the wire. Core carries an
// unmeasured one as 0, a value no receiver hearing a real signal reports.
func measuredDBOf(db int) *int32 {
	if db == 0 {
		return nil
	}
	return proto.Int32(int32Of(db))
}

// utilizationOf narrows an optional utilisation reading for the wire.
func utilizationOf(percent *int) *int32 {
	if percent == nil {
		return nil
	}
	narrowed := int32Of(*percent)
	return &narrowed
}

// withThroughput fills in what an active measurement found.
//
// The rate is set and the signal is set separately: a reading taken on a host
// that reports no association (Windows, #294) has a real rate and no AP behind
// it, and blanking the rate over a missing label would lose the measurement.
func withThroughput(
	out *surveyv1.SurveySample,
	sample *survey.ThroughputSample,
) *surveyv1.SurveySample {
	download := sample.DownloadMbps
	out.DownloadMbps = &download
	out.NetworkCount = 0
	if sample.BSSID != "" {
		strongest := int32Of(sample.RSSI)
		out.StrongestDbm = &strongest
	}
	return out
}

// ListSamples returns the points stored on a survey's active floor, in
// capture order.
func (h *SurveyServiceHandler) ListSamples(
	_ context.Context,
	req *surveyv1.ListSamplesRequest,
) (*surveyv1.ListSamplesResponse, error) {
	id := req.GetSurveyId()
	if id == "" {
		return nil, missing("survey_id")
	}

	svy, err := h.manager.GetSurvey(id)
	if err != nil {
		return nil, toAPIError(err)
	}

	reply := &surveyv1.ListSamplesResponse{}
	floor := svy.GetActiveFloor()
	if floor == nil {
		return reply, nil
	}

	reply.Samples = make([]*surveyv1.SurveySample, 0, len(floor.Samples))
	for _, sp := range floor.Samples {
		reply.Samples = append(reply.Samples, surveySampleOf(sp))
	}
	return reply, nil
}

// surveySampleOf reduces a stored point to its drawable facts.
//
// The strongest signal is found by scanning rather than read from Networks[0]:
// a passive sample is sorted strongest-first when it is captured, but a point
// loaded from the store has been through JSON, and the wire type should not
// depend on that ordering having survived.
func surveySampleOf(sp *survey.SamplePoint) *surveyv1.SurveySample {
	out := &surveyv1.SurveySample{
		X:            int32Of(sp.X),
		Y:            int32Of(sp.Y),
		Interpolated: sp.Interpolated,
	}
	if !sp.Timestamp.IsZero() {
		out.CapturedAt = timestamppb.New(sp.Timestamp)
	}

	// A failed attempt is returned before any payload is read, because there
	// is none: the point carries a reason and no reading, and every value on
	// the wire stays absent so a client cannot read a zero as coverage.
	if sp.Failed != nil {
		out.Failure = sp.Failed.Reason
		return out
	}

	var passive *survey.PassiveSample
	switch data := sp.SampleData.(type) {
	case *survey.PassiveSample:
		passive = data
	case survey.PassiveSample:
		passive = &data
	case *survey.ThroughputSample:
		return withThroughput(out, data)
	case survey.ThroughputSample:
		return withThroughput(out, &data)
	default:
		return out
	}

	out.NetworkCount = int32Of(len(passive.Networks))
	for i, n := range passive.Networks {
		if i == 0 || n.Signal > int(out.GetStrongestDbm()) {
			out.StrongestDbm = proto.Int32(int32Of(n.Signal))
		}
	}
	return out
}
