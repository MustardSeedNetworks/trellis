// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// ForBSSID is the floor as one access point covers it: every point that could
// hear bssid, holding only that AP's reading there, so the heatmap and the
// dead-zone analysis answer about this AP instead of the strongest one.
//
// A scan that listened on this one's band and did not hear it is kept as unheard:
// it measured that the AP does not reach the place. What says that it listened is
// its proof, or, if none was recorded, another access point that it heard on the
// band. Any other scan says nothing about the AP and is left out. So are active
// and throughput points, which measured the connection, not one AP's signal. One
// scan can miss an AP, so a place counts as unheard only if no scan there heard it.
//
// The view is a copy; the floor and its samples are not modified.
func (f *Floor) ForBSSID(bssid string) (*Floor, error) {
	bands := bandsOf(f.Samples, bssid)
	if len(bands) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrBSSIDNotHeard, bssid)
	}
	view := *f
	view.Samples = apPoints(f.Samples, bssid, bands)
	return &view, nil
}

// bandsOf is the bands on which points heard bssid, empty if none did.
func bandsOf(points []*SamplePoint, bssid string) map[string]bool {
	bands := make(map[string]bool)
	for _, sp := range points {
		ps := getPassiveSampleFromPoint(sp)
		if ps == nil {
			continue
		}
		for _, net := range ps.Networks {
			if strings.EqualFold(net.BSSID, bssid) {
				bands[bandLabel(net.Frequency, net.Channel)] = true
			}
		}
	}
	return bands
}

// apPoints is points as [Floor.ForBSSID] describes them, for an access point
// on bands.
func apPoints(points []*SamplePoint, bssid string, bands map[string]bool) []*SamplePoint {
	type place struct{ x, y int }
	heardAt := make(map[place]bool)
	seen := make([]*SamplePoint, 0, len(points))
	noise := noiseMeters(points)
	for _, sp := range points {
		ps := getPassiveSampleFromPoint(sp)
		if ps == nil {
			continue
		}
		only := onlyBSSID(sp, ps, bssid, bands, noise)
		if only == nil {
			continue
		}
		if only.unheard == nil {
			heardAt[place{sp.X, sp.Y}] = true
		}
		point := *sp
		point.SampleData = only
		seen = append(seen, &point)
	}

	view := seen[:0]
	for _, sp := range seen {
		if !isUnheard(sp) || !heardAt[place{sp.X, sp.Y}] {
			view = append(view, sp)
		}
	}
	return view
}

// onlyBSSID is what the scan ps of the point sp says about an access point, nil if
// nothing.
func onlyBSSID(
	sp *SamplePoint, ps *PassiveSample, bssid string, bands map[string]bool, meters map[wifi.Receiver]bool,
) *PassiveSample {
	var heard *wifi.ScannedNetwork
	var listened, noise bool
	for _, net := range ps.Networks {
		if strings.EqualFold(net.BSSID, bssid) && (heard == nil || net.Signal > heard.Signal) {
			heard = net
		}
		if band := bandLabel(net.Frequency, net.Channel); band != bandUnknown && bands[band] {
			listened = true
			noise = noise || net.SNR > 0
		}
	}
	if heard == nil {
		if sp.Failed != nil { // entered by hand, which proves nothing
			return nil
		}
		if sp.Proven != nil {
			listened = false
			for band := range bands {
				listened = listened || sp.Proven.On(band)
			}
			noise = noise || measuresNoise(sp, meters)
		}
		if !listened {
			return nil
		}
		return &PassiveSample{unheard: &unheard{noise: noise}}
	}
	only := &PassiveSample{Networks: []*wifi.ScannedNetwork{heard}}
	only.CalculateAggregations()
	return only
}

// unheard marks a scan that worked and did not hear what a view is about.
type unheard struct {
	// noise is whether the scan measured noise. Only then does it belong to a
	// map of the signal-to-noise ratio.
	noise bool
}

// noiseMeters are the receivers that measured noise at one of points. Only their
// silence belongs to a map of the signal-to-noise ratio.
func noiseMeters(points []*SamplePoint) map[wifi.Receiver]bool {
	meters := map[wifi.Receiver]bool{}
	for _, sp := range points {
		if ps := getPassiveSampleFromPoint(sp); ps != nil && sp.Receiver != nil {
			if slices.ContainsFunc(ps.Networks, func(n *wifi.ScannedNetwork) bool { return n.SNR > 0 }) {
				meters[*sp.Receiver] = true
			}
		}
	}
	return meters
}

func measuresNoise(sp *SamplePoint, meters map[wifi.Receiver]bool) bool {
	return sp.Receiver != nil && meters[*sp.Receiver]
}

// isSilent reports whether a scan proved that no network is received at sp. It
// takes proof for 2.4 and 5 GHz: a radio that listens on one of them says nothing
// about the other, and few networks are on 6 GHz alone. A point with Failed holds
// what the operator says and no proof.
func isSilent(sp *SamplePoint) bool {
	ps := getPassiveSampleFromPoint(sp)
	return ps != nil && ps.unheard == nil && len(ps.Networks) == 0 && sp.Failed == nil &&
		sp.Proven.On("2.4 GHz") && sp.Proven.On("5 GHz")
}

// isUnproven reports whether a scan heard no network at sp and does not prove that
// none is received. Such a point is not counted.
func isUnproven(sp *SamplePoint) bool {
	ps := getPassiveSampleFromPoint(sp)
	return ps != nil && ps.unheard == nil && len(ps.Networks) == 0 && sp.Failed == nil && !isSilent(sp)
}

func isUnheard(sp *SamplePoint) bool {
	ps := getPassiveSampleFromPoint(sp)
	return ps != nil && ps.unheard != nil
}

// unheardPlaces are the points that measured, for a map of valueType, that
// nothing is received there. They have a place and no value.
func unheardPlaces(points []*SamplePoint, valueType string) []SampleValue {
	snr := valueType == string(HeatmapSNR)
	if !snr && valueType != string(HeatmapRSSI) && valueType != HeatmapAliasSignal {
		return nil
	}
	var places []SampleValue
	meters := noiseMeters(points)
	for _, sp := range points {
		noise := measuresNoise(sp, meters)
		switch {
		case isUnheard(sp):
			noise = getPassiveSampleFromPoint(sp).unheard.noise
		case !isSilent(sp):
			continue
		}
		if noise || !snr {
			places = append(places, placeOf(sp))
		}
	}
	return places
}

// measures reports whether points say anything of valueType: values, or proof that
// nothing is received. That one access point was not heard is not enough: then
// the points that heard it did not measure this.
func measures(points []*SamplePoint, values []SampleValue, valueType string) bool {
	return len(values) > 0 || slices.ContainsFunc(points, isSilent) && len(unheardPlaces(points, valueType)) > 0
}

func placeOf(sp *SamplePoint) SampleValue {
	return SampleValue{Point: Point2D{X: float64(sp.X), Y: float64(sp.Y)}}
}
