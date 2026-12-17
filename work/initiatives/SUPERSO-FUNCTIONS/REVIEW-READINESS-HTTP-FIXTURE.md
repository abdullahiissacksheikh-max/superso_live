# Readiness HTTP fixture compatibility review

Decision: scoped PASSED, 2026-12-12. Reviewer: build_recovery. Author: root.
This reviews only the two-file fixture compatibility delta in
`READINESS_HTTP_FIXTURE_SOURCE.json`. It does not reapprove readiness production
code, signed-version persistence, host qualification or any restricted package.

## Frozen scope and observations

| File | SHA256 before and after |
| --- | --- |
| `backend/internal/modules/functions/control/activation_test.go` | `8f08ed7fd88e00ba9ae3cae775f907469ec345f18bbb8f9c5885fa8cd02b55c3` |
| `backend/internal/modules/functions/control/deployments_http_review_test.go` | `e825d811c0cee0cac947bbcbf305c96878dd318cda05c6af3bd9544e0e3d8ab5` |

No findings. The optional `knownVersion` fixture argument opts into the existing
`testutil.SignedVersion` helper only when explicitly true. That helper creates a
new version with exact canonical manifest/signature fields; the opt-in does not
UPDATE or adopt a legacy unknown version. Existing no-argument callers retain
their original legacy manifest inputs. Only the qualified metadata roundtrip
opts in. Its assertions remain meaningful: actual preparation and replay,
rollback preparation, capacity denial, pristine cancellation/replay, unchanged
active pointer/generation, expected readiness jobs/audit and no physical lease.

The fixture comments distinguish real canonical Ed25519 identity from simulated
archive/host/readiness qualification. The existing test validator signs synthetic
metadata; this is HTTP/native metadata compatibility evidence, not actual archive
validation or worker execution. No production checks or acceptance assertions
were weakened to accommodate the new identity requirement.

## Independent checks

Executed from `backend`:

```sh
go test -race -count=1 -json ./internal/modules/functions/control -run 'Test(NativeActivation|ReviewNativeActivation|NativeDeploymentHTTP|ReviewDeployment|ReviewTypedNilDeployment)'
go vet ./internal/modules/functions/control
```

Results: 45 passing test/subtest events across eight top-level tests; zero
failures, zero skips; race exit 0 and vet exit 0. Coverage includes the opt-in
qualified HTTP roundtrip, default legacy activation/CAS/historical replay,
corrupt cached activation projections, exact owner HTTP contract, missing and
cross-DB deployment dependencies, typed nil and pristine cancellation.

Evidence under `.run/functions/readiness-http-fixture-independent/`:
`control-race.jsonl`, `control-vet.txt`, `exits.json`, `summary.json`,
`source-before.json` and `source-after.json`. Both source hashes match the root
manifest and remained unchanged throughout. Tests used the existing self-owned
temporary PostgreSQL helper (private Unix socket, no inherited database profile)
and in-process HTTP fixtures. No new reviewer fixture was necessary; no source
or test code was modified by the reviewer.

This is not a combined candidate or shared-stage/full platform approval. No
nativeassembly source/review/test, whole-backend test, guest/compiler/provider,
Production or shared-data operation was performed. Both unresolved historical
verification restrictions remain unresolved and were not retried.
