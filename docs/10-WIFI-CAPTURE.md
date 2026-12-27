<!-- SPDX-License-Identifier: BUSL-1.1 -->

# Wi-Fi capture capabilities

What Trellis can actually measure on each host OS, and what it cannot. Written
from measurements on real hardware, not from vendor documentation.

## Two tiers, and why the distinction matters

Wi-Fi capture splits into two capabilities with very different costs. Conflating
them is how survey products end up promising data they cannot collect.

**Tier 1 — BSS scanning.** The OS scans and hands back a list of visible BSSs:
SSID, BSSID, RSSI, noise, channel, width, band, security. This is what a
coverage survey needs, and it is available on every platform without special
privilege.

**Tier 2 — frame capture (monitor mode).** The radio is put into monitor mode
and every 802.11 frame is captured. This is the only way to get channel
utilisation, retry rates, airtime, and per-frame rather than per-scan RSSI. It
requires elevated privilege everywhere and takes the interface off the network
while it runs.

Tier 1 is _mostly_ unprivileged, with one measured exception — Linux needs
`CAP_NET_ADMIN` to trigger a scan, though not to read the cache. That is why the
privilege claim below is stated per platform rather than as a blanket.

Trellis implements Tier 1 on macOS, Linux and Windows. Tier 2 is not
implemented on any platform.

## Tier 1 — what is implemented

### macOS

Implemented, via CoreWLAN (`internal/capture/capture_darwin.go`), linked
directly into trellisd (ADR-0006).

**Cadence is the binding constraint.** Measured on macOS 27.0, Apple Silicon:

| | |
| --- | --- |
| Active scan (`scanForNetworks`) | 3–4 s |
| Repeat call inside the cache window | 0.04 s, **returns the same values** |
| Interval between genuinely fresh samples | ~2–6 s |

Calling faster does not sample faster — it re-reads a cache. The effective
ceiling is roughly **0.25–0.3 Hz**, set by the radio.

Continuous operation is possible and does not require polling:
`CWEventTypeScanCacheUpdated` fires whenever the scan cache updates, and
`cachedScanResults` then costs nothing. Measured caveat: the event fires only
when a scan actually occurs. Over 40 s with nothing scanning, zero events
arrived. So a continuous capture drives its own scan on a timer and treats the
event as a way to pick up samples other processes trigger, not as free
background telemetry.

**Practical consequence for survey UX:** at walking pace a fresh sample arrives
every few metres. Stop-and-measure is comfortably within the platform's
ability; fast continuous walking is not, and no amount of code changes that.

**An answer from the cache is not a reading of the place.** After a move it holds
what the place before heard, and CoreWLAN does not mark it. Trellis goes by the time:
an answer in under half a second is remembered. A single point then waits five
seconds and scans again, up to three times, and is refused if every answer was
remembered. A walk stores none. The live view shows them. Measured over 50 scans:
6 of 10 answers were remembered 5 s after the last one, and 1 of 10 after 10 s.

**Permission.** macOS hides SSID and BSSID from any process without Location
Services authorization, and a scan without it **does not fail** — it returns the
right number of networks, with correct RSSI and channel, and every identifier
emptied. Three conditions must all hold:

1. The process runs inside a signed `.app` bundle.
2. The bundle carries `com.apple.security.personal-information.location`.
   Without it, `locationd` registers the client and then declines to show the
   prompt at all, which is indistinguishable from macOS refusing to prompt.
3. The process is launched through LaunchServices. A directly executed inner
   binary registers as `com.apple.locationd.executable-<path>` — a _different_
   client from its bundle, holding no grant. Notarization does not change this;
   a notarized, stapled, authorized bundle still returned 0 of 11 networks with
   a BSSID under direct execution.

Any of the three missing produces the same silent result: a successful scan
naming nothing. `roots/pkg/corewlan` treats a scan that found networks and
named none of them as `ErrLocationDenied`, because a real observation always
carries a BSSID.

Check a bundle's grant with `deploy/macos/location-status.py` (exit 0 authorized,
1 registered but not authorized, 2 unknown to locationd).

**Two consequences of launching through LaunchServices**, both measured, both
handled in `internal/apppaths`:

| | |
| --- | --- |
| Working directory | `/` — a relative data directory would resolve under the filesystem root |
| stdout and stderr | `/dev/null` — a bundled daemon logging to stdout is silent |

So the bundled daemon keeps its survey store at
`~/Library/Application Support/Trellis` and its log at
`~/Library/Logs/Trellis/trellisd.log`. That log is the only output it has; the
capture-readiness line at startup is where an operator sees whether this launch
can read network names.

A bundle launch opens the operator's default browser once, at the address the
daemon actually bound, after the listener is up. `trellisd` binds
`127.0.0.1:8446`, and walks `8447..8455` when something already holds the port —
the fleet convention — so with 8446 held the browser opens at 8447 rather than at
whatever holds the habitual address (#157). The `trellisd listening` line in the
log, and the port in the instance lock, name the same address. Only a binary
running from inside an `.app` bundle does this; a CLI or systemd start never
opens a browser. Opening the app again while it runs opens the page again:
LaunchServices does not start a second copy, it asks the running one to reopen
(`internal/macapp`).

A `TRELLIS_ADDR` given by an operator is taken literally and fails rather than
moving. It must be a loopback address until the operator account is set up
(#160, [ADR-0012](adr/ADR-0012-every-daemon-signs-in-over-tls.md)). The bundle
always opens its `https` address; on first launch that page asks for the setup
code from `~/Library/Application Support/Trellis/setup/setup-code`, a path the
page itself shows and `~/Library/Logs/Trellis/trellisd.log` records.

Environment variables _do_ reach the app when it is launched with `open` from a
shell (`TRELLIS_ADDR=… open -a Trellis.app` works), but not when it is started
from the Finder or the Dock, which inherit launchd's environment instead.

**Building and running it:** releases ship this bundle in the notarized
`trellisd-<version>-darwin-arm64.pkg` (`deploy/macos/build-pkg.sh`, run by
`release.yml`); to build one yourself:

```bash
npm --prefix ui ci && npm --prefix ui run build
./deploy/macos/build-app.sh 0.2.0
./deploy/macos/notarize-app.sh          # for distribution; see below
open -a dist/macos-app/Trellis.app
python3 deploy/macos/location-status.py
```

**Notarization is for distribution, not for permission.** Without it a bundle
copied to another Mac is quarantined and Gatekeeper refuses to open it. It does
not affect what a scan can see — that is the entitlement plus the launch path —
and it does not rescue a directly executed inner binary, which was verified
against a notarized, stapled, authorized bundle returning 0 of 11 BSSIDs.

Notarization also does not disturb an existing Location Services grant:
re-signing and stapling the same bundle identifier at the same path kept the
grant, and the bundle went on reporting named BSSIDs.

### Linux

Implemented, via nl80211 over generic netlink
(`internal/capture/capture_linux.go`) on roots' `pkg/nl80211` client, with
the elements decoded by roots' `pkg/dot11`. Pure Go, so R5's cgo boundary
costs Linux nothing.

The backend is a scan request plus a scan-results notification, which is the
same shape as the macOS event and has no equivalent cache-window restriction. Linux also has the strongest monitor
mode support of the three platforms, so it is the natural first host for Tier 2.

**Privilege, measured** (RTL8723BU USB adapter):

| | |
| --- | --- |
| root, trigger scan | 11 BSSes |
| unprivileged, trigger scan | `Operation not permitted` (EPERM) |
| unprivileged, `scan dump` (cached) | 11 BSSes |

Triggering needs `CAP_NET_ADMIN`; reading the cache does not. Unlike macOS this
is a real privilege boundary, and the capability comes from the service unit
(ADR-0015).
Cached-only is not a free option: the cache is stale, and stays empty if nothing
else on the host ever scans. This backend therefore reports `ErrPermission`
rather than quietly serving the cache. For the same reason a scan the kernel
aborts (`NL80211_CMD_SCAN_ABORTED`, usually a roam or another program needing
the radio) is `ErrScanAborted`, not a success: the table it leaves mixes the
partial sweep with older entries. The walk records nothing for that sweep and
takes the next one.

The `.deb` and `.rpm` run trellisd as `trellisd.service` under the `trellis`
account, with `AmbientCapabilities=CAP_NET_ADMIN CAP_NET_RAW` in the unit
(ADR-0015). `CAP_NET_RAW` is monitor mode's packet socket. The binary carries
no file capability, so only the service holds them: a user who runs
`/usr/bin/trellisd` by hand cannot reconfigure the host's interfaces, and
choosing an adapter from such a process is refused with a pointer to the
service. Without the capabilities Trellis still imports, analyses and reports;
it just cannot trigger a sweep. To check what the service holds:

```bash
grep CapEff /proc/$(systemctl show -p MainPID --value trellisd)/status   # 0000000000003000
```

**One implementation note that cost real time.** The scan-complete notification
must be received on a _second_ netlink socket. Multicast notifications carry
sequence number 0, so a group joined on the socket that sent the request
interleaves them with its own reply and netlink rejects the exchange with
`mismatched sequence in netlink reply`.

**Signal accuracy is the adapter's, not the backend's.** The RTL8723BU reports
−6 dBm for an AP a metre away. `iw` prints exactly the same value from the same
kernel data, so the backend is faithful; the adapter's absolute calibration is
not. A survey is a comparison between points, but a miscalibrated adapter still
makes absolute thresholds meaningless.

### Windows

Implemented, via the Native Wifi API (`internal/capture/capture_windows.go`):
`WlanScan`, `WLAN_NOTIFICATION_ACM_SCAN_COMPLETE`, then
`WlanGetNetworkBssList`. The calls are roots' `pkg/wlanapi`, which Seed uses
too; pure Go, no cgo.

**Windows 11 gates scanning on Location Services, like macOS.** This was not
expected: every summary of the Native Wifi API describes scanning as
unprivileged, and the Linux experience above sets you up to look for a
capability. Measured on Windows 11 build 26200, in a process running as
`nt authority\system` **holding administrator rights**:

| | |
| --- | --- |
| Location consent `Deny` | `WlanScan` → `ERROR_ACCESS_DENIED` |
| `netsh wlan show networks` | "Network shell commands need location permission to access WLAN information." |
| Machine consent set to `Allow`, `lfsvc` running, rebooted | still denied |
| Session state | `console` session present, **no user logged in** |

Elevation is not the missing piece — the process already had it. The consent is
granted **per user in an interactive session**, which a headless service session
cannot satisfy. That is structurally the same gate as macOS's TCC, reached by a
different mechanism, and it means trellisd must run in the surveyor's own
session on Windows too.

**Verified live on 2026-09-24 (#152)**, Windows 11 Pro on Proxmox VM 200 with
the Edimax EW-7611ULB passed through. With **Location services** and **Let
desktop apps access your location** both on, and the user signed in over RDP,
a process in that same user's SSH logon (session 0) scans: `TestLiveScan`
passes (11 BSSs, 7 named) and `netsh wlan show networks` answers. This run
does not separate "consent granted" from "a user is signed in", because both
held at once.

**A failed scan is not a reading.** Only Windows' scan-complete notification
gives a sweep. When the radio gives the scan up, or Windows does not answer in
time, Trellis reports that instead of the list Windows still holds. When the
service WLAN AutoConfig is stopped or not installed, Trellis names it.

**Cadence, measured (#152):** `TestLiveScanCadence` on that host ran 20 scans
in 38.3 s, 1.7-3.3 s each (median 1.87 s), and 19 of 19 returned changed
readings: about **0.5 fresh sweeps a second**, roughly twice the macOS rate,
not rate-limited into serving its cache.

## Tier 2 — monitor mode, on Linux only

Retry rates and airtime are **not obtainable** from any Tier 1 API on any
platform. They require monitor mode.

Monitor-mode _acquisition_ has landed on **Linux** (2.4 GHz). It is opt-in:
choose the adapter's monitor mode in Settings > Daemon > Wi-Fi adapter, which
asks for the administrator's password once and applies without a restart
(ADR-0014). The OS scan remains the default. What it buys is control of time and channel — the radio
dwells on one channel for a known interval, so every reading is attributable
to a channel and a moment, where an OS scan returns a merged cache on the
driver's own schedule. What it costs is the association: monitor mode takes
the adapter away from its network, so it cannot run during an active
(throughput) survey and is the wrong choice on a host whose only radio is
also its uplink.

Retry rates and airtime are still not derived — those need the data frames
counted, not just the management frames decoded. Channel utilisation continues
to come from the AP's own BSS Load element in both modes.

- **macOS:** CoreWLAN exposes no monitor-mode API, so this is a gap the OS
  imposes rather than work outstanding. Raw capture would have to go through
  BPF (`/dev/bpf*`, owned `root:access_bpf`), needing root or membership of
  `access_bpf` — the group Wireshark's ChmodBPF installer creates. Unverified
  on Apple Silicon hardware.
- **Linux:** implemented. A monitor virtual interface (`trlmon0`) is created
  on the adapter's PHY via nl80211, the 2.4 GHz channel plan is read from the
  kernel's own band list (so the regulatory domain is already applied), and
  frames are read from an `AF_PACKET` socket and decoded from radiotap.
  Requires `CAP_NET_ADMIN` and `CAP_NET_RAW`; choosing monitor mode without
  them is refused with a pointer to the trellisd service, whose unit grants
  both. 5 and 6 GHz wait on
  hardware: the only adapter with proven monitor mode is 2.4 GHz-only (#11).
- **Windows:** not attempted. Native Wifi exposes no monitor mode through the
  documented API, so it would mean shipping Npcap — a packaging decision, not
  a port.

### Why a separate interface, and what a crash leaves behind

The monitor interface is created alongside the operator's interface rather
than switching that interface to monitor type. The managed interface therefore
keeps its type no matter how a sweep ends, so no failure can leave the adapter
in a mode nothing recorded as temporary.

Two things do have to be undone, and a process killed with `SIGKILL` cannot
undo them itself: the monitor interface stays, and the managed link stays down
(the link must be down for the radio to accept a channel change — with it up,
`NL80211_CMD_SET_WIPHY` fails with `EBUSY` and every frame keeps arriving on
the association's channel). The next sweep repairs both. A monitor interface
under Trellis's own name is the evidence that Trellis, not the operator, is
why the link is down, so recovery deletes it **and** raises the link — deleting
only the interface would leave the operator's Wi-Fi switched off and the next
run would faithfully "restore" it to off.

Note the architectural consequence, which is the whole of ADR-0006. On macOS
Tier 1 needs **no** privilege — the gate is TCC, not root, and a root daemon gets
_less_ than a user-session bundle, because TCC grants to a signed bundle
identity. Tier 2 needs privilege on every platform, and Linux needs it for Tier 1
scan triggering too. A separate, privileged capture process is therefore
justified by Tier 2, and arguably by Linux Tier 1 — but not by macOS Tier 1,
where it costs a working permission model and buys nothing. That is why capture
is linked into `trellisd` today rather than split out.

## Which adapter took a reading

802.11 leaves the scale of a signal reading to the maker of the radio, so two
adapters at one spot can differ by several dB. Every stored point therefore
names its receiver, as far as the system describes it:

| | macOS | Linux | Windows |
| --- | --- | --- | --- |
| Model | the Mac's own (`Mac14,2`) | udev's name, or the PCI or USB numbers | the adapter's description |
| Driver, version | macOS and its version | from ethtool | from the driver's registry key |
| Firmware | not given | from ethtool | not given |
| Permanent address | SystemConfiguration | the radio's, from sysfs | `PermanentPhysicalAddress` |

The address tells two units of one model apart. One the system made up for a
connection carries the locally administered bit and is not stored: then only
the model is known. The address identifies the operator's device, so no API
reply or report has it. `trellisd backup` copies the whole database, so its
owner-only archive does.

A point without a receiver was imported, or is older than this record.

## Silent places

A place where a scan heard nothing can be a dead spot or a scan that did not
work. So each point also keeps the bands on which its scans prove silence
(`survey_points.proven_bands`): no value when it was not recorded, an empty one
when nothing is proven, else a list such as `2.4 GHz,5 GHz`. Only a scan that is
known to have run to its end proves the bands it listened on. The scans that are
made for one point count together. No system proves a band yet.

A place counts as dead, on the maps and in the score, if nothing was heard there
and both 2.4 and 5 GHz are proven. The map of one access point goes by that
access point's band alone. The map of the signal-to-noise ratio takes a silent
place only from an adapter that measured noise elsewhere on the walk, and the map
of the number of access points shows zero. A continuous walk stores every proven
empty scan, because the operator may have moved since the last one.

## When a scan misses an access point

One scan can miss even a strong access point. On a Linux laptop, 40 scans from
one spot missed a 2.4 GHz access point above -60 dBm in 13 of 126 cases, and
twice in a row in 2 of 112; on 5 GHz in none of 152. So a single point is
scanned again, at most twice, when an access point that the same adapter heard
at -70 dBm or stronger at the nearest point is missing. In 100 points from one
spot, that left 1 miss in 584 on 2.4 GHz and none in 392 on 5 GHz and above; the
first scan alone missed 17 of 531 and 9 of 370. A continuous walk has no second
scan, because the operator is moving: there, and in surveys that were imported
or taken with an earlier version, a missed scan shows as a dark spot on that
access point's map.

On Linux a scan's result holds only what that scan heard, and the joined access
point. The kernel's list keeps entries for a while longer, which could hide a
place that an access point does not reach. On Windows Trellis leaves out what was
last heard before the scan began, the joined access point too. A scan that
another program started there can end Trellis's early, so that an access point
looks unheard although it reaches the place. macOS does not tell, and neither do
some Windows drivers: there an access point that the system remembers from a
place nearby can still count as heard, and the map can then show it a little
beyond where it reaches.

## What is honest to claim

- Coverage survey (RSSI, SNR, channel, band, width, security per BSS): **yes**,
  on all three platforms — the Linux (nl80211) and Windows (Native Wifi)
  backends have landed.
- Continuous capture while walking: **yes**, at the rate each radio actually
  refreshes, which is not the rate a loop can ask at. Measured 2026-09-04:
  CoreWLAN sweeps the air about every 7-14 seconds and answers anything asked in
  between from its cache in a tenth of a second, so a Mac yields **a point every
  ~6.6 s**; nl80211 triggers a real sweep on every call and a Linux adapter
  yields **one every ~3 s**. The capture loop stores only a sweep that differs
  from the last, so the stored points are measurements rather than repeats — an
  earlier version stored 94 points holding two distinct readings. Not a fast
  continuous walk on either platform, and slower on macOS than on Linux.
- Monitor-mode acquisition: **Linux only, 2.4 GHz only**, opt-in from
  Settings (ADR-0014). Validated against the OS scan on the same
  adapter in the same minute — both reported the same 11 BSSs, with no
  disagreement in either direction. macOS cannot do it at all; Windows would
  need Npcap.
- Channel utilisation as _the AP advertises it_ (BSS Load, element 11): **yes
  on Linux and Windows**, which hand back raw information elements; **no on
  macOS**, where CoreWLAN decodes the beacon for us and exposes no elements.
  It is what the AP measured on its own channel, not what this adapter
  measured, and it is absent whenever the AP does not send the element — so
  "not reported" is a distinct answer from 0%, everywhere it is shown.
- Channel utilisation _measured by this radio_, retries, airtime: **no**, on
  any platform, until Tier 2 exists. An nl80211 survey dump would measure only
  the channel the adapter is parked on, which says nothing about the rest of a
  walk and has no equivalent on the other two platforms.
- Which BSS this host is joined to: **yes on macOS** (CoreWLAN reports the
  current network) and **on Linux** (nl80211 flags it on the scan dump
  itself); **and on Windows**, where `WlanQueryInterface`
  (`wlan_intf_opcode_current_connection`) names the joined BSSID separately
  from the BSS list (#294). Native Wifi reports that connection's signal only
  as a 0-100 quality, so a joined BSS the sweep missed is left unmarked rather
  than listed with a signal nobody measured in dBm.
- Anything requiring the radio to leave the network: **no**, and it would need
  to be an explicit mode rather than a background capability.
