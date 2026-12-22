// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/iotest"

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

// TestARestoreThatFailsHalfwayPutsEverythingBack fails the swap itself: the
// credential store is already replaced when the certificates cannot be.
func TestARestoreThatFailsHalfwayPutsEverythingBack(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	source := t.TempDir()
	seedState(t, source)
	archive := backupOf(t, source)
	dataDir, before := newerState(t)

	certs := filepath.Join(dataDir, certDirName)
	t.Cleanup(func() { _ = os.Chmod(certs, 0o700) })
	// Everything is staged once the archive has been read to its end, and
	// nothing is swapped until then. One byte at a time, or the end would be
	// buffered before the certificates are staged.
	locked := false
	reader := io.MultiReader(iotest.OneByteReader(bytes.NewReader(archive)), readerFunc(func([]byte) (int, error) {
		locked = true
		return 0, endOfArchive(os.Chmod(certs, 0o500))
	}))

	_, err := restoreState(t.Context(), reader, dataDir, archiveLimits())
	if !locked {
		t.Fatal("the archive was not read to its end; the test proves nothing")
	}
	if err == nil || !strings.Contains(err.Error(), "move aside "+certDirName) {
		t.Fatalf("restore = %v, want the certificates' swap to fail", err)
	}
	if err = os.Chmod(certs, 0o700); err != nil {
		t.Fatal(err)
	}
	after := tree(t, dataDir)
	for name, body := range before {
		if after[name] != body {
			t.Errorf("%s was not put back", name)
		}
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

// endOfArchive ends the archive, or fails it when err is set.
func endOfArchive(err error) error {
	if err != nil {
		return err
	}
	return io.EOF
}
