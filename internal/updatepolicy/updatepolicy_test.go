// SPDX-License-Identifier: BUSL-1.1

package updatepolicy_test

import (
	"os"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

func TestProductIsValid(t *testing.T) {
	t.Parallel()
	if err := updatepolicy.Product().Validate(); err != nil {
		t.Fatal(err)
	}
}

// StartTrigger runs the task by name, so the installer must register that
// same name.
func TestInstallerRegistersTheUpdateTask(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../deploy/windows/install.ps1")
	if err != nil {
		t.Fatal(err)
	}
	if want := `$UpdateTask = "` + updatepolicy.WindowsUpdateTask + `"`; !strings.Contains(string(raw), want) {
		t.Fatalf("install.ps1 does not register %q", want)
	}
}

func TestInstallSupported(t *testing.T) {
	t.Parallel()
	for goos, want := range map[string]bool{"linux": true, "windows": true, "darwin": false} {
		if got := updatepolicy.InstallSupported(goos); got != want {
			t.Errorf("InstallSupported(%q) = %v, want %v", goos, got, want)
		}
	}
}
