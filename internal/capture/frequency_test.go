// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/dot11"
)

// Every channel the scanner can report must survive a round trip through
// foundation's frequency decode, or a Linux or Windows sample would land on a
// different channel than the same BSS observed from macOS.
func TestFrequencyChannelRoundTrip(t *testing.T) {
	t.Parallel()

	bands := map[int]struct {
		band     dot11.Band
		channels []int
	}{
		band24GHz: {dot11.Band24GHz, []int{1, 6, 11, 14}},
		band5GHz:  {dot11.Band5GHz, []int{36, 44, 52, 100, 149, 165}},
		band6GHz:  {dot11.Band6GHz, []int{1, 37, 101, 233}},
	}

	for bandGHz, plan := range bands {
		for _, want := range plan.channels {
			freq := channelToFrequency(want, bandGHz)
			gotBand, got := dot11.BandAndChannel(freq)
			if got != want || gotBand != plan.band {
				t.Errorf("channel %d band %d -> %d MHz -> (%v, %d), want (%v, %d)",
					want, bandGHz, freq, gotBand, got, plan.band, want)
			}
		}
	}
}
