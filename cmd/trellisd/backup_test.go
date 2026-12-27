// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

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
	"update-answered.json":            `{"version":"1.0.0"}`,
	"update-held-room":                "room",
	"update-room-asked.json":          "{}",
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
	certs := filepath.Join(dataDir, certDirName)
	if _, err = httpserver.EnsureCertificate(nil, filepath.Join(certs, httpserver.DefaultCertFileName),
		filepath.Join(certs, httpserver.DefaultKeyFileName), certOptions()); err != nil {
		t.Fatalf("EnsureCertificate: %v", err)
	}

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
	for _, name := range update.NeverExported() {
		writeFile(t, dataDir, name, "what an undone release logged")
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

// members reads an archive back into the names and contents of its state,
// leaving out the manifest that must lead it.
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
	if got[manifestName] == nil {
		t.Fatalf("the archive has no %s", manifestName)
	}
	delete(got, manifestName)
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
	if _, err := restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits()); err != nil {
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

	changes, err := restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits())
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
	manifest := tarEntry{manifestName, tar.TypeReg, `{"format":1}`}
	good := tarEntry{update.SettingsName, tar.TypeReg, `{"mode":"off","source":"github"}`}
	tests := []struct {
		name    string
		entries []tarEntry
		want    error
	}{
		{"empty", []tarEntry{manifest}, errEmptyArchive},
		{"no manifest", []tarEntry{good}, supportbundle.ErrArchive},
		{"a later format", []tarEntry{{manifestName, tar.TypeReg, `{"format":2}`}, good}, supportbundle.ErrArchive},
		{"an unreadable manifest", []tarEntry{{manifestName, tar.TypeReg, "format 1"}, good}, supportbundle.ErrArchive},
		{"a second manifest", []tarEntry{manifest, good, manifest}, supportbundle.ErrArchive},
		{"a damaged survey database", []tarEntry{manifest, good, {"surveys.db", tar.TypeReg, "not a database"}}, supportbundle.ErrArchive},
		{"approvals", []tarEntry{manifest, good, {captureadapter.ApprovalsFile, tar.TypeReg, "wlan0 monitor\n"}}, supportbundle.ErrArchive},
		{"setup token", []tarEntry{manifest, good, {"setup/code", tar.TypeReg, "code"}}, supportbundle.ErrArchive},
		{"update request", []tarEntry{manifest, good, {update.RequestName, tar.TypeReg, "{}"}}, supportbundle.ErrArchive},
		{"journal", []tarEntry{manifest, good, {"surveys.db-wal", tar.TypeReg, "log"}}, supportbundle.ErrArchive},
		{"hidden", []tarEntry{manifest, good, {"auth/.credential.key", tar.TypeReg, "key"}}, supportbundle.ErrArchive},
		{"bare state directory", []tarEntry{manifest, good, {"certs", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"parent", []tarEntry{manifest, good, {"certs/../../escape", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"absolute", []tarEntry{manifest, good, {"/certs/key.pem", tar.TypeReg, "x"}}, supportbundle.ErrArchive},
		{"symlink", []tarEntry{manifest, good, {"certs/key.pem", tar.TypeSymlink, ""}}, supportbundle.ErrArchive},
		{"directory", []tarEntry{manifest, good, {"certs/", tar.TypeDir, ""}}, supportbundle.ErrArchive},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dataDir := t.TempDir()
			writeFile(t, dataDir, update.SettingsName, "live")

			_, err := restoreState(t.Context(), bytes.NewReader(tarArchive(t, tc.entries...)), dataDir, archiveLimits())
			if !errors.Is(err, tc.want) {
				t.Fatalf("restore = %v, want %v", err, tc.want)
			}
			if got := tree(t, dataDir); len(got) != 1 || got[update.SettingsName] != "live" {
				t.Errorf("after a refused archive the data directory holds %q", got)
			}
		})
	}
}

// tree is every file under dir but the instance lock, by slash-separated name.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := fs.WalkDir(os.DirFS(dir), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || name == instance.LockFileName {
			return err
		}
		body, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		got[name] = string(body)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// newerState is a live install that differs from the one seedState leaves, so
// that a restore which stopped halfway would show.
func newerState(t *testing.T) (dataDir string, before map[string]string) {
	t.Helper()
	dataDir = t.TempDir()
	seedState(t, dataDir)
	writeFile(t, dataDir, certDirName+"/"+httpserver.DefaultCertFileName, "a newer certificate")
	writeFile(t, dataDir, certDirName+"/stale.pem", "a file the backup never had")
	return dataDir, tree(t, dataDir)
}

func TestADamagedArchiveChangesNothing(t *testing.T) {
	source := t.TempDir()
	seedState(t, source)
	archive := backupOf(t, source)
	flipped := bytes.Clone(archive)
	flipped[len(flipped)/2] ^= 0xff

	for name, body := range map[string][]byte{
		"cut short":     archive[:len(archive)-1],
		"a flipped bit": flipped,
	} {
		t.Run(name, func(t *testing.T) {
			dataDir, before := newerState(t)
			if _, err := restoreState(t.Context(), bytes.NewReader(body), dataDir, archiveLimits()); err == nil {
				t.Fatal("a damaged archive was restored")
			}
			if after := tree(t, dataDir); !maps.Equal(after, before) {
				t.Errorf("a damaged archive changed the data directory: %q, was %q", names(after), names(before))
			}
		})
	}
}

// TestARestoreThatFailsHalfwayPutsEverythingBack fails the swap itself: the
// credential store is already replaced when a certificate cannot be.
func TestARestoreThatFailsHalfwayPutsEverythingBack(t *testing.T) {
	source := t.TempDir()
	seedState(t, source)
	archive := backupOf(t, source)
	dataDir, before := newerState(t)

	// Everything is staged once the archive has been read to its end, and
	// nothing is swapped until then. One byte at a time, or the end would be
	// buffered before the certificates are staged.
	lost := 0
	reader := io.MultiReader(iotest.OneByteReader(bytes.NewReader(archive)), readerFunc(func([]byte) (int, error) {
		staged, err := filepath.Glob(filepath.Join(dataDir, certDirName, ".*"))
		if err != nil {
			return 0, err
		}
		for _, name := range staged {
			if err = os.Remove(name); err != nil {
				return 0, err
			}
			lost++
		}
		return 0, io.EOF
	}))

	_, err := restoreState(t.Context(), reader, dataDir, archiveLimits())
	if lost == 0 {
		t.Fatal("no staged certificate was found; the test proves nothing")
	}
	if err == nil || !strings.Contains(err.Error(), "install "+certDirName) {
		t.Fatalf("restore = %v, want installing a certificate to fail", err)
	}
	if after := tree(t, dataDir); !maps.Equal(after, before) {
		t.Errorf("a failed restore left the data directory as %q, was %q", names(after), names(before))
	}
}

type readerFunc func([]byte) (int, error)

func (f readerFunc) Read(p []byte) (int, error) { return f(p) }

func names(files map[string]string) []string { return slices.Sorted(maps.Keys(files)) }

// A session lives in the daemon's memory under a key it draws at each start,
// and a restore runs only while the daemon is stopped, so none outlives one:
// not even when the archive holds the very account that signed in.
func TestARestoreEndsEverySession(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)

	before := daemonMux(t, dataDir)
	body, err := json.Marshal(map[string]string{"username": testUsername, "password": testPassword})
	if err != nil {
		t.Fatal(err)
	}
	login := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	before.ServeHTTP(login, request)
	cookies := login.Result().Cookies()
	if login.Code != http.StatusOK || len(cookies) == 0 {
		t.Fatalf("login = %d with %d cookies: %s", login.Code, len(cookies), login.Body)
	}
	if code := refresh(t, before, cookies); code != http.StatusOK {
		t.Fatalf("refresh before the restore = %d, want %d; the test proves nothing", code, http.StatusOK)
	}

	archive := backupOf(t, dataDir)
	if _, err = restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits()); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if code := refresh(t, daemonMux(t, dataDir), cookies); code != http.StatusUnauthorized {
		t.Errorf("refresh after the restore = %d, want %d", code, http.StatusUnauthorized)
	}
}

// daemonMux is the auth surface of a daemon started on dataDir.
func daemonMux(t *testing.T, dataDir string) *http.ServeMux {
	t.Helper()
	store, err := auth.OpenStore(dataDir, testTrust(t))
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	gate, err := auth.NewGate(dataDir, store, testTrust(t))
	if err != nil {
		t.Fatalf("NewGate: %v", err)
	}
	t.Cleanup(gate.Close)
	mux := http.NewServeMux()
	gate.RegisterRoutes(mux)
	return mux
}

func refresh(t *testing.T, mux http.Handler, cookies []*http.Cookie) int {
	t.Helper()
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/refresh", nil)
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response.Code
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
	_, restoreErr := restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits())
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

	// A destination that cannot be created tells the two orders apart:
	// creating the archive first fails on the path instead of naming the daemon.
	output := filepath.Join(t.TempDir(), "absent", "backup.tar.gz")
	_, _, err = writeBackup(t.Context(), output)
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
	manager, err := survey.NewManager(scratch, nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	if err = manager.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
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
	if info, _ := os.Stat(output); runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("archive mode = %v, want 0600", info.Mode().Perm())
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

// The clock stands still in the test: only a sleep would move it.
func TestTwoArchivesInTheSameSecond(t *testing.T) {
	for command, prefix := range map[string]string{"backup": "trellis-backup-", "support-bundle": "trellis-support-"} {
		t.Run(command, func(t *testing.T) {
			dataDir := t.TempDir()
			t.Setenv(envDataDir, dataDir)
			writeFile(t, dataDir, update.SettingsName, `{"mode":"off","source":"github"}`)
			t.Chdir(t.TempDir())
			synctest.Test(t, func(t *testing.T) {
				stem := prefix + time.Now().UTC().Format("20060102T150405Z")
				for _, want := range []string{stem + ".tar.gz", stem + "-2.tar.gz", stem + "-3.tar.gz"} {
					var stdout, stderr bytes.Buffer
					if code, _ := handleArgs([]string{command}, nil, &stdout, &stderr); code != exitOK {
						t.Fatalf("%s = %d, stderr %q", command, code, stderr.String())
					}
					if !strings.Contains(stdout.String(), want) {
						t.Errorf("printed %q, want it to name %s", stdout.String(), want)
					}
					if info, err := os.Stat(want); err != nil || info.Size() == 0 {
						t.Errorf("%s: %v, %v; want an archive", want, info, err)
					}
				}
			})
		})
	}
}

func TestBackupNamesTheOperatorsCertificateFiles(t *testing.T) {
	dataDir, outside := t.TempDir(), t.TempDir()
	t.Setenv(envDataDir, dataDir)
	writeFile(t, dataDir, certDirName+"/site.crt", "x")
	writeFile(t, outside, "site.key", "x")
	cert, key := filepath.Join(dataDir, certDirName, "site.crt"), filepath.Join(outside, "site.key")
	t.Setenv(envTLSCert, cert)
	t.Setenv(envTLSKey, key)
	var stdout, stderr bytes.Buffer
	output := filepath.Join(t.TempDir(), "state.tar.gz")
	if code, _ := handleArgs([]string{"backup", "-o", output}, nil, &stdout, &stderr); code != exitOK {
		t.Fatalf("backup = %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), key+" is not in it") || strings.Contains(stdout.String(), cert) {
		t.Errorf("printed %q; want the key named, and not the certificate, which is in the archive", &stdout)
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

// What a backup holds is read as the daemon will read it, on both ways.
func TestBackupAndRestoreRefuseWhatThisVersionCannotRead(t *testing.T) {
	broken := map[string]struct{ file, content string }{
		"account":       {"auth/credentials.sealed", "sealed by a later version"},
		"account's key": {"auth/credential.key", `{"version":2}`},
		"certificate":   {certDirName + "/" + httpserver.DefaultCertFileName, "certificate"},
		"update choice": {update.SettingsName, `{"format":2,"mode":"sometimes"}`},
	}
	for name, tc := range broken {
		t.Run(name, func(t *testing.T) {
			source := t.TempDir()
			seedState(t, source)
			good := members(t, backupOf(t, source))
			writeFile(t, source, tc.file, tc.content)
			var archive bytes.Buffer
			if err := backupState(t.Context(), source, &archive, archiveLimits()); err == nil || archive.Len() != 0 {
				t.Errorf("backup = %v with %d bytes written, want a refusal and none", err, archive.Len())
			}

			entries := []tarEntry{{manifestName, tar.TypeReg, `{"format":1}`}}
			for _, file := range slices.Sorted(maps.Keys(good)) {
				body := string(good[file])
				if file == tc.file {
					body = tc.content
				}
				entries = append(entries, tarEntry{file, tar.TypeReg, body})
			}
			dataDir := t.TempDir()
			seedState(t, dataDir)
			before := tree(t, dataDir)
			if _, err := restoreState(t.Context(), bytes.NewReader(tarArchive(t, entries...)), dataDir, archiveLimits()); err == nil {
				t.Error("restore = nil, want a refusal")
			}
			if !maps.Equal(before, tree(t, dataDir)) {
				t.Error("a refused restore changed the data")
			}
		})
	}
}

func TestAnUpdateChoiceSetAsideIsKept(t *testing.T) {
	dataDir := t.TempDir()
	seedState(t, dataDir)
	archived := update.SettingsName + ".unread-20261226T120000Z"
	writeFile(t, dataDir, archived, "of a later version")
	archive := backupOf(t, dataDir)
	if err := os.Remove(filepath.Join(dataDir, archived)); err != nil {
		t.Fatal(err)
	}
	since := update.SettingsName + ".unread-20261227T120000Z"
	writeFile(t, dataDir, since, "damaged since")
	if _, err := restoreState(t.Context(), bytes.NewReader(archive), dataDir, archiveLimits()); err != nil {
		t.Fatal(err)
	}
	after := tree(t, dataDir)
	if after[archived] != "of a later version" || after[since] != "damaged since" {
		t.Errorf("set aside = %q and %q, want both kept", after[archived], after[since])
	}
}
