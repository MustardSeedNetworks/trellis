// SPDX-License-Identifier: BUSL-1.1

// Package captureadapter decides which host Wi-Fi adapter Trellis surveys
// with, and in which mode (D-TRL-33, ADR-0014).
//
// The adapter Trellis finds on its own, read with the OS scan, needs nobody's
// approval. Any other adapter, and monitor mode on any adapter, needs the
// administrator's once: an approval is a line in a file in the daemon's data
// directory, kept by roots' pkg/ifpolicy. Which approved adapter is in
// use is a separate one-line file, because Trellis surveys with one adapter at
// a time and an approval is not a choice to use it now.
package captureadapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MustardSeedNetworks/roots/pkg/atomicfile"
	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"
)

const (
	// ApprovalsFile holds the approvals, one adapter per line.
	ApprovalsFile = "capture-adapters"
	// SelectionFile holds the adapter in use, in the same grammar.
	SelectionFile = "capture-adapter-selected"
)

// ErrCannotRecord means this daemon could not write an approval file it would
// then trust: on Windows, ifpolicy trusts only files SYSTEM or Administrators
// own, which the service (LocalSystem, ADR-0015) writes and a trellisd run
// unelevated in a user's session does not.
var ErrCannotRecord = errors.New("this daemon cannot record adapter approvals")

// ErrNoApproval is a withdrawal of an adapter that has no approval recorded.
var ErrNoApproval = errors.New("no approval of that adapter is recorded")

// Store is where a daemon keeps adapter approvals and the adapter in use.
type Store struct {
	approvals ifpolicy.File[Entry]
	selection string
}

// Open is the store in a data directory. The files are the daemon's own (the
// trellis account's on Linux, SYSTEM's on Windows, the operator's in the macOS
// app), so no root helper stands between the daemon and them, unlike Stem's
// (stem ADR-0013).
func Open(dataDir string) Store {
	return Store{
		approvals: ifpolicy.File[Entry]{
			Path:  filepath.Join(dataDir, ApprovalsFile),
			Trust: ifpolicy.ProcessTrust(),
			Codec: Codec{},
		},
		selection: filepath.Join(dataDir, SelectionFile),
	}
}

// Path is the approvals file.
func (s Store) Path() string { return s.approvals.Path }

// Approved reads the approvals. A file that does not exist approves nothing.
func (s Store) Approved() ([]Entry, error) {
	return s.approvals.Load()
}

// Writable reports whether this process writes approval files it trusts.
func (s Store) Writable() bool { return ifpolicy.CanWrite(s.approvals.Trust) }

// Approve records e, replacing a narrower approval of the same adapter. It
// reports Added for a new adapter and Changed for a widened one.
func (s Store) Approve(e Entry) (ifpolicy.Outcome, error) {
	if !s.Writable() {
		return "", ErrCannotRecord
	}
	outcome, approval, err := s.approvals.Replace(e)
	if outcome == ifpolicy.Changed && len(approval.Replaced) == 0 {
		outcome = ifpolicy.Added
	}
	return outcome, err
}

// Withdraw removes the named adapter's approval, whichever mode it is for,
// and returns it. The adapter need not be on the host.
func (s Store) Withdraw(name string) (Entry, error) {
	if !s.Writable() {
		return Entry{}, ErrCannotRecord
	}
	approved, err := s.approvals.Load()
	if err != nil {
		return Entry{}, err
	}
	i := slices.IndexFunc(approved, func(e Entry) bool { return e.Name == name })
	if i < 0 {
		return Entry{}, fmt.Errorf("%w: %q", ErrNoApproval, name)
	}
	if _, err := s.approvals.Remove(approved[i]); err != nil {
		// Someone edited the file between the read and the removal.
		if errors.Is(err, ifpolicy.ErrAbsent) {
			return Entry{}, fmt.Errorf("%w: %q", ErrNoApproval, name)
		}
		return Entry{}, err
	}
	return approved[i], nil
}

// Selected reads the adapter in use. ok is false when none was chosen.
func (s Store) Selected() (e Entry, ok bool, err error) {
	data, err := os.ReadFile(s.selection)
	if errors.Is(err, fs.ErrNotExist) {
		return Entry{}, false, nil
	}
	if err != nil {
		return Entry{}, false, err
	}
	e, err = Codec{}.Parse(strings.TrimSpace(string(data)))
	if err != nil {
		return Entry{}, false, fmt.Errorf("%s: %w", s.selection, err)
	}
	return e, true, nil
}

// Select records e as the adapter in use, replacing the file whole so a crash
// leaves the old choice or the new one.
func (s Store) Select(e Entry) error {
	return atomicfile.WriteFile(s.selection, []byte(Codec{}.Format(e)+"\n"), 0o600)
}

// Deselect forgets the adapter in use, so Trellis surveys with the
// auto-detected one.
func (s Store) Deselect() error {
	if err := os.Remove(s.selection); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
