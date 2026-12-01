// SPDX-License-Identifier: BUSL-1.1

//go:build !windows

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/MustardSeedNetworks/foundation/pkg/httpserver"
	"github.com/MustardSeedNetworks/foundation/pkg/truststore"

	"github.com/MustardSeedNetworks/trellis/internal/apppaths"
)

// installForUser is what an installer runs as root to offer trust before the
// operator has ever started Trellis: generate the pair, trust it, and hand it
// to the operator's data directory so their daemon serves exactly what was
// trusted.
//
// Root trusts only bytes it generated itself, in a directory nobody else can
// write. Trusting a file from the operator's data directory would let whoever
// is logged in plant a root CA for root to install, and the console user is
// not necessarily the administrator who authorised the install. The copy is
// written through an os.Root anchored at the operator's home, so a symlink they
// placed in the path cannot redirect root's write outside it.
func installForUser(ctx context.Context, stdout io.Writer, name string) error {
	if os.Geteuid() != 0 {
		return errors.New("--for-user is for an installer running as root; run `trellisd install-ca` as yourself instead")
	}
	account, err := user.Lookup(name)
	if err != nil {
		return fmt.Errorf("look up user %q: %w", name, err)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return fmt.Errorf("user %q has a non-numeric uid %q", name, account.Uid)
	}
	gid, err := strconv.Atoi(account.Gid)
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

	dir := filepath.Join(apppaths.HomeDataDir(runtime.GOOS), certDirName)
	// An upgrade replaces the pair. The one it replaces was trusted by the
	// previous install, so that trust is removed first rather than left to
	// pile up; removing trust from bytes the operator could have edited is
	// harmless, which trusting them would not be.
	untrustPrevious(ctx, stdout, account.HomeDir, dir, scratch)

	opts, err := caOptions(certPath)
	if err != nil {
		return err
	}
	if err := truststore.InstallCA(ctx, stdout, opts); err != nil {
		return err
	}

	if err := handOver(account.HomeDir, dir, uid, gid, scratch); err != nil {
		return err
	}
	_, err = fmt.Fprintf(stdout, "Installed it for %s in %s\n", name, filepath.Join(account.HomeDir, dir))
	return err
}

// untrustPrevious removes the trust a previous install added for the pair in
// dir under home, if there is one. It reports and carries on: an old trust it
// cannot remove is no reason to refuse the new one.
func untrustPrevious(ctx context.Context, stdout io.Writer, home, dir, scratch string) {
	root, err := os.OpenRoot(home)
	if err != nil {
		return
	}
	defer func() { _ = root.Close() }()
	data, err := root.ReadFile(filepath.Join(dir, httpserver.DefaultCertFileName))
	if err != nil {
		return
	}
	priv, err := os.OpenRoot(scratch)
	if err != nil {
		return
	}
	defer func() { _ = priv.Close() }()
	if err := priv.WriteFile("previous.crt", data, 0o600); err != nil {
		return
	}
	previous := filepath.Join(scratch, "previous.crt")
	opts, err := caOptions(previous)
	if err != nil {
		return
	}
	if err := truststore.UninstallCA(ctx, stdout, opts); err != nil {
		_, _ = fmt.Fprintf(stdout, "The previous certificate was not removed from the trust store: %v\n", err)
	}
}

// handOver copies the pair from scratch into dir under home, owned by
// uid:gid, replacing any pair already there. The data directory and its
// certificate directory are made private to the operator, which is what the
// daemon's securedir check asks of them; a missing parent is created for, and
// given to, the operator too.
func handOver(home, dir string, uid, gid int, scratch string) error {
	src, err := os.OpenRoot(scratch)
	if err != nil {
		return fmt.Errorf("open %s: %w", scratch, err)
	}
	defer func() { _ = src.Close() }()
	root, err := os.OpenRoot(home)
	if err != nil {
		return fmt.Errorf("open %s: %w", home, err)
	}
	defer func() { _ = root.Close() }()

	if err := root.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Join(home, dir), err)
	}
	dataDir := filepath.Dir(dir)
	for d := dir; d != "."; d = filepath.Dir(d) {
		if err := root.Lchown(d, uid, gid); err != nil {
			return fmt.Errorf("give %s to the operator: %w", filepath.Join(home, d), err)
		}
		if d == dir || d == dataDir {
			if err := root.Chmod(d, 0o700); err != nil {
				return fmt.Errorf("make %s private: %w", filepath.Join(home, d), err)
			}
		}
	}
	for _, file := range []string{httpserver.DefaultCertFileName, httpserver.DefaultKeyFileName} {
		data, err := src.ReadFile(file)
		if err != nil {
			return err
		}
		name := filepath.Join(dir, file)
		tmp := name + ".new"
		if err := root.WriteFile(tmp, data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", filepath.Join(home, name), err)
		}
		if err := root.Lchown(tmp, uid, gid); err != nil {
			return fmt.Errorf("give %s to the operator: %w", filepath.Join(home, name), err)
		}
		if err := root.Rename(tmp, name); err != nil {
			return fmt.Errorf("replace %s: %w", filepath.Join(home, name), err)
		}
	}
	return nil
}
