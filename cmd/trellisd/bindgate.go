// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"fmt"
	"net"
)

// errNotLoopback is returned for a TRELLIS_ADDR that would put the API on a
// network before the operator account exists. An unclaimed daemon serves its
// setup page to whoever reaches it first with the setup code, and the code
// file is the only thing standing between a network and the account; on
// loopback that is someone already on the machine.
var errNotLoopback = errors.New(
	"trellisd binds loopback only until the operator account is set up; " +
		"finish setup in the browser or with `trellisd setup`, then restart with this address")

// requireBindAllowed refuses a listen address the daemon must not serve.
//
// A loopback address is always allowed: that is the desktop app ADR-0007
// describes, one operator's browser on the same machine. Any other address is
// allowed only once the account is claimed, so every request reaching the
// daemon from a network meets a login rather than a setup page.
//
// An empty host (":8446") means every interface, and a hostname other than
// "localhost" could resolve anywhere, so both are treated as non-loopback
// rather than resolved: the check has to be decidable before anything is bound.
func requireBindAllowed(addr string, claimed bool) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("parse listen address %q: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	if claimed {
		return nil
	}
	return fmt.Errorf("%w: refusing %q", errNotLoopback, addr)
}
