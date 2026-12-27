// SPDX-License-Identifier: BUSL-1.1

package wifi

import (
	"slices"
	"strings"
)

// ProvenBands are the bands on which a finished scan is known to have listened,
// so that a network it did not hear there was not to be heard: "2.4 GHz,5 GHz".
// Empty means that nothing is proven. It is stored as it is, and text that this
// release does not know proves nothing.
type ProvenBands string

const bandSeparator = ","

// provableBands are the bands a scan can prove, in the order they are written.
func provableBands() []string { return []string{"2.4 GHz", "5 GHz", "6 GHz"} }

// ProvenOn is the proof of a scan that listened on bands.
func ProvenOn(bands ...string) *ProvenBands {
	known := slices.DeleteFunc(provableBands(), func(band string) bool { return !slices.Contains(bands, band) })
	proven := ProvenBands(strings.Join(known, bandSeparator))
	return &proven
}

// On reports whether band is proven. Nil, not recorded, proves nothing.
func (p *ProvenBands) On(band string) bool { return slices.Contains(p.bands(), band) }

// OnAny reports whether any band is proven.
func (p *ProvenBands) OnAny() bool { return len(p.bands()) > 0 }

// And is what two scans at one place prove together: nil only if neither says
// anything about it.
func (p *ProvenBands) And(other *ProvenBands) *ProvenBands {
	if p == nil && other == nil {
		return nil
	}
	return ProvenOn(append(p.bands(), other.bands()...)...)
}

func (p *ProvenBands) bands() []string {
	if p == nil || *p == "" {
		return nil
	}
	bands := strings.Split(string(*p), bandSeparator)
	if slices.ContainsFunc(bands, func(band string) bool { return !slices.Contains(provableBands(), band) }) {
		return nil
	}
	return bands
}
