# ADR-0016 — Trellis.app answers macOS as an application (amends 0006)

**Status:** Accepted · 2026-12-22 (approved by the owner, relayed by the hub session)

## Context

Trellis.app runs trellisd itself (ADR-0006), because the process that reads the
radio must hold the Location grant. trellisd is not a Cocoa application, so
macOS cannot talk to it. Opening the app while it runs does nothing: macOS
starts no second copy, it sends the running one a reopen event that nobody
reads. An operator who closed the tab has to find the address in the log.

ADR-0006 confines cgo to `internal/capture`, and receiving that event needs
AppKit.

## Decision

Allow cgo in one more package, `internal/macapp`, behind
`//go:build darwin && cgo`. It runs AppKit's event loop on the process's first
thread, calls back when the app is opened again, and turns a quit request into
the SIGTERM the daemon already stops on. It knows nothing of the daemon.
trellisd uses it only when it runs from inside an application bundle.
`scripts/check-cgo-confinement.py` names both packages.

## Alternatives

- **A launcher as the bundle's executable** that starts trellisd and exits, so
  every activation runs it again. macOS grants Location to the process it
  launched, so the daemon would lose the identity ADR-0006 exists to keep.
- **An Objective-C binding without cgo.** A new dependency for one event, with
  the same coupling and none of the compiler's checks.
- **Leave it.** The app is Trellis's launcher on macOS, and one click has to
  open the page.

## Consequences

- `CGO_ENABLED=0 go build ./...` still compiles the tree; the app then does not
  answer reopen, as before.
- Trellis now receives macOS's quit request, so a logout waits for the
  daemon's normal shutdown.
