// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/apierr/classify"

	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// osCause is an error of the operating system in a text of ours that names what a
// person using Trellis can do about it, or nil when there is none and the caller's
// own text says more.
func osCause(err error) *apierr.Error {
	cause := classify.Cause(err)
	if cause == nil || cause.Text == nil {
		return cause
	}
	why, values, ok := osRefusal(*cause.Text)
	if !ok {
		return nil
	}
	return i18n.Refuse(cause.Code, why, values).WithCause(err)
}

// osRefusal words the causes roots tells apart. A cause that it has no text for
// is named, with the reason, in osCausesLeftOut of the test.
func osRefusal(cause apierr.Text) (i18n.Refusal, apierr.Values, bool) {
	path, _ := cause.Values["path"].(string)
	switch cause.Code {
	case classify.TextReadOnly:
		if path == "" {
			return i18n.RefusedOSReadOnlyUnnamed, nil, true
		}
		return i18n.RefusedOSReadOnly, apierr.Values{"path": path}, true
	case classify.TextAccessDenied:
		command := `ls -ld "` + path + `"`
		if cause.Values["os"] == "windows" {
			command = `icacls "` + path + `"`
		}
		return i18n.RefusedOSAccessDenied, apierr.Values{"path": path, "command": command}, true
	case classify.TextNotFound:
		return i18n.RefusedOSNotFound, apierr.Values{"path": path}, true
	case classify.TextInterfaceMissing: // unplugged during a scan
		return i18n.RefusedAdapterMissing, nil, true
	case classify.TextAddressNotAssigned: // iperf3 sends from the adapter's address
		return i18n.RefusedNoAddress, nil, true
	default:
		return "", nil, false
	}
}
