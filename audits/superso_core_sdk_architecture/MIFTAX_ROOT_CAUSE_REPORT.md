# Miftax root-cause report — AUDIT-01

Scope: Superso-side evidence only. Miftax source code, configuration and logs were **not** accessed (workspace boundary rule in `AGENTS.md`) and nothing in Miftax was modified. Two Miftax symptoms are analysed separately because they have unrelated causes.

## Symptom 1 — "Payment gateway status unavailable (Superso: `baseUrl` is required to initialize the SDK.)"

| Step | Evidence | Status |
|---|---|---|
| 1. The text in parentheses is a Superso SDK message | JS: `supersosdk/src/config/SupersoConfig.ts:33-35` (`throw new Error('Superso: \`baseUrl\` is required to initialize the SDK.')`); identical in the published `dist/src/config/SupersoConfig.js`. Flutter has the same text but its `toString()` adds `(code: VALIDATION_ERROR)`, which the Miftax message lacks; but Flutter's `ValidationError.message` is the bare text too, so JS-vs-Flutter attribution is inferred | confirmed (Superso SDK origin); JS attribution inferred (Miftax display code not inspected) |
| 2. It is thrown only when constructing a client with an empty/undefined/null `baseUrl` | Only `new SupersoConfig()` throws it; `new Superso(options)` calls it first (`supersosdk/index.ts:47`). Harness: `''`, `undefined`, `null` → this error; no request recorded | confirmed |
| 3. No HTTP request was made | Construction fails before any module exists; backend, CORS, API keys, WaafiPay and the `/v1/v1` path are not involved at this point | confirmed |
| 4. "Payment gateway status unavailable (…)" is Miftax's wrapper | 0 matches in backend, both SDKs (local and published), dashboard, docs and skills | confirmed (absence in Superso) |
| 5. Why would Miftax construct a client without a base URL? The official JS skill tells integrators to create a **separate payment-only `Superso` instance** with an unversioned origin because of AUD-001 (`skills/superso-sdk/references/payment-gateways.md:7`) | A second instance implies a second base-URL setting; if that setting is absent in the runtime that executes the payment-status code, step 2 follows | **unverified hypothesis** |
| 6. Even with a base URL set, the documented single client fails for payments | AUD-001: `…/v1` base → `/v1/v1/payment/gateway` → Production 404 | confirmed |

Root cause (Superso side): AUD-001 plus the workaround in the skill (AUD-002) push applications towards a fragile two-client setup. Proximate cause (Miftax side, to be confirmed by the Miftax owner): the payment-status code constructs `new Superso({ baseUrl: <missing value> })`.

Owner checks for Miftax (read-only, by whoever maintains Miftax): find where the payment-status feature creates its Superso client and which variable supplies `baseUrl`; confirm the variable is defined for the environment where that code runs (browser build vs server). Temporary workaround until 0.5.3: payment client base = `https://api.superso.live` (no `/v1`) supplied from a defined variable; everything else on `https://api.superso.live/v1`. After 0.5.3: one client on `https://api.superso.live/v1`.

## Symptom 2 — admin features: 403 "This operation is not permitted"

Unrelated to symptom 1. Superso returns `403 INSUFFICIENT_PERMISSIONS` ("API key does not have the required permission", `details.required_permission = "users:admin"`) for `/v1/users/*` when the key lacks `users:admin`; "This operation is not permitted" is not a Superso string. Full analysis, matrix and secure correction: [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md). Root cause: correct enforcement since 34d0d57 + no way to issue the server-only key from the dashboard since `afa2c87` (AUD-004).

## Not causes

- CORS: PLAT-01 made `/v1` reflect any origin; Production preflight from `https://miftax.com` to `/v1/payment/gateway` returns 204 with `Access-Control-Allow-Origin: https://miftax.com`.
- Allowed Domains: would produce 403 `ORIGIN_NOT_ALLOWED` ("Requests from this origin are not allowed for this API key"), a different message.
- Backend availability: `/health` and `/ready` 200 on 2026-12-08.

Production observation (names only): the VPS runs `miftax-auth-gateway.service`, described by systemd as "Miftax server-authorized staff Superso gateway". It was not inspected; it is the natural home for the trusted server key recommended for symptom 2.
