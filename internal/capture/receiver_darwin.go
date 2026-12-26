// SPDX-License-Identifier: BUSL-1.1

package capture

/*
#cgo LDFLAGS: -framework CoreFoundation -framework SystemConfiguration
#include <stdlib.h>
#include <string.h>
#include <SystemConfiguration/SystemConfiguration.h>

// hardware_address writes the address the interface was made with. The one in
// use, which net.Interfaces reports, is made up for each network.
static int hardware_address(const char *bsd_name, char *out, size_t size) {
	int found = 0;
	CFArrayRef all = SCNetworkInterfaceCopyAll();
	CFStringRef want = CFStringCreateWithCString(NULL, bsd_name, kCFStringEncodingUTF8);
	for (CFIndex i = 0; all != NULL && want != NULL && !found && i < CFArrayGetCount(all); i++) {
		SCNetworkInterfaceRef one = CFArrayGetValueAtIndex(all, i);
		CFStringRef name = SCNetworkInterfaceGetBSDName(one);
		CFStringRef address = SCNetworkInterfaceGetHardwareAddressString(one);
		if (name != NULL && address != NULL && CFEqual(name, want))
			found = CFStringGetCString(address, out, size, kCFStringEncodingUTF8);
	}
	if (want != NULL) CFRelease(want);
	if (all != NULL) CFRelease(all);
	return found;
}
*/
import "C"

import (
	"net"
	"sync"
	"unsafe"

	"golang.org/x/sys/unix"

	"github.com/MustardSeedNetworks/roots/pkg/corewlan"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
)

// receiverOf describes this Mac's radio. The Mac stands for the model: its
// radio is part of it, and the driver comes with the system. Neither changes
// while the program runs.
var receiverOf = sync.OnceValue(func() wifi.Receiver {
	receiver := wifi.Receiver{Mode: string(ModeScan), Driver: "macOS"}
	receiver.Model, _ = unix.Sysctl("hw.model")
	receiver.DriverVersion, _ = unix.Sysctl("kern.osproductversion")
	if names, err := corewlan.Interfaces(); err == nil && len(names) > 0 {
		receiver.Name = names[0]
		receiver.HardwareAddr = hardwareAddress(names[0])
	}
	return receiver
})

func hardwareAddress(name string) string {
	bsdName := C.CString(name)
	defer C.free(unsafe.Pointer(bsdName))
	var out [32]C.char
	if C.hardware_address(bsdName, &out[0], C.size_t(len(out))) == 0 {
		return ""
	}
	addr, err := net.ParseMAC(C.GoString(&out[0]))
	if err != nil {
		return ""
	}
	return permanentAddress(addr)
}
