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

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// trustRecordDir is where root keeps a copy of each certificate it trusted
// for a user. Upgrade and uninstall remove trust by these bytes, never by the
// copy in the user's data directory, which the user can replace.
func trustRecordDir(goos string) string {
	if goos == "darwin" {
		return "/Library/Application Support/Trellis"
	}
	return "/var/lib/trellis"
}

// usernamePattern is what a user name may be to name a record file.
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
	if err := checkTrustable(certPath); err != nil {
		return err
	}

	records, err := openTrustRecords(trustRecordDir(runtime.GOOS))
	if err != nil {
		return err
	}
	defer func() { _ = records.Close() }()
	record := "trusted-" + name + ".crt"

	// An upgrade replaces the pair: the trust the previous install recorded
	// is removed first rather than left to pile up.
	if _, err := records.Lstat(record); err == nil {
		opts, optsErr := caOptions(filepath.Join(records.Name(), record))
		if optsErr == nil {
			if err := truststore.UninstallCA(ctx, stdout, opts); err != nil {
				_, _ = fmt.Fprintf(stdout, "The previous certificate was not removed from the trust store: %v\n", err)
			}
		}
	}

	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	if err := truststore.InstallCA(ctx, stdout, opts); err != nil {
		return err
	}
	if err := writeRecord(records, record, certPath); err != nil {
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

// openTrustRecords opens root's record directory, creating it private to
// root, and refuses one that someone else owns or can write.
func openTrustRecords(dir string) (*os.Root, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !info.IsDir() || !ok || st.Uid != 0 || info.Mode().Perm()&0o022 != 0 {
		return nil, fmt.Errorf("%s must be a directory owned by root and writable by no one else; inspect and remove it, then run the installer again", dir)
	}
	return os.OpenRoot(dir)
}

// writeRecord keeps root's copy of the certificate it just trusted.
func writeRecord(records *os.Root, name, certPath string) error {
	data, err := readFileIn(filepath.Dir(certPath), filepath.Base(certPath))
	if err != nil {
		return err
	}
	tmp := name + ".new"
	_ = records.Remove(tmp)
	if err := records.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("record the trusted certificate: %w", err)
	}
	return records.Rename(tmp, name)
}

// readPair is the certificate and key, PEM, one after the other: what the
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
	certBlock, rest := pem.Decode(raw)
	keyBlock, _ := pem.Decode(rest)
	if certBlock == nil || keyBlock == nil || certBlock.Type != "CERTIFICATE" {
		return errors.New("--receive-pair expects a PEM certificate followed by its key on stdin")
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
		httpserver.DefaultCertFileName: pem.EncodeToMemory(certBlock),
		httpserver.DefaultKeyFileName:  pem.EncodeToMemory(keyBlock),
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
	return filepath.Join(home, apppaths.HomeDataDir(runtime.GOOS)), nil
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
