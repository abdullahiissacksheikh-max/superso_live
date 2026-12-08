# 10 — Canonical base URL contract (both SDKs)

## Contract

```
baseUrl  = https://api.superso.live/v1          (documented, canonical)
endpoint = /payment/gateway                      (relative to baseUrl, never versioned)
request  = https://api.superso.live/v1/payment/gateway
```

Exactly one version segment; developers never remove `/v1`; one client serves every module.

## Current implementations

| SDK | Join | Validation | Defect |
|---|---|---|---|
| JS | `SupersoConfig.resolveUrl` (`supersosdk/src/config/SupersoConfig.ts:100-108`): base minus one trailing slash + `/`-prefixed path | falsy only | 19 payment/Stripe literals start with `/v1/` (AUD-001); unversioned/odd bases accepted |
| Flutter | `SupersoConfig.resolveUrl` (`superso_flutter_sdk/lib/src/config/superso_config.dart:283-290`) | empty only (whitespace accepted) | unversioned/odd bases accepted |

Runtime traces (AUDIT-01 evidence): JS 171 cases, 65 with `/v1/v1`; Flutter 114 cases, 0.

## Centralized URL construction (same algorithm in both SDKs)

1. **Normalize base once at construction:** trim; parse with `URL`/`Uri.parse`; require scheme `http` or `https` and a host; reject userinfo, query and fragment; collapse trailing slashes.
2. **Version check:** the last path segment must match `v<digits>`. Missing → `ConfigurationError` with the message `baseUrl must include the API version, e.g. https://api.superso.live/v1` (0.6.0, with an explicit opt-out for prefix proxies); in 0.5.3 a one-time warning through the SDK logger. `ConfigurationError` subclasses today's types (JS `Error`, Flutter `ValidationError`) so existing catches keep working.
3. **Endpoint paths** are module constants without a version; `buildUrl(path)` asserts the path is relative, starts with `/`, contains no `//`, and does **not** start with `/v<digits>/` — violation throws `InternalSdkError` (a programming error caught by tests, never shown to correct apps).
4. **Path parameters** only through `encodeSegment` (`encodeURIComponent` / `Uri.encodeComponent`), additionally rejecting empty, `.` and `..` ids (encoding leaves `..` unchanged); a lint/test rejects template literals that interpolate raw ids into paths (fixes AUD-010 and ARCH-F13).
5. **Query** through the existing shared builders (both encode consistently: `+` for space, `%2F`, `%26`; undefined/null skipped).
6. **WebSocket** derived from the normalized base (`http→ws`, `https→wss`) plus the same relative path, through one shared builder (JS today has four: `storage/realtime.ts:111`, `realtime/connection.ts:214`, `media/connection.ts:525`, `media/events.ts:391`). `api_key`/`token` travel in the query string; server and proxy logs must redact them.
7. **Credentials** attached only to URLs built from the base; dynamic CDN URLs never receive them (Flutter already correct).

## Edge-case table (acceptance tests, both SDKs)

| Input base | 0.5.3 | 0.6.0 |
|---|---|---|
| `https://api.superso.live/v1` | ok | ok |
| `https://api.superso.live/v1/`, `…/v1//` | ok (normalized) | ok |
| `http://localhost:8081/v1` | ok | ok |
| `https://api.superso.live` | warning; non-payment requests unversioned exactly as 0.5.2, payment/Stripe requests get `/v1` added so the skill's origin-base workaround keeps its exact 0.5.2 wire URLs (review K: otherwise 0.5.3 would break it) | `ConfigurationError` (opt-out `allowUnversionedBaseUrl` for prefix proxies) |
| relative `/api/v1` (same-origin proxy), protocol-relative `//host/v1` | accepted in JS (browser only), documented | decision for owner; default accept relative bases in browsers |
| base containing `/v1/v1`, inner `//`, `.`/`..` segments | `ConfigurationError` | same |
| `''`, whitespace, `null`/`undefined` | `ConfigurationError` (JS already throws; Flutter whitespace newly rejected) | same |
| `api.superso.live/v1`, `ftp://x/v1` | `ConfigurationError` | same |
| `https://h/v1?x=1`, `https://h/v1#f` | `ConfigurationError` | same |
| `https://user:pw@h/v1` | `ConfigurationError` | same |

## Backward compatibility for deployed 0.5.2 apps

Backend alias (owner decision 4): only `/v1/v1/payment/*` and `/v1/v1/stripe/*` are rewritten to `/v1/...`, served by the same handlers and authorization, with deprecation telemetry free of sensitive data (no keys, tokens, phones or bodies), a `Deprecation` header, and a documented removal condition and deadline. This repairs existing JS 0.5.2 payment calls without an app release; it is removed after a published deprecation window. Apps that followed the skill's two-client workaround (origin base for payments) keep working in 0.5.3 (warning) and must switch to one versioned client before 0.6.0.
