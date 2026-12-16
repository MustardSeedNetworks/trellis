// SPDX-License-Identifier: BUSL-1.1

// Package captureadapter decides which host Wi-Fi adapter Trellis surveys
// with, and in which mode (D-TRL-33, ADR-0014).
//
// The adapter Trellis finds on its own, read with the OS scan, needs nobody's
// approval. Any other adapter, and monitor mode on any adapter, needs the
// administrator's once: an approval is a line in a file in the daemon's data
// directory, kept by foundation's pkg/ifpolicy. Which approved adapter is in
// use is a separate one-line file, because Trellis surveys with one adapter at
// a time and an approval is not a choice to use it now.
package captureadapter

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/MustardSeedNetworks/foundation/pkg/ifpolicy"
)

const (
	// ApprovalsFile holds the approvals, one adapter per line.
	ApprovalsFile = "capture-adapters"
	// SelectionFile holds the adapter in use, in the same grammar.
	SelectionFile = "capture-adapter-selected"
)

// ErrCannotRecord means this daemon could not write an approval file it would
// then trust: on Windows, ifpolicy trusts only files SYSTEM or Administrators
// own, and a survey session's trellisd is neither (ADR-0014).
var ErrCannotRecord = errors.New("this daemon cannot record adapter approvals")

// Store is where a daemon keeps adapter approvals and the adapter in use.
type Store struct {
	approvals ifpolicy.File[Entry]
	selection string
}

// Open is the store in a data directory. trellisd runs as the operator (a
// user service, or the app), so the files are its own: no root helper stands
// between the daemon and them, unlike Stem's (stem ADR-0013).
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
	dir := filepath.Dir(s.selection)
	tmp, err := os.CreateTemp(dir, "."+SelectionFile+"-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.WriteString(Codec{}.Format(e) + "\n"); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.selection)
}
