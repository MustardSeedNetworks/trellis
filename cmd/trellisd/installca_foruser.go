// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// usernamePattern is what a user name may be to name its record directory.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]*$`)

// renewBefore is how long before it expires an installer replaces the
// certificate. The daemon itself replaces it only once it has expired, and
// that one is not trusted.
const renewBefore = 30 * 24 * time.Hour

// checkTimeout bounds each program keepPair asks: the operator's half, which
// reads two small files, and macOS's own check of the certificate.
const checkTimeout = 20 * time.Second

// maxServedBytes is more than a certificate and its authority take. Root reads
// no more than this from the operator's process.
const maxServedBytes = 64 << 10

// maxLogBytes is how much of the installer's log one operator process may fill.
const maxLogBytes = 4 << 10

// installForUser is what an installer runs as root to offer trust before the
// operator has ever started Trellis: generate the pair, trust it, and hand it
// to the operator's data directory so their daemon serves exactly what was
// trusted. An upgrade keeps the pair an earlier install made (keepPair).
//
// Root trusts only bytes it generated itself, in a directory nobody else can
// write, and only a certificate that cannot vouch for names beyond Trellis's
// own (checkTrustable). It never writes into the operator's home: a child
// process running as the operator does, so no file the operator controls can
// turn a root write or chown against something else.
func installForUser(ctx context.Context, stdout io.Writer, name string) error {
	if runtime.GOOS != "darwin" {
		// Only the macOS app keeps its data in the operator's home; the Linux
		// service's certificate is under /var/lib/trellis (ADR-0015), which
		// `trellisd install-ca` as root reads directly.
		return errors.New("--for-user is for the macOS installer; on Linux run `trellisd install-ca` as root")
	}
	if os.Geteuid() != 0 {
		return errors.New("--for-user is for an installer running as root; run `trellisd install-ca` as yourself instead")
	}
	if !usernamePattern.MatchString(name) {
		return fmt.Errorf("%q is not a user name install-ca can record", name)
	}
	account, err := user.Lookup(name)
	if err != nil {
		return fmt.Errorf("look up user %q: %w", name, err)
	}
	uid, err := strconv.ParseUint(account.Uid, 10, 32)
	if err != nil {
		return fmt.Errorf("user %q has a non-numeric uid %q", name, account.Uid)
	}
	gid, err := strconv.ParseUint(account.Gid, 10, 32)
	if err != nil {
		return fmt.Errorf("user %q has a non-numeric gid %q", name, account.Gid)
	}

	scratch, err := os.MkdirTemp("", "trellis-ca-")
	if err != nil {
		return fmt.Errorf("create a private directory for the certificate: %w", err)
	}
	defer func() { _ = os.RemoveAll(scratch) }()

	userID, groupID := uint32(uid), uint32(gid)
	served := func() ([]byte, error) {
		limited, cancel := context.WithTimeout(ctx, checkTimeout)
		defer cancel()
		return readServed(limited, operatorCommand(limited, account.HomeDir, userID, groupID, "--print-served"), stdout)
	}
	kept, err := keepPair(ctx, stdout, userRecord(name), scratch, served, trustedBySystem)
	if err != nil || kept {
		return err
	}

	certPath := filepath.Join(scratch, httpserver.DefaultCertFileName)
	keyPath := filepath.Join(scratch, httpserver.DefaultKeyFileName)
	if _, err := httpserver.EnsureCertificate(nil, certPath, keyPath, certOptions()); err != nil {
		return fmt.Errorf("generate the certificate: %w", err)
	}
	generated, err := readFileIn(scratch, httpserver.DefaultCertFileName)
	if err != nil {
		return err
	}
	if err := trustRecorded(ctx, stdout, userRecord(name), generated); err != nil {
		return err
	}

	pair, err := readPair(scratch)
	if err != nil {
		return err
	}
	cmd := operatorCommand(ctx, account.HomeDir, userID, groupID, "--receive-pair")
	cmd.Stdin = bytes.NewReader(pair)
	log := &operatorLog{w: stdout, left: maxLogBytes}
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hand the certificate to %s: %w", name, err)
	}
	return nil
}

// keepPair reports whether the pair an earlier install made still serves, and
// then changes nothing but a trust that is missing: a new pair would cut off
// every computer that trusted this one, and removing the old trust can make
// macOS ask for a password.
//
// Root decides by its own record. What the operator's process says is only
// compared with it, so it can cost them the pair but never get one trusted.
// Why a pair is not kept goes to stdout, which is the installer's log.
func keepPair(ctx context.Context, stdout io.Writer, record truststore.Record, scratch string,
	served func() ([]byte, error), trusted func(ctx context.Context, serverPath, authorityPath string) bool,
) (bool, error) {
	replace := func(why string) (bool, error) {
		_, _ = fmt.Fprintf(stdout, "Making a new certificate for Trellis: %s\n", why)
		return false, nil
	}
	recordPEM, recorded, found, err := record.Read(acceptTrellis)
	switch {
	case err != nil:
		return false, fmt.Errorf("root's record of the trusted certificate cannot be used, so nothing was changed: %w\n"+
			"Next step: remove the trellisd certificate from the trust store by hand, delete %s, then run the install again",
			err, record.Dir)
	case !found:
		return replace("no earlier install trusted one")
	case dueForRenewal(recorded, time.Now()):
		return replace("the trusted one ends on " + recorded.NotAfter.UTC().Format(time.DateOnly))
	}
	servedPEM, err := served()
	if err != nil {
		return replace("the one in the data directory could not be checked: " + err.Error())
	}
	chain, err := parseChain(servedPEM)
	if err != nil {
		return replace("the one in the data directory could not be read: " + err.Error())
	}
	if !httpserver.Anchor(chain).Equal(recorded) {
		return replace("Trellis does not serve the one an earlier install trusted")
	}
	certPath, err := writeScratchCert(scratch, "recorded", recordPEM)
	if err != nil {
		return false, err
	}
	serverPath, err := writeScratchCert(scratch, "served", truststore.PEM(chain[0]))
	if err != nil {
		return false, err
	}
	if trusted(ctx, serverPath, certPath) {
		_, _ = fmt.Fprintf(stdout, "Kept Trellis's certificate, which this Mac trusts (SHA-256 %s)\n", truststore.Fingerprint(recorded))
		return true, nil
	}
	if err := httpserver.CheckTrustAnchor(recorded, certOptions()); err != nil {
		return replace("its trust is gone and it cannot be trusted again: " + err.Error())
	}
	opts, err := caOptions(certPath)
	if err != nil {
		return false, err
	}
	return true, truststore.InstallCA(ctx, stdout, opts)
}

// dueForRenewal looks at the authority alone: roots makes it and the server
// certificate it signs end at the same moment.
func dueForRenewal(cert *x509.Certificate, now time.Time) bool {
	return cert.NotAfter.Sub(now) < renewBefore
}

// readServed runs the operator's half and returns what it prints, up to
// maxServedBytes. What it logs goes to log. ctx is the one cmd was made with.
func readServed(ctx context.Context, cmd *exec.Cmd, log io.Writer) ([]byte, error) {
	cmd.Stderr = &operatorLog{w: log, left: maxLogBytes}
	cmd.WaitDelay = time.Second
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	out, readErr := io.ReadAll(io.LimitReader(pipe, maxServedBytes+1))
	if len(out) > maxServedBytes {
		readErr = errors.New("it is larger than a certificate")
		_ = cmd.Process.Kill()
	}
	err = cmd.Wait()
	switch {
	case readErr != nil:
		return nil, readErr
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("no answer within %s", checkTimeout)
	case err != nil:
		return nil, err
	}
	return out, nil
}

// operatorLog passes on what an operator's process logs, up to left bytes and
// without control characters: root's installer log takes neither a flood nor a
// terminal escape from it.
type operatorLog struct {
	w    io.Writer
	left int
}

func (l *operatorLog) Write(p []byte) (int, error) {
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, strings.ToValidUTF8(string(p[:min(len(p), l.left)]), ""))
	l.left -= min(len(p), l.left)
	if _, err := io.WriteString(l.w, text); err != nil {
		return 0, err
	}
	return len(p), nil
}

// parseChain reads what the operator's half printed: the server certificate
// and the authority that signed it, or one that is its own authority.
func parseChain(data []byte) ([]*x509.Certificate, error) {
	var chain []*x509.Certificate
	for len(chain) < 2 && len(data) > 0 {
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			break
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		chain, data = append(chain, cert), rest
	}
	if len(chain) == 0 || len(data) > 0 {
		return nil, errors.New("it is not a certificate and its authority")
	}
	return chain, nil
}

// trustedBySystem asks macOS what a browser asks: whether the certificate
// Trellis serves is good for https://localhost. -l lets a certificate that is
// its own authority count as the server's, which earlier releases made; -L and
// -R offline keep the check off the network.
func trustedBySystem(ctx context.Context, serverPath, authorityPath string) bool {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/security", "verify-cert", "-c", serverPath, "-c", authorityPath,
		"-p", "ssl", "-n", "localhost", "-l", "-L", "-R", "offline").Run() == nil
}

// printServed is the operator's half of keepPair: it writes the certificates
// their daemon would serve. A pair the daemon would not accept (its key does
// not match, others can write it, it lacks this host's name, it expired) is
// replaced here as at the daemon's next start, with the reason in log, and the
// new one is not what root recorded.
func printServed(w, log io.Writer, dataDir string) error {
	if os.Geteuid() == 0 {
		return errors.New("--print-served runs as the operator, never as root")
	}
	loc := certLocator(dataDir).Resolve()
	keyPath := filepath.Join(loc.Dir, httpserver.DefaultKeyFileName)
	pair, err := httpserver.EnsureCertificate(slog.New(slog.NewTextHandler(log, nil)), loc.CertPath, keyPath, certOptions())
	if err != nil {
		return err
	}
	// roots accepts a key others can read; one that ever was is not kept.
	if info, statErr := os.Lstat(keyPath); statErr != nil || info.Mode().Perm()&0o077 != 0 {
		return errors.New("other accounts can read the private key")
	}
	for _, der := range pair.Certificate {
		if err := pem.Encode(w, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
			return err
		}
	}
	return nil
}

// uninstallForUser removes the trust installForUser recorded for name, by
// root's recorded bytes, and the record. With nothing recorded it says so.
func uninstallForUser(ctx context.Context, stdout io.Writer, name string) error {
	if os.Geteuid() != 0 {
		return errors.New("--uninstall --for-user is for an uninstaller running as root")
	}
	if !usernamePattern.MatchString(name) {
		return fmt.Errorf("%q is not a user name install-ca records", name)
	}
	return uninstallRecorded(ctx, stdout, userRecord(name))
}

// readPair is the certificates and the key, PEM, one after the other: what the
// operator-side process reads on its stdin.
func readPair(scratch string) ([]byte, error) {
	cert, err := readFileIn(scratch, httpserver.DefaultCertFileName)
	if err != nil {
		return nil, err
	}
	key, err := readFileIn(scratch, httpserver.DefaultKeyFileName)
	if err != nil {
		return nil, err
	}
	return append(cert, key...), nil
}

// operatorCommand runs `trellisd install-ca` with one of its internal flags as
// the operator, with their home and nothing else from root's environment.
func operatorCommand(ctx context.Context, home string, uid, gid uint32, mode string) *exec.Cmd {
	exe, err := os.Executable()
	if err != nil {
		exe = "trellisd"
	}
	cmd := exec.CommandContext(ctx, exe, "install-ca", mode)
	cmd.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
	cmd.Dir = "/"
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: uid, Gid: gid}}
	return cmd
}

// receivePair is the operator's half of --for-user: it reads the pair from r
// and stores it in their own data directory, as them, replacing any pair
// there, with the directories private to them as the daemon's check expects.
func receivePair(r io.Reader, dataDir string) error {
	if os.Geteuid() == 0 {
		return errors.New("--receive-pair runs as the operator, never as root")
	}
	raw, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return err
	}
	var chain []byte
	block, rest := pem.Decode(raw)
	for ; block != nil && block.Type == "CERTIFICATE"; block, rest = pem.Decode(rest) {
		chain = append(chain, pem.EncodeToMemory(block)...)
	}
	if chain == nil || block == nil {
		return errors.New("--receive-pair expects a PEM certificate, the authority that signed it and its key on stdin")
	}
	dir := filepath.Join(dataDir, certDirName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for _, d := range []string{dataDir, dir} {
		if err := makePrivate(d); err != nil {
			return err
		}
	}
	files := map[string][]byte{
		httpserver.DefaultCertFileName: chain,
		httpserver.DefaultKeyFileName:  pem.EncodeToMemory(block),
	}
	for name, data := range files {
		tmp, err := os.CreateTemp(dir, name+".*")
		if err != nil {
			return err
		}
		_, werr := tmp.Write(data)
		cerr := tmp.Close()
		if err := errors.Join(werr, cerr, os.Chmod(tmp.Name(), 0o600)); err != nil {
			_ = os.Remove(tmp.Name())
			return err
		}
		if err := os.Rename(tmp.Name(), filepath.Join(dir, name)); err != nil {
			_ = os.Remove(tmp.Name())
			return err
		}
	}
	return nil
}

// receiveDataDir is where --receive-pair stores the pair: the operator's
// default data directory under the home the parent set.
func receiveDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, apppaths.HomeDataDir()), nil
}

// makePrivate sets a directory the operator owns to 0700, through the open
// directory rather than its path.
func makePrivate(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	return f.Chmod(0o700)
}

// userRecord is root's record for one account: a subdirectory of Trellis's
// record directory, named for the account.
func userRecord(name string) truststore.Record {
	record := serviceRecord()
	if record.Dir == "" {
		return record
	}
	return truststore.Record{Dir: filepath.Join(record.Dir, name)}
}

// readFileIn reads name from dir without following a path out of it.
func readFileIn(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(name)
}
