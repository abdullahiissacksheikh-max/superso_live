# `users:admin` authorization audit — AUDIT-01

## Every occurrence (47 files outside generated/vendored output)

| Area | Location | What it does / says |
|---|---|---|
| Backend validator | `backend/internal/modules/apikey/validator/api_key_validator.go:16` | `users:admin` is a valid permission value for create/update |
| Backend enforcement | `backend/internal/modules/extauth/middleware/apikey.go:107-123` | `PrivilegedUserKey()`: exact string match, else 403 `INSUFFICIENT_PERMISSIONS` with `required_permission: users:admin` |
| Backend routes | `backend/internal/modules/extauth/routes/extauth_routes.go:147-155` | all six `/v1/users/*` routes: action key (`read`/`write`/`delete`) **then** `PrivilegedUserKey()` |
| Backend policy | `backend/internal/modules/apikey/policy/policy.go` `HasPermission` | ranks only read/write/delete; `users:admin` does not satisfy an action permission |
| Backend tests | `extauth/tests/token_expiry_test.go:455-482` (`TestUserAdministrationRequiresExplicitServerScope`), `cmd/api/cors_sdk_test.go:195,233-234`, `extauth/middleware/provider_test.go:31` | ordinary key denied, explicit scope allowed, revocation effective |
| Dashboard | `frontend/src/types/api-key.types.ts:17`, `frontend/src/components/api-keys/EditApiKeyModal.tsx:259` | constant; edit dialog only *displays* an existing grant |
| Dashboard tests | `frontend/tests/api-keys/ui/ui.test.tsx:126-156` | create/edit do not offer `users:admin`; existing grant preserved |
| JS SDK | `supersosdk/src/auth/user.ts:8-12`, `supersosdk/README.md:31`, `supersosdk/CHANGELOG.md:14` | comments/docs: server-only key with `users:admin` + action permission |
| Flutter SDK | `superso_flutter_sdk/lib/src/auth/user_module.dart:16`, `README.md:61`, `CHANGELOG.md:12` | same |
| JS skill | `skills/superso-sdk/references/security.md:12`, `references/authentication.md:70`, `examples/authentication.ts:160`, `inventories/coverage-manifest.json` (7 entries), `CHANGELOG.md:7`, `references/version-delta.md:14` | trusted server only |
| Flutter skill | `skills/superso-flutter-sdk/SKILL.md:26`, `references/authentication.md:86`, `references/migration-0.5.2.md:8`, manifest (6 entries) | trusted server only |
| Docs | `docs/services/auth.md:164`, `docs/services/platform.md:163`, `docs/security/security.md:14,22`, `docs/operations/release.md:9`, Master Runbook R11 (`:903`), `AUTH_PROVIDER_POLICY_MATRIX.md:20`, `AUTH_VNEXT_ARCHITECTURE.md:13`, `AUTH_VNEXT_STATUS.md:45`, `AUTH_SDK_COMPATIBILITY.md:34,40`, `AUTH_SDK_V052_SKILL_ADDENDUM.md:12`, `CHANGELOG.md:21`, `PROJECT_STATUS.md:10`, `work/HANDOVER.md:48,52`, `releases/reports/AUTHVNEXT-candidate-7.md:5`, `work/tasks/PLAT-01.md:17,24,64` | breaking change since 34d0d57; `security.md` and `services/auth.md` still call it an undeployed candidate (AUD-017) |

## Why Miftax admin features get 403

1. Miftax's student/teacher directory, search, pending approvals, account management and complimentary-premium features need `GET /v1/users` (search/status/provider filters, `extauth/handler/user_handler.go:27-32`), `GET/PATCH /v1/users/:id` (profile fields and `metadata`, `extauth/dto/user_dto.go:27-34`) and `POST /v1/users/disable|enable`. There is no role filter and no role write on `/v1`.
2. All six routes require an action permission **and** `users:admin` (enforced since `1827f09`, released in 34d0d57 on 2026-12-07).
3. A read/write/delete key fails the second check → `403 INSUFFICIENT_PERMISSIONS` (`"API key does not have the required permission"`, `details.required_permission = "users:admin"`). The SDKs turn this into `PermissionError` with code `PERMISSION_ERROR` (AUD-013); Miftax displays its own text "This operation is not permitted" (that string is not in Superso).
4. A Miftax user's JWT does not change the outcome: the user-admin routes do not read the token at all, and the `role` column is a label (`auth/model/user.go:23`).
5. Since PLAT-01 (`afa2c87`) the dashboard cannot create a key with `users:admin`, so the owner cannot issue the required key without the owner API.

The backend behaves as designed (classification: correct behavior); the blocking problem is the missing, safe way to grant user administration (architecture gap, AUD-004/AUD-005).

## Authorization matrix (local disposable PostgreSQL, real route stack)

Harness: [`evidence/audit01_matrix_test.go.txt`](evidence/audit01_matrix_test.go.txt) run in a scratch copy of `backend/` at `69b62a4` through the existing `extauth/tests` environment (real `RegisterExtAuthRoutes`, real key repository and JWT service; no Neon, no Production). Output: [`evidence/authorization_matrix_output.txt`](evidence/authorization_matrix_output.txt). Denominator: 16 actors × 6 routes = 96 cells (including 16 `/v1/auth/me` cells), plus 5 targeted checks. The harness prints results without assertions; the comparison with the outcome expected from the code was done by hand: 101/101 matched. `DELETE /v1/users/:id` is exercised only in the cross-project check; its 403 for ordinary keys rests on static reading and the existing scope test.

| Actor | `GET /v1/users/` | `GET /v1/users/:id` | `PATCH /v1/users/:id` | `POST /users/disable` | `POST /users/enable` | `GET /v1/auth/me` |
|---|---|---|---|---|---|---|
| anonymous (no key, no token) | 401 MISSING_API_KEY | 401 | 401 | 401 | 401 | 401 |
| invalid key | 401 INVALID_API_KEY | 401 | 401 | 401 | 401 | 401 |
| read client key | 403 INSUFFICIENT_PERMISSIONS | 403 | 403 | 403 | 403 | 401 MISSING_ACCESS_TOKEN |
| write client key | 403 | 403 | 403 | 403 | 403 | 401 |
| read/write/delete client key | 403 | 403 | 403 | 403 | 403 | 401 |
| client key + student JWT | 403 | 403 | 403 | 403 | 403 | 200 |
| client key + teacher-role JWT | 403 | 403 | 403 | 403 | 403 | 200 |
| client key + admin-role JWT (application admin) | 403 | 403 | 403 | 403 | 403 | 200 |
| owner dashboard JWT, no key | 401 MISSING_API_KEY | 401 | 401 | 401 | 401 | 401 |
| owner dashboard JWT + client key | 403 | 403 | 403 | 403 | 403 | 401 INVALID_ACCESS_TOKEN |
| `users:admin` only (no action permission) | 403 | 403 | 403 | 403 | 403 | 403 |
| trusted server key (`read,write,delete,users:admin`) | 200 | 200 | 200 | 200 | 200 | 401 MISSING_ACCESS_TOKEN |
| cross-project server key (project B) on project A ids | 200 (own project's list) | 404 | 422 (AUD-019) | 404 | 404 | 401 |
| client key + other-project user JWT | 403 | 403 | 403 | 403 | 403 | 401 INVALID_ACCESS_TOKEN |
| client key + disabled user's JWT | 403 | 403 | 403 | 403 | 403 | 401 INVALID_ACCESS_TOKEN |
| client key + revoked-session JWT (after logout) | 403 | 403 | 403 | 403 | 403 | 401 INVALID_ACCESS_TOKEN |

Targeted checks: cross-project `GET`/`DELETE /v1/users/<other project user>` with a server key → 404/404; disabled user login → 403; disabled user refresh → 401; revoked refresh → 401. The existing `TestUserAdministrationRequiresExplicitServerScope` also passed in the same run.

## Options evaluated

| Option | Security | Miftax effort | Platform effort | Verdict |
|---|---|---|---|---|
| A. Ship a `users:admin` key in the Miftax browser/mobile app | key extractable → any visitor can list, edit, disable or delete every user | none | none | **reject** |
| B. Re-grant user admin to ordinary keys | reverts AUTH VNEXT; same exposure as A | none | revert | **reject** |
| C. Trusted server key in a Miftax server gateway; the gateway authenticates the Miftax staff user (calls `/v1/auth/me` with the user's token) and authorises them with Miftax's own server-side rule before proxying to `/v1/users/*` | key never leaves the server; IP allowlist possible; Superso enforces scope | moderate (a server route per admin feature; Miftax already runs `miftax-auth-gateway.service`, described as a "server-authorized staff Superso gateway" — contents not inspected) | owner must be able to issue the key | **recommended now** |
| D. Platform "application admin" capability: project key + user access token, where the user holds an owner-granted, revocable capability stored server-side (not the role label, not user metadata); limited scopes (list/search/read/update metadata/disable/enable; no delete, no cross-project) | strong if capability is owner-only and audited; session revocation already enforced (matrix rows above) | small (call SDK directly with the admin's token) | backend middleware + owner API + dashboard + migration + both SDKs docs + ADR | **recommended as roadmap (ADR)** |

## Recommendation

Minimum secure correction (no platform code change needed for Miftax to work):

1. **Owner issues one server-only key** with `["read","write","delete","users:admin"]`, **Allowed IPs = the Miftax server's egress IP** (the Superso/Miftax VPS today) — **caveat:** this only works if `TRUSTED_PROXIES` is configured in Production (`cmd/api/main.go:153-157`); otherwise `c.IP()` is the Nginx peer, the Miftax IP never matches, and allowlisting loopback would match every request. Production configuration was not checked (needs `api.env`, owner sudo), **no Allowed Domains** (it is not a browser key), and an expiry. Today this requires the owner API (`POST /api/v1/projects/:projectId/api-keys`), because the dashboard hides the scope (PLAT-01).
2. Miftax keeps it only in its server environment (the existing gateway service), never in a browser bundle, and gates each admin route on the signed-in staff member (Superso `GET /v1/auth/me` with that user's token plus a Miftax-side authorisation decision that the owner controls).
3. Superso platform change, small and safe: restore a **separate "Server key (user administration)" option** in the dashboard that requires an IP allowlist and forbids Allowed Domains, with a clear warning; keep it out of the ordinary Read/Write/Delete toggles (preserves PLAT-01's intent of not confusing client keys).
4. Track option D as an ADR; the owner-managed `role` label must remain profile data and never authorization.
