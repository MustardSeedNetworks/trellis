// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"maps"
	"os/signal"
	"strings"
	"syscall"
	"testing"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// TestAFullDiskLeavesTheLiveStateAlone makes the writes fail for real, with a
// file-size limit in place of a full filesystem, which a test cannot make
// without root: write(2) stops partway with an error in both.
func TestAFullDiskLeavesTheLiveStateAlone(t *testing.T) {
	source := t.TempDir()
	seedState(t, source)
	manager, err := survey.NewManager(source, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err = manager.CreateSurvey("Tower", strings.Repeat("floor ", 1<<19), "", survey.TypePassive); err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err = manager.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	archive := backupOf(t, source)
	dataDir, before := newerState(t)

	var limit syscall.Rlimit
	if err = syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
		t.Fatal(err)
	}
	signal.Ignore(syscall.SIGXFSZ)
	defer signal.Reset(syscall.SIGXFSZ)
	// Room for the credential store and the TLS pair (and for the test
	// framework's own files), not for the database.
	full := limit
	full.Cur = 1 << 20
	if err = syscall.Setrlimit(syscall.RLIMIT_FSIZE, &full); err != nil {
		t.Fatal(err)
	}
	_, err = restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits())
	if resetErr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limit); resetErr != nil {
		t.Fatal(resetErr)
	}

	if err == nil || !strings.Contains(err.Error(), "surveys.db") {
		t.Fatalf("restore onto a full disk = %v, want the survey database's write to fail", err)
	}
	if after := tree(t, dataDir); !maps.Equal(after, before) {
		t.Errorf("a full disk changed the data directory: %q, was %q", names(after), names(before))
	}
}
