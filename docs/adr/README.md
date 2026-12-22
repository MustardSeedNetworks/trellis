# Architecture Decision Records

Short, dated records of the load-bearing decisions and _why_. Supersede by adding a new
ADR that references the old one — don't edit history.

| ADR | Decision | Status |
| --- | --- | --- |
| [0001](ADR-0001-process-isolated-architecture.md) | Process-isolated, local-first, transport-agnostic core | Accepted |
| [0002](ADR-0002-language-per-component.md) | Go core · C++/GPU engine · TS/React UI (not all-Rust) | Accepted |
| [0003](ADR-0003-protobuf-seams-shared-memory.md) | Schema-first protobuf seams; shared-memory for grids | Accepted |
| [0004](ADR-0004-gpu-via-wgpu-dawn.md) | Portable GPU via wgpu-native/Dawn + CPU fallback | Superseded by 0011 |
| [0005](ADR-0005-ed25519-offline-licensing.md) | Ed25519 offline-verifiable licensing | Accepted |
| [0006](ADR-0006-capture-linked-into-core.md) | Wi-Fi capture linked into trellisd, not a separate daemon (amends 0001, 0002) | Accepted |
| [0007](ADR-0007-linux-packaging-and-service-contract.md) | Linux packages install a user-session daemon, not a system service | Superseded by 0015 |
| [0008](ADR-0008-sample-markers-scale-with-density.md) | Sample markers are sized by how close the readings lie | Accepted |
| [0009](ADR-0009-a-failed-measurement-is-a-point.md) | A failed measurement is stored as an attempted point that no layer draws | Accepted |
| [0010](ADR-0010-auth-gated-routable-bind-keeps-0007.md) | Auth, TLS and CSRF gate a routable bind; ADR-0007's packaging shape stands (amends 0007) | Accepted, amended by 0012 |
| [0011](ADR-0011-predictive-model-is-core-rf-on-cpu.md) | The predictive model is `core/rf`'s log-distance model, in Go, on the CPU (supersedes 0004, amends 0002) | Accepted |
| [0012](ADR-0012-every-daemon-signs-in-over-tls.md) | Every daemon signs in, over TLS; the account lives in roots' credstore (amends 0007, 0010) | Accepted |
| [0013](ADR-0013-password-step-up-for-host-actions.md) | Host actions need a password step-up; Restart Trellis is the first | Accepted |
| [0014](ADR-0014-capture-adapter-approval.md) | The administrator approves capture adapters from Settings, applied without a restart | Accepted, amended by 0015 |
| [0015](ADR-0015-fleet-service-model.md) | Trellis runs as a system service on every OS; a per-user helper scans on Windows (supersedes 0007, amends 0014) | Accepted |
| [0016](ADR-0016-trellis-app-answers-macos.md) | Trellis.app answers macOS as an application (amends 0006) | Proposed |

Fleet decisions recorded outside this repository: the API style. Trellis stays
Connect-RPC over its proto contract, and seed, stem and niac stay REST/JSON
over roots' shared route registrar
(`msn-docs-internal/05-Engineering/API_STYLES.md`, owner decision 10,
2026-09-17; revisit at trellis v1).
