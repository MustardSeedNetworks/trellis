// SPDX-License-Identifier: BUSL-1.1

package macapp_test

import (
	"errors"
	"os"
	"testing"

	"github.com/MustardSeedNetworks/trellis/internal/macapp"
)

var (
	errServe = errors.New("the port is taken")
	got      error
)

// AppKit has to run on the first thread, which only TestMain is on.
func TestMain(m *testing.M) {
	got = macapp.Run(func() error { return errServe }, func() {})
	os.Exit(m.Run())
}

// A daemon that fails to start ends the application, even before its event
// loop is up, and the failure reaches main.
func TestRunReturnsWhatServeReturned(t *testing.T) {
	if !errors.Is(got, errServe) {
		t.Errorf("Run = %v, want %v", got, errServe)
	}
}
