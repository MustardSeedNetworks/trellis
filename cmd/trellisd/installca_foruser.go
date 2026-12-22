// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"bytes"
	"context"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"syscall"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// usernamePattern is what a user name may be to name its record directory.
var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]*$`)

// installForUser is what an installer runs as root to offer trust before the
// operator has ever started Trellis: generate the pair, trust it, and hand it
// to the operator's data directory so their daemon serves exactly what was
// trusted.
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
	cmd := receivePairCommand(ctx, account.HomeDir, uint32(uid), uint32(gid))
	cmd.Stdin = bytes.NewReader(pair)
	cmd.Stdout, cmd.Stderr = stdout, stdout
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("hand the certificate to %s: %w", name, err)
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

// receivePairCommand runs `trellisd install-ca --receive-pair` as the
// operator, with their home and nothing else from root's environment.
func receivePairCommand(ctx context.Context, home string, uid, gid uint32) *exec.Cmd {
	exe, err := os.Executable()
	if err != nil {
		exe = "trellisd"
	}
	cmd := exec.CommandContext(ctx, exe, "install-ca", "--receive-pair")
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
