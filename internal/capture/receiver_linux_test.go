// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReceiverFromSysfs(t *testing.T) {
	root := t.TempDir()
	classNet, udev := filepath.Join(root, "net"), filepath.Join(root, "udev")
	put := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(classNet, "wlan0", "ifindex"), "3")
	put(filepath.Join(classNet, "wlan0", "address"), "02:aa:bb:cc:dd:ee")
	put(filepath.Join(classNet, "wlan0", "phy80211", "macaddress"), "00:11:22:33:44:55")
	put(filepath.Join(classNet, "wlan0", "device", "vendor"), "0x8086")
	put(filepath.Join(classNet, "wlan0", "device", "device"), "0x272b")
	put(filepath.Join(classNet, "wlan1", "ifindex"), "4")
	put(filepath.Join(root, "usb", "1-2", "idVendor"), "7392")
	put(filepath.Join(root, "usb", "1-2", "idProduct"), "a611")
	if err := os.MkdirAll(filepath.Join(root, "usb", "1-2", "1-2:1.0"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "usb", "1-2", "1-2:1.0"), filepath.Join(classNet, "wlan1", "device")); err != nil {
		t.Fatal(err)
	}

	if got := radioAddress(classNet, "wlan0"); got != "00:11:22:33:44:55" {
		t.Errorf("address = %q, want the radio's", got)
	}
	if got := radioAddress(classNet, "wlan1"); got != "" {
		t.Errorf("address = %q, want none", got)
	}
	if got := modelOf(classNet, udev, "wlan0"); got != "PCI 8086:272b" {
		t.Errorf("model = %q, want the PCI numbers", got)
	}
	if got := modelOf(classNet, udev, "wlan1"); got != "USB 7392:a611" {
		t.Errorf("model = %q, want the USB numbers", got)
	}
	put(filepath.Join(udev, "n3"), "I:1\nE:ID_VENDOR_FROM_DATABASE=Intel Corporation\nE:ID_MODEL_FROM_DATABASE=Wi-Fi 7 BE200")
	if got := modelOf(classNet, udev, "wlan0"); got != "Intel Corporation Wi-Fi 7 BE200" {
		t.Errorf("model = %q, want udev's name", got)
	}
}
