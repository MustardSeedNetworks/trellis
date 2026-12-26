// SPDX-License-Identifier: BUSL-1.1

package updatepolicy_test

import (
	"errors"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/update"

	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
)

// TestTheUpdaterOnThisHost asks the real system for what the package installs to
// start the updater; macOS has none. CI sets the answer to expect: "missing" or "ready".
func TestTheUpdaterOnThisHost(t *testing.T) {
	t.Parallel()
	want := os.Getenv("TRELLIS_TEST_UPDATER")
	if want == "" {
		t.Skip("set TRELLIS_TEST_UPDATER to missing or ready")
	}
	var log strings.Builder
	err := update.NewStarter(updatepolicy.Product(), slog.New(slog.NewTextHandler(&log, nil))).Check(t.Context())
	if log.Len() > 0 {
		t.Errorf("the system gave no answer: %s", log.String())
	}
	if want == "ready" {
		if err != nil {
			t.Fatalf("Check() = %v, want none", err)
		}
		return
	}
	name := "trellisd-update.path"
	if runtime.GOOS == "windows" {
		name = updatepolicy.WindowsUpdateTask
	}
	down, ok := errors.AsType[*update.StarterError](err)
	if !ok || down.State != update.StarterMissing || down.Name != name {
		t.Fatalf("Check() = %v, want %s missing", err, name)
	}
}
