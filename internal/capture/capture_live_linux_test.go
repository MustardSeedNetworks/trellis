// SPDX-License-Identifier: BUSL-1.1

//go:build linux

package capture

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// TestLiveScanUnprivileged runs where TestLiveScan cannot: a process without
// CAP_NET_ADMIN. The trigger must be refused as ErrPermission, the condition
// the API turns into an operator remedy, and the kernel's cached table, which
// needs no privilege to read, must still map onto plausible readings. That
// second half is what proves the mapping against real kernel output without
// root; Scan itself never falls back to the cache.
func TestLiveScanUnprivileged(t *testing.T) {
	if os.Getenv("TRELLIS_LIVE_SCAN") == "" {
		t.Skip("set TRELLIS_LIVE_SCAN=1 on a host with a Wi-Fi adapter to run this")
	}
	if RequireCapabilities(ModeScan) == nil {
		t.Skip("this process holds CAP_NET_ADMIN; run it unprivileged")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	scanner, err := New("")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := scanner.Scan(ctx); !errors.Is(err, ErrPermission) {
		t.Fatalf("Scan without CAP_NET_ADMIN = %v, want ErrPermission", err)
	}

	client, err := dial()
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = client.Close() }()
	iface, err := wirelessInterface(ctx, client, "")
	if err != nil {
		t.Fatalf("wirelessInterface: %v", err)
	}
	cached, err := client.ScanResults(ctx, iface.Index)
	if err != nil {
		t.Fatalf("read cached results on %s: %v", iface.Name, err)
	}
	if len(cached) == 0 {
		t.Skipf("%s has no cached scan results to check", iface.Name)
	}

	seen := time.Now().UTC()
	for _, bss := range cached {
		n, ok := networkFromBSS(bss, seen)
		if !ok {
			continue
		}
		t.Logf("%-17s %-24q ch %3d %5d MHz %4d dBm %-10s %3d MHz assoc=%v",
			n.BSSID, n.SSID, n.Channel, n.Frequency, n.Signal, n.Security, n.ChannelWidth, n.Associated)
		if n.Signal >= 0 || n.Signal < -110 {
			t.Errorf("%s: signal %d dBm is not a real reading", n.BSSID, n.Signal)
		}
		if n.Channel == 0 {
			t.Errorf("%s: %d MHz mapped to no channel", n.BSSID, n.Frequency)
		}
	}
}
