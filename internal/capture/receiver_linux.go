// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"net"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

const (
	sysClassNet = "/sys/class/net"
	udevData    = "/run/udev/data"
)

// receiverOf describes the adapter behind an interface. What the system does
// not say stays empty: a reading is worth keeping without it.
func receiverOf(name string, mode Mode) wifi.Receiver {
	receiver := wifi.Receiver{
		Name:         name,
		Model:        modelOf(sysClassNet, udevData, name),
		Mode:         string(mode),
		HardwareAddr: radioAddress(sysClassNet, name),
	}
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return receiver
	}
	defer func() { _ = unix.Close(fd) }()
	if info, err := unix.IoctlGetEthtoolDrvinfo(fd, name); err == nil {
		receiver.Driver = unix.ByteSliceToString(info.Driver[:])
		receiver.DriverVersion = unix.ByteSliceToString(info.Version[:])
		receiver.Firmware = unix.ByteSliceToString(info.Fw_version[:])
	}
	return receiver
}

// radioAddress reads the address of the radio, not of the interface: that one
// changes while NetworkManager scans with a made-up address.
func radioAddress(classNet, name string) string {
	addr, err := net.ParseMAC(readTrimmed(filepath.Join(classNet, name, "phy80211", "macaddress")))
	if err != nil {
		return ""
	}
	return permanentAddress(addr)
}

// modelOf is the name udev's hardware database has for the adapter, or its
// vendor and product numbers.
func modelOf(classNet, udev, name string) string {
	properties := map[string]string{}
	record := readTrimmed(filepath.Join(udev, "n"+readTrimmed(filepath.Join(classNet, name, "ifindex"))))
	for line := range strings.Lines(record) {
		if key, value, ok := strings.Cut(strings.TrimSpace(line), "="); ok {
			properties[strings.TrimPrefix(key, "E:")] = value
		}
	}
	if model := properties["ID_MODEL_FROM_DATABASE"]; model != "" {
		return strings.TrimSpace(properties["ID_VENDOR_FROM_DATABASE"] + " " + model)
	}
	device := filepath.Join(classNet, name, "device")
	if vendor, product := readTrimmed(filepath.Join(device, "vendor")), readTrimmed(filepath.Join(device, "device")); vendor != "" {
		return "PCI " + strings.TrimPrefix(vendor, "0x") + ":" + strings.TrimPrefix(product, "0x")
	}
	// A USB adapter's numbers are on the device its interface belongs to.
	usb, err := filepath.EvalSymlinks(device)
	if err != nil {
		return ""
	}
	if vendor := readTrimmed(filepath.Join(usb, "..", "idVendor")); vendor != "" {
		return "USB " + vendor + ":" + readTrimmed(filepath.Join(usb, "..", "idProduct"))
	}
	return ""
}

func readTrimmed(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(content))
}
