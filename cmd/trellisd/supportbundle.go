// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/redact"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/supportbundle"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
	"github.com/MustardSeedNetworks/trellis/internal/version"
)

const supportBundleUsage = `Usage: trellisd support-bundle [-o FILE]

Writes a support bundle: a gzipped tar of this host's platform, trellisd's
build and settings, the running daemon's status and the end of its log, with
credentials removed. Nothing is sent anywhere; review the file before you
share it. It never reads the operator account, the keys or the survey data.
Run it with the TRELLIS_* environment the daemon uses. On Linux the service
logs to the journal: attach journalctl -u trellisd output separately.

Flags:
`

// The bundle's members.
const (
	memberManifest = "manifest.json"
	memberConfig   = "config.json"
	memberStatus   = "status.json"
	memberPlatform = "platform.txt"
	memberLog      = "logs/trellis.log"
)

const (
	// maxLogTail is how much of the log a bundle carries: the end of it,
	// where the fault being reported is.
	maxLogTail = 4 << 20
	// minScrubLen is the shortest secret value scrubbed from every member by
	// value. Higher than seed's 4: trellis has no secret setting of its own, so
	// a value reaching this is an environment variable whose name merely
	// looks secret, and a short one ("on", "true", a port) would rewrite
	// unrelated words throughout the log. It is still withheld from the
	// configuration by name.
	minScrubLen = 8
	// daemonProbeTimeout bounds the whole status fetch from the running
	// daemon, which is on this host.
	daemonProbeTimeout = 5 * time.Second
	// maxStatusDoc caps each answer read from the daemon: both documents are
	// a few hundred bytes.
	maxStatusDoc = 64 << 10
	// envPrefix marks the environment variables a bundle reports.
	envPrefix = "TRELLIS_"
)

// supportBundleCommand runs `trellisd support-bundle` and returns the exit
// code.
func supportBundleCommand(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("trellisd support-bundle", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("o", "", "the file to write (default trellis-support-<UTC time>.tar.gz here)")
	flags.Usage = func() {
		_, _ = fmt.Fprint(flags.Output(), supportBundleUsage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.SetOutput(stdout)
			flags.Usage()
			return exitOK
		}
		return exitUsage
	}
	if flags.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "trellisd support-bundle: unexpected argument %q\n", flags.Arg(0))
		return exitUsage
	}

	src, err := hostBundleSources()
	if err == nil {
		path := *out
		if path == "" {
			path = defaultBundleName(src.now)
		}
		if err = writeSupportBundle(ctx, path, src); err == nil {
			_, _ = fmt.Fprintf(stdout, "Wrote %s. Review it before you share it.\n", path)
			return exitOK
		}
	}
	_, _ = fmt.Fprintf(stderr, "trellisd support-bundle: %v\n", err)
	return exitFailure
}

func defaultBundleName(now time.Time) string {
	return "trellis-support-" + now.UTC().Format("20060102T150405Z") + ".tar.gz"
}

// bundleSources is what a bundle is collected from, so a test can stand in
// for the host and the running daemon.
type bundleSources struct {
	now     time.Time
	dataDir string
	// logFile is the installed daemon's log; "" means it logs to the journal.
	logFile string
	// environ is the process environment, in os.Environ's form.
	environ []string
	status  func(ctx context.Context) daemonStatus
}

// hostBundleSources resolves the data directory exactly as the daemon does,
// without creating it, and the log the installed daemon writes.
func hostBundleSources() (bundleSources, error) {
	dataDir, _, err := dataDirPath()
	if err != nil {
		return bundleSources{}, err
	}
	logFile, err := apppaths.InstalledLogFile()
	if err != nil {
		return bundleSources{}, err
	}
	return bundleSources{
		now:     time.Now(),
		dataDir: dataDir,
		logFile: logFile,
		environ: os.Environ(),
		status: func(ctx context.Context) daemonStatus {
			return probeDaemon(ctx, dataDir, servedCertPath(dataDir), os.Getenv(envAddr))
		},
	}, nil
}

// bundleManifest is manifest.json: what was collected, when and from where.
type bundleManifest struct {
	CollectedAt string         `json:"collectedAt"`
	Build       buildinfo.Info `json:"build"`
	OS          string         `json:"os"`
	Arch        string         `json:"arch"`
	CPUs        int            `json:"cpus"`
	GoVersion   string         `json:"goVersion"`
	DataDir     string         `json:"dataDir"`
	LogFile     string         `json:"logFile"`
	Members     []string       `json:"members"`
	// Missing names each member left out and why.
	Missing map[string]string `json:"missing,omitempty"`
	// UnreadableSecrets says which secrets could not be read, so that the bundle
	// was not searched for them.
	UnreadableSecrets string `json:"unreadableSecrets,omitempty"`
}

// writeSupportBundle collects the bundle and writes it to path, which must
// not exist: a bundle never replaces a file, which could be one the operator
// meant to keep or a link planted to redirect the write. A failed write
// removes what it created.
func writeSupportBundle(ctx context.Context, path string, src bundleSources) (err error) {
	f, err := securedir.CreateFile(path, serviceDirs())
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(path)
		}
	}()

	bundle := supportbundle.NewBundle(f, nil)
	manifest := bundleManifest{
		CollectedAt: src.now.UTC().Format(time.RFC3339),
		Build:       version.Build(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		CPUs:        runtime.NumCPU(),
		GoVersion:   runtime.Version(),
		DataDir:     src.dataDir,
		LogFile:     src.logFile,
		Missing:     map[string]string{},
	}

	config, secrets := collectConfig(src)
	bundle.Secrets(secrets...)
	codes, err := supportbundle.SecretFiles(auth.PathsFor(src.dataDir).CodeFiles()...)
	if err != nil {
		manifest.UnreadableSecrets = err.Error()
	}
	bundle.Secrets(codes...)
	type member struct{ name, text string }
	var members []member
	for _, m := range []struct {
		name string
		v    any
	}{{memberConfig, config}, {memberStatus, src.status(ctx)}} {
		text, encodeErr := encodeMember(m.v)
		if encodeErr != nil {
			return fmt.Errorf("%s: %w", m.name, encodeErr)
		}
		members = append(members, member{m.name, text})
	}
	members = append(members, member{memberPlatform, platformText()})
	if log, why := logTail(src.logFile); why != "" {
		manifest.Missing[memberLog] = why
	} else {
		members = append(members, member{memberLog, log})
	}
	for _, m := range members {
		manifest.Members = append(manifest.Members, m.name)
	}

	text, err := encodeMember(manifest)
	if err != nil {
		return fmt.Errorf("%s: %w", memberManifest, err)
	}
	if err := bundle.Add(memberManifest, text); err != nil {
		return err
	}
	for _, m := range members {
		if err := bundle.Add(m.name, m.text); err != nil {
			return err
		}
	}
	return bundle.Close()
}

// bundleConfig is config.json: trellis's effective settings. Trellis has no
// configuration file; it is the environment and the few settings the daemon
// keeps under its data directory. The credential store, the TLS key and the survey
// database are never read, and the setup code and the recovery token only to be
// removed from every member.
type bundleConfig struct {
	// Environment is every TRELLIS_ variable set for this command, which is
	// the daemon's only when the command runs with the daemon's environment.
	Environment map[string]string `json:"environment"`
	Effective   effectiveConfig   `json:"effective"`
	Update      *update.Settings  `json:"update,omitempty"`
	// UpdateStatus is the last update attempt, absent when there was none.
	UpdateStatus *update.Status `json:"updateStatus,omitempty"`
	// ApprovedAdapters and SelectedAdapter are in the approvals file's
	// grammar: "wlan1", or "wlan1 monitor".
	ApprovedAdapters []string `json:"approvedAdapters"`
	SelectedAdapter  string   `json:"selectedAdapter,omitempty"`
	// Errors names each setting that could not be read, and why.
	Errors map[string]string `json:"errors,omitempty"`
}

type effectiveConfig struct {
	Addr         string `json:"addr"`
	DataDir      string `json:"dataDir"`
	TLSCert      string `json:"tlsCert"`
	PublicOrigin string `json:"publicOrigin,omitempty"`
}

// collectConfig builds config.json and returns the secret values it withheld.
func collectConfig(src bundleSources) (bundleConfig, []string) {
	cfg := bundleConfig{Environment: map[string]string{}, ApprovedAdapters: []string{}, Errors: map[string]string{}}
	var secrets []string
	for _, kv := range src.environ {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(name, envPrefix) {
			continue
		}
		if redact.Key(name) {
			if len(value) >= minScrubLen {
				secrets = append(secrets, value)
			}
			value = redact.Placeholder
		}
		cfg.Environment[name] = value
	}

	getenv := func(name string) string { return cfg.Environment[name] }
	cfg.Effective = effectiveConfig{
		Addr:         cmp.Or(getenv(envAddr), defaultAddr),
		DataDir:      src.dataDir,
		TLSCert:      cmp.Or(cleanPath(getenv(envTLSCert)), certLocator(src.dataDir).Resolve().CertPath),
		PublicOrigin: getenv(envPublicOrigin),
	}

	if settings, err := update.LoadSettings(src.dataDir); err != nil {
		cfg.Errors["update"] = err.Error()
	} else {
		cfg.Update = &settings
	}
	if status, found, err := update.LoadStatus(src.dataDir); err != nil {
		cfg.Errors["updateStatus"] = err.Error()
	} else if found {
		cfg.UpdateStatus = &status
	}

	adapters := captureadapter.Open(src.dataDir)
	if approved, err := adapters.Approved(); err != nil {
		cfg.Errors["approvedAdapters"] = err.Error()
	} else {
		for _, e := range approved {
			cfg.ApprovedAdapters = append(cfg.ApprovedAdapters, captureadapter.Codec{}.Format(e))
		}
	}
	if selected, ok, err := adapters.Selected(); err != nil {
		cfg.Errors["selectedAdapter"] = err.Error()
	} else if ok {
		cfg.SelectedAdapter = captureadapter.Codec{}.Format(selected)
	}
	return cfg, secrets
}

// daemonStatus is status.json: what the running daemon says about itself, or
// why it could not be asked.
type daemonStatus struct {
	Running bool `json:"running"`
	PID     int  `json:"pid,omitempty"`
	Port    int  `json:"port,omitempty"`
	// Version is the daemon's /__version document.
	Version json.RawMessage `json:"version,omitempty"`
	// Ready is the daemon's readiness report, and ReadyCode its status code.
	Ready     json.RawMessage `json:"ready,omitempty"`
	ReadyCode int             `json:"readyCode,omitempty"`
	// Errors names each step that failed, and why.
	Errors map[string]string `json:"errors,omitempty"`
}

// probeDaemon asks the daemon holding dataDir for its version and readiness.
// It trusts only the certificate at certPath, the one the daemon serves, so
// the answer is the daemon's and not something else on its port.
func probeDaemon(ctx context.Context, dataDir, certPath, addr string) daemonStatus {
	status := daemonStatus{Errors: map[string]string{}}
	info, held, err := instance.Probe(dataDir)
	switch {
	case err != nil:
		status.Errors["instance"] = err.Error()
		return status
	case !held:
		status.Errors["instance"] = "no trellisd is running on this data directory"
		return status
	}
	status.Running, status.PID, status.Port = true, info.PID, info.Port
	if info.Port == 0 {
		status.Errors["instance"] = "the running trellisd has not published its port yet"
		return status
	}

	client, err := daemonClient(certPath, net.JoinHostPort(daemonHost(addr), strconv.Itoa(info.Port)))
	if err != nil {
		status.Errors["certificate"] = err.Error()
		return status
	}
	ctx, cancel := context.WithTimeout(ctx, daemonProbeTimeout)
	defer cancel()
	fetchDaemonStatus(ctx, client, &status)
	return status
}

// daemonHost is the address the daemon answers on: the one TRELLIS_ADDR binds
// when it names a single address, otherwise loopback, which the default and a
// wildcard bind both serve and the generated certificate always names.
func daemonHost(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		if ip := net.ParseIP(host); ip != nil && !ip.IsUnspecified() {
			return host
		}
	}
	return "127.0.0.1"
}

// daemonOrigin is the origin every status request names. The connection goes
// to the daemon's own address whatever the URL says (daemonClient dials it),
// and localhost is the name the generated certificate always carries.
const daemonOrigin = "https://localhost"

// daemonClient reaches the daemon at addr, trusting only the certificate at
// certPath.
func daemonClient(certPath, addr string) (*http.Client, error) {
	pem, err := os.ReadFile(certPath)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no PEM certificate", certPath)
	}
	var dialer net.Dialer
	return &http.Client{
		Transport: &http.Transport{
			Proxy:             nil,
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, addr)
			},
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

// fetchDaemonStatus reads /__version and the readiness report into status,
// recording a failed read rather than stopping at it.
func fetchDaemonStatus(ctx context.Context, client *http.Client, status *daemonStatus) {
	if doc, _, err := getJSON(ctx, client, daemonOrigin+buildinfo.Path); err != nil {
		status.Errors["version"] = err.Error()
	} else {
		status.Version = doc
	}
	// A 503 is an answer: the report says which check failed.
	if doc, code, err := getJSON(ctx, client, daemonOrigin+api.ReadyPath); err != nil {
		status.Errors["ready"] = err.Error()
	} else {
		status.Ready, status.ReadyCode = doc, code
	}
}

func getJSON(ctx context.Context, client *http.Client, url string) (json.RawMessage, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxStatusDoc))
	if err != nil {
		return nil, 0, err
	}
	if !json.Valid(body) {
		return nil, 0, fmt.Errorf("%s answered %d with a body that is not JSON", url, resp.StatusCode)
	}
	return bytes.TrimSpace(body), resp.StatusCode, nil
}

// osReleaseFiles name the OS release on each platform, readable without
// privilege. Windows has no such file; the manifest's os and arch stand.
var osReleaseFiles = map[string][]string{
	"linux":  {"/etc/os-release", "/usr/lib/os-release"},
	"darwin": {"/System/Library/CoreServices/SystemVersion.plist"},
}

// platformText is platform.txt: the facts a support engineer asks first.
func platformText() string {
	var b strings.Builder
	fmt.Fprintf(&b, "os: %s\narch: %s\ncpus: %d\ngo: %s\n", runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), runtime.Version())
	for _, path := range osReleaseFiles[runtime.GOOS] {
		if data, err := os.ReadFile(path); err == nil {
			fmt.Fprintf(&b, "\n%s:\n%s\n", path, strings.TrimSpace(string(data)))
			break
		}
	}
	return b.String()
}

// logTail is the last maxLogTail bytes of the log at path, from the first
// whole line. why says what left it out of the bundle, when it was.
func logTail(path string) (tail, why string) {
	if path == "" {
		return "", "the service logs to the journal; attach `journalctl -u trellisd` output"
	}
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", "no log file at " + path
	}
	if err != nil {
		return "", err.Error()
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", err.Error()
	}
	if !info.Mode().IsRegular() {
		return "", path + " is not a regular file"
	}
	offset := max(info.Size()-maxLogTail, 0)
	data, err := io.ReadAll(io.NewSectionReader(f, offset, maxLogTail))
	if err != nil {
		return "", err.Error()
	}
	if offset > 0 {
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			data = data[i+1:]
		}
	}
	return string(data), ""
}

func encodeMember(v any) (string, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
