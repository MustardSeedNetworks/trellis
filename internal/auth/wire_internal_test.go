// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/lockout"
	"github.com/MustardSeedNetworks/roots/pkg/passwordpolicy"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
)

// Every refused choice is the operator's to fix and names the field, and so is a
// data folder that takes no account; anything else is the daemon's fault.
func TestChoiceError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		err   error
		code  apierr.Code
		field string
		text  i18n.Refusal
		value string // a value the hint names
	}{
		{"busy", lockout.ErrBusy, apierr.RateLimited, "", i18n.RefusedSignInRateLimited, ""},
		{"username", credstore.ErrUsername, apierr.InvalidInput, "username", i18n.RefusedUsernameUnusable, fmt.Sprint(credstore.MaxUsernameRunes)},
		{"too short", passwordpolicy.ErrTooShort, apierr.InvalidInput, "password", i18n.RefusedPasswordTooShort, fmt.Sprint(passwordpolicy.MinLength)},
		{"too long", passwordpolicy.ErrTooLong, apierr.InvalidInput, "password", i18n.RefusedPasswordTooLong, ""},
		{"too weak", passwordpolicy.ErrTooWeak, apierr.InvalidInput, "password", i18n.RefusedPasswordTooWeak, ""},
		{"breached", passwordpolicy.ErrBreached, apierr.InvalidInput, "password", i18n.RefusedPasswordBreached, ""},
		{"no access", os.ErrPermission, apierr.Unavailable, "", i18n.RefusedDataFolderDenied, ""},
		{"untrusted folder", securedir.ErrUntrustedOwner, apierr.Unavailable, "", i18n.RefusedDataFolderUntrusted, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e, ok := apierr.As(choiceError(fmt.Errorf("wrapped: %w", tt.err)))
			if !ok || e.Code != tt.code || e.Field != tt.field || e.Text == nil || e.Text.Code != string(tt.text) {
				t.Fatalf("choiceError = %+v, want %s with %s on %q", e, tt.code, tt.text, tt.field)
			}
			if !strings.Contains(e.Hint, tt.value) || strings.Contains(e.Message+e.Hint, "{{") {
				t.Errorf("hint %q, want %q in it", e.Hint, tt.value)
			}
		})
	}
	if e, ok := apierr.As(choiceError(errors.New("credstore: write: broken"))); ok {
		t.Errorf("a store that fails = %+v, want a fault of the daemon", e)
	}
}

// Why a setup code or recovery token was not written is told apart where the next
// step differs. Nobody is signed in then, so the path goes to the log alone.
func TestUnwrittenFilesNameTheNextStep(t *testing.T) {
	t.Parallel()
	const secretPath = "/srv/hidden/trellis"
	at := func(err error) error {
		return fmt.Errorf("securedir: write %s: %w", secretPath, &fs.PathError{Op: "open", Path: secretPath, Err: err})
	}
	full, readOnly := syscall.ENOSPC, syscall.EROFS
	if runtime.GOOS == "windows" {
		full, readOnly = syscall.Errno(112), syscall.Errno(19) // ERROR_DISK_FULL, ERROR_WRITE_PROTECT
	}
	tests := []struct {
		name            string
		err             error
		setup, recovery i18n.Refusal
	}{
		{"disk full", full, i18n.RefusedDataFolderFull, i18n.RefusedDataFolderFull},
		{"read-only disk", readOnly, i18n.RefusedDataFolderReadOnly, i18n.RefusedDataFolderReadOnly},
		{"no access", fs.ErrPermission, i18n.RefusedDataFolderDenied, i18n.RefusedRecoveryFileDenied},
		{"another owner", securedir.ErrUntrustedOwner, i18n.RefusedDataFolderUntrusted, i18n.RefusedRecoveryFileUntrusted},
		{"others may write", securedir.ErrUnsafeAccess, i18n.RefusedDataFolderUntrusted, i18n.RefusedRecoveryFileUntrusted},
		{"a link", securedir.ErrReparsePoint, i18n.RefusedDataFolderUntrusted, i18n.RefusedRecoveryFileUntrusted},
		{"anything else", errors.New("odd"), i18n.RefusedSetupUnavailable, i18n.RefusedRecoveryUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for want, e := range map[i18n.Refusal]*apierr.Error{tt.setup: setupUnavailable(at(tt.err)), tt.recovery: recoveryUnavailable(at(tt.err))} {
				if e.Text == nil || e.Text.Code != string(want) || e.Code != apierr.Unavailable {
					t.Errorf("refusal = %+v, want %s", e, want)
				}
				if strings.Contains(fmt.Sprint(e.Message, e.Hint, e.Text), secretPath) {
					t.Errorf("%s names the path to a caller who is not signed in", want)
				}
				if e.Cause() == nil || !strings.Contains(e.Cause().Error(), secretPath) {
					t.Errorf("%s keeps no cause for the log", want)
				}
			}
		})
	}
}

// A write that fails names its temporary file, a new one on each try.
func TestOneCauseWhateverTheTemporaryFile(t *testing.T) {
	t.Parallel()
	failed := func(tmp string, err error) noTokenCause {
		return causeOf(recoveryUnavailable(fmt.Errorf("write code: %w", &fs.PathError{Op: "write", Path: tmp, Err: err})))
	}
	if failed(".tmp-a", syscall.EIO) != failed(".tmp-b", syscall.EIO) {
		t.Error("one cause with two temporary files is two causes")
	}
	if failed(".tmp-a", syscall.EIO) == failed(".tmp-a", syscall.EROFS) {
		t.Error("two causes are one")
	}
}
