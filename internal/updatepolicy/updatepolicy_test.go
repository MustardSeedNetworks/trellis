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

// StartTrigger runs the task by name, and the update recognises an MSI install
// by its upgrade code and folder, so the MSI must be built with the same ones,
// in the release and in the CI job that proves the MSI.
func TestInstallerMatchesThePolicy(t *testing.T) {
	t.Parallel()
	pkg := updatepolicy.Product().WindowsPackage
	wants := []string{
		"update-task-name: " + updatepolicy.WindowsUpdateTask + "\n",
		"upgrade-code: " + pkg.UpgradeCode + "\n",
		"install-dir-name: " + pkg.InstallDir + "\n",
	}
	for _, workflow := range []string{"release.yml", "ci.yml"} {
		raw, err := os.ReadFile("../../.github/workflows/" + workflow)
		if err != nil {
			t.Fatal(err)
		}
		// A Windows checkout may end its lines with CRLF.
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not build the MSI with %q", workflow, want)
			}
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
