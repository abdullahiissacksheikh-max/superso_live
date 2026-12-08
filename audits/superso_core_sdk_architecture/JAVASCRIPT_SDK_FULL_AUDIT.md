# JavaScript SDK full audit — `supersosdk` 0.5.2

## Artifact provenance

| Item | Value | Verified how |
|---|---|---|
| Registry | `https://registry.npmjs.org/supersosdk/-/supersosdk-0.5.2.tgz`, dist-tag `latest` = 0.5.2 | `npm view` on 2026-12-08 |
| Integrity | `sha512-D/NKPMIW…P+8sz+g==` = hex `0ff34a3c…cb33fa` | recomputed from `.run/sdk-skills/packages/js/0.5.2/package.tgz` |
| gitHead | `d2ef19d816ddab63184ab5bbf057daf19c50c47f` | registry metadata; **not present in the local `supersosdk` Git history** (AUD-021) |
| Local source equality | `tsc -p tsconfig.json --outDir <scratch>` → 0 differing `.js`/`.d.ts` files vs published `dist` (only `.map` paths differ); local `supersosdk/dist` = published `dist` (0 differences) | rebuild |
| Published files | `dist/`, `CHANGELOG.md` (the 52 stale Dart files under `supersosdk/lib` are not published, AUD-020) | `package.json` `files` |

## Public surface (denominators)

From the official skill's coverage manifest generated from the published archive (`skills/superso-sdk/inventories/coverage-manifest.json`): **853 callables** = 559 methods + 155 constructors + 100 functions + 29 interface callables + 10 accessors; **258 endpoint rows** (unique HTTP/WS shapes). Per service (callables): media 331, notification 107, realtime 105, payment 83, database 63, auth 57, storage 40, ai 34, config 13, errors 12, root 8. Endpoint rows per area: media 106, notifications 64, auth 26, database 18, storage 11, payment 10, stripe 9, users 6, realtime 6, ai 1, generic `request(path)` 1.

This audit re-checked the inventory against the backend route table (273 `/v1` routes) and executed a URL trace of 33 operations × 5 base URLs, plus 3 empty-base construction cases and 3 malformed-base cases (171 traced cases; 65 of them produced a `/v1/v1` URL).

## Configuration and transport

- One `SupersoConfig` per `Superso` instance (`index.ts:46-57`); every module shares one `HttpClient`.
- `baseUrl`: required, falsy rejected with the Miftax message (`SupersoConfig.ts:33-35`); one trailing slash stripped; no scheme/path/query validation (AUD-011).
- Headers: `Content-Type: application/json` (omitted for `FormData`), default headers, `x-api-key` when configured, `Authorization: Bearer` when an access token is set (`HttpClient.ts:112-133`).
- Timeout: 30 s via `AbortController`; a caller `signal` replaces (does not combine with) the timeout signal (`HttpClient.ts:146-148`) — noted, low impact.
- No automatic retry and no automatic token refresh on 401.
- Errors: status → `ValidationError`(400/422), `AuthenticationError`(401), `PermissionError`(403), `NotFoundError`(404), `ConflictError`(409), `RateLimitError`(429), `ServerError`(5xx); backend codes only in `details` (AUD-013).

## Service-by-service result

| Service | Callables | Result | Findings |
|---|---:|---|---|
| auth (incl. users admin) | 57 | paths correct; PKCE OAuth handoff; users-admin needs a server key | AUD-010 (unencoded ids), AUD-004 (scope) |
| database | 63 | paths correct, ids encoded | — |
| storage | 40 | correct; multipart via `FormData` | — |
| realtime | 105 | WS URL derived from base; key + token in query | AUD-012 |
| media | 331 | REST + signaling paths correct | AUD-012 |
| notification | 107 | 4 queue methods call owner-only routes | AUD-008 |
| payment (WaafiPay + Stripe) | 83 | **all 19 request paths duplicate `/v1`** | AUD-001, AUD-016, AUD-014 |
| ai | 34 | `POST /ai/chat` correct; provider/model admin helpers are static catalogues | — |
| config/errors/root | 33 | | AUD-011, AUD-013 |

## Skill and documentation findings

- `skills/superso-sdk/references/payment-gateways.md:7` documents the `/v1/v1` behaviour and recommends a second client with an unversioned base; `references/troubleshooting.md:4` repeats it; `scripts/payments-mock.mjs:57` asserts `GET /v1/v1/payment/gateway` (AUD-002).
- `supersosdk/README.md:44` says every module shares the same configuration and no application concatenates paths, which is true but the payment module still fails with the documented base — README and runtime disagree.
- `docs/payment-gateways/stripe.md:283,351` raw-HTTP examples build `$baseUrl/v1/...`, i.e. treat `baseUrl` as an origin, the opposite of the SDK convention.

## Tests

`npm test` (local source): 187/187 pass. There is no payment test file; no test asserts the final URL of any payment call — the reason AUD-001 shipped.
