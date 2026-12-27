# ADR-0014 — The administrator approves capture adapters from Settings, applied without a restart

Status: Accepted, amended by [ADR-0015](ADR-0015-fleet-service-model.md) (#2, #5, Windows) · Date: 2026-12-16 ·
Adopts roots `pkg/ifpolicy` (F-29);
fleet policy msn-owner-decisions §28/§29; plan row D-TRL-33; builds on ADR-0013

## Context

Trellis surveyed with whatever adapter the OS listed first, and monitor mode
was an environment variable (`TRELLIS_CAPTURE_MODE=monitor`) read once at
start. §28 puts the choice of host interface in the administrator's hands
and §29 puts it in the UI behind the password step-up, the same way Stem
approves test interfaces (stem ADR-0013, amended 2026-12-15).

## Decision

1. **What needs approval.** The adapter Trellis finds on its own (the first
   station interface on Linux, the first WLAN interface on Windows, the
   default interface on macOS), read with the OS scan, keeps working with no
   prompt. Every other adapter, and monitor mode on any adapter, needs the
   administrator's approval once.
2. **The approvals file.** `capture-adapters` in the daemon's data directory,
   kept by roots' `pkg/ifpolicy` with Trellis's codec: one line per
   adapter, `NAME` (OS scan) or `NAME monitor` (monitor mode, which covers the
   scan). Approving monitor on an adapter approved for scanning rewrites its
   line. trellisd runs as the operator (the systemd user unit, the macOS app),
   so the file is the daemon's own (`ifpolicy.ProcessTrust`) and no root
   helper is needed, unlike Stem's. The file has no format number: one line
   that is no approval makes the whole file unreadable, so a later grammar
   starts with such a line. An unreadable file approves nothing and stays as it
   is until the administrator approves an adapter again, which sets it aside.
3. **Selection is separate.** Trellis surveys with one adapter at a time, so
   the adapter in use is its own file, `capture-adapter-selected`, a small JSON
   document with a format number, written whole on every choice. At start the selection is
   used if the adapter is still present, still approved and the process still
   holds what its mode needs; otherwise the daemon surveys with the
   auto-detected adapter in scan mode and logs why. Nothing else is persisted.
4. **RPCs: approve once, switch freely.** `DaemonService.ListCaptureAdapters`
   lists every Wi-Fi adapter on the host with, for each mode it can be read
   in, whether an approval is recorded, whether choosing it needs one and
   whether it is in use. `SelectCaptureAdapter(name, mode)` needs only the
   session: it switches to the auto-detected adapter in scan mode or to an
   adapter and mode already approved, and refuses anything else with
   `interface_not_approved`, so switching back to an approved adapter never
   asks for the password. `ApproveCaptureAdapter(name, mode)` is the host
   action (`hostActions`, ADR-0013): it records the approval, then selects as
   `SelectCaptureAdapter` does. Both check the name against the host's own
   adapter list, the mode against what the platform offers and the process's
   capabilities, and open the adapter before recording anything; then they
   record the selection (and the approval), swap the survey engine's backend
   (`survey.Manager.SetScanner`) and check the new radio. Approving logs
   `event=capture.adapter_approved` with the username, adapter, mode and
   outcome (`added`, `changed`, `present`, or `not_required`), or
   `event=capture.adapter_approval_failed` with the error; switching logs
   `event=capture.adapter_selected`; withdrawing logs
   `event=capture.adapter_approval_withdrawn` or
   `event=capture.adapter_withdrawal_failed`. A refusal records nothing.
5. **Refuse with the exact command.** On Linux an OS scan needs
   `CAP_NET_ADMIN` and monitor mode also `CAP_NET_RAW`; trellisd cannot grant
   itself either. A choice the process lacks them for is refused with
   `sudo setcap cap_net_admin[,cap_net_raw]+ep <path of the running
   trellisd>`, then a restart, since file capabilities apply at exec.
6. **`TRELLIS_CAPTURE_MODE` is removed.** No compatibility path (pre-1.0).
   `GetConfig.capture_mode` reports the mode running now.
7. **Every user sees the label.** Trellis has one account and no roles
   (ADR-0012), so the step-up is the administrator gate; the picker marks an
   adapter that needs approval for whoever is looking.

## Platform limits

- **macOS.** roots' `corewlan` scans with the default interface only and
  does not name it. Trellis lists every interface CoreWLAN reports, takes the
  first as the default, and marks the others as unable to scan with the
  reason rather than scanning the default behind their names. A Mac has one
  built-in adapter, so the two only differ with a second adapter whose driver
  registers with CoreWLAN. A `corewlan` accessor for the default's name, and a
  scan of a named interface, are roots work. No monitor mode.
- **Windows.** Adapters are selected by interface GUID and labelled with
  their description. No monitor mode. `ifpolicy` on Windows trusts only files
  SYSTEM or Administrators own, and a survey session's trellisd is neither
  (the service cannot scan at all, #152), so approving another adapter is
  refused with that reason and the picker lists every other adapter as
  needing approval; the auto-detected adapter works as before. Lifting it
  needs an `ifpolicy` trust for the process's own account on Windows
  (roots).
- **Linux.** Any station interface, in either mode. Whether a driver really
  has a monitor mode is learned on the first sweep.

## Consequences

- The UI switches to an adapter that needs no approval directly and opens
  the password dialog, which calls `ApproveCaptureAdapter`, only for one that
  does. A monitor-mode switch to an adapter already approved for it shows no
  warning again; the approval dialog showed it once.
- Settings withdraws an approval with `WithdrawCaptureAdapterApproval`,
  confirmed with the password like approving one. Withdrawing the adapter in
  use falls back to the auto-detected one and forgets the choice, so it is not
  reported as waiting on approval.
- A throughput survey still binds iperf3 to the interface named on the survey
  when it was created, not to the adapter chosen here. Monitor mode cannot
  carry a throughput test anyway (it takes the adapter off its network).
- The readiness scan of a newly chosen adapter goes through the survey
  engine's radio lock, so it never sweeps beside a walk or the live view.
- The e2e build scripts five adapters over the one scripted scanner, two
  unapproved ones per browser project, so the Playwright suite exercises the
  whole flow without a radio and a retried attempt approves the adapter its
  first attempt did not.
