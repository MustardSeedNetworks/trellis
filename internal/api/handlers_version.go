// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"encoding/json"
	"net/http"

	"github.com/MustardSeedNetworks/trellis/internal/version"
)

// BuildVersionHandler serves GET /__version with build metadata for
// deployment validation, matching the /__version contract shared across
// seed, stem, and niac, plus tlsFingerprint: the SHA-256 of the certificate the
// daemon serves, which `trellisd install-ca` prints for comparison. No auth: it
// is a deployment introspection surface, not a data endpoint. Any method other
// than GET or HEAD is refused with 405.
func BuildVersionHandler(tlsFingerprint string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		info := version.Info()
		info["tlsFingerprint"] = tlsFingerprint
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(info)
	}
}
