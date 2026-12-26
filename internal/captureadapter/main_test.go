// SPDX-License-Identifier: BUSL-1.1

package captureadapter

import (
	"os"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/securedir/securedirtest"
)

// Adapter approvals count only in a folder that nobody but administrators can change.
func TestMain(m *testing.M) {
	os.Exit(securedirtest.RunAdminOnly(m))
}
