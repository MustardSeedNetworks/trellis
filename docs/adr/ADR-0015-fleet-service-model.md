# ADR-0015 — Trellis runs as a system service on every OS, like the rest of the fleet

Status: Accepted · Date: 2026-12-19 · Supersedes [ADR-0007](ADR-0007-linux-packaging-and-service-contract.md)
(the user unit, decision 6 and the Windows amendment's account) · Amends
[ADR-0014](ADR-0014-capture-adapter-approval.md) #2 and #5 and its Windows limit ·
Fleet policy msn-owner-decisions §29 and §36.4; plan row FR-TRL-SVC

## Context

ADR-0007 made Trellis the one product without a service: a systemd _user_ unit
that shipped disabled, data under `$XDG_DATA_HOME/trellis`, and the scan
capability left as `sudo setcap` for the operator to run. Its premises are
gone. Since ADR-0012 every daemon serves HTTPS and asks for a sign-in, so a
service is no longer an unauthenticated port handed to every local user. And
§36 requires that a default install reach a first scan with no terminal
command, which a postinstall that grants nothing cannot do.

seed, stem and niac already run a system service under their own account with
the capabilities in the unit. On Windows Trellis had a service, but it could
not scan: Windows gates WLAN scanning on the signed-in user's Location consent,
which a service never holds (#152). And approving a second adapter was refused
there, because roots' `ifpolicy` trusts only files SYSTEM or Administrators own
and the service ran as `NT SERVICE\Trellis`.

## Decision

### Linux

1. **A system unit, `/usr/lib/systemd/system/trellisd.service`, runs trellisd
   as the `trellis` system account**, which the package creates. The
   postinstall enables and starts it; an upgrade restarts it. The old user
   unit is deleted, with no compatibility path (pre-1.0). The package is
   named `trellisd`, after its binary and unit: Fedora ships an unrelated
   `trellis` package (FPGA tools), and sharing its name made `rpm -e` treat
   a removal of ours as an upgrade and leave the service running.
2. **The capabilities are in the unit, never on the file.**
   `AmbientCapabilities=CAP_NET_ADMIN CAP_NET_RAW`, with the bounding set the
   same two. `CAP_NET_ADMIN` triggers scans and drives monitor interfaces;
   `CAP_NET_RAW` opens monitor mode's packet socket. Only the service process
   holds them: a user who runs `/usr/bin/trellisd` gets none, which is the
   objection ADR-0007 #6 raised against `setcap` and the reason this shape
   answers it.
3. **Data lives in `/var/lib/trellis`**, owned by `trellis`, mode 0750. It is
   the Linux default of `apppaths.DataDir`, not only the unit's environment,
   so `trellisd setup` and the daemon open the same store. `TRELLIS_DATA_DIR`
   still overrides it, for development and tests.
4. **The postinstall migrates one operator's surveys there** (§29).
   - It moves the survey database (`surveys.db` and its `-wal`/`-shm`
     journal) and nothing else. The operator account, TLS certificate, setup
     state, recovery files and adapter approvals stay behind: they sat in a
     directory the operator could write, and the system service must not adopt
     credentials or approvals from one. The service starts unclaimed and the
     operator claims it with its setup code, or runs `sudo trellisd setup`,
     which writes as the `trellis` account.
   - The postinstall migrates only when `/var/lib/trellis` has no survey database yet,
     neither directory's instance lock is held (a live SQLite copy is not
     consistent), and exactly one account has a survey database under
     `~/.local/share/trellis`. Root cannot read another user's
     `XDG_DATA_HOME`, so a store kept elsewhere is not found; the message names
     the command that moves it.
   - It refuses a link or anything but a regular file. It copies rather than
     moves and leaves the source untouched; the copy is owned by `trellis` with
     mode 0600, and replaces nothing until SQLite has read it.
   - When it cannot choose or the copy fails, the service still starts, with an
     empty database. `trellisd migrate-data --from DIR` replaces a database
     that holds no surveys, keeping it as `surveys-replaced-<time>.db`, and
     refuses one that holds any. The service starts rather than refusing because an
     operator who wants neither home's surveys has nothing to resolve.
   - It runs on every install and upgrade. While the service has no surveys
     and a home does, it prints the commands again and copies nothing: the
     operator may have deleted the service's surveys on purpose.
5. **Removal stops and disables the unit. Purge deletes the account and
   `/var/lib/trellis`**; a plain remove keeps the surveys.

### Windows

6. **The service runs as LocalSystem, starts automatically, and is started by
   the installer**, as Seed's does. The ADR-0007 amendment kept it off
   LocalSystem because the loopback port had no login; it has one now
   (ADR-0012). The data directory belongs to SYSTEM and Administrators alone,
   so the approvals file the service writes is SYSTEM-owned and `ifpolicy`
   trusts it. Approving a non-default adapter works.
7. **A per-user scan helper holds the Location grant**, modelled on Seed's
   macOS Wi-Fi helper. `trellis-scanhelper.exe` is a GUI-subsystem build, so
   no console window opens, and it starts at every sign-in from the
   machine-wide Run key.
   - The service listens on an AF_UNIX socket,
     `%ProgramData%\Trellis\run\scan.sock`, and the helper connects to it.
     Go serves AF_UNIX on Windows with deadlines and no new dependency. The
     socket inherits from its directory a DACL that lets interactive users
     connect, and the directory lets them enter but not create, so only the
     service can put a socket there. An upgrade deletes the stale socket while
     the service is stopped, because a socket is a reparse point and the
     installer refuses those under its data root.
   - Each end reads the other's process ID from the socket
     (`SIO_AF_UNIX_GETPEERPID`), never from anything the peer says. The
     service accepts a helper only if its executable is the installed
     `trellis-scanhelper.exe` and it runs in the active console session. The
     newest such connection replaces the last.
   - The helper answers a server only if it runs as SYSTEM, so a socket some
     other process managed to open cannot collect a user's scans.
   - The protocol is newline-delimited JSON, one reply per request: `scan` an
     adapter by GUID, and `consent` to read the Location setting.
   - Adapters are still listed by the service itself; WLAN enumeration needs
     no consent.
8. **"No helper" and "Location denied" are different answers.** With no
   helper connected, a scan fails with a reason that says nobody signed in to
   the console is running the helper. A denied consent is reported as
   denied, with where to grant it.

### macOS

9. **The app keeps the Location consent and reports its live state.** Nothing
   changes in how Trellis.app runs (ADR-0006, ADR-0007's `.pkg` paragraph).

### Every OS

10. **`GetCaptureCapability` reports the Location consent, read on every
    call** (`location_consent`): macOS asks CoreWLAN, the Windows service asks
    the helper, and Linux reports not applicable. FR-TRL's readiness item reads
    this one field.
11. **ADR-0014 #5 is replaced.** With the capabilities in the unit, a refusal
    for a missing capability names the service rather than a `setcap` command:
    "run Trellis as the trellisd service, whose unit grants them". No message,
    doc or test in Trellis prints `setcap` any more.

## Consequences

- An rpm or deb install reaches a scan with no terminal command. The first-run
  link and the readiness checklist are FR-TRL's.
- Every surveyor on a Linux host now shares one store, which ADR-0012's
  single account already implied. Per-user stores are gone.
- `ProtectHome=yes` and the kernel protections ADR-0007's user unit could not
  carry are now in the unit.
- The Windows scan path depends on a signed-in console user, the same
  precondition a survey laptop always had. A helper started before the service
  retries every few seconds.
- Seed needs the same per-user Windows IPC when its Wi-Fi features reach
  Windows. When a second product needs it, it moves to roots (§24), as a plan
  row of its own.
