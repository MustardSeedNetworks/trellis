// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/redact"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/supportbundle"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// The secret an operator's environment happens to carry, and one too short to
// scrub by value.
const (
	bundleSecret      = "tr3llis-s3cret-value"
	bundleShortSecret = "short"
	bundleUndoneLog   = "what an undone release logged"
)

func testSources(t *testing.T, logFile string) bundleSources {
	t.Helper()
	return bundleSources{
		now:     time.Date(2026, 12, 21, 10, 15, 0, 0, time.UTC),
		dataDir: t.TempDir(),
		logFile: logFile,
		environ: []string{
			"PATH=/usr/bin",
			envAddr + "=127.0.0.1:9446",
			"TRELLIS_API_TOKEN=" + bundleSecret,
			"TRELLIS_SHORT_TOKEN=" + bundleShortSecret,
		},
		status: func(context.Context) daemonStatus {
			return daemonStatus{Errors: map[string]string{"instance": "no trellisd is running on this data directory"}}
		},
	}
}

// protectedDir is a data directory whose files a daemon trusts. On Windows that
// takes a directory only administrators may write, below ones only they may replace.
// Who may write the temp directory is up to the computer, so this one is made under
// %ProgramData%.
func protectedDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return t.TempDir()
	}
	service, err := apppaths.DataDir() // %ProgramData%\Trellis\data
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(filepath.Dir(filepath.Dir(service)), "trellis-test-"+rand.Text())
	if err = securedir.Ensure(dir, securedir.Options{}); err != nil {
		t.Fatalf("make a protected directory: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// readBundle returns the members of the bundle at path, in archive order.
func readBundle(t *testing.T, path string) ([]string, map[string]string) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	var names []string
	members := map[string]string{}
	err = supportbundle.Read(f, supportbundle.Limits{Entries: 16, EntryBytes: 8 << 20, TotalBytes: 16 << 20},
		func(e supportbundle.Entry) error {
			body, err := io.ReadAll(e.Body)
			names = append(names, e.Name)
			members[e.Name] = string(body)
			return err
		})
	if err != nil {
		t.Fatalf("read bundle: %v", err)
	}
	return names, members
}

func TestWriteSupportBundle(t *testing.T) {
	logFile := filepath.Join(t.TempDir(), "trellisd.log")
	log := "level=INFO msg=started\nlevel=WARN msg=\"upload\" header=" + bundleSecret + "\nlevel=INFO msg=short word " + bundleShortSecret + "\n"
	if err := os.WriteFile(logFile, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	src := testSources(t, logFile)
	src.dataDir = protectedDir(t)
	for _, name := range update.NeverExported() {
		writeFile(t, src.dataDir, name, bundleUndoneLog)
	}
	t.Chdir(t.TempDir())
	path, err := writeSupportBundle(t.Context(), "", src)
	if err != nil {
		t.Fatalf("writeSupportBundle: %v", err)
	}

	if path != "trellis-support-20261221T101500Z.tar.gz" {
		t.Errorf("default name = %q", path)
	}
	// Windows has no permission bits to assert; the file's ACL is inherited.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("bundle mode = %v, want 0600", info.Mode().Perm())
		}
	}

	names, members := readBundle(t, path)
	wantNames := []string{memberManifest, memberConfig, memberStatus, memberPlatform, memberLog}
	if !slices.Equal(names, wantNames) {
		t.Fatalf("members = %v, want %v", names, wantNames)
	}
	for name, body := range members {
		if strings.Contains(body, bundleSecret) {
			t.Errorf("%s carries the secret value: %q", name, body)
		}
		if strings.Contains(body, bundleUndoneLog) {
			t.Errorf("%s carries what an undone release logged: %q", name, body)
		}
	}
	if !strings.Contains(members[memberLog], "short word "+bundleShortSecret) {
		t.Errorf("log lost a value shorter than minScrubLen: %q", members[memberLog])
	}

	var manifest bundleManifest
	if err := json.Unmarshal([]byte(members[memberManifest]), &manifest); err != nil {
		t.Fatalf("manifest: %v", err)
	}
	if !slices.Equal(manifest.Members, wantNames[1:]) || len(manifest.Missing) != 0 ||
		manifest.CollectedAt != "2026-12-21T10:15:00Z" || manifest.Build.Product != "trellis" ||
		manifest.DataDir != src.dataDir || manifest.LogFile != logFile {
		t.Errorf("manifest = %+v", manifest)
	}

	var config bundleConfig
	if err := json.Unmarshal([]byte(members[memberConfig]), &config); err != nil {
		t.Fatalf("config: %v", err)
	}
	wantEnv := map[string]string{
		envAddr:               "127.0.0.1:9446",
		"TRELLIS_API_TOKEN":   redact.Placeholder,
		"TRELLIS_SHORT_TOKEN": redact.Placeholder,
	}
	if len(config.Environment) != len(wantEnv) {
		t.Errorf("environment = %v, want %v", config.Environment, wantEnv)
	}
	for name, want := range wantEnv {
		if config.Environment[name] != want {
			t.Errorf("environment[%s] = %q, want %q", name, config.Environment[name], want)
		}
	}
	if config.Effective.Addr != "127.0.0.1:9446" || config.Effective.DataDir != src.dataDir || config.Effective.TLSCert == "" {
		t.Errorf("effective = %+v", config.Effective)
	}
	if config.Update == nil || config.Update.Mode == "" {
		t.Errorf("config update = %+v, want the default update choice", config.Update)
	}
	if len(config.Errors) != 0 {
		t.Errorf("config errors = %v, want none", config.Errors)
	}
}

// What the bundle could not collect is recorded in it, not fatal to it.
func TestWriteSupportBundleRecordsWhatIsMissing(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "trellisd.log")
	for _, tc := range []struct {
		name    string
		logFile string
		why     string
	}{
		{"journal only", "", "journalctl -u trellisd"},
		{"no log file yet", absent, "no log file at " + absent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bundle.tar.gz")
			if _, err := writeSupportBundle(t.Context(), path, testSources(t, tc.logFile)); err != nil {
				t.Fatalf("writeSupportBundle: %v", err)
			}
			names, members := readBundle(t, path)
			if slices.Contains(names, memberLog) {
				t.Errorf("members = %v, want no log", names)
			}
			var manifest bundleManifest
			if err := json.Unmarshal([]byte(members[memberManifest]), &manifest); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(manifest.Missing[memberLog], tc.why) {
				t.Errorf("missing[%s] = %q, want it to say %q", memberLog, manifest.Missing[memberLog], tc.why)
			}
			var status daemonStatus
			if err := json.Unmarshal([]byte(members[memberStatus]), &status); err != nil {
				t.Fatal(err)
			}
			if status.Running || status.Errors["instance"] == "" {
				t.Errorf("status = %+v, want the daemon recorded as not running", status)
			}
		})
	}
}

// A bundle never replaces a file: the operator may have meant to keep it, or
// it may be a link planted to redirect the write.
func TestWriteSupportBundleRefusesAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bundle.tar.gz")
	if err := os.WriteFile(path, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := writeSupportBundle(t.Context(), path, testSources(t, "")); err == nil {
		t.Fatal("writeSupportBundle over an existing file succeeded")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "keep me" {
		t.Errorf("existing file = %q (%v), want it untouched", got, err)
	}
}

func TestLogTail(t *testing.T) {
	line := strings.Repeat("x", 99) + "\n"
	for _, tc := range []struct {
		name  string
		size  int
		lines int
	}{
		{"small log is whole", 3 * len(line), 3},
		{"exactly the cap is whole", maxLogTail, maxLogTail / len(line)},
		{"over the cap keeps the end from a whole line", maxLogTail + 50*len(line) + 37, maxLogTail / len(line)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "trellisd.log")
			// A partial line first, so a cut inside it shows.
			body := strings.Repeat("p", tc.size%len(line)) + strings.Repeat(line, tc.size/len(line))
			body += "last line\n"
			if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}

			tail, why := logTail(path)
			if why != "" {
				t.Fatalf("logTail: %s", why)
			}
			if len(tail) > maxLogTail {
				t.Errorf("tail is %d bytes, over the %d cap", len(tail), maxLogTail)
			}
			if !strings.HasSuffix(tail, "last line\n") {
				t.Errorf("tail does not end with the log's last line")
			}
			if len(body) > maxLogTail && !strings.HasPrefix(tail, line) {
				t.Errorf("tail starts %q, want a whole line", tail[:20])
			}
			if got := strings.Count(tail, "\n"); got < tc.lines-1 {
				t.Errorf("tail holds %d lines, want about %d", got, tc.lines)
			}
		})
	}
}

// With nothing holding the data directory, the bundle says so without
// creating anything there.
func TestProbeDaemonRecordsNoDaemon(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	status := probeDaemon(t.Context(), dataDir, filepath.Join(dataDir, "absent.crt"), "")
	if status.Running || status.Errors["instance"] == "" {
		t.Errorf("status = %+v, want not running with the reason", status)
	}
	if _, err := os.Stat(dataDir); !os.IsNotExist(err) {
		t.Errorf("probe created the data directory (stat: %v)", err)
	}
}

// The status fetch trusts only the daemon's own certificate and keeps a 503
// readiness report as an answer.
func TestFetchDaemonStatus(t *testing.T) {
	pair, err := httpserver.SelfSignedCertificate(certOptions())
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case buildinfo.Path:
			_, _ = io.WriteString(w, `{"product":"trellis","version":"v1.2.3"}`)
		case api.ReadyPath:
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"status":"not_ready","checks":{"operatorAccount":{"status":"error","error":"operator account is not set up"}}}`)
		default:
			http.NotFound(w, r)
		}
	}))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	trusted := filepath.Join(t.TempDir(), "server.crt")
	if err := os.WriteFile(trusted, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pair.Certificate[0]}), 0o600); err != nil {
		t.Fatal(err)
	}
	other := writeCert(t, certOptions())

	for _, tc := range []struct {
		name      string
		certPath  string
		wantReady int
		wantErr   bool
	}{
		{"the daemon's certificate", trusted, http.StatusServiceUnavailable, false},
		{"another certificate", other, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := daemonClient(tc.certPath, srv.Listener.Addr().String())
			if err != nil {
				t.Fatalf("daemonClient: %v", err)
			}
			status := daemonStatus{Errors: map[string]string{}}
			fetchDaemonStatus(t.Context(), client, &status)

			if tc.wantErr {
				if status.Errors["version"] == "" || status.Errors["ready"] == "" || status.Version != nil {
					t.Errorf("status = %+v, want both reads refused", status)
				}
				return
			}
			if len(status.Errors) != 0 || status.ReadyCode != tc.wantReady ||
				!strings.Contains(string(status.Version), `"v1.2.3"`) || !strings.Contains(string(status.Ready), "not_ready") {
				t.Errorf("status = %+v (version %s, ready %s)", status, status.Version, status.Ready)
			}
		})
	}
}
