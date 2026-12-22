// SPDX-License-Identifier: BUSL-1.1

package updatepolicy_test

import (
	"os"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/update/updatetest"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// An in-place update moves a real install of a published release to this
// build and back, with the settings the operator gave the service. The
// windows-service job in ci.yml supplies the two packages.
func TestUpdateReplacesTheInstalledPackage(t *testing.T) {
	older, newer := os.Getenv("TRELLIS_TEST_MSI_OLDER"), os.Getenv("TRELLIS_TEST_MSI_NEWER")
	if older == "" || newer == "" {
		t.Skip("set TRELLIS_TEST_MSI_OLDER (0.29.0) and TRELLIS_TEST_MSI_NEWER (99.0.0)")
	}
	updatetest.MSI{
		Product:      updatepolicy.Product(),
		ProductName:  "Trellis",
		Task:         updatepolicy.WindowsUpdateTask,
		Older:        older,
		OlderVersion: "0.29.0",
		Newer:        newer,
		NewerVersion: "99.0.0",
	}.Run(t)
}
