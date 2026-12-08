# A0b — Realtime and collection security report (ARCH-04)

Status: **passed — deployed to Production `2438cdd` 2026-12-08 04:28 UTC** (owner approval "Approve A0 release"; [VPS report](VPS_DEPLOYMENT_REPORT.md)). Implementation, tests, independent review and Staging passed. Date 2026-12-08. (Sections below that say "awaits approval"/"not yet deployed" are the pre-release record.)

## Defects fixed

| ID | Defect | Fix |
|---|---|---|
| ARCH-F10 | `database:<collection>` channels required only a key and streamed full documents | subscribe and every delivery evaluate the collection's read rule (`list` for a collection channel, `read` for a document channel; subcollection paths by segment parity) via an authorizer injected in `cmd/api/main.go`; no authorizer = deny |
| ARCH-F11 | collection rename/delete were key-only | rename needs update+delete rules, delete needs delete (temporary until the `database.manage` policy of workstream C) |
| ARCH-F15 (new) | realtime validated user tokens with the bare platform secret: genuine per-project end-user tokens never authenticated, dashboard owner tokens were accepted as end users | `validateRealtimeToken` uses the standard end-user validation (project-scoped key, expiry, project binding, live session) |
| review F4 | revocation/expiry ignored on open sockets | token expiry tracked per connection (`EffectiveUserID`); session re-validated every 60 s, socket closed with `SESSION_ENDED`; presence uses the effective identity |
| review F2/R1/R2 | rule lookups on the hub's single event loop | lookups off-loop: cache-miss subscribes evaluated in bounded background workers (64 slots, singleflight, `BUSY` when saturated) and re-enqueued; database deliveries in 8 per-project ordered shards; 2 s decision cache, 3 s evaluation timeout |
| review R3 | delayed close could hit a pooled connection | close only while the handler still owns the socket |

Files: `backend/internal/modules/realtime/engine/{hub.go,client.go,dispatcher.go}`, `realtime/handler/{helpers.go,websocket_handler.go}`, `backend/cmd/api/main.go`, `database/sdk/handler/sdk_collection_handler.go`.

## Tests

`realtime/engine/arch04_database_channels_test.go` (subscribe allow/deny, malformed channels, fail-closed without authorizer, delivery re-check after revocation and token expiry, async path with a slow authorizer not delaying a ping, subcollections, presence expiry), `realtime/handler/arch04_token_test.go` (valid token; dashboard, other-project, mismatched, expired and garbage tokens rejected). All pass with `-race`. Client publishing to `database:*` remains blocked (existing `TestMediaChannelsAreServerOnly`).

## Independent review

Reviewer V (AI): F2 High (loop blocking: 9.0 s stall) → after fix 109 µs; F3, F4 fixed; re-verification **PASS, no High findings**. Remaining accepted items: R5 (a subscribe re-queued on a cache miss can be overtaken by an immediate unsubscribe → client ends subscribed; low impact, deliveries are still authorized) and an unrelated pre-existing data race in `email_service.go:385` (registered as a follow-up).

## Staging

Realtime checks 4/4 within the 22/22 Staging run: anonymous subscribe denied under `auth`; signed-in subscribe allowed (proves per-project tokens now authenticate); events received; no events after the read rule is revoked.

## Behavior changes (documented in BACKWARD_COMPATIBILITY_REPORT)

Rule changes/revocations apply within 2 s; finite-token sockets close within about 60 s after expiry or session end; a temporary session-lookup failure also closes authenticated sockets (they reconnect).
