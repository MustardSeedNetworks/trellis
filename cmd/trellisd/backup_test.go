// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/password"
	"github.com/MustardSeedNetworks/roots/pkg/setupcode"
	"github.com/MustardSeedNetworks/roots/pkg/supportbundle"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// excludedFiles are what a data directory holds beside the managed state; a
// backup never carries them and a restore never touches them.
var excludedFiles = map[string]string{
	"setup/code":                      "one-time setup code",
	"recovery/token":                  "one-time recovery token",
	captureadapter.ApprovalsFile:      "wlan0 monitor\n",
	captureadapter.SelectionFile:      "wlan0 monitor\n",
	update.RequestName:                `{"requested":true}`,
	update.StatusName:                 `{"outcome":"ok"}`,
	".surveys-backup-left-by-a-crash": "hidden",
}

// seedState fills dataDir the way a set-up daemon leaves it: a claimed
// operator account, a TLS pair, the update choice, one survey, and the files
// a backup leaves out.
func seedState(t *testing.T, dataDir string) {
	t.Helper()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	if err = auth.Claim(t.Context(), store, testUsername, testPassword, password.Hash); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if err = update.SaveSetupChoice(dataDir, setupcode.UpdatesOn); err != nil {
		t.Fatalf("SaveSetupChoice: %v", err)
	}
	writeFile(t, dataDir, certDirName+"/"+httpserver.DefaultCertFileName, "certificate")
	writeFile(t, dataDir, certDirName+"/"+httpserver.DefaultKeyFileName, "private key")

	manager, err := survey.NewManager(dataDir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if _, err = manager.CreateSurvey("Lobby", "ground floor", "", survey.TypePassive); err != nil {
		t.Fatalf("CreateSurvey: %v", err)
	}
	if err = manager.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	for name, body := range excludedFiles {
		writeFile(t, dataDir, name, body)
	}
}

// writeFile writes body as name, slash-separated, under dir, creating the
// directories above it owner-only as the daemon does.
func writeFile(t *testing.T, dir, name, body string) {
	t.Helper()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	name = filepath.FromSlash(name)
	if err = root.MkdirAll(filepath.Dir(name), 0o700); err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile(name, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func backupOf(t *testing.T, dataDir string) []byte {
	t.Helper()
	var archive bytes.Buffer
	if err := backupState(t.Context(), dataDir, &archive, archiveLimits()); err != nil {
		t.Fatalf("backup: %v", err)
	}
	return archive.Bytes()
}

// members reads an archive back into its member names and contents.
func members(t *testing.T, archive []byte) map[string][]byte {
	t.Helper()
	got := map[string][]byte{}
	err := supportbundle.Read(bytes.NewReader(archive), archiveLimits(), func(entry supportbundle.Entry) error {
		body, err := io.ReadAll(entry.Body)
		got[entry.Name] = body
		return err
	})
	if err != nil {
		t.Fatalf("read the archive: %v", err)
	}
	return got
}

func surveyNames(t *testing.T, dataDir string) []string {
	t.Helper()
	manager, err := survey.NewManager(dataDir, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	defer func() { _ = manager.Close() }()
	if err = manager.LoadSurveys(); err != nil {
		t.Fatalf("LoadSurveys: %v", err)
	}
	var names []string
	for _, s := range manager.ListSurveys() {
		names = append(names, s.Name)
	}
	return names
}

func TestBackupCarriesExactlyTheManagedState(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)

	archive := backupOf(t, dataDir)
	var names []string
	for name := range members(t, archive) {
		names = append(names, name)
	}
	slices.Sort(names)
	want := []string{
		"auth/credential.key", "auth/credentials.sealed",
		"certs/server.crt", "certs/server.key",
		"surveys.db", "update.json",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("backup carries %q, want %q", names, want)
	}
	if again := backupOf(t, dataDir); !bytes.Equal(archive, again) {
		t.Error("two backups of unchanged state differ")
	}
}

func TestRestoreBringsBackABackupAfterTheStateIsLost(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	archive := backupOf(t, dataDir)

	for _, name := range []string{"auth", certDirName, "surveys.db", update.SettingsName} {
		if err := os.RemoveAll(filepath.Join(dataDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := restoreState(bytes.NewReader(archive), dataDir, archiveLimits()); err != nil {
		t.Fatalf("restore: %v", err)
	}

	for name, want := range members(t, archive) {
		if got, _ := os.ReadFile(filepath.Join(dataDir, filepath.FromSlash(name))); !bytes.Equal(got, want) {
			t.Errorf("restored %s differs from the archived one", name)
		}
	}
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore after restore: %v", err)
	}
	if claimed, claimErr := auth.Claimed(store); claimErr != nil || !claimed {
		t.Fatalf("Claimed after restore = %v, %v; want the operator account back", claimed, claimErr)
	}
	if got := surveyNames(t, dataDir); !slices.Equal(got, []string{"Lobby"}) {
		t.Errorf("surveys after restore = %q, want [Lobby]", got)
	}
	settings, err := update.LoadSettings(dataDir)
	if err != nil || settings.Mode != update.ModeCheck {
		t.Errorf("update settings after restore = %+v, %v; want mode check", settings, err)
	}
	if runtime.GOOS != "windows" {
		for name, want := range map[string]os.FileMode{
			"auth":                    0o700,
			"auth/credentials.sealed": 0o600,
			"certs/server.key":        0o600,
			"surveys.db":              0o600,
			update.SettingsName:       0o640,
		} {
			info, statErr := os.Stat(filepath.Join(dataDir, filepath.FromSlash(name)))
			if statErr != nil || info.Mode().Perm() != want {
				t.Errorf("%s restored as %v (%v), want %v", name, info.Mode().Perm(), statErr, want)
			}
		}
	}
}

func TestRestoreReplacesOnlyTheManagedState(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	archive := backupOf(t, dataDir)

	writeFile(t, dataDir, certDirName+"/stale.pem", "a pair the backup never had")
	writeFile(t, dataDir, "surveys.db-wal", "a log from another database")
	writeFile(t, dataDir, "surveys.db-journal", "a journal from another database")

	changes, err := restoreState(bytes.NewReader(archive), dataDir, archiveLimits())
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	for _, want := range []string{"restored surveys.db", "removed certs/stale.pem", "removed surveys.db-wal", "removed surveys.db-journal"} {
		if !slices.Contains(changes, want) {
			t.Errorf("restore reported %q, want it to include %q", changes, want)
		}
	}
	for _, gone := range []string{"certs/stale.pem", "surveys.db-wal", "surveys.db-journal"} {
		if _, statErr := os.Lstat(filepath.Join(dataDir, filepath.FromSlash(gone))); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("%s survived the restore", gone)
		}
	}
	for name, body := range excludedFiles {
		if got, _ := os.ReadFile(filepath.Join(dataDir, filepath.FromSlash(name))); string(got) != body {
			t.Errorf("restore changed %s to %q", name, got)
		}
	}
	if _, statErr := os.Lstat(filepath.Join(dataDir, instance.LockFileName)); statErr != nil {
		t.Errorf("the instance lock file: %v", statErr)
	}
	if got := surveyNames(t, dataDir); !slices.Equal(got, []string{"Lobby"}) {
		t.Errorf("surveys after restore = %q, want [Lobby]", got)
	}
}

type tarEntry struct {
	name     string
	typeflag byte
	body     string
}

func tarArchive(t *testing.T, entries ...tarEntry) []byte {
	t.Helper()
	var out bytes.Buffer
	gz := gzip.NewWriter(&out)
	tw := tar.NewWriter(gz)
	for _, e := range entries {
		header := &tar.Header{Name: e.name, Typeflag: e.typeflag, Mode: 0o600, Size: int64(len(e.body))}
		if e.typeflag != tar.TypeReg {
			header.Size, header.Linkname = 0, "/etc/passwd"
		}
		if err := tw.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(e.body)); e.typeflag == tar.TypeReg && err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestRestoreRefusesAnArchiveItDidNotWrite(t *testing.T) {
	good := tarEntry{update.SettingsName, tar.TypeReg, `{"mode":"off","source":"github"}`}
	tests := []struct {
		name    string
		entries []tarEntry
		want    error
	}{
		{"empty", nil, errEmptyArchive},
		{"approvals", []tarEntry{good, {captureadapter.ApprovalsFile, tar.TypeReg, "wlan0 monitor\n"}}, supportbundle.ErrArchive},
		{"setup token", []tarEntry{good, {"setup/code", tar.TypeReg, "code"}}, supportbundle.ErrArchive},
		{"update request", []tarEntry{good, {update.RequestName, tar.TypeReg, "{}"}}, supportbundle.ErrArchive},
		{"journal", []tarEntry{good, {"surveys.db-wal", tar.TypeReg, "log"}}, supportbundle.ErrArchive},
		{"hidden", []tarEntry{good, {"auth/.credential.key", tar.TypeReg, "key"}}, supportbundle.ErrArchive},
		{"bare state directory", []tarEntry{good, {"certs", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"parent", []tarEntry{good, {"certs/../../escape", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"absolute", []tarEntry{good, {"/certs/key.pem", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"symlink", []tarEntry{good, {"certs/key.pem", tar.TypeSymlink, ""}}, supportbundle.ErrArchive},
		{"directory", []tarEntry{good, {"certs/", tar.TypeDir, ""}}, supportbundle.ErrArchive},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			writeFile(t, dataDir, update.SettingsName, "live")

			_, err := restoreState(bytes.NewReader(tarArchive(t, tc.entries...)), dataDir, archiveLimits())
			if !errors.Is(err, tc.want) {
				t.Fatalf("restore = %v, want %v", err, tc.want)
			}
			if got, _ := os.ReadFile(filepath.Join(dataDir, update.SettingsName)); string(got) != "live" {
				t.Errorf("a refused archive changed update.json to %q", got)
			}
		})
	}
}

func TestBackupAndRestoreRefuseWhileTheDaemonRuns(t *testing.T) {
	dataDir := t.TempDir()
	writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
	archive := backupOf(t, dataDir)

	lock, err := instance.Acquire(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Release() })

	backupErr := backupState(t.Context(), dataDir, io.Discard, archiveLimits())
	_, restoreErr := restoreState(bytes.NewReader(archive), dataDir, archiveLimits())
	for verb, err := range map[string]error{"backup": backupErr, "restore": restoreErr} {
		if _, held := errors.AsType[*instance.HeldError](err); !held || !strings.Contains(err.Error(), "stop the trellisd service first") {
			t.Errorf("%s under a running daemon = %v; want it refused, naming the service to stop", verb, err)
		}
	}
}

// Refused before the archive exists: once the process is the service account
// it may not remove a file root created, so the refusal must not leave one.
func TestBackupUnderARunningDaemonLeavesNoArchive(t *testing.T) {
	dataDir := t.TempDir()
	writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
	t.Setenv(envDataDir, dataDir)
	lock, err := instance.Acquire(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Release() })

	// An unwritable destination tells the two orders apart: creating the
	// archive first fails on the directory instead of naming the daemon.
	outDir := t.TempDir()
	if err := os.Chmod(outDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(outDir, 0o700) })
	output := filepath.Join(outDir, "backup.tar.gz")
	_, err = writeBackup(t.Context(), output)
	if _, held := errors.AsType[*instance.HeldError](err); !held {
		t.Fatalf("writeBackup under a running daemon = %v, want HeldError", err)
	}
	if _, statErr := os.Stat(output); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("archive after a refused backup: stat = %v, want not exist", statErr)
	}
}

func TestBackupRefusesStateARestoreWouldRefuse(t *testing.T) {
	dataDir := t.TempDir()
	writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
	writeFile(t, dataDir, certDirName+"/"+httpserver.DefaultKeyFileName, "private key")

	tests := []struct {
		name string
		lim  supportbundle.Limits
	}{
		{"too many files", supportbundle.Limits{Entries: 1, EntryBytes: 1 << 20, TotalBytes: 1 << 20}},
		{"a file too large", supportbundle.Limits{Entries: 10, EntryBytes: 4, TotalBytes: 1 << 20}},
		{"too large in all", supportbundle.Limits{Entries: 10, EntryBytes: 1 << 20, TotalBytes: 40}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var archive bytes.Buffer
			err := backupState(t.Context(), dataDir, &archive, tc.lim)
			if err == nil || !strings.Contains(err.Error(), "a restore accepts") {
				t.Fatalf("backup = %v, want it refused as more than a restore accepts", err)
			}
			if archive.Len() != 0 {
				t.Error("a refused backup wrote to the archive")
			}
		})
	}
}

// TestBackupFoldsInTheWriteAheadLog is the unclean stop: the last writes sit
// in surveys.db-wal, which the database file alone does not hold.
func TestBackupFoldsInTheWriteAheadLog(t *testing.T) {
	scratch := t.TempDir()
	conn, err := sql.Open("sqlite", "file:"+filepath.Join(scratch, "surveys.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	conn.SetMaxOpenConns(1)
	for _, stmt := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA wal_autocheckpoint=0",
		"CREATE TABLE probe (note TEXT)",
		"INSERT INTO probe VALUES ('written before the crash')",
	} {
		if _, err = conn.ExecContext(t.Context(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	// Copied while the writer is still open, as a crash would leave them. The
	// shared-memory index is left behind: SQLite rebuilds it from the log.
	dataDir, mainOnly := t.TempDir(), t.TempDir()
	for _, name := range []string{"surveys.db", "surveys.db-wal"} {
		body, readErr := os.ReadFile(filepath.Join(scratch, name))
		if readErr != nil {
			t.Fatal(readErr)
		}
		writeFile(t, dataDir, name, string(body))
		if name == "surveys.db" {
			writeFile(t, mainOnly, name, string(body))
		}
	}
	if note := probe(t, filepath.Join(mainOnly, "surveys.db")); note != "" {
		t.Fatalf("the database file alone already holds %q; the test proves nothing", note)
	}

	archived := members(t, backupOf(t, dataDir))
	if _, ok := archived["surveys.db-wal"]; ok {
		t.Error("the backup carries the write-ahead log")
	}
	restored := t.TempDir()
	writeFile(t, restored, "surveys.db", string(archived["surveys.db"]))
	if note := probe(t, filepath.Join(restored, "surveys.db")); note != "written before the crash" {
		t.Errorf("the archived database holds %q, want the write from the log", note)
	}
}

// probe reads the note TestBackupFoldsInTheWriteAheadLog writes, or "" when
// the database does not have it.
func probe(t *testing.T, path string) string {
	t.Helper()
	conn, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	var note string
	if err = conn.QueryRowContext(t.Context(), "SELECT note FROM probe").Scan(&note); err != nil {
		return ""
	}
	return note
}

func TestBackupCommandWritesAnOwnerOnlyArchiveOnce(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
	output := filepath.Join(t.TempDir(), "state.tar.gz")

	var stdout, stderr bytes.Buffer
	if code, _ := handleArgs([]string{"backup", "-o", output}, nil, &stdout, &stderr); code != exitOK {
		t.Fatalf("backup = %d, stderr %q", code, stderr.String())
	}
	first, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(output); runtime.GOOS != "windows" && info.Mode().Perm() != archiveMode {
		t.Errorf("archive mode = %v, want %v", info.Mode().Perm(), os.FileMode(archiveMode))
	}

	stderr.Reset()
	if code, _ := handleArgs([]string{"backup", "-o", output}, nil, &stdout, &stderr); code != exitFailure {
		t.Fatalf("a second backup to the same file = %d, want %d", code, exitFailure)
	}
	if again, _ := os.ReadFile(output); !bytes.Equal(again, first) {
		t.Error("a refused backup changed the existing archive")
	}

	stdout.Reset()
	if code, _ := handleArgs([]string{"restore", output}, nil, &stdout, &stderr); code != exitOK {
		t.Fatalf("restore = %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "restored update.json") {
		t.Errorf("restore printed %q, want the file it restored", stdout.String())
	}
}

func TestBackupRemovesAnArchiveItCouldNotFinish(t *testing.T) {
	t.Setenv(envDataDir, t.TempDir())
	output := filepath.Join(t.TempDir(), "state.tar.gz")

	var stdout, stderr bytes.Buffer
	if code, _ := handleArgs([]string{"backup", "-o", output}, nil, &stdout, &stderr); code != exitFailure {
		t.Fatalf("backup of an empty data directory = %d, want %d", code, exitFailure)
	}
	if !strings.Contains(stderr.String(), errNothingToBackUp.Error()) {
		t.Errorf("stderr %q does not say there was nothing to back up", stderr.String())
	}
	if _, err := os.Lstat(output); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a failed backup left %s behind", output)
	}
}
