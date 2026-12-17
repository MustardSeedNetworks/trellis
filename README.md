# Trellis

**MSN's Wi-Fi survey and planning product**, also carrying Wi-Fi troubleshooting
alongside Seed. Glance at live signal/SNR/neighbor-APs, or open a project: floorplan +
walls, AP placement, coverage/SNR/data-rate/interference heatmaps, walk-surveys, and
calibration. A modern, cross-platform successor to AirMagnet Survey/Planner (EOL) and a
source-available alternative to Ekahau / Hamina / iBwave. **Both Seed and Trellis carry
Wi-Fi analysis; Trellis owns survey/planning** (decided 2026-09-03, superseding the
2026-06-20 "Seed exits Wi-Fi" decision).

> Status (2026-09-14): pre-alpha, one binary (`trellisd`). **Exists:** the measured-
> survey engine migrated from Seed (`core/survey`, ~92% covered), the survey Connect/gRPC
> API (`proto/trellis/survey/v1`), a four-page UI (Surveys, Coverage, Live scan, Reports; Import is an action on Surveys)
> wired to the live measured-survey workflow, and per-OS scan capture (macOS CoreWLAN,
> Linux nl80211, Windows Native WiFi — passive/active scan on all three, plus
> monitor-mode acquisition on Linux 2.4 GHz only, opted into from Settings; see
> `docs/10-WIFI-CAPTURE.md`).
> **Does not exist:** the predictive C++/GPU RF engine — Gate G1 ran 2026-09-07 and
> failed its original thresholds, and the owner re-scoped it on 2026-09-08 to 10 dB mean
> error against the Link-Live oracle, which the corrected run of 2026-10-15 passes
> (`docs/11-GATE-G1-RESULT.md`) — licensing, and the desktop shell (the
> macOS build is a hand-rolled bundle serving loopback HTTP, not Wails). The product/
> architecture plan lives in `docs/`; see `docs/06-ROADMAP.md` for a phase-by-phase
> status table.

## Why "Trellis"

A trellis is a structure you **deliberately design before growth** — the right
metaphor for site design and AP layout. Fits the MSN botanical fleet (Seed, Stem).

## The shape (one breath)

The target shape: a pure-function **C++/GPU RF engine** (scene → grids, golden-tested)
behind a **Go** core that owns domain/DB/orchestration/capture/licensing and serves one
protobuf API to a **React/TypeScript** WebGL UI — four isolated processes, schema-first
seams, shared-memory for big buffers, same Go core running desktop (Wails) or cloud.
Today it is one binary (`trellisd`): Go core + linked-in capture + embedded UI, no
engine process, no shared memory, no Wails.

```text
React+TS UI ──Connect/gRPC + binary grids──► Go core ──shmem/Arrow──► C++/GPU RF engine (planned)
                                               │
                                               ├─ SQLite (project) — Parquet (planned)
                                               ├─ internal/capture (Go, per-OS Wi-Fi radio)
                                               └─ Reporter (Go, pure-Go PDF via fpdf; headless Chromium planned)
```

## Install

Linux packages carry the daemon and a systemd **user** unit that ships
disabled — Trellis serves the one operator who runs it, on loopback, storing
surveys in their own data directory, so there is no system service and no
service user ([ADR-0007](docs/adr/ADR-0007-linux-packaging-and-service-contract.md)).

```bash
sudo apt install ./trellis_<version>_amd64.deb     # or: sudo dnf install ./trellis-<version>-1.x86_64.rpm
trellisd                                            # or, to have it come back after a reboot:
systemctl --user enable --now trellisd
```

Then open <https://127.0.0.1:8446> and [set it up](#first-run). Linux lets a
process trigger a Wi-Fi scan only with a capability Trellis cannot grant itself;
when it is missing, Settings > Daemon > Wi-Fi adapter shows the one command to
run ([docs/10-WIFI-CAPTURE.md](docs/10-WIFI-CAPTURE.md)).

### macOS (Apple silicon only)

Trellis for macOS runs on Apple silicon (arm64) only; there is no Intel build.
Install the notarized package from the release page:

```bash
sudo installer -pkg trellis-<version>-darwin-arm64.pkg -target /     # or double-click it
open -a Trellis
```

The package installs `/Applications/Trellis.app`: no launchd job and no open
port, mirroring the Linux contract above. One optional choice under Customize,
selected by default, is "Trust Trellis's certificate", which lets your browser
open Trellis without a security warning: the installer generates the
certificate, trusts it in the System keychain and hands it to your data
directory. Untick it to trust nothing; Trust this certificate in the web UI does it later. Start it
with `open -a Trellis`; it opens <https://127.0.0.1:8446> itself. To have it start at
login, add Trellis under System Settings > General > Login Items. Always launch
it as the app: macOS gives Wi-Fi network names only to the signed bundle, and
only after you allow its Location Services prompt
([docs/10-WIFI-CAPTURE.md](docs/10-WIFI-CAPTURE.md)). The bare `trellisd` in
the `.tar.gz` serves imported surveys but cannot name the networks it scans.

Uninstall with `sudo /Applications/Trellis.app/Contents/Resources/uninstall.sh`,
which also removes the certificate trust the installer added.
Surveys in `~/Library/Application Support/Trellis` are never deleted; remove
that folder yourself if you want them gone.

### Windows

Extract `trellis-<version>-windows-amd64.zip` (or `-arm64`) and run `install.ps1`
from an elevated PowerShell. It installs `trellisd.exe` to
`C:\Program Files\Trellis` and registers a Windows service named `Trellis`
that runs as its own virtual account (`NT SERVICE\Trellis`, never LocalSystem),
keeps surveys and its log under `%ProgramData%\Trellis` (owned by Administrators,
writable only by SYSTEM, Administrators and the service), and is **neither
started nor set to start at boot**, the counterpart of the disabled Linux user
unit:

```powershell
.\install.ps1                  # install, or upgrade in place; trusts Trellis's certificate
.\install.ps1 -SkipTrust       # the same, leaving the certificate untrusted
trellisd service start         # then open https://127.0.0.1:8446
trellisd service status        # also: stop, uninstall
sc config Trellis start= auto  # optional: start with Windows
.\install.ps1 -Uninstall       # surveys under %ProgramData%\Trellis are kept
```

The service serves imported surveys and reports but **cannot scan Wi-Fi**:
Windows gates WLAN scanning on a per-user Location grant in an interactive
session, which a service never has (#152). To survey with a live adapter, run
`trellisd.exe` from your own session. The service runs only the
`trellisd.exe` in `C:\Program Files\Trellis`: `trellisd service install`
refuses any other copy, and an upgrade with `install.ps1` moves a service an
earlier release registered elsewhere. `TRELLIS_ADDR`, `TRELLIS_DATA_DIR`
and `TRELLIS_TLS_*` set in the shell that runs `install.ps1` (or
`trellisd service install`) are copied into the service, and an upgrade keeps
the values the service already has for any the shell leaves unset; none of
them is a secret, since a service's environment is readable by every local
user. A
routable `TRELLIS_ADDR` is refused at install: a fresh service is unclaimed,
and an unclaimed daemon binds loopback only. It will not start if its data
directory is not owned by
SYSTEM or Administrators, grants write access to anyone else, or is a junction.
Set the service up in the browser: its setup code is in
`%ProgramData%\Trellis\data\setup\setup-code`. `trellisd setup` run from an
administrator shell writes the account under the administrator's identity, not
the service's virtual account, which the service may then be unable to read.

### First run

Every install starts with no account and no default password. On first start
`trellisd` writes a one-time setup code to `setup/setup-code` under its data
directory and logs the path; the setup page at `https://127.0.0.1:8446` shows
the same path. Read the code on that machine, enter it with the username and
password you choose, and you are signed in. The code works once and for 15
minutes; the page renews it after that.

The browser warns about the daemon's self-signed certificate until you trust
it, or until you set `TRELLIS_TLS_CERT` and `TRELLIS_TLS_KEY` to a certificate
it already trusts. To trust it, open Settings > Daemon > Trust this
certificate (or the link under the sign-in form) in the web UI on the computer
you browse from, which may be another machine: it downloads a profile for macOS
or a `.crt` for Windows and Linux, with one sentence of install steps for each,
and needs no `sudo`. `trellisd install-ca` remains for this host's own system store,
which command-line clients such as curl read; `trellisd install-ca
--print-fingerprint` and the `tlsFingerprint` in
`https://127.0.0.1:8446/__version` must match.

To restart Trellis, for example after an upgrade, use Settings > Daemon >
Restart Trellis. It asks for your password again, signs everyone out, and
restarts the daemon in place, so the service manager records no failure.

For a headless or scripted install, stop the daemon and run
`trellisd setup --generate-password` (prints a password once) or
`--password-stdin`, with the same `TRELLIS_DATA_DIR` the daemon uses. The
account is named `admin` unless you pass `--username NAME`; a username has no
spaces and is at most 64 characters.

Forgot the password? On the sign-in page choose "Forgot your password?". It
names a file to create on the host (`recovery/recover` under the data
directory); Trellis then writes a one-time token beside it. The token and a new
password reset the account, remove any authenticator and passkeys, and sign out
every session.

`TRELLIS_ADDR` may name a non-loopback address only once the account exists.
When it names one specific IP address, the generated certificate covers that
address; run `trellisd install-ca` with the same `TRELLIS_ADDR`, or it refuses
the certificate as naming an address this host did not ask for.

### Commands that remain, and why

Normal operation happens in the web UI: setup, sign-in, password recovery,
trusting the certificate (Settings > Daemon > Trust this certificate), choosing
and allowing a Wi-Fi adapter, including Linux monitor mode (Settings > Daemon >
Wi-Fi adapter), and restarting (Settings > Daemon > Restart Trellis). Allowing
an adapter and restarting ask for your password again. These steps still use a
terminal:

| Step | Why it stays a command |
| --- | --- |
| Installing the package (`sudo apt`/`dnf install`, the macOS `.pkg`, `install.ps1` from an elevated PowerShell) | Installing software is the operating system's privileged step, and Trellis is not running yet. The macOS package can also be double-clicked. |
| Starting Trellis (`trellisd`, `systemctl --user enable --now trellisd`, `open -a Trellis`, `trellisd service start`) | A daemon that is not running cannot offer a button. None of these needs `sudo`. Login Items on macOS and `sc config Trellis start= auto` on Windows are optional, one-time choices. |
| Reading the setup code, and creating the recovery file | These are the security boundary: they prove you control the computer Trellis runs on. The setup and recovery pages show the exact command for each operating system. |
| Granting the Linux scan capability (`sudo setcap ... trellisd`) | Trellis runs as you, so it cannot raise its own privileges. Packages do not grant the capability at install ([ADR-0007](docs/adr/ADR-0007-linux-packaging-and-service-contract.md)). When an adapter needs it, Settings shows the exact command, and Trellis restarts from Settings afterwards. |
| `trellisd install-ca` | Only for command-line clients such as curl on the Trellis computer, which read the system store. Browsers use the Trust this certificate download. |
| `trellisd setup ...` | Only for headless or scripted installs. The setup page is the normal path. |
| Uninstalling (`sudo .../uninstall.sh` on macOS, `install.ps1 -Uninstall` on Windows, the package manager on Linux) | A running Trellis cannot remove its own files, and removing the certificate trust the installer added needs administrator rights. |

## Docs (read in order)

| Doc | What |
| --- | --- |
| [docs/00-VISION.md](docs/00-VISION.md) | Problem, positioning, what it is / isn't |
| [docs/01-PRD.md](docs/01-PRD.md) | Functional + non-functional requirements, MVP scope |
| [docs/02-ARCHITECTURE.md](docs/02-ARCHITECTURE.md) | System architecture — processes, components, seams, data flows |
| [docs/03-TECH-STACK.md](docs/03-TECH-STACK.md) | Language per component + libraries + rationale |
| [docs/04-RF-ENGINE.md](docs/04-RF-ENGINE.md) | Propagation models, derived layers, calibration, GPU |
| [docs/05-DATA-MODEL.md](docs/05-DATA-MODEL.md) | Project bundle format, schema, measurement storage |
| [docs/06-ROADMAP.md](docs/06-ROADMAP.md) | Phased build plan with exit criteria |
| [docs/07-RISKS.md](docs/07-RISKS.md) | Risks + mitigations |
| [docs/08-SEED-TRELLIS-BOUNDARY.md](docs/08-SEED-TRELLIS-BOUNDARY.md) | Wi-Fi boundary — both products carry analysis, Trellis owns survey/planning (decided 2026-09-03) |
| [docs/09-SEED-MIGRATION.md](docs/09-SEED-MIGRATION.md) | Seed survey subsystem migration inventory (measured = reuse; engine = new) |
| [docs/adr/](docs/adr/) | Architecture Decision Records |
| [docs/contracts/](docs/contracts/) | Protobuf seam definitions (the keystone) |

## Repo layout (as of 2026-09-03)

```text
cmd/trellisd     Go. Single binary entrypoint.
core/            Go. Domain: core/survey (measured-survey engine), core/wifi (scan model).
internal/api     Go. Connect/gRPC handlers for the survey API.
internal/capture Go, per-OS Wi-Fi scan backends (macOS/Linux/Windows). The only cgo bits.
internal/i18n    Go. UI string catalog.
proto/           .proto (single source of truth) → codegen Go/TS. trellis/survey/v1 implemented.
ui/              TypeScript + React. Four pages: Surveys (with Import survey), Coverage, Live scan, Reports.
docs/            this.
deploy/          Packaging (macOS app bundle, etc.).
```

`/engine` (C++/GPU RF engine) and `/reporter` (headless-Chromium reporter) from the
target architecture are not started — the reporter that exists today is pure-Go
(`core/survey/report.go`, fpdf).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report vulnerabilities privately, per
[SECURITY.md](SECURITY.md).

## License

Trellis is source-available under the [Business Source License 1.1](LICENSE),
not an OSI-approved license. The Additional Use Grant permits any use except
offering the Licensed Work to third parties as a Wi-Fi Survey Service, as
defined in the LICENSE file. The work converts to Apache-2.0 on the Change Date
stated there (2030-08-01).

For commercial licensing inquiries: `kris.armstrong@icloud.com`.
