// SPDX-License-Identifier: BUSL-1.1

package auth

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/apierr"
	"github.com/MustardSeedNetworks/foundation/pkg/credstore"
	"github.com/MustardSeedNetworks/foundation/pkg/lockout"
	"github.com/MustardSeedNetworks/foundation/pkg/passwordpolicy"
)

// Every refused choice is the operator's to fix and names the field; only a
// store that will not take the account is the daemon's fault, and its next
// step is the log.
func TestChoiceError(t *testing.T) {
	t.Parallel()
	g := &Gate{faultHint: "Check trellisd.log for the line with this request ID: /logs/trellisd.log"}
	tests := []struct {
		name   string
		err    error
		code   apierr.Code
		field  string
		inHint string
	}{
		{"busy", lockout.ErrBusy, apierr.RateLimited, "", "Wait"},
		{"username", credstore.ErrUsername, apierr.InvalidInput, "username", "no spaces"},
		{"too short", passwordpolicy.ErrTooShort, apierr.InvalidInput, "password", fmt.Sprint(passwordpolicy.MinLength)},
		{"too long", passwordpolicy.ErrTooLong, apierr.InvalidInput, "password", "shorter"},
		{"too weak", passwordpolicy.ErrTooWeak, apierr.InvalidInput, "password", "passphrase"},
		{"breached", passwordpolicy.ErrBreached, apierr.InvalidInput, "password", "not used anywhere else"},
		{"store fault", errors.New("credstore: write: disk full"), apierr.Internal, "", "/logs/trellisd.log"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e, ok := apierr.As(g.choiceError(fmt.Errorf("wrapped: %w", tt.err)))
			if !ok || e.Code != tt.code || e.Field != tt.field {
				t.Fatalf("choiceError = %+v, want %s on %q", e, tt.code, tt.field)
			}
			if !strings.Contains(e.Hint, tt.inHint) {
				t.Errorf("hint %q, want %q in it", e.Hint, tt.inHint)
			}
			if strings.Contains(e.Message, "disk full") {
				t.Errorf("message %q carries the cause; that is the log's", e.Message)
			}
		})
	}
}
