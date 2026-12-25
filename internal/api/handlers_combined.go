// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	surveyv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1"
)

// Why a walk does not fit on a map, as LeftOutWalk names it.
const (
	mismatchPlan  = "plan"
	mismatchScale = "scale"
)

// ListWalksOnPlan returns the walks that share a floor's plan image.
func (h *SurveyServiceHandler) ListWalksOnPlan(
	_ context.Context,
	req *surveyv1.ListWalksOnPlanRequest,
) (*surveyv1.ListWalksOnPlanResponse, error) {
	if req.GetSurveyId() == "" {
		return nil, missing("survey_id")
	}
	svy, err := h.manager.GetSurvey(req.GetSurveyId())
	if err != nil {
		return nil, toAPIError(err)
	}
	given, err := floorOf(svy, req.GetFloorId())
	if err != nil {
		return nil, err
	}
	walks, err := h.manager.WalksOnPlan(svy.ID, given.ID)
	if err != nil {
		return nil, toAPIError(err)
	}
	reply := &surveyv1.ListWalksOnPlanResponse{}
	for _, walk := range walks {
		reply.Walks = append(reply.Walks, &surveyv1.WalkOnPlan{
			Walk:      surveyWalk(walk),
			SameScale: walk.Floor.FloorPlan.ScaleM == given.FloorPlan.ScaleM,
		})
	}
	return reply, nil
}

// ListCombinedMaps returns every combined map.
func (h *SurveyServiceHandler) ListCombinedMaps(
	context.Context, *surveyv1.ListCombinedMapsRequest,
) (*surveyv1.ListCombinedMapsResponse, error) {
	maps, err := h.manager.CombinedMaps()
	if err != nil {
		return nil, toAPIError(err)
	}
	reply := &surveyv1.ListCombinedMapsResponse{}
	for _, c := range maps {
		reply.Maps = append(reply.Maps, h.combinedMap(c))
	}
	return reply, nil
}

// CreateCombinedMap stores a choice of walks as one map.
func (h *SurveyServiceHandler) CreateCombinedMap(
	_ context.Context,
	req *surveyv1.CreateCombinedMapRequest,
) (*surveyv1.CreateCombinedMapResponse, error) {
	walks, err := chosenWalks(req.GetWalks(), req.GetMainFloorId())
	if err != nil {
		return nil, err
	}
	created, err := h.manager.CreateCombinedMap(req.GetName(), walks)
	if err != nil {
		return nil, combineError(err)
	}
	return &surveyv1.CreateCombinedMapResponse{Map: h.combinedMap(created)}, nil
}

// UpdateCombinedMap replaces a map's name and its walks.
func (h *SurveyServiceHandler) UpdateCombinedMap(
	_ context.Context,
	req *surveyv1.UpdateCombinedMapRequest,
) (*surveyv1.UpdateCombinedMapResponse, error) {
	if req.GetId() == "" {
		return nil, missing("id")
	}
	if req.GetRevision() == "" {
		return nil, missing("revision")
	}
	walks, err := chosenWalks(req.GetWalks(), req.GetMainFloorId())
	if err != nil {
		return nil, err
	}
	updated, err := h.manager.UpdateCombinedMap(req.GetId(), req.GetRevision(), req.GetName(), walks)
	if err != nil {
		return nil, combineError(err)
	}
	return &surveyv1.UpdateCombinedMapResponse{Map: h.combinedMap(updated)}, nil
}

// DeleteCombinedMap removes a map and leaves its walks.
func (h *SurveyServiceHandler) DeleteCombinedMap(
	_ context.Context,
	req *surveyv1.DeleteCombinedMapRequest,
) (*surveyv1.DeleteCombinedMapResponse, error) {
	if req.GetId() == "" {
		return nil, missing("id")
	}
	if err := h.manager.DeleteCombinedMap(req.GetId()); err != nil {
		return nil, toAPIError(err)
	}
	return &surveyv1.DeleteCombinedMapResponse{}, nil
}

// oneSubject refuses a request that names both a survey and a combined map:
// answering about one of them would hide that the other was asked for.
func oneSubject(surveyID, combinedMapID string) error {
	if surveyID == "" || combinedMapID == "" {
		return nil
	}
	return apierr.Invalid("combined_map_id",
		"The request names both a survey and a combined map.",
		"Name one of them.")
}

// combinedHeatmap draws one layer of a combined map.
func (h *SurveyServiceHandler) combinedHeatmap(
	id string, config survey.HeatmapConfig, bssid string,
) (*surveyv1.GetHeatmapResponse, error) {
	combined, leftOut, err := h.manager.OpenCombinedMap(id)
	if err != nil {
		return nil, toAPIError(err)
	}
	result, err := combined.Heatmap(config, bssid)
	if err != nil {
		return nil, layerError(err)
	}

	parts := &surveyv1.CombinedMapParts{}
	for i, readings := range combined.Adapters {
		parts.Adapters = append(parts.Adapters, combinedAdapter(combined, i, readings))
	}
	for _, row := range result.Owner {
		for _, own := range row {
			parts.Owner = append(parts.Owner, int32Of(own))
		}
	}
	for _, out := range leftOut {
		mismatch := mismatchPlan
		if errors.Is(out.Reason, survey.ErrDifferentScales) {
			mismatch = mismatchScale
		}
		parts.LeftOut = append(parts.LeftOut, &surveyv1.LeftOutWalk{Walk: surveyWalk(out.Walk), Mismatch: mismatch})
	}
	reply := heatmapReply(result, survey.APInventory(combined.Points()))
	reply.Combined = parts
	return reply, nil
}

// combinedCoverage judges the coverage of a combined map.
func (h *SurveyServiceHandler) combinedCoverage(
	id string, metric survey.HeatmapType, threshold int, bssid string,
) (*surveyv1.GetCoverageResponse, error) {
	combined, _, err := h.manager.OpenCombinedMap(id)
	if err != nil {
		return nil, toAPIError(err)
	}
	analysis, err := combined.DetectDeadZones(id, metric, threshold, bssid)
	if err != nil {
		return nil, layerError(err)
	}
	return coverageReply(analysis), nil
}

// combinedAdapter leaves out the hardware address: it identifies the operator's
// device, and the client only needs to know whether there is one.
func combinedAdapter(c *survey.CombinedFloor, i int, readings *survey.AdapterReadings) *surveyv1.CombinedMapAdapter {
	entry := &surveyv1.CombinedMapAdapter{
		FloorIds: readings.Walks,
		Readings: int32Of(len(readings.Points)),
	}
	if r := readings.Receiver; r != nil {
		entry.Adapter = &surveyv1.SurveyAdapter{Name: r.Name, Model: r.Model, Mode: r.Mode}
		entry.UnitKnown = r.HardwareAddr != ""
	}
	for _, version := range readings.Versions() {
		entry.Versions = append(entry.Versions, &surveyv1.AdapterVersion{
			Driver: version.Driver, DriverVersion: version.Version, Firmware: version.Firmware,
		})
	}
	if i > 0 {
		difference := c.Difference(i)
		entry.CommonPlaces = int32Of(difference.Places)
		if difference.Known {
			entry.MedianDifferenceDb = &difference.MedianDB
		}
	}
	return entry
}

// combinedMap names the walks of a stored map. One deleted since the map was
// read is left out, as it is from the map itself.
func (h *SurveyServiceHandler) combinedMap(c *survey.CombinedMap) *surveyv1.CombinedMap {
	entry := &surveyv1.CombinedMap{
		Id:        c.ID,
		Name:      c.Name,
		CreatedAt: timestamppb.New(c.CreatedAt),
		UpdatedAt: timestamppb.New(c.UpdatedAt),
		Revision:  c.Revision(),
	}
	for _, chosen := range c.Walks {
		svy, err := h.manager.GetSurvey(chosen.SurveyID)
		if err != nil {
			continue
		}
		floor := svy.GetFloorByID(chosen.FloorID)
		if floor == nil {
			continue
		}
		entry.Walks = append(entry.Walks, surveyWalk(survey.Walk{SurveyID: svy.ID, Name: svy.Name, Floor: floor}))
		if chosen.Main {
			entry.MainFloorId = chosen.FloorID
		}
	}
	return entry
}

func surveyWalk(walk survey.Walk) *surveyv1.SurveyWalk {
	points := walk.Floor.MeasuredSamples()
	entry := &surveyv1.SurveyWalk{
		SurveyId:   walk.SurveyID,
		FloorId:    walk.Floor.ID,
		SurveyName: walk.Name,
		FloorName:  walk.Floor.Name,
		Readings:   int32Of(len(points)),
	}
	type adapter struct{ name, model, mode string }
	seen := make(map[adapter]bool)
	var last time.Time
	for _, point := range points {
		if point.Timestamp.After(last) {
			last = point.Timestamp
		}
		if point.Receiver == nil {
			continue
		}
		a := adapter{point.Receiver.Name, point.Receiver.Model, point.Receiver.Mode}
		if !seen[a] {
			seen[a] = true
			entry.Adapters = append(entry.Adapters, &surveyv1.SurveyAdapter{Name: a.name, Model: a.model, Mode: a.mode})
		}
	}
	if !last.IsZero() {
		entry.WalkedAt = timestamppb.New(last)
	}
	return entry
}

func chosenWalks(chosen []*surveyv1.WalkChoice, mainFloorID string) ([]survey.CombinedWalk, error) {
	walks := make([]survey.CombinedWalk, 0, len(chosen))
	found := mainFloorID == ""
	for _, walk := range chosen {
		isMain := walk.GetFloorId() == mainFloorID
		found = found || isMain
		walks = append(walks, survey.CombinedWalk{SurveyID: walk.GetSurveyId(), FloorID: walk.GetFloorId(), Main: isMain})
	}
	if !found {
		return nil, apierr.Invalid("main_floor_id",
			"The main walk is not one of the walks on the map.",
			"Add it to the map, or pick another main walk.")
	}
	return walks, nil
}

// combineError is toAPIError for saving a combined map, where the operator needs
// to know which of the walks it is about.
func combineError(err error) error {
	if mismatch, ok := errors.AsType[*survey.PlanMismatchError](err); ok {
		if errors.Is(err, survey.ErrDifferentScales) {
			return apierr.Wrap(err, apierr.Precondition,
				fmt.Sprintf("“%s” and “%s” give the same floor plan a different scale.", mismatch.First, mismatch.Second),
				"Correct the scale of one of the floors, or leave one of the walks out.")
		}
		return apierr.Wrap(err, apierr.Precondition,
			fmt.Sprintf("“%s” and “%s” are not on the same floor plan.", mismatch.First, mismatch.Second),
			"Leave one of the walks out.")
	}
	if empty, ok := errors.AsType[*survey.EmptyWalkError](err); ok {
		return apierr.Wrap(err, apierr.Precondition,
			fmt.Sprintf("“%s” has no readings.", empty.Name),
			"Walk the floor first, or leave this walk out.")
	}
	return toAPIError(err)
}
