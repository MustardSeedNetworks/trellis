// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestFollowService(t *testing.T) {
	const moved, own = "/moved", "/own"
	for name, tc := range map[string]struct {
		args            []string
		caller, service string
		want            string
	}{
		"setup":                    {[]string{"setup", "--generate-password"}, "", moved, moved},
		"setup link":               {[]string{"setup", "link"}, "", moved, moved},
		"install-ca":               {[]string{"install-ca"}, "", moved, moved},
		"backup":                   {[]string{"backup"}, "", moved, moved},
		"restore":                  {[]string{"restore", "archive"}, "", moved, moved},
		"support-bundle":           {[]string{"support-bundle"}, "", moved, moved},
		"the caller names another": {[]string{"backup"}, own, moved, own},
		"not moved":                {[]string{"backup"}, "", "", ""},
		"the daemon":               {nil, "", moved, ""},
		"the service":              {[]string{"service", "run"}, "", moved, ""},
		"an update asks itself":    {[]string{"update"}, "", moved, ""},
		"help":                     {[]string{"backup", "--help"}, "", moved, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(envDataDir, tc.caller)
			if err := followService(tc.args, func(string) ([]string, error) { return []string{envDataDir + "=" + tc.service}, nil }, t.Output()); err != nil {
				t.Fatal(err)
			}
			if got := os.Getenv(envDataDir); got != tc.want {
				t.Errorf("%s = %q, want %q", envDataDir, got, tc.want)
			}
		})
	}
}

func TestFollowServiceTakesTheAddressAndBothCertificateFilesOrNeither(t *testing.T) {
	service := []string{envAddr + "=192.0.2.10:8446", envTLSCert + "=/site.crt", envTLSKey + "=/site.key"}
	for name, tc := range map[string]struct{ caller, want [4]string }{
		"the service's":                {[4]string{}, [4]string{"", "192.0.2.10:8446", "/site.crt", "/site.key"}},
		"the caller's certificate":     {[4]string{"", "", "/own.crt", "/own.key"}, [4]string{"", "192.0.2.10:8446", "/own.crt", "/own.key"}},
		"the caller names one of them": {[4]string{"", "", "", "/own.key"}, [4]string{"", "192.0.2.10:8446", "", "/own.key"}},
		"the caller's address":         {[4]string{"", "127.0.0.1:9000", "", ""}, [4]string{"", "127.0.0.1:9000", "/site.crt", "/site.key"}},
		"the caller's data directory":  {[4]string{"/own", "", "", ""}, [4]string{"/own", "", "", ""}},
	} {
		t.Run(name, func(t *testing.T) {
			names := [4]string{envDataDir, envAddr, envTLSCert, envTLSKey}
			for i, variable := range names {
				t.Setenv(variable, tc.caller[i])
			}
			ask := func(string) ([]string, error) { return service, nil }
			if err := followService([]string{"install-ca"}, ask, t.Output()); err != nil {
				t.Fatal(err)
			}
			for i, variable := range names {
				if got := os.Getenv(variable); got != tc.want[i] {
					t.Errorf("%s = %q, want %q", variable, got, tc.want[i])
				}
			}
		})
	}
}

func TestFollowServiceThatCannotBeAsked(t *testing.T) {
	t.Setenv(envDataDir, "")
	broken := errors.New("wrong type")
	ask := func(string) ([]string, error) { return nil, broken }
	if err := followService([]string{"backup"}, ask, t.Output()); !errors.Is(err, broken) {
		t.Errorf("backup: %v, want it refused", err)
	}
	var stderr bytes.Buffer
	if err := followService([]string{"support-bundle"}, ask, &stderr); err != nil || !strings.Contains(stderr.String(), "wrong type") {
		t.Errorf("support-bundle: %v, printed %q; want it to go on with a warning", err, &stderr)
	}
}
