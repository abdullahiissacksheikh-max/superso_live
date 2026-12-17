# Native dashboard Functions request accounting

Status: implemented local candidate, pending independent review and complete route/stage qualification. This module does not authenticate an HTTP request or replace native authorization. The existing verified dashboard principal must precede `Store.Consume`.

`Consume(ctx, Principal{ProjectID, DeveloperID, Environment}, Read|Mutation)` commits one request to a rolling 60-second project window: 120 reads or 30 mutations. An empty Environment resolves the current PostgreSQL project label; a supplied label must match. Current owner/project/environment is checked under a project row lock before accessing any accounting row. Mutations also require active/nonarchived project state and no durable internal deletion fence. Reads remain allowed on archived/deleting projects so their actual domain state can be inspected; later handlers still perform all ordinary resource checks.

Only two fixed private operation-discriminated rows per project are created in existing `functions_idempotency`: `internal_owner_rate_read` and `internal_owner_rate_mutation`. They have a constant internal actor/key, no function reference or response status, and bounded schema/limit/admission-timestamp metadata (120/30 entries maximum). They store no request bodies, secrets, credentials or customer payloads. Public replay operations and execution's `internal_rate_bucket` namespace are never altered. Logical environment relabel retags the same row while preserving budget. Owner changes also preserve the project budget. Corrupt or duplicate private state fails closed.

HTTP GET remains domain-resource read-only; this private platform accounting is the explicit exception. A downstream400/404/500 or public idempotency replay does not refund the already admitted request. Invalid/foreign owner, environment mismatch, disallowed mutation, exhausted window or failed accounting transaction does not change counters. A transport failure during commit can conservatively consume a token without starting the downstream domain handler.

`Decision` gives Limit, Remaining, DB ObservedAt and, only on `ErrLimited` / `*LimitedError`, exact RetryAt with positive ceiling RetryAfterSeconds. The integer header is the lower-bound wait until the oldest live admission expires; another authorized request may consume that slot first. Database time, never caller/host wall time, determines the window. This is a rolling admission window, not a calendar-minute or token bucket that doubles capacity across a boundary.

Lock order: project `FOR UPDATE` → private counter `FOR UPDATE`. The short transaction uses explicit Read Committed isolation, a five-second context cap, three-second PostgreSQL statement timeout and one-second lock timeout. **Consume must commit/release before calling a domain handler or execution admission**, whose global advisory lock would otherwise invert lock order. Other counter purgers must take the same project-first order.

A legitimate GET can recreate private accounting after Functions project drain commits. Therefore the native final project deletion must atomically remove only these two private operation namespaces under its existing project lock, immediately before deleting the durable deletion fence and project. Unrelated replay records must retain their FK protection. The disposable integration test verifies both successful final cleanup and rollback when an unrelated replay record remains.

Checks from `backend/`:

```sh
go test -race -count=1 ./internal/modules/functions/ownerrate
go vet ./internal/modules/functions/ownerrate
```

Tests initialize self-owned PostgreSQL Unix-socket clusters and actual native migrations. They cover both limits, cross-store concurrent last-token admission, bounded rolling expiry and exact retry, unchanged denied state, native owner-before-counter access, project relabel/owner-change budgets, corrupt/future state, rollback, context bounds, archive/deletion read semantics and native final deletion. No shared Development/Staging target, API process, paid provider or production resource is contacted. These are author tests, not independent approval or complete owner-route/stage acceptance.
