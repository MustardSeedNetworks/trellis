// SPDX-License-Identifier: BUSL-1.1

// Package auth authenticates the single operator Trellis serves.
//
// Trellis is a one-surveyor tool, so it keeps one account and no roles. The
// mechanism is foundation's (ADR 0005, "design B"): the account lives in a
// sealed credstore, a fresh daemon is claimed with a one-time setup code read
// from a private file, sessions and lockout come from pkg/session and
// pkg/lockout, and a forgotten password is reset through pkg/recovery. What
// stays here is policy: the directory layout, the limits, the routes and what
// each refusal looks like on the wire.
//
// There is no default credential and no unauthenticated mode. Until someone
// with access to the host claims it, the daemon serves only the setup surface.
package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/passwordpolicy"
	"github.com/MustardSeedNetworks/foundation/pkg/securedir"
)

// Directories under the data directory. Each foundation package judges every
// file in the directory it is given, so they are three and not one, and none
// of them is the certificate directory.
const (
	storeDirName    = "auth"
	setupDirName    = "setup"
	recoveryDirName = "recovery"
)

// MaxUsernameLength bounds the operator's chosen name. It appears in logs and
// in the session token, and nothing longer is a name.
const MaxUsernameLength = 64

var (
	// ErrAlreadyClaimed means the daemon already has its operator. Setup does
	// not replace an account; recovery does.
	ErrAlreadyClaimed = errors.New("trellis is already set up")

	// ErrInvalidUsername means an empty, oversized or non-printable username.
	ErrInvalidUsername = fmt.Errorf("username must be 1 to %d printable characters", MaxUsernameLength)
)

// Paths names the private directories the account machinery lives in.
type Paths struct {
	Store    string
	Setup    string
	Recovery string
}

// PathsFor returns the layout under dataDir.
func PathsFor(dataDir string) Paths {
	return Paths{
		Store:    filepath.Join(dataDir, storeDirName),
		Setup:    filepath.Join(dataDir, setupDirName),
		Recovery: filepath.Join(dataDir, recoveryDirName),
	}
}

// Trust is the securedir trust for this process, shared by every private
// directory the daemon and `trellisd setup` open. On Windows it adds the
// process's own identity (the service's virtual account, or the user running
// trellisd in their session); on unix it is the zero value.
func Trust() (securedir.Options, error) {
	trust, err := credstore.ProcessTrust()
	if err != nil {
		return securedir.Options{}, fmt.Errorf("resolve the process identity: %w", err)
	}
	return trust, nil
}

// OpenStore opens the account store under dataDir. An existing store that
// cannot be read is an error, never "unclaimed": treating it as empty would
// hand the daemon to whoever reached the setup page first.
func OpenStore(dataDir string, trust securedir.Options) (*credstore.Store, error) {
	store, err := credstore.Open(PathsFor(dataDir).Store, credstore.Options{Trust: trust})
	if err != nil {
		return nil, fmt.Errorf("open the credential store: %w", err)
	}
	return store, nil
}

// Claimed reports whether store holds the operator's account.
func Claimed(store *credstore.Store) (bool, error) {
	_, err := store.Account()
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, credstore.ErrUnclaimed):
		return false, nil
	default:
		return false, err
	}
}

// CheckPassword applies the fleet password policy to a password the operator
// is choosing. The breach lookup is never wired here: Trellis makes no
// outbound call (no-phone-home), so the online check stays off.
func CheckPassword(ctx context.Context, username, candidate string) error {
	_, err := passwordpolicy.Check(ctx, candidate, passwordpolicy.Context{
		UserInputs: []string{username, "trellis"},
	})
	return err
}

// Claim creates the operator account on an unclaimed store. It is the one
// write behind both the setup page and `trellisd setup`. hash derives the
// stored hash: password.Hash from the CLI, and the gate's capped hash from the
// setup page, which anyone can reach before the daemon is claimed.
func Claim(ctx context.Context, store *credstore.Store, username, plaintext string, hash func(string) (string, error)) error {
	if err := validUsername(username); err != nil {
		return err
	}
	if err := CheckPassword(ctx, username, plaintext); err != nil {
		return err
	}
	derived, err := hash(plaintext)
	if err != nil {
		return fmt.Errorf("hash the password: %w", err)
	}
	return store.Update(func(a *credstore.Account) error {
		if a.PasswordHash != "" {
			return ErrAlreadyClaimed
		}
		a.Username = username
		a.PasswordHash = derived
		return nil
	})
}

// resetPassword is the recovery write: the new hash and the removal of every
// second factor in one Update, so a crash cannot leave a recovered password
// beside the old factors. The store bumps the epoch, which ends every session.
func resetPassword(store *credstore.Store, hash string) error {
	return store.Update(func(a *credstore.Account) error {
		a.PasswordHash = hash
		a.TOTPSecret = ""
		a.Passkeys = nil
		return nil
	})
}

func validUsername(name string) error {
	if name == "" || utf8.RuneCountInString(name) > MaxUsernameLength || !utf8.ValidString(name) ||
		strings.TrimSpace(name) != name {
		return ErrInvalidUsername
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return ErrInvalidUsername
		}
	}
	return nil
}

// sameUsername compares in constant time so that a wrong name costs what a
// right one does.
func sameUsername(submitted, stored string) bool {
	return subtle.ConstantTimeCompare([]byte(submitted), []byte(stored)) == 1
}
