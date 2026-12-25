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
			if err := followService(tc.args, func() (string, error) { return tc.service, nil }, t.Output()); err != nil {
				t.Fatal(err)
			}
			if got := os.Getenv(envDataDir); got != tc.want {
				t.Errorf("%s = %q, want %q", envDataDir, got, tc.want)
			}
		})
	}
}

func TestFollowServiceThatCannotBeAsked(t *testing.T) {
	t.Setenv(envDataDir, "")
	broken := errors.New("wrong type")
	ask := func() (string, error) { return "", broken }
	if err := followService([]string{"backup"}, ask, t.Output()); !errors.Is(err, broken) {
		t.Errorf("backup: %v, want it refused", err)
	}
	var stderr bytes.Buffer
	if err := followService([]string{"support-bundle"}, ask, &stderr); err != nil || !strings.Contains(stderr.String(), "wrong type") {
		t.Errorf("support-bundle: %v, printed %q; want it to go on with a warning", err, &stderr)
	}
}
