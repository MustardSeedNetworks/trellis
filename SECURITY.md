# Security Policy

## Supported versions

Until Trellis reaches 1.0, only the **latest released version** receives
security fixes. Older 0.x versions stay on the repo for reference but are not
patched — upgrade to the current minor.

| Version | Supported |
| --------------- | ------------------ |
| Latest (`main`) | :white_check_mark: |
| Older 0.x | :x: |
| Future 1.x | :white_check_mark: |

## Read this first: how `trellisd` is protected

`trellisd` binds `127.0.0.1:8446` by default and serves HTTPS only, with an
operator certificate (`TRELLIS_TLS_CERT`/`TRELLIS_TLS_KEY`) or a generated
self-signed one. Every RPC needs a session and its CSRF token; there is no
default credential and no unauthenticated mode
([ADR-0012](docs/adr/ADR-0012-every-daemon-signs-in-over-tls.md)).

- **First run** is proved by a one-time setup code the daemon writes to a
  private file (`0600`, owner-only DACL on Windows) under its data directory.
  Whoever claims the daemon must be able to read that file.
- **The account** (password hash; second-factor fields reserved) is kept in a
  sealed, AES-256-GCM encrypted store under `<data>/auth`.
- **Login** is rate-limited per client, the account locks after repeated
  failures, and denials are logged as `event=auth.forbidden`.
- **Recovery** needs the host: a trigger file the operator creates and a
  one-time token the daemon writes. It clears every second factor and ends
  every session.
- **A routable `TRELLIS_ADDR`** is refused until the account exists.

Trellis makes no outbound call; the online breached-password check is not
used.

## Reporting a vulnerability

**Please do not open a public issue for a security vulnerability.**

Use one of these private channels:

1. **GitHub Security Advisories (preferred):**
   <https://github.com/MustardSeedNetworks/trellis/security/advisories/new>.
   Creates a private advisory visible only to maintainers and you, with a
   built-in audit trail and CVE coordination workflow.
2. **Email:** `kris.armstrong@icloud.com` with subject `[TRELLIS SECURITY]`.

Include in your report:

- A description of the vulnerability and the affected component(s).
- Steps to reproduce, ideally with a minimal proof-of-concept.
- The version / commit you tested against.
- The potential impact.
- A suggested fix or mitigation, if you have one.

## What to expect

- **Acknowledgment** within 2 business days.
- **Triage** with a severity assessment within 7 business days.
- **Fix or mitigation** within the target window for the severity tier below.
  Disclosure timing is coordinated with you for high-impact issues.
- **Credit** in the resulting advisory and release notes, if you would like it.

### Severity levels

| Level | Description | Target Resolution |
| -------- | ----------------------------------- | ----------------- |
| Critical | Remote code execution, auth bypass | 24-48 hours |
| High | Data exposure, privilege escalation | 7 days |
| Medium | Limited impact vulnerabilities | 30 days |
| Low | Minor issues, hardening | Next release |

## Scope

In scope:

- Code in this repository — the Go daemon, the embedded React UI, the CI
  workflows and the release pipeline.
- Built artifacts published as part of a tagged GitHub release, verifiable via
  the `cosign` bundle and CycloneDX SBOM shipped with each one.

Out of scope:

- **Reaching `trellisd` over the network after overriding `TRELLIS_ADDR`.**
  That is documented above as unauthenticated by design; exposing it is an
  operator decision, not a vulnerability in this code.
- Vulnerabilities in third-party dependencies — report those upstream. They are
  tracked here by Renovate and `govulncheck` and patched on the next release.
- Denial of service requiring sustained external traffic.
- Social engineering or physical access attacks.

## Hardening notes for operators

- Leave the listener on loopback. If you need it elsewhere, put an
  authenticating reverse proxy with TLS in front of it and firewall the port.
- Treat survey projects as sensitive: floor plans and site names describe a
  physical building, and the API serves them without authentication.
- Verify release artifacts before installing:
  `cosign verify-blob` against the `<file>.cosign.bundle` shipped with each
  release. Every archive also ships an SBOM.

## Acknowledgments

Security researchers who help keep Trellis secure are credited in the resulting
advisory and release notes, unless they prefer to remain anonymous.
