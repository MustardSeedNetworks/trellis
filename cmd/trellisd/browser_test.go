// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"net"
	"testing"
)

func TestBundleLaunchURL(t *testing.T) {
	const bundled = "/Applications/Trellis.app/Contents/MacOS/trellisd"
	loopback := func(port int) net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port} }

	tests := []struct {
		name  string
		exe   string
		addr  net.Addr
		want  string
		opens bool
	}{
		{"bundle on the canonical port", bundled, loopback(8446), "https://localhost:8446/", true},
		{"bundle after a port fallback", bundled, loopback(8447), "https://localhost:8447/", true},
		{
			"bundle bound to every interface", bundled,
			&net.TCPAddr{IP: net.IPv4zero, Port: 8448}, "https://localhost:8448/", true,
		},
		{
			"bundle bound to IPv6 loopback", bundled,
			&net.TCPAddr{IP: net.IPv6loopback, Port: 8446}, "https://localhost:8446/", true,
		},
		{
			"bundle bound to one LAN address", bundled,
			&net.TCPAddr{IP: net.IPv4(192, 0, 2, 10), Port: 8446}, "https://192.0.2.10:8446/", true,
		},
		{"bundle copied outside Applications", "/Users/s/Desktop/Trellis.app/Contents/MacOS/trellisd", loopback(8446), "https://localhost:8446/", true},
		{"CLI install", "/usr/local/bin/trellisd", loopback(8446), "", false},
		{"systemd install", "/usr/bin/trellisd", loopback(8446), "", false},
		{"go run build cache", "/tmp/go-build123/b001/exe/trellisd", loopback(8446), "", false},
		{"MacOS directory outside a bundle", "/opt/Contents/MacOS/trellisd", loopback(8446), "", false},
		{"bundle resources, not the executable directory", "/Applications/Trellis.app/Contents/Resources/trellisd", loopback(8446), "", false},
		{"non-TCP listener", bundled, &net.UnixAddr{Name: "/tmp/trellisd.sock", Net: "unix"}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, opens := bundleLaunchURL(tt.exe, tt.addr)
			if opens != tt.opens || got != tt.want {
				t.Fatalf("bundleLaunchURL(%q, %v) = %q, %v; want %q, %v",
					tt.exe, tt.addr, got, opens, tt.want, tt.opens)
			}
		})
	}
}
