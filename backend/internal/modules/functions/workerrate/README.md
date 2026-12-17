# Private worker request admission

This service consumes a durable 600-request rolling 60-second allowance per
existing worker ID. The private transport must first verify real mTLS, then pass
the authenticated worker ID, exact certificate fingerprint and pool. Consume
relocks that worker, revalidates active/nonrevoked identity against the current
certificate, and reads clock_timestamp after the lock. Certificate rotation
preserves accounting; no owner, project or execution counters are reused.

All claim requests additionally require at least one second after the last
admitted claim. This is deliberately conservative: empty polls and exact claim
replays are also restricted to one admission/second. A too-frequent claim still
commits its request charge, but never advances the last admitted claim. A full
600-request window rejects without extending the window. RateError returns a
positive ceiling RetryAfterSeconds for the transport's HTTP429/Retry-After.
The short accounting transaction commits before dispatch and does not imply the
worker operation, host, runtime, artifact or lease was qualified or successful.

Migration 002 adds two columns on functions_workers and three uniquely named
functions_wr001..003 constraints, separate from the canonical research C001-C290
inventory. History contains at most600 finite nonnull one-dimensional timestamps;
last claim is finite when present. Runtime checks also reject future, zero,
unsorted or invalid-precision state and fail closed on unavailable SQL/schema.
Timestamps originate from the PostgreSQL clock at microsecond precision.
Calls have a three-second outer timeout and one-second lock timeout. No global
mutex, new entity, authentication issuer or secret is introduced.

Author tests use self-owned disposable PostgreSQL only. They cover concurrent
admission at the600 boundary, certificate rotation preserving budget, revoked/
wrong identity denial, window expiry, conservative claim timing and charged
rejection, corrupt future/unsorted state, SQL array constraints and bounded lock
wait. This is local rate-accounting evidence, not public worker, PT02 integrated
transport, hostile sandbox, Development or Staging acceptance. Root owns migration
registration and worker transport integration; independent review is required.

```sh
go test -race -count=1 ./internal/modules/functions/workerrate
go vet ./internal/modules/functions/workerrate
```
