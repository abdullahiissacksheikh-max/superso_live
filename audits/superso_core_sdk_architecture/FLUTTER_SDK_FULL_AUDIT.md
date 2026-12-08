# Flutter SDK full audit — `superso_flutter_sdk` 0.5.2

## Artifact provenance

| Item | Value | Verified how |
|---|---|---|
| Registry | pub.dev `superso_flutter_sdk`, latest = 0.5.2 | pub.dev API on 2026-12-08 |
| Archive SHA-256 | `e51c86f4320bb56c7046ec370f3e31d8c8eb6f89e1a10cd890bf9e194582c59d` | pub.dev `archive_sha256` = local recomputation of `.run/sdk-skills/packages/flutter/0.5.2/package.tgz` |
| Local source equality | `diff -rq` published `lib/` vs `superso_flutter_sdk/lib` → identical | diff |
| Release repository | `superso_flutter_sdk` GitHub `a903523` (handover record; not re-fetched) | historical record |

## Public surface (denominators)

Skill coverage manifest (`skills/superso-flutter-sdk/inventories/coverage-manifest.json`): **1035 callables** = 560 methods + 355 constructors + 88 getters + 27 functions + 5 operators; **252 endpoint rows** (WebSocket endpoints are not listed; this audit mapped `/realtime` and `/media/signal` from source). Callables per service: media 301, notification 166, auth 102, realtime 92, database 89, storage 84, payment 73, ai 41, config 23, types 18, client 17, errors 14, core 9, utils 4, interfaces 2.

URL trace: 16 operations × 7 base URLs + 2 construction cases = 114 traced operations through an injected `MockClient` (published package as path dependency).

## Configuration and transport

- `SupersoConfig` throws `ValidationError('Superso: \`baseUrl\` is required…')` only for an empty string; whitespace and scheme-less values are accepted (AUD-011).
- `resolveUrl` identical to JS; all request paths unversioned — **payment and Stripe correct**.
- Path segments encoded with `encodeSegment` (users admin included).
- `RetryPolicy`: retries transport failures and 5xx/429 on idempotent verbs only (POST payments are not retried).
- Interceptors and logger hooks exist (no JS equivalent — parity note).
- Storage `download()` fetches `cdnUrl` with a bare `http.get`, no Superso credentials (correct).

## Service-by-service result

| Service | Result | Findings |
|---|---|---|
| auth | parity with JS; PKCE OAuth via `OAuthModule.start/complete` | — |
| database, storage, realtime, media, ai | paths correct | AUD-012 (WS query credentials) |
| notification | 4 queue methods call owner-only routes; `inbox.click` uses PATCH (backend POST) | AUD-008, AUD-009 |
| payment | 19/19 paths correct; `waitForCompletion`/`watch` WaafiPay helpers (Flutter only) | AUD-014, AUD-016 |
| errors | 403 → `PermissionError`; backend code only in `details` | AUD-013 |

## Tests

`flutter test` (local = published lib): 237/237 pass (2026-12-08). No test asserts the HTTP verb of `inbox.click` (why AUD-009 shipped).
