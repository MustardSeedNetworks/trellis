// SPDX-License-Identifier: BUSL-1.1

package wifi_test

import (
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

func stored(text string) *wifi.ProvenBands {
	proven := wifi.ProvenBands(text)
	return &proven
}

func TestOnlyKnownBandsAreProven(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		proven         *wifi.ProvenBands
		low, mid, high bool
	}{
		"not recorded":          {},
		"nothing proven":        {proven: stored("")},
		"one band":              {proven: stored("5 GHz"), mid: true},
		"three bands":           {proven: stored("2.4 GHz,5 GHz,6 GHz"), low: true, mid: true, high: true},
		"an unknown word":       {proven: stored("60 GHz")},
		"one beside known ones": {proven: stored("2.4 GHz,60 GHz,5 GHz")},
		"other spelling":        {proven: stored("2.4 GHz, 5 GHz")},
		"a scan of no band":     {proven: wifi.ProvenOn()},
		"a band nobody knows":   {proven: wifi.ProvenOn("Unknown", "5 GHz"), mid: true},
	} {
		if tc.proven.On("2.4 GHz") != tc.low || tc.proven.On("5 GHz") != tc.mid || tc.proven.On("6 GHz") != tc.high {
			t.Errorf("%s: 2.4 GHz %v, 5 GHz %v, 6 GHz %v; want %v, %v, %v", name,
				tc.proven.On("2.4 GHz"), tc.proven.On("5 GHz"), tc.proven.On("6 GHz"), tc.low, tc.mid, tc.high)
		}
		if tc.proven.On("60 GHz") || tc.proven.On("") {
			t.Errorf("%s proves a band that does not exist", name)
		}
	}
}

func TestScansAtOnePlaceProveTogether(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		first, second, want *wifi.ProvenBands
	}{
		"neither says anything":        {},
		"one says nothing is proven":   {second: stored(""), want: stored("")},
		"only the first proves":        {first: stored("5 GHz"), want: stored("5 GHz")},
		"each proves another band":     {first: stored("5 GHz"), second: stored("2.4 GHz"), want: stored("2.4 GHz,5 GHz")},
		"both prove the same":          {first: stored("5 GHz"), second: stored("5 GHz"), want: stored("5 GHz")},
		"an unknown word adds nothing": {first: stored("60 GHz"), second: stored("5 GHz"), want: stored("5 GHz")},
	} {
		got := tc.first.And(tc.second)
		if (got == nil) != (tc.want == nil) || got != nil && *got != *tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}
