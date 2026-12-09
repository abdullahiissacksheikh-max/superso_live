# ARCH-14: Token defence in depth (aud/typ claims, HKDF-derived keys)
Hierarchy: Product → Platform → ARCH-01 → ARCH-14
- Status: passed (owner-approved 2026-12-08; implemented; independent AI review PASS-WITH-CORRECTIONS; deployed to Production in `b101644` 2026-12-08 19:43 UTC; Production and Staging checks pass. Not done: human security review and the owner decision on `TOKEN_LEGACY_UNTIL` remain open; see the final acceptance checklist)
- Origin: review-S correction 7 in audits/superso_general_purpose_architecture/07_APPLICATION_OWNED_ROLES_DESIGN.md; deferred out of ARCH-08 by the C review round 1 (2026-12-08)
- Scope: add `aud`/`typ` to dashboard and end-user tokens; derive per-purpose keys with HKDF; accept the old form during a bounded transition so no active session is dropped.
- Today's separation (verified by reviewer S): dashboard and end-user tokens use different HMAC keys (`secret` vs `secret|projectID`).
- SDK impact: none expected (tokens are opaque to the SDKs).

## Implementation (2026-12-08, working tree, uncommitted)
- New `backend/pkg/tokenkeys`: HKDF-SHA256 (stdlib `crypto/hkdf`, no new module) per-purpose keys (dashboard; per-project end-user access; Media participant) and the legacy policy (`TOKEN_LEGACY_CUTOFF`, default process start; `TOKEN_LEGACY_UNTIL`, default none) parsed in `internal/config`, installed in `cmd/api/main.go`.
- Dashboard JWT (`pkg/auth`): `aud=superso:dashboard`, `typ=access`. End-user access JWT (`extauth/service/jwt.go`): `aud=superso:project:<id>`, `typ=access`, project claim always checked, HS256 only. Media participant: `mpt2.` with `typ=media-participant`, `aud=superso:project:<id>:media`.
- Legacy forms accepted only with iat < cutoff and before the deadline; refresh issues new-format tokens. Refresh tokens, OAuth state/app codes, OTP links and API keys are opaque, DB-hashed; unchanged.
- Validators unchanged at call sites (all go through `pkg/auth.ValidateToken`, `JWTService.ValidateAccessToken*`, `TokenSigner.Verify`).
- Tests: `pkg/tokenkeys` unit + cross-context matrix, `extauth/tests/arch14_token_context_test.go` (HTTP), updated fixtures; full `.run/gate.sh` passed.
- SDK impact: JS none, Flutter none (tokens opaque; no client decodes them). Skills: none.
- Canonical notes: [security](../../docs/security/security.md#token-contexts-arch-14-working-tree-not-deployed).
