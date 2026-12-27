// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/MustardSeedNetworks/roots/pkg/winservice"
)

const (
	helperServiceEnv  = "TRELLIS_TEST_SERVICE"
	helperRefusalEnv  = "TRELLIS_TEST_SERVICE_REFUSES" // it refuses to start while this folder has the file
	helperRefusalFile = "refuses"
	helperRefusal     = "the data directory is not private"
)

// TestServiceHelper is the service of TestServiceStatusSaysWhyItStopped.
func TestServiceHelper(t *testing.T) {
	name := os.Getenv(helperServiceEnv)
	if name == "" {
		t.Skip("only the service manager runs this")
	}
	err := winservice.Service{Name: name}.Run(func() (func(context.Context) error, error) {
		if _, err := fs.Stat(os.DirFS(os.Getenv(helperRefusalEnv)), helperRefusalFile); err == nil {
			return nil, errors.New(helperRefusal)
		}
		return func(ctx context.Context) error { <-ctx.Done(); return nil }, nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestServiceStatusSaysWhyItStopped(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an elevated token")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	refuses := filepath.Join(folder, helperRefusalFile)
	name := fmt.Sprintf("TrellisStopReason%d", os.Getpid())
	service := winservice.Service{
		Name: name, DisplayName: name, Args: []string{"-test.run=^TestServiceHelper$"},
		InstallDir: filepath.Dir(exe), StartType: winservice.StartManual,
		Environment: []string{helperServiceEnv + "=" + name, helperRefusalEnv + "=" + folder},
	}
	t.Cleanup(func() { _ = service.Uninstall() })
	if _, err = service.Install(); err != nil {
		t.Fatal(err)
	}
	status := func() string {
		t.Helper()
		var out bytes.Buffer
		if statusErr := showServiceStatus(service, &out); statusErr != nil {
			t.Fatal(statusErr)
		}
		t.Logf("service status:\n%s", out.String())
		return out.String()
	}

	if err = os.WriteFile(refuses, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err = service.Start(); err == nil || !strings.Contains(err.Error(), helperRefusal) {
		t.Errorf("service start = %v, want the reason", err)
	}
	if got := status(); !strings.Contains(got, "Status:  Stopped\nReason:  ") || !strings.Contains(got, helperRefusal) {
		t.Errorf("after a refused start: %q", got)
	}

	if err = os.Remove(refuses); err != nil {
		t.Fatal(err)
	}
	if err = service.Start(); err != nil {
		t.Fatal(err)
	}
	if got := status(); strings.Contains(got, "Reason:") {
		t.Errorf("while it runs: %q", got)
	}
	if err = service.Stop(); err != nil {
		t.Fatal(err)
	}
	if got := status(); !strings.Contains(got, "Stopped") || strings.Contains(got, "Reason:") {
		t.Errorf("after a good start and a stop: %q", got)
	}
}
