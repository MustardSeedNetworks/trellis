// SPDX-License-Identifier: BUSL-1.1

// Package version provides build-time version information for Trellis.
//
// Values are populated in this order of precedence:
//  1. -ldflags injected at build time (canonical for releases)
//  2. [runtime/debug.ReadBuildInfo] VCS settings (modules built locally)
//  3. Compile-time defaults ("dev" / "unknown")
//
// ldflags example:
//
//	go build -ldflags "-X github.com/MustardSeedNetworks/trellis/internal/version.Version=v1.2.3"
package version

import (
	"github.com/MustardSeedNetworks/roots/pkg/buildinfo"
	"github.com/MustardSeedNetworks/roots/pkg/fleet"
)

// These variables are set via ldflags at build time. Names match the
// canonical contract used by sibling projects (seed, stem, niac).
//
//nolint:gochecknoglobals // Build metadata injected via ldflags.
var (
	Version     string // -X .../internal/version.Version=v1.2.3
	Commit      string // -X .../internal/version.Commit=abc1234
	BuildTime   string // -X .../internal/version.BuildTime=2025-01-10T12:00:00Z
	UIBuildHash string // -X .../internal/version.UIBuildHash=<md5 of internal/api/ui>
)

// Build is the running binary's build metadata: the ldflags values, with what
// they left empty filled from the Go toolchain.
func Build() buildinfo.Info {
	return buildinfo.Info{Product: fleet.Trellis, Version: Version, Commit: Commit, BuildTime: BuildTime, UIBuildHash: UIBuildHash}.Resolve()
}
