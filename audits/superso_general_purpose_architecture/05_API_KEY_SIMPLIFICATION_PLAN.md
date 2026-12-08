# 05 — API key simplification plan

## Current dashboard (inspected)

`frontend/src/components/api-keys/`: `CreateApiKeyModal.tsx` (Key Name*, Description, Permissions* Read/Write/Delete, Allowed Domains, Allowed IPs, Expiration), `EditApiKeyModal.tsx` (same; shows an existing `users:admin` grant read-only, line 259), `RotateApiKeyModal.tsx`, `DeleteApiKeyModal.tsx` (revocation), `ApiKeyRevealModal.tsx`. Backend: `apikey/validator/api_key_validator.go` (`read|write|delete|users:admin`; expiry `never|30d|90d|custom`), `apikey/policy/policy.go` (expiry → project → permission → IPs → domains).

## Keep

- Read / Write / Delete as the only permission toggles (ceilings: `delete ⊇ write ⊇ read`).
- Allowed Domains, Allowed IPs, Expiration, Rotation, Revocation exactly as today.
- No role dropdowns, no service-by-service permission lists.

## Add exactly one control: "Trusted server key"

| Aspect | Design |
|---|---|
| Purpose | machine credential that may act without a user token inside its own project (bypasses project policies; still bound by read/write/delete, expiry, IPs) |
| Dashboard | a toggle in Create/Edit, off by default, with a short warning: "Never put this key in a web, mobile or desktop app." When on: Allowed IPs required, Allowed Domains disabled |
| Storage | new boolean column `api_keys.trusted_server` (migration) — clearer than overloading the permissions array |
| Legacy | keys holding `users:admin` are **not** converted automatically (that would expand them to bypass database, notification and payment policies, possibly without IP limits — review S). They keep exactly today's authority (`/v1/users/*` only). The owner may opt a key in to `trusted_server`, which requires Allowed IPs — **no existing integration breaks and no key gains authority** |
| Enforcement | `PrivilegedUserKey()` accepts `trusted_server=true` **or** `users:admin` (legacy, `/v1/users/*` only) **or** a satisfied `users.*` policy with a user token (see 06) |
| Not allowed | IP list empty, domains set, loopback/private-only IP entries, or `TRUSTED_PROXIES` unset on the server (otherwise every client appears as `127.0.0.1`) → 422 at create/edit |

Rationale: the security responsibility of `users:admin` (separate privileged machine credential) is preserved and generalized to payments and notifications; developers who never need machine access never see it.

## What a key alone can do after the plan

| Key type | Alone | With user token |
|---|---|---|
| Ordinary (client) key | sign-up/sign-in flows, public-rule data, gateway info, AI chat (policy) | everything the project's policies allow that user |
| Trusted server key | everything within read/write/delete in its project | n/a (the token is ignored for authorization) |

## Error clarity

403 responses keep `INSUFFICIENT_PERMISSIONS` and gain `POLICY_DENIED` (with `details.policy` = operation name, never data) and `TRUSTED_KEY_REQUIRED`; both SDKs expose the backend code (AUD-013 fix) so applications can show precise messages.

## Allowed Domains and Allowed IPs — audited behavior

Source: `backend/internal/modules/apikey/policy/policy.go` (`Evaluate`, `OriginAllowed`, `IPAllowed`), `extauth/middleware/apikey.go:150-170`, `internal/config/config.go:29-110`, `cmd/api/main.go:150-157`; tests `cmd/api/cors_sdk_test.go:179-253` (32-case matrix, passing in AUDIT-01's gate run).

| Case | Behavior | Assessment |
|---|---|---|
| Empty Allowed Domains | unrestricted (any or no Origin) | correct; localhost needs no registration |
| Explicit domain | `Origin` host (else `Referer`) must equal the entry; only http/https accepted; port ignored | correct |
| Wildcard `*.example.com` | subdomains at any depth; apex not included; suffix/prefix look-alikes rejected | correct, documented |
| Request without Origin/Referer on a domain-restricted key | rejected (`ORIGIN_NOT_ALLOWED`) | consistent: a domain-restricted key is a browser key; Flutter mobile/desktop and servers must use a key without domains |
| `Origin: null` | rejected | correct |
| IPv4, IPv6, IPv4-mapped IPv6, CIDR | supported | correct |
| Reverse proxy | `c.IP()` honours `X-Real-IP` only when the TCP peer is in `TRUSTED_PROXIES`; `X-Forwarded-For` is refused as a configured header (`config.go:98`) | correct design |
| `TRUSTED_PROXIES` unset | silently uses the TCP peer (Nginx loopback) → every client appears as `127.0.0.1` | **risk**: IP allowlists would not work and a `127.0.0.1` entry would match everyone; Production value **unverified** (needs `api.env`, owner sudo) |
| Spoofed forwarding headers | ignored unless from a trusted proxy | correct |
| CORS on `/v1` | any well-formed origin reflected without credentials (PLAT-01) | correct; CORS is not authorization |

Plan items: (1) log a startup warning when `APP_ENV=production` and `TRUSTED_PROXIES` is empty; (2) owner verifies the Production value before the trusted-server-key feature ships (it relies on IP allowlists); (3) the dashboard explains under Allowed Domains: "Browser apps only. Leave empty for mobile, desktop and server apps."
