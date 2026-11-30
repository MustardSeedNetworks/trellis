// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// The pair root generated reaches the operator's data directory intact and
// private, and their daemon then serves exactly that certificate rather than
// replacing it: the trusted fingerprint is the served one.
func TestHandOverIsWhatTheDaemonServes(t *testing.T) {
	home := t.TempDir()
	scratch := t.TempDir()
	if _, err := httpserver.EnsureCertificate(nil,
		filepath.Join(scratch, httpserver.DefaultCertFileName),
		filepath.Join(scratch, httpserver.DefaultKeyFileName), certOptions()); err != nil {
		t.Fatal(err)
	}
	dataRel := apppaths.HomeDataDir(runtime.GOOS)
	dir := filepath.Join(dataRel, certDirName)

	if err := handOver(home, dir, os.Getuid(), os.Getgid(), scratch); err != nil {
		t.Fatalf("handOver: %v", err)
	}
	for _, d := range []string{dataRel, dir} {
		info, err := os.Stat(filepath.Join(home, d))
		if err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("%s: mode %v (%v), want 0700", d, info.Mode().Perm(), err)
		}
	}
	for _, f := range []string{httpserver.DefaultCertFileName, httpserver.DefaultKeyFileName} {
		want, _ := os.ReadFile(filepath.Join(scratch, f))
		got, err := os.ReadFile(filepath.Join(home, dir, f))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s was not copied intact (%v)", f, err)
		}
		if info, _ := os.Stat(filepath.Join(home, dir, f)); info.Mode().Perm() != 0o600 {
			t.Errorf("%s: mode %v, want 0600", f, info.Mode().Perm())
		}
	}

	dataDir := filepath.Join(home, dataRel)
	ln, err := listen(t.Context(), listenConfig{addr: "127.0.0.1:0", dataDir: dataDir})
	if err != nil {
		t.Fatalf("listen over the handed-over pair: %v", err)
	}
	_ = ln.Close()
	served, err := servedFingerprint(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	opts, err := caOptions(filepath.Join(scratch, httpserver.DefaultCertFileName))
	if err != nil {
		t.Fatal(err)
	}
	var printed bytes.Buffer
	if err := truststore.PrintFingerprint(&printed, opts); err != nil {
		t.Fatal(err)
	}
	if trusted := strings.TrimSpace(printed.String()); served != trusted {
		t.Errorf("the daemon serves %s, root trusted %s: the pair was regenerated", served, trusted)
	}
}

// A symlink the operator planted in the path cannot send root's write outside
// their home.
func TestHandOverRefusesASymlinkOutOfHome(t *testing.T) {
	home := t.TempDir()
	outside := t.TempDir()
	scratch := t.TempDir()
	if _, err := httpserver.EnsureCertificate(nil,
		filepath.Join(scratch, httpserver.DefaultCertFileName),
		filepath.Join(scratch, httpserver.DefaultKeyFileName), certOptions()); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(home, "data")); err != nil {
		t.Fatal(err)
	}
	if err := handOver(home, filepath.Join("data", certDirName), os.Getuid(), os.Getgid(), scratch); err == nil {
		t.Fatal("handOver followed a symlink out of the home directory")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("something was written outside the home directory: %v", entries)
	}
}

func TestInstallForUserNeedsRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root")
	}
	err := installForUser(t.Context(), &bytes.Buffer{}, "nobody")
	if err == nil || !strings.Contains(err.Error(), "as yourself") {
		t.Errorf("err = %v, want the run-it-as-yourself next step", err)
	}
}
