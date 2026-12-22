// SPDX-License-Identifier: BUSL-1.1

package survey

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrStaleEdit is returned when what an operator edited is no longer what they
// saw when they began: another window saved first, and writing over it would
// undo that change without telling anyone.
var ErrStaleEdit = errors.New("changed since it was read")

// Revision identifies what UpdateFloor would replace. It is computed from
// those fields rather than kept as a counter or read from UpdatedAt: every
// reading of a walk moves UpdatedAt, and a floor renamed during a walk is not
// a conflict.
func (f *Floor) Revision() string { return revisionOf(f.Name, f.Level) }

// Revision identifies what UpdateAPPlacement would replace.
func (ap APLocation) Revision() string {
	return revisionOf(ap.X, ap.Y, ap.Label, ap.TxPowerDBm, ap.Band)
}

func revisionOf(fields ...any) string {
	// Plain strings, integers and finite numbers: they always encode.
	encoded, err := json.Marshal(fields)
	if err != nil {
		panic(fmt.Sprintf("survey: encode a revision: %v", err))
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:8])
}
