# 02 — Current architecture audit and reconciliation with AUDIT-01

## Versions re-verified (2026-12-08)

| Item | Value |
|---|---|
| Repository `main` | `69b62a4` (unchanged since AUDIT-01) |
| Production | `69b62a4` (AUDIT-01 [PRODUCTION_VERIFICATION](../superso_core_sdk_architecture/PRODUCTION_VERIFICATION.md); not re-read today) |
| npm `supersosdk` latest | 0.5.2 (`npm view`) |
| pub.dev `superso_flutter_sdk` latest | 0.5.2 (pub.dev API) |
| JS SDK local repository | `02914f1`; published gitHead `d2ef19d` absent locally (AUD-021) |

## AUDIT-01 findings — still accurate?

All 22 AUDIT-01 findings were re-checked against the unchanged source; none is resolved. Corrections from AUDIT-01's independent review (route count 273, AUD-019 root cause, AUD-006 scope) stand. Re-confirmed today by direct reading: AUD-001 literals (`supersosdk/src/payment/*.ts`), AUD-006 (`sdk_payment_routes.go:51-63`), AUD-008 (`sdk_notification_routes.go:149-151`), `users:admin` enforcement (`extauth_routes.go:147-155`, `apikey.go:107-123`).

## New findings (ARCH-01)

| ID | Severity | Finding | Evidence | Classification |
|---|---|---|---|---|
| ARCH-F01 | **Critical** | Database rules never deny on SDK document, query, count, exists, bulk routes: `checkRule` returns `nil` after writing 403 | `sdk_collection_handler.go:208-235`; 11 call sites (`sdk_document_handler.go:30,63,81,114,138,162,181`, `sdk_query_handler.go:37,101,144`, `sdk_batch_handler.go:94`); runtime: deny-all rules + key only → create 201, read 200, query 200, delete 200 (independently reproduced by reviewer S on all 12 paths incl. PUT/PATCH/count/exists/bulk/legacy/restore). Batch evaluates per operation (200 with a `denied` entry) | confirmed defect / security risk |
| ARCH-F02 | High | No resource ownership in rules: only `true/false/public/auth` exist; `owner` and `admin` are documented in a model comment (`model/rules.go:15-16`) but evaluate to deny (would deny, once F01 is fixed) | `rules_service.go:154-171`; runtime debug line shows `expr="owner" … -> false` | architecture gap / doc inconsistency |
| ARCH-F03 | High | With the default rules auto-provisioned for new collections (`"auth"`, `rules_service.go:137-151`), any signed-in user can write any document, including a self-assigned role document; another user can overwrite it | runtime: alice writes `app_roles/<alice> {role:super_admin}` 201; bob overwrites 200; bob reads/deletes alice's note 200 | security risk |
| ARCH-F04 | High | Notification inbox read routes take `user_id` from the query; empty = all users (`backend/internal/modules/notification/sdk/handler/sdk_notification_handler.go:121-138,211-229`; `user_id` required but caller-chosen at `:257,274,291`) — any read key reads every user's notifications | static | security risk (IDOR) |
| ARCH-F05 | Medium | `/v1/notifications/send`, `/broadcast`, `/trigger`, `/schedules` are key-only (`write`); a browser key can message any user or broadcast; SMS bounded by the credit gate and sending limits (`notification_service.go:66-93`) | static | security risk |
| ARCH-F06 | Medium | Storage SDK routes are key-only (11): any `write` key can delete files (`DELETE /v1/storage/files/:fileId` needs only `write`), any `delete` key can delete buckets; no user ownership | `storage/sdk/routes/sdk_storage_routes.go` | security risk |
| ARCH-F07 | Medium | Payment transactions carry no `user_id`; no Stripe/WaafiPay webhook receiver exists although Stripe webhook secrets are stored (`stripe/service/service.go:95-117`) and a `stripe_007_webhook_events` migration exists | `payment/migrations/001_payment_gateways.sql`; route table has no webhook route | architecture gap |
| ARCH-F08 | Low | No `/v1/users` create route; user creation by an app admin is impossible through the SDK (owner API only) | route table | parity/feature gap |
| ARCH-F10 | High | Realtime `database:<collection>` channels require only a key (`realtime/engine/dispatcher.go` `onSubscribe` checks only `presence/` channels) and fan out full document data (`realtime/service/realtime_service.go:423-440`): read rules are bypassed even after A0 | reviewer S (code reading; not run) | security risk |
| ARCH-F11 | High | Collection management `PATCH/DELETE /v1/database/collections/:collection` is key-only and ignores rules: any write/delete key can rename or soft-delete a collection (incl. a role source) | `database/sdk/routes/sdk_routes.go:136-137`; reviewer S scratch run: key-only rename 200 | security risk |
| ARCH-F12 | Low | Same "write response, return nil" bug in `parseProjectAndID` (`database/handler/saved_query_handler.go:192-201`): 5 dashboard callers (+1 in `query_history_handler.go`) continue with `uuid.Nil` after a 400 | reviewer S | confirmed defect (dashboard only) |
| ARCH-F13 | Medium | JS database ids not encoded: `supersosdk/src/database/documents.ts:46,56,63,74,89,95,119`, `collections.ts:40,52,58` (Flutter encodes) | reviewer K | confirmed defect; parity gap |
| ARCH-F14 | Low | `backendCode` already exists in both SDKs but is broken: JS reads `details.error` as a string (`SupersoError.ts:21-27`), Flutter reads `details['error']` while `details` holds `error.details` (`superso_http_client.dart:451-461`); the two SDKs also store different `details` contents | reviewer K (scratch test: `backendCode=undefined` on a 403) | confirmed defect; parity gap |
| ARCH-F09 | Info | `TRUSTED_PROXIES` is optional and silent when unset (`cmd/api/main.go:153-157,494-499`); Production value unknown (needs `api.env`, owner sudo). Production example sets `127.0.0.1` + `X-Real-IP` and Nginx sends `X-Real-IP` (Master Runbook §302) | static | unverified configuration |

## Current authorization map of the 273 `/v1` routes

| Service | Routes | Who is authorized today |
|---|---:|---|
| auth | 33 | key; 10 also need the user token (own account only) |
| users | 6 | key + `users:admin` |
| database | 25 | key + optional user token; **rules not enforced (F01)** except batch |
| storage | 11 | key only |
| realtime | 4 | key (+ optional token) |
| media | 106 | key; 62 need user token; host/self/participant guards |
| notifications | 68 | key only (inbox by caller-supplied user id) |
| payment / stripe | 19 | key only |
| ai | 1 | `write` key; project AI usage limits apply |

Conclusion: outside auth and media, the platform today behaves almost like **Option A (unrestricted project key)**, because the key that every client application must embed already reaches notifications, storage, payments and — through F01 — the whole database.
