// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"log/slog"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
)

// bundleLaunchURL returns the address to open in the operator's browser when
// exe is the daemon inside a macOS application bundle, and false otherwise.
//
// A Finder launch of Trellis.app gives the operator nothing to look at: the
// bundle runs trellisd with no window and no terminal, and after a port
// fallback the habitual address reaches whatever holds 8446 (#157). So a
// bundled launch opens the address it actually bound, once. A CLI or systemd
// start runs a binary outside any bundle and never opens a browser.
//
// exe is taken as reported, not resolved: a shell symlink into the bundle is a
// CLI start, and resolving it would make it look like a Finder launch.
func bundleLaunchURL(exe string, addr net.Addr) (string, bool) {
	if !inAppBundle(exe) {
		return "", false
	}

	tcp, ok := addr.(*net.TCPAddr)
	if !ok {
		return "", false
	}
	// A claimed daemon may bind every interface; the browser is on this
	// machine. Loopback opens as localhost, which the generated certificate
	// names and which is the origin passkeys work on by default.
	host := tcp.IP.String()
	if tcp.IP == nil || tcp.IP.IsUnspecified() || tcp.IP.IsLoopback() {
		host = "localhost"
	}
	u := url.URL{Scheme: "https", Host: net.JoinHostPort(host, strconv.Itoa(tcp.Port)), Path: "/"}
	return u.String(), true
}

// launchURL is the address the bundled daemon serves, once it does.
var launchURL atomic.Pointer[string]

// openLaunchURL opens the page of the bundled daemon in the operator's
// browser. Before the daemon listens there is none, and it opens it itself.
func openLaunchURL(ctx context.Context) {
	target := launchURL.Load()
	if target == nil {
		return
	}
	if err := openBrowser(ctx, *target); err != nil {
		slog.Warn("could not open the browser; open the address by hand", "url", *target, "error", err)
	}
}

// inAppBundle reports whether exe is the daemon inside a macOS application
// bundle, which is a launch with no terminal to print to.
func inAppBundle(exe string) bool {
	macOS := filepath.Dir(exe)
	contents := filepath.Dir(macOS)
	return filepath.Base(macOS) == "MacOS" && filepath.Base(contents) == "Contents" &&
		strings.HasSuffix(filepath.Dir(contents), ".app")
}
