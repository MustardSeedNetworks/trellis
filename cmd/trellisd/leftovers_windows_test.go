// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// The service checks its whole data directory before it starts, and refuses a
// file with a second name.
func TestLeftoversDoNotKeepTheServiceFromStarting(t *testing.T) {
	trust := currentUserTrust(t)
	dir := filepath.Join(t.TempDir(), "data")
	if err := securedir.Ensure(dir, trust); err != nil {
		t.Fatal(err)
	}
	if err := securedir.WriteFile(filepath.Join(dir, survey.DatabaseName), []byte("surveys"), trust); err != nil {
		t.Fatal(err)
	}
	leftovers, _ := leaveScratch(t, dir)
	if err := securedir.Verify(dir, trust); err == nil {
		t.Fatal("the leftovers are accepted, so the test proves nothing")
	}
	if _, err := verifyDataDir(dir, trust); err != nil {
		t.Errorf("verifyDataDir = %v, want the directory accepted", err)
	}
	for _, left := range leftovers {
		if _, err := os.Lstat(filepath.Join(dir, left)); !os.IsNotExist(err) {
			t.Errorf("%s was left: %v", left, err)
		}
	}
}

// The key of the service is kept from administrators, who make the backup.
func TestBackupHasTheKeyThatOnlyTheServiceReads(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	certs, err := os.OpenRoot(filepath.Join(dataDir, certDirName))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = certs.Close() }()
	content, err := certs.ReadFile(httpserver.DefaultKeyFileName)
	if err != nil {
		t.Fatal(err)
	}
	if err = certs.Remove(httpserver.DefaultKeyFileName); err != nil {
		t.Fatal(err)
	}
	key, err := securedir.CreateKey(certs, httpserver.DefaultKeyFileName, serviceTrust)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = key.Write(content); err != nil {
		t.Fatal(err)
	}
	if err = key.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.ReadFile(filepath.Join(dataDir, certDirName, httpserver.DefaultKeyFileName)); err == nil {
		t.Fatal("this account can read the key, so the test proves nothing")
	}

	got := members(t, backupOf(t, dataDir))
	if !bytes.Equal(got[keyName], content) || len(got[certName]) == 0 {
		t.Errorf("the backup has %d bytes of the certificate and %d of the key, want both whole",
			len(got[certName]), len(got[keyName]))
	}
}
