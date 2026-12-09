# Requirements traceability matrix

Every audit finding (AUDIT-01 `AUD-0xx`, ARCH-01 `ARCH-F0x`), owner decision and plan workstream, mapped to its implementation, verification and Production state. "Prod" = deployed backend/dashboard; SDK versions = published.

## Findings

| ID | Finding (short) | Resolution | Task / commit | Verification | State |
|---|---|---|---|---|---|
| AUD-001 | JS payments sent `/v1/v1` | paths relative to versioned base | ARCH-05 / supersosdk 0.5.3 `7bcd397` | 171-case URL trace, 0 `/v1/v1` | published 0.5.3+ |
| AUD-002 | skill codified `/v1/v1`, two clients | skills rewritten (one client) | ARCH-05 skills 0.5.3 | skills review PASS-WC | skills 0.5.3+ |
| AUD-003 | Miftax "baseUrl is required" | canonical base contract + 0.5.3 + alias for 0.5.2 | ARCH-05/06 | Staging + published traces | done (no Miftax change, per mission) |
| AUD-004 / AUD-005 | no app-admin model; `users:admin` dead end | `users.*` policies with roles in the app's own collection; trusted server keys | ARCH-08 `20b7625` | ARCH08 users tests; Staging 27/27; external tests | Prod |
| AUD-006 | payment mutations with an ordinary key | `payments:server` scope, trusted keys, `payments.merchant` policy | ARCH-07 `1e8d068`, ARCH-08 | ARCH07 tests; Staging 23/23 | Prod |
| AUD-007 | no WaafiPay idempotency | reserve-then-call per merchant reference, replay rules | ARCH-07 | tests + 2 review rounds | Prod |
| AUD-008 | phantom queue methods | deprecated 0.5.3, removed 0.6.0 | ARCH-05/10 | parity gate (no phantom calls) | published |
| AUD-009 | Flutter inbox click PATCH | POST | ARCH-05 Flutter 0.5.3 | tests; parity gate | published |
| AUD-010 | JS ids unencoded | `encodeSegment` everywhere | ARCH-05 | URL contract tests | published |
| AUD-011 | unversioned base silently wrong | warning 0.5.3, `ConfigurationError` 0.6.0 (owner decision 5) | ARCH-05/10 | tests; external tests | published 0.6.0 |
| AUD-012 | intentional (see AUDIT-01) | unchanged by design | — | — | n/a |
| AUD-013 | backend code hidden | `backendCode`, `requiredPermission`; typed policy errors 0.6.0 | ARCH-05/10 | tests | published |
| AUD-014 | payment API shape differs | recorded as intentional idiomatic difference | ARCH-10 | parity report | documented |
| AUD-015 | 23 routes without SDK methods | 3 devices added; 8 more methods added in 0.7.0; 4 compatibility aliases approved as exceptions (owner, 2026-12-08); parity gate PASS | ARCH-10 parity gate, [route classification](NOTIFICATION_ROUTE_CLASSIFICATION.md) | [parity_gate_070](evidence/parity_gate_070.md); fresh external tests | published 0.7.0 |
| AUD-016 | optional `referenceId` client-side | required client-side (`invoiceId` accepted where backend accepts) | ARCH-05 | tests | published |
| AUD-017 | status docs disagreed with Prod | living docs updated per release (status/handover) | ARCH-11 | QA cross-check | see final audit |
| AUD-018 | Prod binary `vcs.modified=true` | unchanged (untracked VPS artifacts) | — | — | open (low, ops) |
| AUD-019 | cross-project PATCH 422 | lookup first → 404 | ARCH-08 | ARCH08 users tests | Prod |
| AUD-020 | stale Dart in JS repo | not changed (info) | — | — | open (info) |
| AUD-021 | local JS repo missing published gitHead | local repo fast-forwarded; releases from pushed main | ARCH-05 | gitHead checks | resolved |
| AUD-022 | Stripe refund key collision | per-request key (`Idempotency-Key` or random) | ARCH-07; SDK 0.5.4 | tests | Prod + published |
| ARCH-F01 | rules never denied (critical) | `(ok, err)` pattern | ARCH-03 `2438cdd` | tests; Staging; Prod impact v2 | Prod |
| ARCH-F02 | no ownership | `owner`, `owner_field` + server-side filters | ARCH-08 | tests; Staging; external | Prod |
| ARCH-F03 | users write any role doc | role-source protection + self-write ban | ARCH-08 (+ review F1) | adversarial tests | Prod |
| ARCH-F04 | inbox IDOR | user from token; no project-wide list for non-trusted | ARCH-08 | tests; Staging | Prod (report-only for existing projects) |
| ARCH-F05 | key-only notification send | `notifications.send` policy | ARCH-08 | tests; Staging | Prod (report-only existing) |
| ARCH-F06 | key-only storage management | `storage.manage/write` | ARCH-08 | tests; Staging | Prod (report-only existing) |
| ARCH-F07 | no payment ownership / webhooks | user_id, read rules, signed Stripe webhooks | ARCH-07 | tests | Prod |
| ARCH-F08 | no `POST /v1/users` | added (users.create) + SDK 0.6.0 | ARCH-08/10 | tests; external | Prod + published |
| ARCH-F09 | TRUSTED_PROXIES unknown | owner-verified set (loopback, X-Real-IP); trusted keys require it | decision 8 | release gate | done |
| ARCH-F10 | realtime bypassed rules | subscription authorization | ARCH-04 | tests; Staging | Prod |
| ARCH-F11 | key-only collection rename/delete | rules (A0b) → `database.manage` (C) | ARCH-04/08 | tests | Prod |
| ARCH-F12 | `parseProjectAndID` bug | fixed | ARCH-03 | test | Prod |
| ARCH-F13 | JS db ids unencoded | encoded | ARCH-05 | tests | published |
| ARCH-F14 | broken `backendCode` | fixed | ARCH-05 | tests | published |
| CLOSURE-01 (new) | notification preferences/devices accepted a caller-chosen user_id (found in the route review) | user-scoped from the token, device ownership, project-wide lists need a trusted key, JSON-only bodies | closure commit `b101644` | `arch08_user_data_test.go`; review H1 fixed; Staging 27/27; Production key-only checks 6/6 | Prod |
| CLOSURE-02 | key-only reads of a user's payment (transition) | ended (owner decision); `payments.merchant` for signed-in staff | `b101644` | `TestARCH07*`; Production 0 transition reads in 30 days | Prod |
| CLOSURE-03 | ARCH-14 token aud/typ + per-purpose keys | `pkg/tokenkeys`; legacy accepted until natural expiry | `b101644` | cross-context matrix, HTTP tests, Staging | Prod; legacy-token deadline open (owner) |
| CLOSURE-04 | F7 realtime ownership, F8 peer-admin protection, would-deny counters, capabilities | implemented | `b101644` | engine and HTTP tests; Staging F7 | Prod |
| ARCH-13 (new) | dashboard cross-developer access (critical) | project ownership guard | `01e2da9`/`790d099` | tests; Staging 23/23; review | Prod |
| ARCH-12 (new) | email login data race | strings detached | `1e8d068` | -race ×3 | Prod |

## Owner decisions (2026-12-08)

| # | Decision | Implemented |
|---|---|---|
| 1 | A0 immediate enforcement | `2438cdd` |
| 2 | architecture B + C + optional D, no app-specific roles | ARCH-08/09 |
| 3 | trusted server key toggle; no automatic `users:admin` upgrade | apikey_003 (0 converted) |
| 4 | narrow `/v1/v1` alias with deadline | `f8c71de`, Sunset 2027-03-31 |
| 5 | base URL warning 0.5.3 / strict 0.6.0 | SDK 0.5.3 / 0.6.0 |
| 6 | trusted amounts from protected order documents | ARCH-07 order resolver; SDK 0.5.4 |
| 7 | immediate enforcement for critical, shortest window otherwise | A0, ARCH-13 immediate; C report-only for existing projects |
| 8 | verify TRUSTED_PROXIES before trusted key | verified |

## Plan workstreams

| WS | Task | State |
|---|---|---|
| A0, A0b | ARCH-03, ARCH-04 | Prod |
| A | ARCH-05 | published 0.5.3 |
| A-compat | ARCH-06 | Prod; removal due 2027-03-31 |
| B (+0.5.4) | ARCH-07 | Prod; published 0.5.4 |
| C | ARCH-08 | Prod |
| D | ARCH-09 | Prod; signed-in dashboard check done 2026-12-08 ([report](PRODUCTION_VERIFICATION_REPORT.md)) |
| E | ARCH-10 | 0.7.0 published (npm + pub.dev); parity gate PASS; skills 0.7.0 in progress |
| F | ARCH-11 | final reports; independent QA; Production key-based check done (14/14 + 6/6) |
