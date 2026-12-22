// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"errors"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

type stubPinger struct{ err error }

func (p stubPinger) Ping(context.Context) error { return p.err }

func TestHealthChecks(t *testing.T) {
	storeDown := errors.New("sql: database is closed /var/lib/trellis/surveys.db")
	for _, tc := range []struct {
		name         string
		ping         error
		claimed      bool
		wantStore    error
		wantOperator error
	}{
		{name: "ready", claimed: true},
		{name: "unclaimed", claimed: false, wantOperator: errUnclaimed},
		{name: "survey store down", ping: storeDown, claimed: true, wantStore: errStoreUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			store, err := auth.OpenStore(dataDir, testTrust(t))
			if err != nil {
				t.Fatalf("OpenStore: %v", err)
			}
			if tc.claimed {
				if err := auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
					t.Fatalf("Claim: %v", err)
				}
			}

			got := map[string]error{}
			for _, check := range healthChecks(stubPinger{tc.ping}, store) {
				got[check.Name] = check.Run(t.Context())
			}
			if len(got) != 2 {
				t.Fatalf("checks = %v, want surveyStore and operatorAccount", got)
			}
			// The cause never reaches the anonymous answer, only the sentinel.
			if !errors.Is(got["surveyStore"], tc.wantStore) {
				t.Errorf("surveyStore = %v, want %v", got["surveyStore"], tc.wantStore)
			}
			if !errors.Is(got["operatorAccount"], tc.wantOperator) {
				t.Errorf("operatorAccount = %v, want %v", got["operatorAccount"], tc.wantOperator)
			}
		})
	}
}
