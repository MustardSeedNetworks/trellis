// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/instance"
	"github.com/MustardSeedNetworks/roots/pkg/update"
)

// maxVersionDoc caps how much of a /__version answer is read.
const maxVersionDoc = 4 << 10

// daemonHealth asks the restarted service for /__version, at the port it
// published in its instance lock, over the certificate it serves: it must
// report the target version with its web UI embedded.
func daemonHealth(dataDir string) func(context.Context, string) error {
	return func(ctx context.Context, want string) error {
		holder, running, err := instance.Probe(dataDir)
		switch {
		case err != nil:
			return err
		case !running || holder.Port == 0:
			return errors.New("the service is not serving its API yet")
		}
		client, err := pinnedClient(servedCertPath(dataDir))
		if err != nil {
			return err
		}
		build, err := fetchBuild(ctx, client, "https://localhost:"+strconv.Itoa(holder.Port)+buildinfo.Path)
		if err != nil {
			return err
		}
		return checkBuild(want, build)
	}
}

// pinnedClient trusts only the certificate the daemon serves. Generated, it
// is self-signed and names localhost; an operator's own certificate is
// trusted the same way, as the leaf the daemon presents.
func pinnedClient(certPath string) (*http.Client, error) {
	pem, err := os.ReadFile(certPath)
	if err != nil {
		return nil, fmt.Errorf("read the served certificate: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("%s holds no certificate", certPath)
	}
	return &http.Client{Transport: &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool},
	}}, nil
}

func fetchBuild(ctx context.Context, client *http.Client, url string) (buildinfo.Info, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return buildinfo.Info{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return buildinfo.Info{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return buildinfo.Info{}, fmt.Errorf("%s answered %s", url, resp.Status)
	}
	var build buildinfo.Info
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxVersionDoc)).Decode(&build); err != nil {
		return buildinfo.Info{}, fmt.Errorf("read %s: %w", url, err)
	}
	return build, nil
}

// checkBuild is roots' judgement of a build, except that /__version reports a
// missing UI hash as "unknown" (buildinfo.Resolve), which is no UI either.
func checkBuild(want string, build buildinfo.Info) error {
	hash := build.UIBuildHash
	if hash == buildinfo.Unknown {
		hash = ""
	}
	return update.CheckBuild(want, build.Version, hash)
}
