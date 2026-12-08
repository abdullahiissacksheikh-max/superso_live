# Unified base URL audit — AUDIT-01

Question: does either SDK duplicate `/v1` or drop it at runtime? **Yes — the JS SDK duplicates it in all 19 payment/Stripe requests (AUD-001); both SDKs drop it everywhere if the base is configured without `/v1` (AUD-011). Flutter is correct with the documented base.**

## Contract

| Layer | Contract | Source |
|---|---|---|
| Backend | SDK routes are mounted at `/v1/...`; owner routes at `/api/v1/...` | `backend/cmd/api/main.go:337-453` |
| JS SDK | `baseUrl` is the *versioned* base (`https://api.superso.live/v1`); modules pass unversioned paths; `resolveUrl` = base + path; one trailing slash stripped | `supersosdk/src/config/SupersoConfig.ts:10,33-36,100-108`, `supersosdk/README.md:39,54` |
| Flutter SDK | Identical: "[baseUrl] is required and must include the API version" | `superso_flutter_sdk/lib/superso_flutter_sdk.dart:76`, `lib/src/config/superso_config.dart:190-195,283-290` |
| JS payment module | Violates the contract: absolute `/v1/payment/...`, `/v1/stripe/...` | 19 literals, see AUD-001 |

## Runtime trace (outgoing requests intercepted, published 0.5.2 packages)

Method: JS — `globalThis.fetch` and `WebSocket` replaced by recorders ([`evidence/js_url_harness.mjs`](evidence/js_url_harness.mjs)); Flutter — `MockClient` injected through the public `httpClient` parameter ([`evidence/flutter_url_harness_test.dart`](evidence/flutter_url_harness_test.dart)). No network; dummy key `sk_test_HARNESS`, dummy token `jwt_HARNESS`. Raw output: [`evidence/js_url_trace.json`](evidence/js_url_trace.json), [`evidence/flutter_url_trace.json`](evidence/flutter_url_trace.json).

| Base URL | Operation | JS 0.5.2 request | Flutter 0.5.2 request | Verdict |
|---|---|---|---|---|
| `https://api.superso.live/v1` | `auth.login` | `POST …/v1/auth/login` | `POST …/v1/auth/login` | both correct |
| same | `auth.users.list` | `GET …/v1/users` | `GET …/v1/users` | both correct |
| same | `payment.gateway.get` | `GET …/v1/v1/payment/gateway` | `GET …/v1/payment/gateway` | **JS wrong** |
| same | `payment.purchase` | `POST …/v1/v1/payment/purchase` | `POST …/v1/payment/purchase` | **JS wrong** |
| same | `payment.status({referenceId:'ref 1/&x'})` | `GET …/v1/v1/payment/status?reference_id=ref+1%2F%26x` | `GET …/v1/payment/status?reference_id=ref+1%2F%26x` | query encoding identical and correct; JS path wrong |
| same | `payment.transaction('t/1')` | `GET …/v1/v1/payment/transaction/t%2F1` | `GET …/v1/payment/transaction/t%2F1` | segment encoding correct; JS path wrong |
| same | Stripe (9 methods) | `…/v1/v1/stripe/…` | `…/v1/stripe/…` (3 runtime-traced; 6 static from `payment_module.dart:296,311,326,343,356,386`) | **JS wrong** |
| same | realtime connect | `wss://api.superso.live/v1/realtime?api_key=…&token=…` | (same derivation, `realtime_socket.dart:291-300`) | correct path; credentials in query (AUD-012) |
| `https://api.superso.live/v1/` | all | identical to the row above (one slash stripped) | identical | trailing slash handled |
| `https://api.superso.live/v1//` | all | `…/v1//auth/login`, `…/v1//v1/payment/…` | `…/v1//auth/login` | double slash kept (AUD-011) |
| `https://api.superso.live` (unversioned) | `auth.login` | `POST https://api.superso.live/auth/login` (404) | same (404) | `/v1` silently dropped, both |
| same | `payment.gateway.get` | `GET https://api.superso.live/v1/payment/gateway` | `GET https://api.superso.live/payment/gateway` (404) | JS payment "works" only here |
| `http://localhost:8081/v1` | all | as production row; `ws://localhost:8081/v1/realtime` | as production row | local base fine except JS payment |
| `''`, `undefined`, `null` | construct | `Error: Superso: \`baseUrl\` is required to initialize the SDK.` | `ValidationError … (code: VALIDATION_ERROR)` for `''` | Miftax string (AUD-003) |
| `'   '` | construct | (falsy check passes for non-empty strings) | accepted, no error | whitespace accepted |
| `api.superso.live/v1` | any | `GET api.superso.live/v1/v1/payment/gateway` (relative URL) | `POST api.superso.live/v1/auth/login` | scheme-less accepted (AUD-011) |
| `https://evil.example/v1?x=` | any | `GET https://evil.example/v1?x=/v1/payment/gateway` | `POST https://evil.example/v1?x=/auth/login` | query in base corrupts URL; credentials go to configured host (AUD-011) |

Leading-slash paths: both SDKs add a leading slash when missing (`resolveUrl`), so `"auth/login"` and `"/auth/login"` resolve identically. Path parameters: JS encodes ids with `encodeURIComponent` everywhere except `auth.users.get/update/delete` (AUD-010); Flutter uses `encodeSegment` everywhere observed. Query strings: both use form encoding (`+` for space, `%2F`, `%26`).

## WebSocket, media and storage URL derivation

| Feature | JS | Flutter | Notes |
|---|---|---|---|
| Realtime socket | `resolveUrl('/realtime').replace(/^http/,'ws')` (`src/realtime/connection.ts:212-214`) | `resolveUrl(path).replaceFirst('^http','ws')` (`realtime_socket.dart:291-293`) | `https→wss`, `http→ws`; base must include `/v1` |
| Media signaling | `resolveUrl('/media/signal')…` (`src/media/connection.ts:525`) | `media_signaling.dart:716` | same |
| Storage realtime events | `resolveUrl('/realtime')` (`src/storage/realtime.ts:110-111`) | via realtime module | same |
| Storage download | none (application uses `cdnUrl`) | bare `http.get(Uri.parse(file.cdnUrl))` (`storage_module.dart:398`) | no Superso credential sent to the CDN origin (correct) |
| OAuth redirect helper | `resolveUrl('/auth/google')` (deprecated `signIn`, `src/auth/google.ts:31-35`) | `signInUrl` (deprecated) | PKCE start/complete is the supported flow |

## Credential leakage to other origins

- REST: `x-api-key` and `Authorization: Bearer` are attached to every request built from `baseUrl` (`HttpClient.ts:112-133`); no request is sent to any other origin by REST modules. Misconfiguring `baseUrl` sends credentials to that host (no allowlist; documented in the JS skill security reference).
- WebSocket: credentials in the query string (AUD-012).
- CDN downloads (Flutter): no credentials (correct).
- Error messages: JS `NetworkError` includes method and *path* only, not the full URL or headers (`HttpClient.ts:160-166`).

## Conclusion

| Item | Result |
|---|---|
| `/v1` duplication | JS payment + Stripe (19 routes), confirmed at runtime and against Production (404) |
| `/v1` dropped | both SDKs when the base lacks `/v1` — configuration error not detected |
| Flutter vs JS | Flutter consistent; JS inconsistent inside one package |
| Fix | 0.5.3: unversioned payment paths + base validation + URL-contract tests in both SDKs ([plan](PROPOSED_IMPLEMENTATION_PLAN.md)) |
