# Infrastructure worker independent review

11 December 2026; reviewer `/root/consumer_review` (AI), distinct from root author. Review pending → in-progress → corrected slice independently reviewed. **PASS for the reviewed source and offline dispatch/worker probes, including corrected actual cmd/api focused race checks.** This does not pass PROG-14, full infrastructure integration, shared-stage or release gates.

## Scope and ownership

Reviewed infrastructure TTL/outbox worker, narrow main callback/start/join wiring, native outbox release delta and durable realtime dispatch acknowledgement/filtering. Installed TTL recurring authority was traced through the native callback to existing native index batch boundary. Reviewer owns this report and ignored `.run/programmable-sdk-review/infrastructure/` probes only; no product source edited. Index lifecycle/query implementation is separately owned and only read to establish the callback boundary. No secrets, provider/shared-stage request, API startup or Production action performed.

## Findings and correction review

1. **Medium availability, corrected by root:** initial worker ran all TTL batches and then drained the outbox with the same 25-second context. Sustained slow TTL work could repeatedly exhaust the context before dispatching already committed events. Current worker drains first with an independent 5-second budget, then creates a separate 25-second TTL budget. Even discovery failure cannot bypass the earlier drain. An independent mock SQL-driver/service probe confirms drain gets a live context before a deliberately blocked TTL batch and worker cancellation joins. Only ticker/TTL timing constants were scaled to milliseconds using Go overlay; this is flow verification, not real database timing/performance evidence. The initial probe expected the original defect and failed after root's fix had already landed (`got nil`); the corrected assertion passes.

2. **Medium shutdown, corrected by root:** publish-error lease release used unbounded context.Background while main waits for infrastructure worker completion. A database lock/connectivity stall could prevent worker join. Current release uses a fresh independent two-second timeout; failed best-effort release leaves the existing one-minute lease expiry as recovery. An independent SQL-driver probe exercises actual DrainRealtimeOutbox failure handling and verifies a positive deadline no later than two seconds. No real lock/network-failure measurement is claimed.

No remaining blocker was found in this scoped bridge/ack source after these corrections. Full native TTL/index/query acceptance and durable database contention/restart tests remain separate mandatory gates.

## Dispatch, privacy and acknowledgement semantics

The bridge validates nonnil event/document, stable event ID, nonnil project and exact event/document project+collection+key agreement, and accepts only document-deleted events. It preserves original CreatedBy and document data for existing ownership rules. Two sequential channels carry the same stable event_id; a partial failure returns error and retries both channels, so duplicates are expected. Consumers need deduplication. Root bridge tests exercise partial retry and invalid cross-project event rejection.

BroadcastDatabaseAndWait assigns an internal buffered completion channel, waits until the database delivery worker finishes the existing filtering/dispatch path, returns retryable queue/cancellation errors and never exposes completion authority to clients. Independent probes verify acknowledgement stays pending while the read authorizer is blocked, then succeeds after filtering. Full shard backpressure returns an error. Cancellation after queue acceptance can still allow the queued attempt to execute, so retry can duplicate; buffered completion prevents a later ack blocking the hub after the caller cancels.

Current project/channel membership isolates projects; per-document authorizer filters original owner, denies other/anonymous subscribers and respects managed inactive collection guard. Independent probes cover owner/other/anonymous/foreign project and inactive collection. A legitimate deny, no subscribers, closed/slow subscriber or transient fail-closed authorizer/state check can all yield successful dispatch-attempt acknowledgement with zero client receipts. This is the explicit contract: **at least one dispatch attempt through filtering, not durable client delivery**. A slow/full client send buffer deliberately drops its frame while dispatch acknowledges; independent probe confirms it. Reconnect replay, multiple-process websocket fanout and offline client receipts are not added by this bridge. Existing hub audit counters count send attempts, so their names do not prove actual receipt.

Outbox rows are leased before publish and marked delivered only after publisher returns success; failed/ambiguous publication stays retryable with a stable event ID. The delivered_at field therefore records completed dispatch attempt, not client receipt. Per-project row predicates and lease ID qualify acknowledgement updates. Postcommit outbox means deletion/history/audit/accounting need not be repeated to retry notification. Root bridge contains no grant or provider call.

## Installed TTL authority and lifecycle

Main wires ManagedIndexService.SetTTLDeleter to TransactionalDocumentService.DeleteExpiredTx before starting background workers. Callback checks collection path/key, shared collection/graph guard, project-bound index, exact installed index revision/generation, ready+physical_verified+active TTL state, active project, expected document version and recomputed eligible expiry. It then soft-deletes and writes native history/audit/usage/collection accounting plus outbox in one transaction. Installed approved TTL revision supplies recurring authority; it does not replay an expired human management grant. Pause/tombstone/generation/revision changes are rechecked at the native boundary. This source trace is not a substitute for the separate real-PostgreSQL tests of these invariants.

The worker discovers only active-project ready+physical-verified active TTL indexes, rotates by project/index key and calls a bounded native batch. Native service/repository rechecks authority/state and project minute budget; discovery is not relied on as authorization. Main uses shared cancellation and waits for both workers before subsequent shutdown steps. Dependency assertion failures stop startup; there is no silent fallback. Existing hub lifetime goroutines are unchanged.

## Actual verification

| Check | Result |
|---|---|
| Root bridge + durable hub existing focused tests under race, initial source | PASS cmd/api and engine |
| Four independent ignored Go-overlay hub probes under race | 4/4 PASS: authorizer/ack barrier, owner/project/anon/state filtering, full-shard retryable error, disconnected/slow attempt-only semantics |
| Independent worker mock-SQL/service overlay probe under race | PASS: fresh drain-first context and cancellation/join; timing scaled only in overlay |
| Independent actual repository publish-failure probe under race | PASS: failed publish not acknowledged, independent bounded lease-release context |
| Corrected actual source focused race invocation | PASS `go test -race ./cmd/api -run 'TestOutboxBridge\|TestManagementWorker' -count=1`: 3 tests passed. Earlier two retries failed on concurrent CollectionAdapter definition/unused import; final compilation includes those fixes. |

Go overlays inject dedicated test filenames without editing tracked source. Synthetic probes are not migration, API startup, real provider or real PostgreSQL evidence. Root's broader native PG test evidence is not re-executed or self-certified by this review.

## Exact reviewed source hashes

SHA-256 snapshot; any subsequent edits need renewed comparison:

| Path | SHA-256 |
|---|---|
| `backend/cmd/api/infrastructure_worker.go` | `7296db8791d4b210e573ae078522093f9b088478ff2c56c281ad075e4f0ef134` |
| `backend/cmd/api/infrastructure_worker_test.go` | `511434c4eb8fb4515ff217ed8f721f2bd93395728259f49e5a6bf7f3ca3d49dc` |
| `backend/cmd/api/main.go` | `9b45be97408682525ed87942609f245f395105434950c1ee82c5a8a2644dbecb` |
| `backend/internal/modules/realtime/engine/hub.go` | `2ad356fe75190947439e04e11908a583b3872cd5748fa60e76ca85ed1070a0bc` |
| `backend/internal/modules/realtime/engine/durable_broadcast_test.go` | `33a867d0cf93850a1032a537a746f2595632f81b566ef050cb91bbc511953ab6` |
| `backend/internal/modules/realtime/engine/database_state.go` | `a3647172653893552b093d6fba6f7ce368e1417aa84d32b157799a9a286797f9` |
| `backend/internal/modules/database/repository/document_transactions.go` | `4df4c7547e0d1803ec9c5b5f6c20a4396025fe5bf8d86dd008ef716650ea6597` |
| `backend/internal/modules/database/service/document_transactions.go` | `0fd11a969312bb9397e4cf3b95196c705efdd02dc0f6ddfcac1423e487c37930` |

Final source comparison after actual cmd/api race qualification: all eight reviewed source hashes remain unchanged.
