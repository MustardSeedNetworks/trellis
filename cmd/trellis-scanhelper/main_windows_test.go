// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestEachSignInStartsAFreshLog(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("LocalAppData", dir)
	before := slog.Default()
	t.Cleanup(func() { slog.SetDefault(before) })

	for _, message := range []string{"first sign-in", "second sign-in"} {
		closeLog := installLogger()
		slog.Info(message)
		closeLog()
	}
	log, err := os.ReadFile(filepath.Join(dir, "Trellis", "scanhelper.log"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(log); !strings.Contains(got, "second sign-in") || strings.Contains(got, "first sign-in") {
		t.Errorf("log = %q, want the second sign-in only", got)
	}
}

func TestASecondHelperInTheSessionEnds(t *testing.T) {
	mutex, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(instanceMutex))
	if mutex == 0 {
		t.Fatal(err)
	}
	defer func() { _ = windows.CloseHandle(mutex) }()

	done := make(chan struct{})
	go func() {
		main()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the second helper keeps running")
	}
}
