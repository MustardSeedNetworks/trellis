//go:build windows

package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/release"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/updatepolicy"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

type proofRelease struct{ tag, msi string }

func (p proofRelease) Latest(context.Context) (string, error) { return p.tag, nil }

func (p proofRelease) Open(context.Context, string, string) (io.ReadCloser, error) {
	return nil, errors.New("not used")
}

func (p proofRelease) Fetch(_ context.Context, _ release.Source, _, asset, dir string) (string, error) {
	data, err := os.ReadFile(p.msi)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	return filepath.Join(dir, asset), root.WriteFile(asset, data, 0o600)
}

func (p proofRelease) Verify(string, string, string) error { return nil }

func proofFolder(t *testing.T, id *windows.KNOWNFOLDERID) string {
	t.Helper()
	dir, err := windows.KnownFolderPath(id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func proofRun(t *testing.T, name string, args ...string) string {
	t.Helper()
	out, err := exec.CommandContext(context.WithoutCancel(t.Context()), name, args...).CombinedOutput()
	if err != nil {
		t.Errorf("%s %q: %v: %s", name, args, err, out)
	}
	return string(out)
}

func proofSecure(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	proofRun(t, "icacls.exe", dir, "/inheritance:r", "/grant", "*S-1-5-18:(OI)(CI)F", "/grant", "*S-1-5-32-544:(OI)(CI)F")
	proofRun(t, "icacls.exe", dir, "/setowner", "*S-1-5-32-544", "/T")
}

func proofCertificate(t *testing.T, dir string) (cert, key string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "own"}, DNSNames: []string{"own.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, private.Public(), private)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	cert, key = filepath.Join(dir, "c.pem"), filepath.Join(dir, "k.pem")
	for path, block := range map[string]*pem.Block{
		cert: {Type: "CERTIFICATE", Bytes: der}, key: {Type: "PRIVATE KEY", Bytes: keyDER},
	} {
		if err = os.WriteFile(path, pem.EncodeToMemory(block), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return cert, key
}

// proofTree names every file below dir, with its content's size and time.
func proofTree(t *testing.T, dir string) []string {
	t.Helper()
	var all []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		all = append(all, path+" "+info.ModTime().Format(time.RFC3339Nano))
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return all
}

// A real update, with the certificate and the data directory set for the service
// alone: dist/older.msi is this build as 98.0.0 and dist/newer.msi as 99.0.0.
func TestProofServiceSettings(t *testing.T) {
	older, olderErr := filepath.Abs("../../dist/older.msi")
	newer, newerErr := filepath.Abs("../../dist/newer.msi")
	if olderErr != nil || newerErr != nil {
		t.Fatal(olderErr, newerErr)
	}
	if _, err := os.Stat(newer); err != nil {
		t.Skip("no packages")
	}
	p := proofProduct(t)
	exe := filepath.Join(proofFolder(t, windows.FOLDERID_ProgramFiles), p.product.WindowsPackage.InstallDir, p.product.Name+".exe")
	service := p.product.WindowsService
	proofRun(t, "msiexec.exe", "/i", older, "/qn", "/norestart", "FIREWALL=0", "TRUSTCERT=0")
	t.Cleanup(func() {
		proofRun(t, "powershell.exe", "-NoProfile", "-Command",
			"Get-Package -Name '"+p.name+"' -ProviderName msi | Uninstall-Package -Force | Out-Null")
	})
	proofRun(t, "powershell.exe", "-NoProfile", "-Command", "Stop-Service "+service)

	root := filepath.Join(proofFolder(t, windows.FOLDERID_ProgramData), "OwnPlace")
	data, certs := filepath.Join(root, "data"), filepath.Join(root, "certs")
	proofSecure(t, root)
	proofSecure(t, data)
	proofSecure(t, certs)
	cert, key := proofCertificate(t, certs)
	marker := filepath.Join(data, "marker.txt")
	if err := os.WriteFile(marker, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	proofRun(t, "icacls.exe", root, "/setowner", "*S-1-5-32-544", "/T")
	registered, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+service, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer registered.Close()
	if err = registered.SetStringsValue("Environment", p.environment(data, cert, key)); err != nil {
		t.Fatal(err)
	}
	start := func() { t.Helper(); proofRun(t, "powershell.exe", "-NoProfile", "-Command", "Start-Service "+service) }
	start()

	// at checks which version runs, and that it runs on the service's own directory.
	at := func(when, version string) {
		t.Helper()
		var says error
		for end := time.Now().Add(90 * time.Second); time.Now().Before(end); time.Sleep(time.Second) {
			// The pin fails: only what the service recorded counts.
			says = update.ServiceHealth(p.lockDir(data), func() (string, error) { return "", errors.New("no certificate recorded") })(t.Context(), version)
			if says == nil {
				break
			}
		}
		holder, _, _ := instance.Probe(p.lockDir(data))
		kept, readErr := os.ReadFile(marker)
		t.Logf("%s: %s runs in %s (%v), certificate %.23s..., marker %q", when, version, data, says, holder.Certificate, kept)
		if says != nil || readErr != nil || !strings.Contains(proofRun(t, exe, "version"), version) {
			t.Errorf("%s: %v, %v", when, says, readErr)
		}
	}
	at("before", "98.0.0")
	packaged := proofTree(t, p.packaged)

	install := func(tag string) error {
		var out bytes.Buffer
		cli, cliErr := p.cli(&out, "98.0.0")
		if cliErr != nil {
			t.Fatal(cliErr)
		}
		if !strings.EqualFold(cli.DataDir, data) || cli.Blocked != nil {
			t.Fatalf("the update works on %s (%v), want %s", cli.DataDir, cli.Blocked, data)
		}
		cli.SetupComplete = func() (bool, error) { return true, nil }
		cli.Extend = func(ctx context.Context, u *update.Updater) func() error {
			method, detectErr := update.Detect(ctx, update.ExecRunner, p.product, "windows", exe)
			if detectErr != nil {
				t.Fatal(detectErr)
			}
			u.Method, u.Health = method, cli.DaemonHealth
			u.Source, u.Verifier = proofRelease{tag, newer}, proofRelease{tag, newer}
			return func() error { return nil }
		}
		runErr := cli.Run(t.Context(), update.Args{})
		status, _ := os.ReadFile(filepath.Join(data, "update-status.json"))
		t.Logf("update to %s with method msi: %v\n%s\n%s", tag, runErr, out.String(), status)
		return runErr
	}

	// The package says 99.0.0, so an update that wants 99.0.1 is undone.
	if err = install("v99.0.1"); !errors.Is(err, update.ErrRolledBack) {
		t.Errorf("an update that has to be undone = %v", err)
	}
	at("undone, service was running", "98.0.0")

	proofRun(t, "powershell.exe", "-NoProfile", "-Command", "Stop-Service "+service)
	if err = install("v99.0.1"); !errors.Is(err, update.ErrRolledBack) {
		t.Errorf("an update that has to be undone, with the service stopped = %v", err)
	}
	start()
	at("undone, service was stopped", "98.0.0")

	proofRun(t, "powershell.exe", "-NoProfile", "-Command", "Stop-Service "+service)
	if err = install("v99.0.0"); err != nil {
		t.Errorf("the update with the service stopped: %v", err)
	}
	start()
	at("updated, service was stopped", "99.0.0")
	if after := proofTree(t, p.packaged); !slices.Equal(packaged, after) {
		t.Errorf("the package's own directory changed:\nbefore %q\nafter  %q", packaged, after)
	}
	t.Logf("the package's own directory holds %q", packaged)
}

type proofed struct {
	product        update.Product
	name, packaged string
	environment    func(data, cert, key string) []string
	lockDir        func(data string) string
	cli            func(out io.Writer, running string) (update.CLI, error)
}

func proofProduct(t *testing.T) proofed {
	t.Helper()
	return proofed{
		product: updatepolicy.Product(), name: "Trellis",
		packaged: filepath.Join(proofFolder(t, windows.FOLDERID_ProgramData), "Trellis", "data"),
		environment: func(data, cert, key string) []string {
			return []string{"TRELLIS_DATA_DIR=" + data, "TRELLIS_TLS_CERT=" + cert, "TRELLIS_TLS_KEY=" + key}
		},
		lockDir: func(data string) string { return data },
		cli: func(out io.Writer, running string) (update.CLI, error) {
			cli, err := newUpdateCLI(out)
			cli.Running = running
			return cli, err
		},
	}
}
