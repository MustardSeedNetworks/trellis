# ADR-0005 — Ed25519 offline-verifiable licensing

Status: Accepted · Date: 2026-06-20

## Context

Trellis needs licences that can be checked on a computer with no internet connection,
and a scheme simple enough to maintain across the product fleet.

## Decision

Use **Ed25519-signed, offline-verifiable license tokens**, reusing the MSN Ed25519
license spec. The Go core embeds the public key and verifies signatures locally;
optional node-lock and feature flags; optional (not required) online activation.

## Why

- Modern, small, fast, hard to forge; no phone-home requirement (works air-gapped).
- Aligns with the rest of the MSN fleet (Seed/Stem/NIAC license direction).

## Consequences

- Need a keygen/issuer workflow (private key custody, signing) — kept off any product
  binary.
- Feature gating wires through the Go core (single enforcement point), not scattered.

## Notes

- Decide host-lock policy deliberately (none / soft / hard); pick one model and
  document it.
