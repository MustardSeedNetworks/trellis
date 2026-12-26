// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// Approvals in a directory that users may write are refused, and the bundle records
// the refusal rather than leaving the field quietly empty.
func TestWriteSupportBundleRecordsUntrustedApprovals(t *testing.T) {
	src := testSources(t, "")
	src.dataDir = protectedDir(t)
	setDACL(t, src.dataDir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FW;;;BU)")

	path := filepath.Join(t.TempDir(), "bundle.tar.gz")
	if _, err := writeSupportBundle(t.Context(), path, src); err != nil {
		t.Fatalf("writeSupportBundle: %v", err)
	}
	_, members := readBundle(t, path)
	var config bundleConfig
	if err := json.Unmarshal([]byte(members[memberConfig]), &config); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(config.Errors["approvedAdapters"], "not trusted") {
		t.Errorf("errors[approvedAdapters] = %q, want the refusal", config.Errors["approvedAdapters"])
	}
}
