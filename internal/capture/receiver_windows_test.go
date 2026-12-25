// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"net"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The driver and the permanent address are read the same way for every network
// adapter, so a machine without Wi-Fi can show that it works.
func TestDriverAndAddressOfARealAdapter(t *testing.T) {
	size := uint32(64 << 10)
	buffer := make([]byte, size)
	first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0]))
	if err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, 0, 0, first, &size); err != nil {
		t.Fatal(err)
	}
	read := 0
	for adapter := first; adapter != nil; adapter = adapter.Next {
		if adapter.IfType != windows.IF_TYPE_ETHERNET_CSMACD || adapter.PhysicalAddressLength != 6 {
			continue
		}
		name := windows.BytePtrToString(adapter.AdapterName)
		guid, err := windows.GUIDFromString(name)
		if err != nil {
			t.Fatal(err)
		}
		provider, version := driverOf(guid.String())
		address := hardwareAddress(guid)
		t.Logf("driver %q %q, permanent address known: %t", provider, version, address != "")
		if version == "" {
			continue // a virtual adapter can have no driver of its own
		}
		read++
		current := permanentAddress(net.HardwareAddr(adapter.PhysicalAddress[:6]))
		if current != "" && address == "" {
			t.Error("the adapter has an address of its own, and none was read")
		}
	}
	if read == 0 {
		t.Error("no adapter's driver could be read")
	}
	if provider, version := driverOf("{00000000-0000-0000-0000-000000000000}"); provider != "" || version != "" {
		t.Errorf("an adapter that is not there has the driver %q %q", provider, version)
	}
}
