// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"golang.org/x/sys/windows/registry"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

const runMainEnv = "TRELLIS_TEST_RUN_MAIN"

// The program itself, started by an administrator who names no directory, works in
// the one that the service's own settings name.
func TestCommandsWorkWhereTheServiceDoes(t *testing.T) {
	if args, child := os.LookupEnv(runMainEnv); child {
		os.Args = append([]string{"trellisd"}, strings.Split(args, "|")...)
		main()
		return
	}
	packaged, err := apppaths.DataDir()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	programData := filepath.Dir(filepath.Dir(packaged))
	moved := filepath.Join(programData, "trellis-test-"+filepath.Base(t.TempDir()))
	t.Cleanup(func() { _ = os.RemoveAll(moved) })
	if err = securedir.Ensure(moved, serviceTrust); err != nil {
		t.Skipf("needs an administrator: %v", err)
	}
	servedDir := t.TempDir()
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: servedDir})
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := ln.Fingerprint()
	_ = ln.Close()
	cert := certLocator(servedDir).Resolve().CertPath
	key := filepath.Join(filepath.Dir(cert), httpserver.DefaultKeyFileName)
	moveService(t, envDataDir+"="+moved, envTLSCert+"="+cert, envTLSKey+"="+key)
	archive := filepath.Join(t.TempDir(), "state.tar.gz")
	for _, args := range []string{"setup|--password-stdin", "backup|-o|" + archive, "restore|" + archive, "install-ca|--print-fingerprint"} {
		cmd := exec.CommandContext(t.Context(), program, "-test.run=^"+t.Name()+"$")
		cmd.Env = append(os.Environ(), runMainEnv+"="+args, envDataDir+"=", envTLSCert+"=", envTLSKey+"=")
		cmd.Stdin = strings.NewReader(testPassword)
		out, err := cmd.CombinedOutput()
		t.Logf("trellisd %s: %v\n%s", args, err, out)
		if err != nil {
			t.Errorf("trellisd %s: %v", args, err)
		}
		for prefix, want := range map[string]string{"install-ca": fingerprint, "backup": "The TLS file " + key + " is not in it"} {
			if strings.HasPrefix(args, prefix) && !strings.Contains(string(out), want) {
				t.Errorf("trellisd %s did not print %q", args, want)
			}
		}
	}
	if _, err = os.Stat(auth.PathsFor(moved).Store); err != nil {
		t.Errorf("no account in the service's directory: %v", err)
	}
}

// moveService registers a service whose own settings are env.
func moveService(t *testing.T, env ...string) {
	t.Helper()
	path := `SYSTEM\CurrentControlSet\Services\` + serviceName
	key, existed, err := registry.CreateKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE)
	if err != nil {
		t.Skipf("needs an administrator: %v", err)
	}
	if existed {
		_ = key.Close()
		t.Skip("Trellis is installed here")
	}
	t.Cleanup(func() {
		if deleteErr := registry.DeleteKey(registry.LOCAL_MACHINE, path); deleteErr != nil {
			t.Error(deleteErr)
		}
	})
	if err = errors.Join(key.SetStringsValue("Environment", env), key.Close()); err != nil {
		t.Fatal(err)
	}
}
