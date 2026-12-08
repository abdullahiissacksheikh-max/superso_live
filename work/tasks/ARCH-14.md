# ARCH-14: Token defence in depth (aud/typ claims, HKDF-derived keys)
Hierarchy: Product → Platform → ARCH-01 → ARCH-14
- Status: pending (needs owner decision: rolling key change invalidates or must dual-accept existing tokens)
- Origin: review-S correction 7 in audits/superso_general_purpose_architecture/07_APPLICATION_OWNED_ROLES_DESIGN.md; deferred out of ARCH-08 by the C review round 1 (2026-12-08)
- Scope: add `aud`/`typ` to dashboard and end-user tokens; derive per-purpose keys with HKDF; accept the old form during a bounded transition so no active session is dropped.
- Today's separation (verified by reviewer S): dashboard and end-user tokens use different HMAC keys (`secret` vs `secret|projectID`).
- SDK impact: none expected (tokens are opaque to the SDKs).
