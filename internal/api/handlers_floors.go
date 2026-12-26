// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"encoding/base64"
	"fmt"
	"sort"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// ListFloors returns every floor of a survey, lowest level first.
func (h *SurveyServiceHandler) ListFloors(
	_ context.Context,
	req *surveyv1.ListFloorsRequest,
) (*surveyv1.ListFloorsResponse, error) {
	surveyID := req.GetSurveyId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}

	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil, toAPIError(err)
	}

	// The active floor is resolved once here rather than compared per floor:
	// an empty ActiveFloorID means the first floor is active, and asking each
	// floor whether its ID equals "" would mark none of them.
	active := svy.GetActiveFloor()

	floors := make([]*surveyv1.Floor, 0, len(svy.Floors))
	for _, floor := range svy.Floors {
		floors = append(floors, toFloor(floor, active))
	}
	// Storey order, which is what a picker lists and is not the order floors
	// were added in — an imported basement arrives after the ground floor.
	sort.SliceStable(floors, func(i, j int) bool {
		return floors[i].GetLevel() < floors[j].GetLevel()
	})

	return &surveyv1.ListFloorsResponse{Floors: floors}, nil
}

// GetFloor returns one floor of a survey by ID.
func (h *SurveyServiceHandler) GetFloor(
	_ context.Context,
	req *surveyv1.GetFloorRequest,
) (*surveyv1.GetFloorResponse, error) {
	surveyID, floorID := req.GetSurveyId(), req.GetFloorId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	if floorID == "" {
		return nil, missing("floor_id")
	}

	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil, toAPIError(err)
	}
	floor, err := h.manager.GetFloor(surveyID, floorID)
	if err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.GetFloorResponse{
		Floor: toFloor(floor, svy.GetActiveFloor()),
	}, nil
}

// CreateFloor adds a storey to a survey.
//
// The new floor is not made active: a survey is laid out floor by floor before
// it is walked, and switching the walk on every add would move it away from the
// floor being measured.
func (h *SurveyServiceHandler) CreateFloor(
	_ context.Context,
	req *surveyv1.CreateFloorRequest,
) (*surveyv1.CreateFloorResponse, error) {
	surveyID, name := req.GetSurveyId(), req.GetName()
	if surveyID == "" {
		return nil, missing("survey_id")
	}

	// AddFloor refuses a blank name itself, so there is one rule about what a
	// floor may be called rather than two that can drift apart.
	floor, err := h.manager.AddFloor(surveyID, name, int(req.GetLevel()))
	if err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.CreateFloorResponse{
		Floor: h.floorAfterChange(surveyID, floor.ID),
	}, nil
}

// SetActiveFloor moves the walk onto another floor of the same survey.
func (h *SurveyServiceHandler) SetActiveFloor(
	_ context.Context,
	req *surveyv1.SetActiveFloorRequest,
) (*surveyv1.SetActiveFloorResponse, error) {
	surveyID, floorID := req.GetSurveyId(), req.GetFloorId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	if floorID == "" {
		return nil, missing("floor_id")
	}

	if err := h.manager.SetActiveFloor(surveyID, floorID); err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.SetActiveFloorResponse{
		Floor: h.floorAfterChange(surveyID, floorID),
	}, nil
}

// UpdateFloor renames a floor and sets its storey number.
func (h *SurveyServiceHandler) UpdateFloor(
	_ context.Context,
	req *surveyv1.UpdateFloorRequest,
) (*surveyv1.UpdateFloorResponse, error) {
	surveyID, floorID := req.GetSurveyId(), req.GetFloorId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	if floorID == "" {
		return nil, missing("floor_id")
	}

	if req.GetRevision() == "" {
		return nil, missing("revision")
	}

	if err := h.manager.UpdateFloor(surveyID, floorID, req.GetRevision(),
		req.GetName(), int(req.GetLevel())); err != nil {
		return nil, toAPIError(err)
	}

	return &surveyv1.UpdateFloorResponse{
		Floor: h.floorAfterChange(surveyID, floorID),
	}, nil
}

// DeleteFloor removes a storey and the measurements walked on it.
//
// The reply is the survey's remaining floors rather than an acknowledgement:
// deleting the floor being walked moves the walk, so the caller cannot derive
// the new state from the request it sent.
func (h *SurveyServiceHandler) DeleteFloor(
	ctx context.Context,
	req *surveyv1.DeleteFloorRequest,
) (*surveyv1.DeleteFloorResponse, error) {
	surveyID, floorID := req.GetSurveyId(), req.GetFloorId()
	if surveyID == "" {
		return nil, missing("survey_id")
	}
	if floorID == "" {
		return nil, missing("floor_id")
	}

	if err := h.manager.DeleteFloor(surveyID, floorID); err != nil {
		return nil, toAPIError(err)
	}

	listed, err := h.ListFloors(ctx,
		&surveyv1.ListFloorsRequest{SurveyId: surveyID})
	if err != nil {
		return nil, err
	}
	return &surveyv1.DeleteFloorResponse{
		Floors: listed.GetFloors(),
	}, nil
}

// toFloor maps a domain floor onto the wire, marking it active by identity
// against the floor the survey collects onto.
func toFloor(floor *survey.Floor, active *survey.Floor) *surveyv1.Floor {
	out := &surveyv1.Floor{
		Id:    floor.ID,
		Name:  floor.Name,
		Level: int32Of(floor.Level),
		// Measurements, not points — see the survey summary (ADR-0009).
		SampleCount:  int32Of(len(floor.MeasuredSamples())),
		HasFloorPlan: floor.FloorPlan != nil,
		IsActive:     active != nil && active.ID == floor.ID,
		Revision:     floor.Revision(),
	}
	if floor.FloorPlan != nil {
		out.PlanWidth = int32Of(floor.FloorPlan.Width)
		out.PlanHeight = int32Of(floor.FloorPlan.Height)
		out.ScaleM = floor.FloorPlan.ScaleM
	}
	return out
}

// SetFloorPlan stores an image as a floor's plan.
func (h *SurveyServiceHandler) SetFloorPlan(
	_ context.Context,
	req *surveyv1.SetFloorPlanRequest,
) (*surveyv1.SetFloorPlanResponse, error) {
	svy, floor, err := h.floorFor(req.GetSurveyId(), req.GetFloorId())
	if err != nil {
		return nil, err
	}
	if err := h.manager.SetFloorPlan(svy.ID, floor.ID, req.GetImage()); err != nil {
		return nil, orElse(err, planRejected("The floor plan image was not accepted",
			"Choose a PNG or JPEG image within the size limit, then upload it again."))
	}
	return &surveyv1.SetFloorPlanResponse{
		Floor: h.floorAfterChange(svy.ID, floor.ID),
	}, nil
}

// CalibrateFloorPlan sets how many metres a pixel of the plan is.
func (h *SurveyServiceHandler) CalibrateFloorPlan(
	_ context.Context,
	req *surveyv1.CalibrateFloorPlanRequest,
) (*surveyv1.CalibrateFloorPlanResponse, error) {
	svy, floor, err := h.floorFor(req.GetSurveyId(), req.GetFloorId())
	if err != nil {
		return nil, err
	}
	if err := h.manager.CalibrateFloorPlan(svy.ID, floor.ID,
		survey.Position{X: int(req.GetX1()), Y: int(req.GetY1())},
		survey.Position{X: int(req.GetX2()), Y: int(req.GetY2())},
		req.GetMetres(),
	); err != nil {
		return nil, orElse(err, planRejected("The calibration was not accepted",
			"Mark two different points on the plan and enter the real distance between them in metres."))
	}
	return &surveyv1.CalibrateFloorPlanResponse{
		Floor: h.floorAfterChange(svy.ID, floor.ID),
	}, nil
}

// GetFloorPlanImage returns a floor's plan image, or nothing when it has none.
//
// An empty reply rather than an error: "this floor has no plan" is an ordinary
// answer, and a client asking so it can draw one has to be able to tell that
// from a failure.
func (h *SurveyServiceHandler) GetFloorPlanImage(
	_ context.Context,
	req *surveyv1.GetFloorPlanImageRequest,
) (*surveyv1.GetFloorPlanImageResponse, error) {
	_, floor, err := h.floorFor(req.GetSurveyId(), req.GetFloorId())
	if err != nil {
		return nil, err
	}
	if floor.FloorPlan == nil {
		return &surveyv1.GetFloorPlanImageResponse{}, nil
	}

	image, err := base64.StdEncoding.DecodeString(floor.FloorPlan.ImageData)
	if err != nil {
		return nil, i18n.Refuse(apierr.Internal, i18n.RefusedFloorPlanDamaged, nil).WithCause(err)
	}
	return &surveyv1.GetFloorPlanImageResponse{
		Image:  image,
		Width:  int32Of(floor.FloorPlan.Width),
		Height: int32Of(floor.FloorPlan.Height),
	}, nil
}

// floorFor resolves the survey and floor a request named, with an empty floor
// meaning the active one.
func (h *SurveyServiceHandler) floorFor(
	surveyID, floorID string,
) (*survey.Survey, *survey.Floor, error) {
	if surveyID == "" {
		return nil, nil, missing("survey_id")
	}
	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil, nil, toAPIError(err)
	}
	floor, err := floorOf(svy, floorID)
	if err != nil {
		return nil, nil, err
	}
	return svy, floor, nil
}

// floorAfterChange re-reads the floor so the reply describes what was stored
// rather than what was asked for.
func (h *SurveyServiceHandler) floorAfterChange(surveyID, floorID string) *surveyv1.Floor {
	svy, err := h.manager.GetSurvey(surveyID)
	if err != nil {
		return nil
	}
	return toFloor(svy.GetFloorByID(floorID), svy.GetActiveFloor())
}

// planRejected is a floor plan or calibration the engine refused for a reason
// about the input itself: not an image, too large, two identical points. The
// engine's reason is about what the operator supplied, so it is shown.
func planRejected(what, hint string) func(error) *apierr.Error {
	return func(err error) *apierr.Error {
		return apierr.Wrap(err, apierr.InvalidInput, what+": "+err.Error()+".", hint)
	}
}

// floorOf resolves the floor a request named, or the active floor when it
// named none. A named floor that does not exist is an error rather than a
// silent fall back to the active one, which would answer about a floor the
// caller did not ask for.
func floorOf(svy *survey.Survey, floorID string) (*survey.Floor, error) {
	if floorID == "" {
		floor := svy.GetActiveFloor()
		if floor == nil {
			return nil, toAPIError(survey.ErrNoActiveFloor)
		}
		return floor, nil
	}

	floor := svy.GetFloorByID(floorID)
	if floor == nil {
		return nil, toAPIError(fmt.Errorf("%w: %s", survey.ErrFloorNotFound, floorID))
	}
	return floor, nil
}
