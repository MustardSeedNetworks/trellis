// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"context"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const (
	// expectedDBm is the level from which an access point heard at the nearest
	// point is expected at this one too.
	expectedDBm = -70
	// maxRescans bounds how long an operator stands still for one point. In 40
	// scans from one spot, a 2.4 GHz access point above -60 dBm was missing from
	// 13 of 126, and from two in a row in 2 of 112.
	maxRescans = 2
	// rescanLimit bounds the scans for a missed access point together. Each may wait
	// for the system, and the service ends a reply after two minutes.
	rescanLimit = time.Minute
)

// RescanningAt reports whether a point of the survey is being scanned again.
func (m *Manager) RescanningAt(surveyID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rescanning[surveyID]
}

// setFlag sets or clears the survey in flags, which mu guards.
func (m *Manager) setFlag(flags map[string]bool, surveyID string, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if on {
		flags[surveyID] = true
	} else {
		delete(flags, surveyID)
	}
}

// rescan scans again, at most maxRescans times, while sweep misses an access point
// that is expected at (x, y): one scan can miss even a strong one, and a miss would
// be drawn as a place it does not reach. What only a later scan heard is added to
// sweep. A level it has stays, so the point holds readings and no averages. A scan
// that fails leaves the point with what was heard, and so does a system that answers
// only from memory or takes longer than rescanLimit. An answer that the radio repeats
// without saying so counts: the operator is standing still.
func (m *Manager) rescan(ctx context.Context, scanner Scanner, surveyID string, x, y int, sweep *wifi.Sweep) {
	missing := missingFrom(m.expectedAt(surveyID, x, y, sweep.Receiver), sweep.Networks)
	if len(missing) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, rescanLimit)
	defer cancel()
	m.setFlag(m.rescanning, surveyID, true)
	defer m.setFlag(m.rescanning, surveyID, false)
	last, repeated := airspace(sweep.Networks), false
	for range maxRescans {
		if repeated {
			// The radio gave its last answer again. Give it time for a scan.
			select {
			case <-ctx.Done():
				return
			case <-time.After(m.captureGap()):
			}
		}
		again, err := m.scanHere(ctx, scanner, surveyID)
		if err != nil || again.Receiver != sweep.Receiver {
			return
		}
		heard := airspace(again.Networks)
		last, repeated = heard, heard == last
		sweep.Proven = sweep.Proven.And(again.Proven)
		for _, network := range again.Networks {
			if len(missingFrom([]string{network.BSSID}, sweep.Networks)) > 0 {
				sweep.Networks = append(sweep.Networks, network)
			}
		}
		if len(missingFrom(missing, sweep.Networks)) == 0 {
			return
		}
	}
}

// expectedAt are the access points that the same adapter heard well at the stored
// point nearest to (x, y) on the active floor.
func (m *Manager) expectedAt(surveyID string, x, y int, receiver wifi.Receiver) []string {
	svy, err := m.GetSurvey(surveyID)
	if err != nil {
		return nil
	}
	floor := svy.GetActiveFloor()
	if floor == nil {
		return nil
	}
	var nearest *PassiveSample
	closest := math.Inf(1)
	for _, point := range floor.Samples {
		ps := getPassiveSampleFromPoint(point)
		if ps == nil || point.Interpolated || point.Receiver == nil || *point.Receiver != receiver {
			continue
		}
		// The latest of several at the same distance.
		if d := math.Hypot(float64(point.X-x), float64(point.Y-y)); d <= closest {
			nearest, closest = ps, d
		}
	}
	if nearest == nil {
		return nil
	}
	var expected []string
	for _, network := range nearest.Networks {
		if network.Signal < 0 && network.Signal >= expectedDBm {
			expected = append(expected, network.BSSID)
		}
	}
	return expected
}

// missingFrom are those of bssids that networks does not have.
func missingFrom(bssids []string, networks []wifi.ScannedNetwork) []string {
	return slices.DeleteFunc(slices.Clone(bssids), func(bssid string) bool {
		return slices.ContainsFunc(networks, func(n wifi.ScannedNetwork) bool { return strings.EqualFold(n.BSSID, bssid) })
	})
}
