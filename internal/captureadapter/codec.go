// SPDX-License-Identifier: BUSL-1.1

package captureadapter

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/MustardSeedNetworks/foundation/pkg/ifpolicy"

	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

// Entry is one approval: an adapter and the mode it may be read in. Monitor
// covers scan, since it is the mode that asks more of the adapter.
type Entry struct {
	Name string
	Mode capture.Mode
}

// covers reports whether an approval of e lets Trellis use want.
func (e Entry) covers(want Entry) bool {
	return e.Name == want.Name && (e.Mode == want.Mode || e.Mode == capture.ModeMonitor)
}

// monitorSuffix marks a monitor approval in the file: `wlan1 monitor`.
const monitorSuffix = " " + string(capture.ModeMonitor)

// Codec is the approvals file's grammar: `NAME` approves scanning with the
// adapter, `NAME monitor` approves monitor mode on it. An adapter appears at
// most once.
type Codec struct{}

var _ ifpolicy.Codec[Entry] = Codec{}

// Parse reads `NAME` or `NAME monitor`. No adapter name Trellis lists has a
// space in it, so the one space is the separator.
func (Codec) Parse(text string) (Entry, error) {
	name, mode := text, capture.ModeScan
	if before, ok := strings.CutSuffix(text, monitorSuffix); ok {
		name, mode = before, capture.ModeMonitor
	}
	if strings.Contains(name, " ") {
		return Entry{}, fmt.Errorf("adapter entry %q: want NAME or NAME monitor", text)
	}
	if _, err := (ifpolicy.Names{}).Parse(name); err != nil {
		return Entry{}, err
	}
	return Entry{Name: name, Mode: mode}, nil
}

// Format is the entry's line.
func (Codec) Format(e Entry) string {
	if e.Mode == capture.ModeMonitor {
		return e.Name + monitorSuffix
	}
	return e.Name
}

// Interface is the adapter the entry approves.
func (Codec) Interface(e Entry) string { return e.Name }

// Validate rejects an adapter listed twice: two lines for one adapter would
// leave which mode it is approved for to the order they were read in.
func (Codec) Validate(entries []Entry) error {
	for i, e := range entries {
		if slices.ContainsFunc(entries[:i], func(o Entry) bool { return o.Name == e.Name }) {
			return fmt.Errorf("adapter %q is listed twice", e.Name)
		}
	}
	return nil
}

// Transition keeps one line per adapter: approving monitor mode replaces a
// scan approval, and approving scan where monitor is approved changes nothing.
func (Codec) Transition(existing []Entry, e Entry) ifpolicy.Approval[Entry] {
	for _, old := range existing {
		switch {
		case old.Name != e.Name:
		case old.covers(e):
			return ifpolicy.Approval[Entry]{Result: old}
		default:
			return ifpolicy.Approval[Entry]{Result: e, Replaced: []Entry{old}}
		}
	}
	return ifpolicy.Approval[Entry]{Result: e}
}

// ErrMode is a mode Trellis does not have.
var ErrMode = errors.New("capture mode must be scan or monitor")

// ParseMode reads a mode as the API sends it.
func ParseMode(s string) (capture.Mode, error) {
	switch mode := capture.Mode(s); mode {
	case capture.ModeScan, capture.ModeMonitor:
		return mode, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrMode, s)
	}
}
