// SPDX-License-Identifier: BUSL-1.1

//go:build windows

package apppaths

import (
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// The service and every CLI verb share one store under ProgramData, never a
// per-user folder: the installer sets no environment for the service.
func TestDataDirIsUnderProgramData(t *testing.T) {
	t.Parallel()

	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(programData, "Trellis", "data"); got != want {
		t.Fatalf("DataDir() = %q, want %q", got, want)
	}
}

func TestServiceLogFile(t *testing.T) {
	t.Parallel()

	got, err := serviceLogFile()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("Trellis", "logs", "trellisd.log")
	if !filepath.IsAbs(got) || !strings.HasSuffix(got, want) {
		t.Fatalf("serviceLogFile() = %q, want an absolute path ending in %q", got, want)
	}
}

// A test process is not started by the Service Control Manager, so it logs
// the way any console process does.
func TestUnderServiceIsFalseInATest(t *testing.T) {
	t.Parallel()

	if UnderService() {
		t.Fatal("UnderService() = true in a test process")
	}
}
