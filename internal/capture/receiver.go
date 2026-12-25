// SPDX-License-Identifier: BUSL-1.1

package capture

import "net"

// permanentAddress is addr if it can be the address an adapter was made with.
// One made up by the system carries the locally administered bit, and kept as
// the adapter's it would make one unit look like many.
func permanentAddress(addr net.HardwareAddr) string {
	const groupOrLocal = 0b11
	if len(addr) != 6 || addr[0]&groupOrLocal != 0 || [6]byte(addr) == [6]byte{} {
		return ""
	}
	return addr.String()
}
