# API key security audit — AUDIT-01

## Model (as implemented at `69b62a4`)

| Property | Implementation | Source |
|---|---|---|
| Transport | `x-api-key` header; `?api_key=` query fallback (for WebSocket upgrades, but accepted on any route) | `extauth/middleware/apikey.go:137-142` |
| Storage | SHA-256 hash lookup; inactive keys filtered by the repository | `apikey.go:50-58,146-149` |
| Policy order | expiry → project active → permission → allowed IPs → allowed domains | `apikey/policy/policy.go` `Evaluate` |
| Permissions | `delete ⊇ write ⊇ read`; `users:admin` is an extra exact scope | `policy.go` `HasPermission`; `apikey.go:107-123` |
| Allowed domains | `Origin` (else `Referer`) host must match; a key with a domain list rejects requests without either header; `null` origin rejected | `policy.go` `OriginAllowed` |
| Allowed IPs | exact or CIDR; client IP from Fiber, trusting proxy headers only from configured trusted proxies | `apikey.go:150-170` |
| Errors | 401 `MISSING_API_KEY` / `INVALID_API_KEY` (incl. expired, `details.reason=expired`); 403 `INSUFFICIENT_PERMISSIONS` (+required/granted), `PROJECT_INACTIVE`, `IP_NOT_ALLOWED`, `ORIGIN_NOT_ALLOWED` | `apikey.go:174-235` |
| CORS (PLAT-01) | `/v1/*` reflects any well-formed origin without credentials; dashboard `/api/v1` keeps its allowlist | `cmd/api/cors.go`; Production preflight from `https://miftax.com` → 204 with reflected origin |

## Evidence

- Existing 32-case key matrix (`cmd/api/cors_sdk_test.go:179-253` (`TestSDKKeyAuthorizationMatrix`)) and the full Go gate: 33 packages `ok`, exit 0 (2026-12-08, disposable PostgreSQL).
- AUDIT-01 authorization matrix (96 cells + 5 checks, all as expected): [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md#authorization-matrix-local-disposable-postgresql-real-route-stack).

## Risks

| ID | Severity | Classification | Risk |
|---|---|---|---|
| AUD-006 | High | security risk | `write` keys — which every browser app that signs users up must hold — can mutate payments (refund/reversal/capture/cancel/commit) and read any project transaction |
| AUD-004 | High | architecture gap | no dashboard path to issue a server-only `users:admin` key; pressure to put privileged keys in clients |
| AUD-012 | Low | security risk (intentional) | key and access token in WebSocket query strings; the `?api_key=` fallback is also accepted on REST routes, so keys can end up in URLs and logs |
| — | Info | correct behavior | Allowed Domains is an extra browser control, not authentication: non-browser clients can send any `Origin`. Documented in `policy.go` and the JS skill. IP allowlists are the right control for server keys |
| — | Info | correct behavior | keys are project-scoped; cross-project access to users returns 404; user JWTs must match the key's project (`userauth.go:37-40`) |

## Recommendations

1. Server-only scopes for user administration (exists) **and** payment mutation (new, AUD-006); dashboard "server key" flow that requires an IP allowlist and forbids domains.
2. Accept `?api_key=` only on the two WebSocket upgrade routes (backend change; check no SDK REST call relies on it — none found in either SDK).
3. Short-lived WebSocket tickets to remove long-lived credentials from URLs (roadmap).
4. Owner verification (needs sudo, not done): Nginx access-log format for `/v1/realtime` and `/v1/media/signal`.
