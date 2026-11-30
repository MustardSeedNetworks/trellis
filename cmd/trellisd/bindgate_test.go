// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/instance"
)

func TestRequireLoopback(t *testing.T) {
	t.Parallel()

	tests := []struct {
		addr string
		ok   bool
	}{
		{"127.0.0.1:8446", true},
		{"127.0.0.2:8446", true},
		{"[::1]:8446", true},
		{"localhost:8446", true},
		{"0.0.0.0:8446", false},
		{"[::]:8446", false},
		{":8446", false},
		{"10.44.10.5:8446", false},
		{"192.168.1.20:0", false},
		{"trellis.msn.lab:8446", false},
	}
	for _, tc := range tests {
		t.Run(tc.addr, func(t *testing.T) {
			t.Parallel()
			err := requireBindAllowed(tc.addr, false)
			if tc.ok && err != nil {
				t.Fatalf("requireLoopback(%q) = %v, want nil", tc.addr, err)
			}
			if !tc.ok {
				if !errors.Is(err, errNotLoopback) {
					t.Fatalf("requireLoopback(%q) = %v, want errNotLoopback", tc.addr, err)
				}
				// The remedy travels with the refusal: the operator is told
				// how to lift it, not just that they may not do this.
				got := err.Error()
				for _, want := range []string{tc.addr, "trellisd setup"} {
					if !strings.Contains(got, want) {
						t.Errorf("error %q should name %q", got, want)
					}
				}
			}
		})
	}
}

func TestRequireLoopbackRejectsUnparseableAddress(t *testing.T) {
	t.Parallel()
	if err := requireBindAllowed("8446", false); err == nil || errors.Is(err, errNotLoopback) {
		t.Fatalf("requireLoopback(\"8446\") = %v, want a parse error", err)
	}
}

// The gate runs before the survey store, the radio or the listener is opened.
// run returning the error is what makes main exit non-zero.
func TestRunRefusesNonLoopbackAddressUntilClaimed(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("TRELLIS_ADDR", "0.0.0.0:0")
	t.Setenv("TRELLIS_DATA_DIR", dataDir)

	err := run(t.Context())
	if !errors.Is(err, errNotLoopback) {
		t.Fatalf("run() = %v, want errNotLoopback", err)
	}
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatalf("read data dir: %v", err)
	}
	for _, e := range entries {
		// The instance lock and the (still empty) credential store directory
		// are opened to decide; nothing else may be.
		if e.Name() != instance.LockFileName && e.Name() != "auth" {
			t.Errorf("refused run created %q in the data directory", e.Name())
		}
	}
}

// The whole point of the feature: a claimed daemon may bind a routable
// address. The gate stays for an unclaimed one.
func TestRequireBindAllowedAdmitsAProtectedDaemon(t *testing.T) {
	t.Parallel()
	for _, addr := range []string{"0.0.0.0:8446", "10.44.10.5:8446", "[::]:8446"} {
		t.Run(addr, func(t *testing.T) {
			t.Parallel()
			if err := requireBindAllowed(addr, true); err != nil {
				t.Fatalf("requireBindAllowed(%q, claimed) = %v, want nil", addr, err)
			}
		})
	}
}
