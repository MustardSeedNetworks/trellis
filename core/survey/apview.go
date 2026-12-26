// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"fmt"
	"strings"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// ForBSSID is the floor as one access point covers it: every point that could
// hear bssid, holding only that AP's reading there, so the heatmap and the
// dead-zone analysis answer about this AP instead of the strongest one.
//
// A scan that heard other access points on this one's band but not this one is
// kept as unheard: it measured that the AP does not reach the place. A scan that
// heard nothing on the band says nothing about it, since its radio may not have
// listened there, and is left out. So are active and throughput points, which
// measured the connection, not one AP's signal. One scan can miss an AP, so a
// place counts as unheard only if no scan there heard it.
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
	for _, sp := range points {
		ps := getPassiveSampleFromPoint(sp)
		if ps == nil {
			continue
		}
		only := onlyBSSID(ps, bssid, bands)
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

// onlyBSSID is what one scan says about an access point, nil if nothing.
func onlyBSSID(ps *PassiveSample, bssid string, bands map[string]bool) *PassiveSample {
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

func isUnheard(sp *SamplePoint) bool {
	ps := getPassiveSampleFromPoint(sp)
	return ps != nil && ps.unheard != nil
}

// unheardPlaces are the points that measured, for a map of valueType, that
// nothing is received there. They have a place and no value.
func unheardPlaces(points []*SamplePoint, valueType string) []SampleValue {
	var places []SampleValue
	for _, sp := range points {
		if !isUnheard(sp) {
			continue
		}
		if valueType == string(HeatmapSNR) && !getPassiveSampleFromPoint(sp).unheard.noise {
			continue
		}
		places = append(places, SampleValue{Point: Point2D{X: float64(sp.X), Y: float64(sp.Y)}})
	}
	return places
}
