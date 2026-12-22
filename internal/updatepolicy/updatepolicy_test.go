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

// StartTrigger runs the task by name, so the MSI must register that same name,
// in the release and in the CI job that proves the MSI.
func TestInstallerRegistersTheUpdateTask(t *testing.T) {
	t.Parallel()
	for _, workflow := range []string{"release.yml", "ci.yml"} {
		raw, err := os.ReadFile("../../.github/workflows/" + workflow)
		if err != nil {
			t.Fatal(err)
		}
		if want := "update-task-name: " + updatepolicy.WindowsUpdateTask + "\n"; !strings.Contains(string(raw), want) {
			t.Errorf("%s does not register %q", workflow, updatepolicy.WindowsUpdateTask)
		}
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
