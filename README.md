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

Linux packages install the system service `trellisd.service`, enabled and
started, running as the `trellis` account with the two capabilities a Wi-Fi
scan needs granted in the unit. Surveys live in `/var/lib/trellis`
([ADR-0015](docs/adr/ADR-0015-fleet-service-model.md)).

```bash
sudo apt install ./trellisd_<version>_amd64.deb    # or: sudo dnf install ./trellisd-<version>-1.x86_64.rpm
```

Supported Linux systems: Ubuntu 24.04 LTS or later, Debian 13 or later, RHEL 10 and its
rebuilds (Rocky, AlmaLinux), and the Fedora releases that Fedora still supports; x86_64 and
ARM64. Older systems are neither tested nor supported, and the package does not check for
them.

The install prints the setup link, with its one-time code, to open in a browser
on that computer; [first run](#first-run) explains the page. Run
`sudo trellisd setup link` to print it again while Trellis is not set up.

Installing a newer `.deb` or `.rpm` leaves the service as you set it: a running one runs
the new version, and one you stopped, disabled or masked stays so. The update units you
disabled stay disabled too. After you remove Trellis, the next install starts them all again.

Automatic updates wait while the service is stopped or disabled. An update that you start
with `sudo trellisd update` or in Settings starts a stopped service, and so does finishing
one that was cut off. To keep the service down, use `sudo systemctl mask trellisd`.

Installed into a system image, the service starts at the first boot. To keep it down there,
use `systemctl mask trellisd` in the image: the first boot may enable a disabled unit again.

Removing the package keeps the surveys in `/var/lib/trellis`. To delete them too:

```bash
sudo apt purge trellisd        # Debian, Ubuntu
# RHEL, Fedora: rpm has no purge, so after `sudo dnf remove trellisd`
sudo rm -rf /var/lib/trellis
sudo env LC_ALL=C find /var/lib -regextype posix-extended -mindepth 1 -maxdepth 1 -user 0 \
  \( -type d -regex '.*/\.trellisd-(rollback|moving|updating|update-([A-Z2-7]{26}|[0-9]{1,10}|replaced-data(\.new)?)|taken-[0-9a-f]{16}-old)' \
  -o -type f -regex '.*/\.(trellisd-taken-[0-9a-f]{16}|\.trellisd-taken-[0-9a-f]{16}\.tmp-[A-Z2-7]{26})' \) \
  -exec grep -q / /proc/self/mountinfo \; ! -exec grep -q ' {}[/ ]' /proc/self/mountinfo \; \
  -exec rm -rf --one-file-system --preserve-root=all {} +
sudo userdel trellis
```

Trellis refuses to be removed while an update or a rollback is unfinished, because
only the installed version can finish it. It names the command that does, and says
how to remove Trellis anyway.

### macOS (Apple silicon only)

Trellis for macOS runs on Apple silicon (arm64) only; there is no Intel build.
Install the notarized package from the release page:

```bash
sudo installer -pkg trellisd-<version>-darwin-arm64.pkg -target /     # or double-click it
open -a Trellis
```

The package installs `/Applications/Trellis.app` and links
`/usr/local/bin/trellisd` to the command inside it (a file you put there
yourself stays): no launchd job and no open port, mirroring the Linux contract
above. One optional choice under Customize,
selected by default, is "Trust Trellis's certificate", which lets your browser
open Trellis without a security warning: the installer generates the
certificate, trusts it in the System keychain and hands it to your data
directory. A package installed over an earlier one keeps that certificate, so
nothing has to be trusted again, and makes a new one only when it no longer
fits or has less than 30 days left. If you took the trust away by hand, the
next package adds it again unless you untick the choice. Untick it to trust
nothing; Trust this certificate in the web UI does it later. Start it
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

Run `trellisd-<version>-windows-amd64.msi` from the release page and approve the
administrator prompt. Windows on Arm runs the same package. It installs
`trellisd.exe` and `trellis-scanhelper.exe` to `C:\Program Files\Trellis`,
registers a Windows service named `Trellis` that runs as LocalSystem and starts
with Windows, trusts Trellis's certificate on this computer, allows port 8446 in
Windows Firewall on Domain and Private networks, and opens the setup page. The
Trellis entry in the Start menu opens it again. Surveys and the log are kept
under `%ProgramData%\Trellis` (owned by Administrators, writable only by SYSTEM
and Administrators) ([ADR-0015](docs/adr/ADR-0015-fleet-service-model.md)):

```powershell
msiexec /i trellisd-<version>-windows-amd64.msi /qn                # silent; add TRUSTCERT=0 or FIREWALL=0 to skip either
trellisd service status                                            # says why it stopped; also: start, stop
msiexec /x trellisd-<version>-windows-amd64.msi                    # or Settings > Apps; surveys are kept, PURGE=1 deletes them
```

While an update is unfinished, uninstalling fails: run `trellisd update` as
administrator first, or uninstall with `PURGE=1` to delete everything without
finishing it.

Automatic updates wait while the service is stopped or its startup type is Disabled. An
update that you start with `trellisd update` or in Settings starts a stopped service, and
refuses while the startup type is Disabled.

The package is not signed yet, so SmartScreen warns about it: choose More info,
then Run anyway, once you have checked it against the release's
`checksums.txt`. The firewall rule does nothing until `TRELLIS_ADDR` names an
address other than loopback.

The service deletes its scan helper socket, `%ProgramData%\Trellis\run\scan.sock`,
when it stops. If it crashed instead, the socket can remain after uninstalling:
Windows Installer cannot delete a socket. Delete `C:\ProgramData\Trellis\run`
by hand.

Windows gates WLAN scanning on the signed-in user's Location consent, which a
service never holds (#152), so the scan helper does the scanning: it starts at
every sign-in, runs as that user, and scans for the service over a local
socket. Turn on Settings > Privacy & security > Location and allow desktop
apps; `GetCaptureCapability` reports whether it is on. The service runs only the
`trellisd.exe` in `C:\Program Files\Trellis`: `trellisd service install`
refuses any other copy. To give the service `TRELLIS_ADDR`, `TRELLIS_DATA_DIR`
or `TRELLIS_TLS_*`, set them in a terminal opened as administrator and run
`trellisd service install`: they are copied into the service, and it keeps the values it already
has for any the shell leaves unset. An update or a rollback in Settings >
Updates keeps them, and so does installing a newer MSI. None of them is a secret, since a service's
environment is readable by every local user. A
routable `TRELLIS_ADDR` is refused at install: a fresh service is unclaimed,
and an unclaimed daemon binds loopback only. It will not start if its data
directory is not owned by
SYSTEM or Administrators, grants write access to anyone else, or is a junction.
The data directory is `%ProgramData%\Trellis\data` for the service and every
`trellisd` command alike, with no environment needed. Only a terminal opened as
administrator may use it; in any other `trellisd` stops and says so. A command
run as an administrator creates it, and `%ProgramData%\Trellis\logs`, for SYSTEM and
Administrators alone when it is missing; the service creates only the log
directory. If the service does not start, the reason is in that log, and in
Event Viewer under Windows Logs > Application, source `Trellis`.
Set the service up in the browser: its setup code is in
`%ProgramData%\Trellis\data\setup\setup-code`.

On Windows, a link (symbolic link or junction) inside the data folder isn't
supported: the service doesn't start with one, and an update is refused.

### First run

Every install starts with no account and no default password. On first start
`trellisd` writes a one-time setup code to `setup/setup-code` under its data
directory and logs the path; the setup page at `https://localhost:8446` shows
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

Trellis generates two certificates: the one it serves, and the authority that
signed it. The authority is what you trust. It can only vouch for this host's own
names, and its private key was discarded once it had signed.

To replace both, for example when the service's private key may have been copied,
run `trellisd install-ca --new-certificate` and restart Trellis. The restart makes a
new key, certificate and authority. The old authority stays trusted where it was,
and whoever has the old key can still pose as this host there. So run `trellisd
install-ca` again on this host, and remove the old authority from every trust store
that holds it; on Linux and Windows, install-ca does that for this host.

A renewed certificate is served without a restart: trellisd notices the files
changing within a few seconds, and on Linux and macOS a SIGHUP (`sudo systemctl
reload trellisd`) reads them at once. A pair that does not load is logged and
the old one keeps serving.

`trellisd open` opens the running Trellis in the default browser, on whichever
port it bound; the Trellis entry in the Linux app menu runs it.

After the claim, setup offers an authenticator app as a second factor, or a
passkey. For the app, type the key it shows into the app and enter the app's
first code; sign-in then asks for a code after the password. A passkey signs
you in on its own, with no password, and "Forgot password" can reset the
password with it (your passkeys and authenticator app stay; every session is
signed out). Settings > Account changes the password (every other session is
signed out), adds, renames or removes passkeys, adds or removes the
authenticator app (adding or removing either asks for the password again;
removing the app also takes a current code), and signs out.

Passkeys work on one address: `https://localhost` on the port Trellis serves,
or the `https://` origin you set in `TRELLIS_PUBLIC_ORIGIN` (a host name, not
an IP address; Trellis refuses to start with anything else). A page opened at
another address, such as `https://127.0.0.1:8446`, offers no passkeys and
names the address where they work.

To restart Trellis, for example after an upgrade, use Settings > Daemon >
Restart Trellis. It asks for your password again, signs everyone out, and
restarts the daemon in place, so the service manager records no failure.

For a headless or scripted install, stop the daemon and run
`trellisd setup --generate-password` (prints a password once) or
`--password-stdin`, with the same `TRELLIS_DATA_DIR` the daemon uses. On
Windows, `setup`, `backup`, `restore`, `install-ca` and `support-bundle` find the
one that the installed service was given on their own. The
account is named `admin` unless you pass `--username NAME`, and Trellis looks
for updates unless you pass `--updates off`, the setup page's air-gapped choice; a username has no
spaces and is at most 64 characters. On Linux run it for the service as
`sudo systemctl stop trellisd && sudo trellisd setup --generate-password`; it
writes as the `trellis` account.

Forgot the password? On the sign-in page choose "Forgot your password?". It
names a file to create on the host (`recovery/recover` under the data
directory); Trellis then writes a one-time token beside it. The token and a new
password reset the account, remove any authenticator and passkeys, and sign out
every session.

`TRELLIS_ADDR` may name a non-loopback address only once the account exists.
Trellis's certificate then has to cover this computer's name, and the address
when `TRELLIS_ADDR` names one specific IP address. If it does not yet, Trellis
makes a new certificate at its next start and says so in its log. Trust the new
one once: run `trellisd install-ca` on this computer, with the same
`TRELLIS_ADDR` for a specific IP address, or it refuses the certificate as
naming an address this host did not ask for. On other computers, use Trust this
certificate in the web UI. The same goes for a computer that is given a new name
while other computers can reach Trellis. Without `TRELLIS_ADDR`, a new name
changes nothing where the certificate is already trusted. A certificate that
names the earlier host name cannot be newly trusted, though: Trellis refuses it
and names the command that replaces it, `trellisd install-ca --new-certificate`,
followed by a restart. The macOS package replaces such a certificate by itself.

On Linux the service keeps its data in `/var/lib/trellis` and starts with no
other directory, because its updates copy and restore that one. To keep the data
on another disk, mount the disk at `/var/lib/trellis`, or bind a directory
there with `sudo mount --bind /your/directory /var/lib/trellis` and this line in
`/etc/fstab`:

```text
/your/directory /var/lib/trellis none bind,nofail,x-systemd.requires-mounts-for=/your/directory 0 0
```

The disk needs a line of its own in `/etc/fstab`.
The last option lets the bind wait for the disk: without the disk Trellis does not start,
instead of starting on an empty directory. `nofail`, here and in the disk's own line,
lets the rest of the system start without it. Once the disk is back, run
`sudo systemctl start trellisd`. A symbolic link in
place of the directory is not supported.

An update also needs free space in `/var/lib`, for up to three copies of
the data: check `sudo du -sh /var/lib/trellis` against `df -h /var/lib`. A
`trellisd` that you run by hand takes any `TRELLIS_DATA_DIR`, on Windows any but
the installed service's. One in a container
that does not show the service's control group, or under a copy of the unit with
another name, counts as run by hand.

### Updating

Settings > Updates chooses how Trellis updates: Off (no update request at
all, the air-gapped choice), Check and notify (the default; first-run setup
records on or off), or Install automatically. Nothing calls out before setup
is complete. While updates are on, Trellis looks for a newer release every six
hours and shows it with its release notes. Changing the mode, Install and Roll
back ask for your password again.

On Linux and Windows, Install hands the request to a root-owned trigger
(the `trellisd-update.path` and daily `trellisd-update.timer` units on Linux,
the "Trellis Update" scheduled task on Windows), which runs `trellisd update
--scheduled`. It verifies the release offline (signature, checksum, build
provenance), copies the data directory, installs it, and goes back to the
previous release if the new one does not start. An install never interrupts a
survey walk: it runs once the walk ends. After an update on Linux, Roll back
restores the previous release and the surveys as they were before it. A
rollback never waits for a walk: end the walk first. From a terminal,
`sudo trellisd update` installs now and `sudo trellisd update --mode
off|check|automatic [--source SOURCE]` sets the mode; `--source` takes an
https mirror or an absolute directory for an air-gapped install. Without root
the verb exits 77.

Automatic updates leave a release alone whose update failed and was undone: for
seven days, or, if it did not get done with its start, until a newer release is
out. Install still tries it at once. `update-undone-log.json` in the data
directory holds up to five of the last lines that release logged (not on
Windows). Backups and support bundles leave it out; do not send it to anyone who
may not install updates.

When Settings > Updates says that updates cannot be installed from the page, what
starts the updater is missing, switched off or failed, so nothing would take the
request. Trellis leaves none behind, and refuses to roll back the same way. If it is
missing, install the newest package again. Otherwise the page shows the command for
this computer, such as `sudo systemctl enable --now trellisd-update.path`.
`sudo trellisd update` works either way.

An update that was cut off is finished, or undone, whatever the update mode is: a
trigger of its own runs `trellisd update --settle`, which installs no other
release and uses no network. On Linux (`trellisd-update-boot.timer`) it runs two
minutes after a boot, and every five minutes from then on; on Windows, a few
minutes after the computer starts. Until then Trellis may not start,
and says so in its log. To do it at once, run `sudo trellisd update`.

On macOS, Trellis.app does not update itself: Settings > Updates still shows a
newer release, with a link to download it, and `trellisd update` names the
[release page](https://github.com/MustardSeedNetworks/trellis/releases/latest).
Install the new `.pkg` over the old one.

#### Going back after an update

When an update changes how surveys are stored, Trellis first copies them to
`surveys.db.before-upgrade-<from>-to-<to>-<time>.db`, beside `surveys.db`, and
logs the name. If the disk has no room for the copy and the change, Trellis does
not start or change the surveys, and says how much space it needs. It keeps one
copy, the newest.

An older Trellis does not open surveys a later one has changed. It leaves them
as they are, and says so. Install the later version again, or go back:

1. Stop Trellis, with the later version installed. To keep what you surveyed
   since the update, run `trellisd backup`: only that version, or a newer one,
   can restore it.
2. Run `trellisd restore` with the copy. That replaces the surveys only: the
   account, the certificate and the update choice stay as they are. The
   surveys it replaces, with all you surveyed since the update, are kept beside
   them as `surveys-replaced-<time>.db`, which only the later version can read.
   Do not start Trellis yet: the later version would change the surveys again.
3. Install the older version, and start Trellis. The Windows installer does not
   replace a later version: uninstall that first, which keeps your data. On Linux
   use `sudo apt install --allow-downgrades ./FILE` or `sudo dnf install
   --allow-downgrade ./FILE`.

If the older version is installed already, it says so when it stops, and names
the copy. Stop Trellis, run its `trellisd restore` with the copy, and start it
again.

To return to the newer surveys, install the later version, stop it, and run its
`trellisd restore` with the `surveys-replaced` file.

Roll back in Settings, on Linux, puts the older surveys back by itself.

### Commands that remain, and why

Normal operation happens in the web UI: setup, sign-in, password recovery,
trusting the certificate (Settings > Daemon > Trust this certificate), choosing
and allowing a Wi-Fi adapter, including Linux monitor mode (Settings > Daemon >
Wi-Fi adapter), restarting (Settings > Daemon > Restart Trellis), and updating
(Settings > Updates). Allowing an adapter, restarting and updating ask for your
password again. These steps still use a terminal:

| Step | Why it stays a command |
| --- | --- |
| Installing the package (`sudo apt`/`dnf install`, the macOS `.pkg`, the Windows `.msi`) | Installing software is the operating system's privileged step, and Trellis is not running yet. The macOS and Windows packages can also be double-clicked. |
| Starting Trellis on macOS (`open -a Trellis`) | The app holds the Location consent, so it runs in your session; Login Items is an optional, one-time choice. The Linux and Windows installers start the service themselves. |
| Reading the setup code, and creating the recovery file | These are the security boundary: they prove you control the computer Trellis runs on. The setup and recovery pages show the exact command for each operating system. |
| `trellisd install-ca` | Only for command-line clients such as curl on the Trellis computer, which read the system store. Browsers use the Trust this certificate download. |
| `trellisd install-ca --new-certificate` | It cuts off every computer that trusted the old certificate, so it runs on the Trellis computer, on purpose. |
| `trellisd setup ...` | Only for headless or scripted installs. The setup page is the normal path. |
| `trellisd support-bundle [-o FILE]` | Writes a support bundle (platform, build, settings, the running daemon's status and the end of its log, credentials removed) to send with a support request. Nothing is uploaded; review the file first. On Linux, attach `journalctl -u trellisd` output as well. |
| `trellisd update --source ...` | Only to update from a mirror or an air-gapped directory. The release source is not a browser setting. |
| `trellisd backup [-o FILE]` | Archives the operator account, the TLS pair, the update choice and the surveys to an owner-only file. It runs with the daemon stopped, so the copy is consistent. Do not copy the data directory with hard links (`cp -al`) instead: Trellis does not start while such a copy exists, and names the file. |
| `trellisd restore FILE` | Puts a backup's state back, with the daemon stopped, and lists each file it restored or removed. A backup that is damaged, or that this version cannot read, is refused and changes nothing. Wi-Fi adapter approvals are not in a backup; Settings asks for them again. It also takes the copy of the surveys that an update keeps. |
| Uninstalling (`sudo .../uninstall.sh` on macOS, Settings > Apps on Windows, the package manager on Linux) | A running Trellis cannot remove its own files, and removing the certificate trust the installer added needs administrator rights. |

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
