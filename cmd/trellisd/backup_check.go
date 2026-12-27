// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/update"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
)

// accountDir is the credential store in the data directory.
const accountDir = "auth"

const certName = certDirName + "/" + httpserver.DefaultCertFileName

// maxCheckedBytes is far above the size of any file a [stateCheck] reads.
const maxCheckedBytes = 4 << 20

// stateCheck reads the account, the certificate and the update choice of a
// backup the way the daemon will, so that one this version cannot use is
// refused before it replaces one it can. The surveys have survey.Verify.
type stateCheck struct {
	files map[string][]byte
}

// checked reports whether name is a file that a stateCheck reads.
func checked(name string) bool {
	return name == certName || name == keyName || name == update.SettingsName || isAccountFile(name)
}

func isAccountFile(name string) bool {
	for _, file := range credstore.Files() {
		if name == accountDir+"/"+file {
			return true
		}
	}
	return false
}

// add takes the file name from body and returns the same content again.
func (c *stateCheck) add(name string, body io.Reader) (io.Reader, error) {
	content, err := io.ReadAll(io.LimitReader(body, maxCheckedBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if len(content) > maxCheckedBytes {
		return nil, fmt.Errorf("%s is larger than any that Trellis writes", name)
	}
	if c.files == nil {
		c.files = map[string][]byte{}
	}
	c.files[name] = content
	return bytes.NewReader(content), nil
}

// run reads what was added. The account store and the update choice are read
// from a directory, so they go into a hidden one of the data directory for that
// long, which only the accounts in trust can look into.
func (c *stateCheck) run(dataDir *os.Root, trust securedir.Options) (err error) {
	if err = c.certificate(); err != nil {
		return err
	}
	if len(c.files) == 0 {
		return nil
	}
	parent, err := securedir.Canonical(dataDir.Name(), trust)
	if err != nil {
		return fmt.Errorf("check the state: %w", err)
	}
	scratch := ".state-check-" + rand.Text()
	defer func() { err = errors.Join(err, dataDir.RemoveAll(scratch)) }()
	dir := filepath.Join(parent, scratch)
	if err = securedir.Ensure(dir, trust); err != nil {
		return fmt.Errorf("check the state: %w", err)
	}
	if err = securedir.Ensure(filepath.Join(dir, accountDir), trust); err != nil {
		return fmt.Errorf("check the state: %w", err)
	}
	for name, content := range c.files {
		if name == certName || name == keyName {
			continue
		}
		if err = securedir.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), content, trust); err != nil {
			return fmt.Errorf("check %s: %w", name, err)
		}
	}
	if _, err = auth.OpenStore(dir, trust); err != nil {
		return fmt.Errorf("this version of Trellis cannot read the account in %s: %w", accountDir, err)
	}
	if _, err = update.LoadSettings(dir); err != nil {
		return fmt.Errorf("this version of Trellis cannot read the update choice in %s: %w", update.SettingsName, err)
	}
	return nil
}

// certificate checks the pair. The key alone or the certificate alone is of no
// use to the daemon, which would replace both.
func (c *stateCheck) certificate() error {
	cert, key := c.files[certName], c.files[keyName]
	if cert == nil && key == nil {
		return nil
	}
	if _, err := tls.X509KeyPair(cert, key); err != nil {
		return fmt.Errorf("%s and %s are not a certificate and its key: %w", certName, keyName, err)
	}
	return nil
}
