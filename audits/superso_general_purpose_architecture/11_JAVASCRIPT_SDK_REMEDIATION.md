# 11 — JavaScript SDK remediation (`supersosdk`)

Verified 2026-12-08: npm latest 0.5.2 (integrity matches the pinned archive); local `src` compiles to the published `dist` (AUDIT-01 E3). Surface: 853 callables, 258 endpoint rows (skill manifest).

## 0.5.3 (Workstream A — fixes, backward compatible)

| # | Change | Files | Finding | Test |
|---|---|---|---|---|
| J1 | payment/Stripe paths unversioned | `src/payment/{gateway,purchase,reversal,preauthorize,commit,cancel,status,transactions,hpp,payment-intents,customers,setup-intents,checkout,refunds}.ts` (19 literals) | AUD-001 | URL-contract test over every public method |
| J2 | central `buildUrl` + base normalization + version warning | `src/config/SupersoConfig.ts`, `src/client/HttpClient.ts` | AUD-011 | edge-case table (10) |
| J3 | encode all path ids (users and database) | `src/auth/user.ts:26,31,36`; `src/database/documents.ts:46,56,63,74,89,95,119`; `src/database/collections.ts:40,52,58` | AUD-010, ARCH-F13 | `get('../x')`, `?`/`#` ids |
| J4 | queue `statistics/worker/history/get` and `notification.logs()` → `@deprecated`, throw `UnsupportedOperationError` without a network call | `src/notification/queue.ts`, `logs.ts` | AUD-008 | no fetch issued |
| J5 | runtime check: purchase and HPP need `referenceId ?? invoiceId` (backend accepts either, `payment/dto/sdk_request_dto.go:101,229`); preauthorize needs `referenceId`; TS field stays optional | `src/payment/validators.ts:58-62,68-72,82-86` | AUD-016 | validation |
| J6 | **fix** the existing `backendCode`/`retryAfterSeconds` getters (they read `details.error` as a string; the envelope is `error:{code,retry_after,policy,details}`, `pkg/response/response.go:94-104`) and add `requiredPermission` | `src/errors/SupersoError.ts:16-44,117-127`, `HttpClient.ts:172-175,192-206` | AUD-013, ARCH-F14 | 403 envelope round-trip |
| J7 | moved to 0.5.4 (after backend B, which must also add `Idempotency-Key` to the CORS allow-list, `cmd/api/cors.go:39-47`): `Idempotency-Key` option, `USER_TOKEN_REQUIRED`/`IN_PROGRESS` handling, `order` reference | payment modules | AUD-007 support | header present |
| J8 | combine caller `signal` with the timeout signal | `HttpClient.ts:147-149` | AUDIT-01 note | abort tests |
| J1b | when the base has no version segment, add `/v1` to payment/Stripe paths (keeps 0.5.2 wire URLs of the two-client workaround) and warn | `src/config`, payment modules | compatibility | origin-base trace equals 0.5.2 |

## 0.6.0 (with backend workstream C)

| # | Change | Note |
|---|---|---|
| J9 | strict base URL (`ConfigurationError` when unversioned) | breaking for misconfigured apps only |
| J10 | remove phantom queue/logs methods | breaking (they never worked) |
| J11 | `auth.users.create()` (new backend route) and docs: user token + policy or trusted key | additive |
| J12 | typed errors `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError` | additive |
| J13 | payments: own-transaction semantics documented; `order` reference for trusted amounts (T1) | depends on B |

## Not exposed (unchanged decision)

Dashboard-only routes (`/api/v1/...`, queue statistics/worker/history, version history, rules, indexes, settings) stay out of the SDK.

## Release gates

`npm test` + new contract tests green; `npm pack --dry-run` lists only `dist`, `CHANGELOG.md`, `package.json`, README; built from a commit whose history contains `d2ef19d` (AUD-021); published by the existing npm OIDC workflow after GitHub push and owner approval; clean external install and URL harness against the published tarball (0 `/v1/v1`).
