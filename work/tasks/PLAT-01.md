# PLAT-01: WaafiPay Direct-API form, API key permission options, SDK-route CORS
Hierarchy: Product → Platform → API keys / payments → PLAT-01 → acceptance criteria
- Initiative / feature: platform improvements (owner mission 2026-12-07)
- Status: passed (acceptance checks passed; owner release approval granted 2026-12-07 in chat: "Approve release"; Production deployment and live verification pending)
- Priority: high (CORS blocks every browser SDK app on origins outside a hardcoded list)
- Owner: project owner
- Reviewer: independent AI reviewer (to be recorded)
- Branch: main (local, uncommitted until owner release approval)
- Target environment: Development → Staging → Production (after owner release approval)
- Credential reference/purpose (no values): local Dev/Staging accounts per docs/environments/accounts.md; no provider credentials, no real SMS or payment
- JS SDK impact: no change (server-side CORS; SDK sends no credentials mode, headers already allowed)
- Flutter SDK impact: no change (mobile/desktop send no Origin; Flutter Web benefits from the open SDK-route CORS without code changes)
- Dependencies: none

## Objective
A. WaafiPay dashboard form shows only Merchant UID, API User ID, API Key, API URL (+ environment and controls); HPP fields hidden; HPP backend, data and SDK methods preserved.
B. Create/Edit API Key shows only Read, Write, Delete; `users:admin` no longer offered; existing privileged keys not silently revoked; backend enforcement unchanged.
C. Browser CORS for project SDK routes (`/v1/*`) accepts any well-formed origin without credentials; per-key Allowed Domains (existing apikey/policy) stays the origin authority on the actual request; dashboard/admin routes keep the existing credentialed allowlist.

## Root cause (C)
`backend/cmd/api/cors.go` applied one static `AllowOrigins` list (superso.live, www, localhost:5173/3000/5174-5176) with credentials to every route. A preflight from any other origin (e.g. `http://127.0.0.1:5173`) got 204 without `Access-Control-Allow-Origin`, so the browser blocked the request before the API key and its Allowed Domains were ever evaluated. Reproduced read-only against Production 2026-12-07 (OPTIONS /v1/auth/phone/send-otp).

## Scope / out of scope
In: backend CORS split, WaafiPay save preserving omitted Store ID, dashboard forms, docs, tests. Out: deleting HPP endpoints/columns/SDK methods, retiring `users:admin`, Stripe, Nginx, migrations.

## Acceptance checklist
- [ ] Unit/integration tests for CORS split and key policy matrix
- [ ] Dashboard tests for WaafiPay form and API key modals
- [ ] Independent review
- [ ] Staging browser verification with two origins
- [ ] Owner release approval
- [ ] Production deployment and live verification

## Modified paths
backend/cmd/api/{cors.go,main.go,cors_sdk_test.go(new)}; backend/internal/modules/payment/{dto/dto.go,service/payment_service.go,service/save_gateway_test.go(new)}; frontend/src/{pages/projects/payment/PaymentGateways.tsx,services/payment.service.ts,types/api-key.types.ts,components/api-keys/{apiKeyForm.ts,CreateApiKeyModal.tsx,EditApiKeyModal.tsx},pages/projects/ProjectApiKeys.tsx}; frontend/tests/api-keys/ui/ui.test.tsx; docs/services/{platform.md,auth.md}; docs/payment-gateways/waafipay.md; docs/environments/provisioning-checklist.md; work/TASK_REGISTRY.md; this record.

## Test evidence (2026-12-07, uncommitted working tree on 16004f3)
- `.run/gate.sh` (full Go suite, disposable PostgreSQL): 33 packages ok, 0 failed. (A plain parallel `go test ./...` fails TestCollectionPurgeOwnedPostgres at isolated pg_ctl start — environment/concurrency; passes in the gate.)
- `go test ./cmd/api ./internal/modules/payment/service` after review fixes: ok. New: CORS split, 32-case key matrix (domains, wildcard/lookalikes, missing Origin, invalid/revoked/expired, read/write/delete, users:admin, IP, CORS headers on 401/403), project isolation, dynamic domain/permission/revocation changes, path fail-closed variants; WaafiPay Direct-API-only save, secret preservation, store_id JSON forms, health without HPP.
- Frontend: `tsc -b` clean, `vite build` ok; api-keys UI 22/22, accessibility 4/4, admin-access 17/17, auth 17/17 (jsdom/esbuild in scratch UI_TOOLS).
- Staging (local, candidate code, Neon superso-staging, project "PLAT-01 CORS test"): curl preflights reflect 127.0.0.1:5199 / localhost:5198 / arbitrary origins on /v1 without credentials; dashboard /api/v1 preflight from an unauthorized origin gets no CORS headers. Real browser (Chromium pane) with published supersosdk 0.5.2 from two origins: unrestricted key OK on both; key restricted to `localhost` OK on localhost:5198, readable 403 "Requests from this origin are not allowed for this API key" on 127.0.0.1:5199; adding 127.0.0.1 → OK; restricting to miftax.com → 403 on both; removing all → OK. No restart between edits. WaafiPay admin API: Direct-API-only save 200; update with blank api_key keeps the encrypted key; no secret fields in responses; health 200 (see limitation).
- Independent AI review: no must-fix; should-fix items applied (store_id blank keeps, JSON-form test, fail-closed path tests, Edit validation text, Flutter Web note); Nginx error-CORS gap and Direct-API health semantics recorded as limitations.

## Expansion (owner-authorized 2026-12-07)
- WaafiPay health: three-way result. Not configured / invalid URL / unreachable / rejected (`5301`) → `unhealthy`; HPP lookup `2001`/`2006` → `healthy` only when no Direct API credentials are stored, otherwise `unknown` ("HPP verified, Direct API key not verified"); Direct API only + HTTPS reachable → `unknown` ("credentials not verified"). WaafiPay documents no non-financial Direct API call (docs.waafipay.com/api-introduction, purchase-api, hpp-api read 2026-12-07). Save resets the stored health result; old "Connected successfully" rows display as "Not checked".
- SSRF/credential guard: `api_url` only https on api.waafipay.net / sandbox.waafipay.com, port 443, no userinfo/query/fragment; enforced on save (400), on every operation via loadGateway (SDK 503) and in health; redirects never followed; probe sends no credentials.
- Nginx: `deploy/production/nginx/superso-api` = live site file + CORS maps + `error_page 413/502/503/504 = @named` JSON errors (SDK any valid origin, no credentials; dashboard fixed origins, credentialed; preflight answered 204 while API down). Local nginx 1.31 test: 11/11 scenarios as designed, no duplicate headers on API responses.

## Final evidence (final candidate, 2026-12-07)
- `.run/gate.sh`: 33 packages ok, 0 failed; `go vet ./...` clean.
- Frontend: tsc clean, vite build ok, api-keys UI 22/22, accessibility 4/4, admin-access 17/17, auth 17/17, apiKeyForm 7/7 (esbuild bundle).
- Staging browser (owner signed in): WaafiPay shows Merchant UID, API User ID, API Key, API URL, Environment, Active/Sandbox status, Check Health, Disable, Update Configuration; no HPP section/Store ID/HPP Key; save → "Configuration saved…"; Check Health → "Reachable · credentials not verified" with explanation; Stripe tab unchanged. Create API Key: Read/Write/Delete only. Edit of a `['delete','users:admin']` key: Read/Write/Delete toggles + note "server-only user administration access… kept unchanged"; after Save permissions still `['delete','users:admin']`. `/v1/users`: ordinary delete key 403 INSUFFICIENT_PERMISSIONS (CORS present), users:admin key 200.
- Staging API: invalid/metadata/http URLs rejected 400; legacy fake URL row → health `unhealthy` "Invalid API URL"; real sandbox URL with fake credentials → `unknown` (never `healthy`).
- SDK browser page (published supersosdk 0.5.2) on final candidate: both origins OK.
- Second independent AI review: no must-fix; applied: HPP-only vs Direct verification message, legacy healthy rows, URL trim in apiURL, exact host allowlist, Nginx preflight while down. Production preflight gate added: read-only count of gateway rows with a non-conforming api_url.

## Limitations / owner decisions
- Direct-API-only health check makes no WaafiPay call and reports "Connected successfully" when the fields are present (pre-existing behaviour; documented).
- Nginx-generated 413/502 on /v1 carry CORS only for dashboard origins (Nginx out of scope; follow-up).
- No real SMS or payment was executed.

## Decisions
- HPP retained server-side: published SDK `payment.hpp.purchase/refund` depend on it (JS `src/payment/hpp.ts`). UI removal only.
- `users:admin` retained server-side (guards `/v1/users/*` via PrivilegedUserKey); hidden from forms; an existing key's grant is preserved on edit.

## Session history
- 2026-12-07: registered, investigation complete; implemented; tests, independent review and Staging API/SDK browser verification done; dashboard visual check pending owner sign-in on Staging.
