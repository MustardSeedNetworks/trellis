// SPDX-License-Identifier: BUSL-1.1

// Package captureadapter decides which host Wi-Fi adapter Trellis surveys
// with, and in which mode (D-TRL-33, ADR-0014).
//
// The adapter Trellis finds on its own, read with the OS scan, needs nobody's
// approval. Any other adapter, and monitor mode on any adapter, needs the
// administrator's once: an approval is a line in a file in the daemon's data
// directory, kept by roots' pkg/ifpolicy. Which approved adapter is in
// use is a separate file, because Trellis surveys with one adapter at a time and
// an approval is not a choice to use it now.
package captureadapter

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"github.com/MustardSeedNetworks/roots/pkg/fileformat"
	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"

	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

const (
	// ApprovalsFile holds the approvals, one adapter per line.
	ApprovalsFile = "capture-adapters"
	// SelectionFile holds the adapter in use.
	SelectionFile = "capture-adapter-selected"
)

// selectionFormat numbers the selection. An undone update leaves the file as the
// later version wrote it. The approvals have no number: a file with a line that
// is no approval is refused as a whole, so a later grammar begins with such a line.
var selectionFormat = fileformat.Format{Product: "Trellis", Number: 1}

type selection struct {
	Name string       `json:"name"`
	Mode capture.Mode `json:"mode"`
}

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
// reports Added for a new adapter and Changed for a widened one. Approvals that
// cannot be read stay beside the file under another name, and approve nothing.
func (s Store) Approve(e Entry) (ifpolicy.Outcome, error) {
	if !s.Writable() {
		return "", ErrCannotRecord
	}
	if _, err := s.approvals.Load(); errors.Is(err, ifpolicy.ErrMalformed) {
		if err = setAside(s.approvals.Path); err != nil {
			return "", err
		}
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
	root, err := os.OpenRoot(filepath.Dir(s.selection))
	if err != nil {
		return Entry{}, false, err
	}
	defer func() { _ = root.Close() }()
	var stored selection
	err = selectionFormat.ReadFile(root, SelectionFile, &stored)
	if errors.Is(err, fs.ErrNotExist) {
		return Entry{}, false, nil
	}
	if err != nil {
		return Entry{}, false, fmt.Errorf("%s: %w", s.selection, err)
	}
	if _, err = ParseMode(string(stored.Mode)); err != nil {
		return Entry{}, false, fmt.Errorf("%s: %w", s.selection, err)
	}
	return Entry(stored), true, nil
}

// Select records e as the adapter in use, replacing the file whole so a crash
// leaves the old choice or the new one. A file that cannot be read stays beside
// it under another name.
func (s Store) Select(e Entry) error {
	root, err := os.OpenRoot(filepath.Dir(s.selection))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	err = selectionFormat.WriteFile(root, SelectionFile, selection(e), 0o600)
	if errors.Is(err, fileformat.ErrNewer) || errors.Is(err, fileformat.ErrUnreadable) {
		if err = setAside(s.selection); err != nil {
			return err
		}
		err = selectionFormat.WriteFile(root, SelectionFile, selection(e), 0o600)
	}
	return err
}

// setAside moves the file at path out of the way, for an administrator who
// chooses again.
func setAside(path string) error {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	kept, err := fileformat.SetAside(root, filepath.Base(path))
	if err != nil {
		return fmt.Errorf("set %s aside: %w", path, err)
	}
	slog.Warn("a file that this version of Trellis cannot read was set aside", "path", path, "kept", kept)
	return nil
}

// Deselect forgets the adapter in use, so Trellis surveys with the
// auto-detected one. A file that cannot be read stays beside it under another
// name.
func (s Store) Deselect() error {
	if _, _, err := s.Selected(); errors.Is(err, fileformat.ErrNewer) || errors.Is(err, fileformat.ErrUnreadable) {
		return setAside(s.selection)
	}
	if err := os.Remove(s.selection); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
