# ACT-SW10 persisted log flush review

2026-12-14 · Independent static review · pending → in-progress → corrections requested. Reviewer owns this report only.

| workerlogs file | SHA-256 |
|---|---|
| flush.go | aa3c17c212fd23b7cb19ec376982c58f790860aa33e12cce9f6b9a173921afc6 |
| flush_test.go | 2e3e3d3baa0976063fbfb5b907d78b9d69778cd65f559684938e43be8d7fbe6f |

## Findings

1. **Valid epoch zero blocks settlement.** validFlushScope requires a positive policy epoch. migrations/001_native_schema.sql lines 47 and 664 default the function epoch to zero and permit zero. The build and heartbeat contracts also permit zero. A valid epoch-zero producer with LogsIncomplete false receives ErrUnavailable before the receipt lookup. The engine then aborts settlement even when an absent proof should have led to incomplete closure. Reject negative epochs and preserve exact equality with the original binding. Add zero and negative cases.
2. **Historical settlement and append custody have different eligibility.** workerengine/recovery.go permits expired recovery and terminal.go permits limited timeout grace. For a matching nonempty proof, Store.verify delegates to custody.Logs.VerifyLog, which requires live appendAuthority both before and after opening the object. Expired leases cannot pass this check. A present proof can therefore block settlement where missing proof would yield incomplete logs. Before wiring the verifier, explicitly handle known historical ineligibility as incomplete under the settlement transaction or supply a separately reviewed settlement custody path. Preserve hard errors for actual SQL and custody failures. Do not weaken live append checks.

## Checks and limits

The engine locks the physical lease with job, project, environment, worker and generation predicates before invoking the verifier. The verifier ties the receipt to that producer and epoch. It uses the caller's transaction for receipt lookup, ordered chunk reads and per-object custody. Bounds mirror Append at 10000 chunks, 64 KiB per chunk and 1 MiB total. Exact sequence, ancestry, digest, size, charge, verified state and truncation are checked. Rows close before custody callbacks. A missing or mismatched receipt cannot claim lossless delivery. A zero-chunk match still requires a trusted final EOF receipt and no persisted rows.

The three synthetic tests cover helper predicates. They do not prove transaction behavior, receipt authenticity, publisher verification or recovery. Trust in the injected receipt source and settlement caller remains necessary. No Go tooling, SQL, fixture, service or runtime execution. No activation or delivery acceptance.
