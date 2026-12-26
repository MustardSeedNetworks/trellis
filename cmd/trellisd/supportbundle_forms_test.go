// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// secretForms are the ways a log line can hold a secret without naming it.
func secretForms(secret string) map[string]string {
	raw := []byte(secret)
	return map[string]string{
		"text":               secret,
		"quoted":             strconv.Quote(secret),
		"base64":             base64.StdEncoding.EncodeToString(raw),
		"base64, no padding": base64.RawStdEncoding.EncodeToString(raw),
		"base64url":          base64.URLEncoding.EncodeToString(raw),
		"base64url, short":   base64.RawURLEncoding.EncodeToString(raw),
		"hex":                hex.EncodeToString(raw),
		"upper-case hex":     strings.ToUpper(hex.EncodeToString(raw)),
		"numbers":            fmt.Sprintf("%d", raw),
		"JSON numbers":       strings.ReplaceAll(fmt.Sprintf("%d", raw), " ", ","),
	}
}

func TestSupportBundleCarriesNoSecretInAnyForm(t *testing.T) {
	const setupCode = "ABCDE-FGHJK-23456-MNPQR"
	const recoveryToken = "RRRRR-SSSSS-TTTTT-VVVVV"
	forms := map[string]string{"used setup code": "ZZZZZ-FGHJK-23456-MNPQR"}
	forms["setup code, no dashes"] = strings.ReplaceAll(setupCode, "-", "")
	forms["user part of an update mirror"] = "https://m1rr0rt0ken@10.0.0.5:8443/latest"
	for _, secret := range []string{setupCode, recoveryToken, bundleSecret} {
		for name, form := range secretForms(secret) {
			forms[secret[:5]+" "+name] = form
		}
	}
	harmless := []string{
		"commit 1aceae4b0c5d6e7f8091a2b3c4d5e6f708192a3b", "bssid aa:bb:cc:dd:ee:ff",
		"8f6f8712-bdd4-4ad7-a5b7-91f4d543dcd1", "event=auth.password_changed", "reason=credentials", "factor=totp",
	}
	var text strings.Builder
	for _, form := range forms {
		fmt.Fprintf(&text, "seen %s here\n", form)
	}
	text.WriteString(strings.Join(harmless, "\n") + "\n")

	logFile := filepath.Join(t.TempDir(), "trellisd.log")
	if err := os.WriteFile(logFile, []byte(text.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	src := testSources(t, logFile)
	for i, path := range auth.PathsFor(src.dataDir).CodeFiles() {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte([]string{setupCode, recoveryToken}[i]+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const version = `{"commit":"1aceae4b0c5d6e7f8091a2b3c4d5e6f708192a3b","tlsFingerprint":"AA:BB:CC:DD","port":8446}`
	seen, err := json.Marshal(text.String())
	if err != nil {
		t.Fatal(err)
	}
	src.status = func(context.Context) daemonStatus {
		return daemonStatus{Running: true, PID: 4242, Port: 8446, Version: json.RawMessage(version), Ready: seen, ReadyCode: 200}
	}

	path := filepath.Join(t.TempDir(), "bundle.tar.gz")
	if _, err := writeSupportBundle(t.Context(), path, src); err != nil {
		t.Fatal(err)
	}
	_, members := readBundle(t, path)
	for member, body := range members {
		for name, form := range forms {
			if strings.Contains(body, strings.Trim(form, `"[]=`)) {
				t.Errorf("%s carries: %s", member, name)
			}
		}
	}
	if kept := strings.Count(members[memberLog], "seen "); kept != len(forms) {
		t.Errorf("the log kept %d of %d lines", kept, len(forms))
	}
	for _, line := range harmless {
		if !strings.Contains(members[memberLog], line+"\n") {
			t.Errorf("the log lost %q", line)
		}
	}
	for _, field := range []string{`"pid": 4242`, `"port": 8446`, `"readyCode": 200`,
		`"commit": "1aceae4b0c5d6e7f8091a2b3c4d5e6f708192a3b"`, `"tlsFingerprint": "AA:BB:CC:DD"`} {
		if !strings.Contains(members[memberStatus], field) {
			t.Errorf("status.json lost %s: %s", field, members[memberStatus])
		}
	}
	if strings.Contains(members[memberManifest], "unreadableSecrets") {
		t.Errorf("manifest.json = %s", members[memberManifest])
	}
}
