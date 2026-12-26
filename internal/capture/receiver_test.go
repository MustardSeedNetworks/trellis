// SPDX-License-Identifier: BUSL-1.1

package capture

import (
	"net"
	"testing"
)

func TestPermanentAddress(t *testing.T) {
	for in, want := range map[string]string{
		"00:11:22:33:44:55":       "00:11:22:33:44:55",
		"02:11:22:33:44:55":       "", // made up by the system
		"01:11:22:33:44:55":       "", // a group's
		"00:00:00:00:00:00":       "", // the driver gave none
		"00:11:22:33:44:55:66:77": "",
	} {
		addr, err := net.ParseMAC(in)
		if err != nil {
			t.Fatal(err)
		}
		if got := permanentAddress(addr); got != want {
			t.Errorf("permanentAddress(%s) = %q, want %q", in, got, want)
		}
	}
	if got := permanentAddress(nil); got != "" {
		t.Errorf("no address gave %q", got)
	}
}
