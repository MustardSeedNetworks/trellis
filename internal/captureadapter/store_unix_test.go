// SPDX-License-Identifier: BUSL-1.1

//go:build unix

package captureadapter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"
)

// A daemon that cannot write approvals it trusts cannot withdraw one either,
// and leaves the adapter in use alone.
func TestWithdrawNeedsAWritableStore(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes root-owned approvals")
	}
	dir := t.TempDir()
	store := Open(dir)
	if _, err := store.Approve(Entry{"wlan1", scan}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	other := Store{
		approvals: ifpolicy.File[Entry]{
			Path:  filepath.Join(dir, ApprovalsFile),
			Trust: ifpolicy.OperatorTrust(),
			Codec: Codec{},
		},
		selection: filepath.Join(dir, SelectionFile),
	}
	var rec recorder
	c := NewController(other, newFakeHost(scan, monitor), rec.use)
	c.Start()
	if err := c.Withdraw("wlan1"); !errors.Is(err, ErrCannotRecord) {
		t.Fatalf("Withdraw = %v, want %v", err, ErrCannotRecord)
	}
	if got, err := store.Approved(); err != nil || len(got) != 1 {
		t.Errorf("Approved = %v, %v; want the approval kept", got, err)
	}
}
