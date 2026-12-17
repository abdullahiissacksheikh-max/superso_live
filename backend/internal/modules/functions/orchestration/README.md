# Durable orchestration foundation

This package currently provides **local database primitives**, not a qualified execution service. It is not registered on a public or private HTTP listener and executes no source code.

`Scheduler.Heartbeat` implements the database part of W02 using an authenticated worker identity supplied by the future private mTLS listener. It validates the current physical lease through `persistence.WithLease`, extends it by at most 15 seconds and caps it at the job and owning resource's absolute deadline. It maintains job/lease expiry mirrors and prevents a delayed `leased` heartbeat from regressing a running resource.

`AppendOutbox` takes the producer's existing `*sql.Tx`. Domain services must call it inside the actual domain mutation transaction; invoking it in a later transaction is not durable producer integration. Event IDs replay only when every immutable producer field agrees. Project/environment/resource ancestry still uses native database constraints. Approved producer contracts must define minimal payload, event type, recursion suppression and supported mutation paths before integration.

`Scheduler.DispatchOutbox` commits pending deliveries and immutable trigger snapshots atomically with marking an event published. Concurrent dispatchers use row locking and the canonical `(trigger_id,event_id)` uniqueness key. Only exact event-type matching with an empty resource filter is implemented; nonempty filters fail closed and preserve the unpublished event. It does not admit an execution, render a template or call a service. Trigger snapshots preserve JSON nulls in user templates.

## Verification

Run from `backend`:

```sh
go test ./internal/modules/functions/orchestration -count=1 -race
go vet ./internal/modules/functions/orchestration
```

The tests create and tear down their own PostgreSQL cluster on a private Unix socket using `migrations/testutil`. They never read an environment database URL or start the API. They verify heartbeat fencing, bounded expiry, phase monotonicity, producer rollback, event replay/conflict, concurrent delivery deduplication, pinned snapshots, and fail-closed unsupported filters. These results establish neither Development/Staging acceptance nor runtime isolation.

## Remaining integration contracts and gates

- Register and qualify a private mTLS listener; establish peer-derived worker IDs and certificate fingerprints. Worker identity must never come from guest request JSON.
- Supply qualified immutable runtime, artifact readiness and host/pool qualification contracts before issuing assignments.
- Implement fair, capacity-bounded claims and encrypted replay under dedicated key custody. No claim sealer or infrastructure profile is implicitly trusted.
- Implement durable invocation admission only after real API key, subject, invocation policy, quota and reservation authorization contracts are wired. No ordinary application principal is accepted by these primitives.
- Define and implement reservation settlement, trusted metering and retry-policy transitions together with fenced discriminated completion, terminal replay and crash reconciliation. An uncertain external effect must not be retried automatically.
- Implement schedule parsing, timezone/DST/overlap/misfire semantics and transactional schedule occurrence/admission; no schedule success is currently reported.
- Wire qualified transactional producers for every supported service mutation path, followed by independent concurrency, failure, security, restore and Development/Staging verification.

There are no passing claims for IMP07, IMP12 or IMP16 as complete tasks.
