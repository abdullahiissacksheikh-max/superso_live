# Independent persistence retained-fence delta review

Reviewer artifact_runtime; current delta author root; original persistence author
Database specialist. Updated 2026-12-11T20:10:59.335162+00:00. Candidate feature/superso-functions at
ceae0d359e3d7c0721fc16dd54b6307204ed96dd plus exact working-tree hashes below.
Reviewer wrote only fence_review_test.go and this record. No production source
was changed by the reviewer. Scope is the new guards/deletion-fence checks in
projectTransaction and WithLease, not reapproval of every persistence/activation
or physical worker requirement.

No blocking scoped delta defect found. Independently reproduced:

- Before adding the reviewer fixtures, persistence17 race cases and vet PASS.
- Final `go test -race -count=1 ./internal/modules/functions/persistence`:
  PASS,19 cases (17 existing plus2 reviewer cases; do not add both runs together).
- `go vet ./internal/modules/functions/persistence`: PASS.

Code checks:

- projectTransaction rejects missing store/DB/callback before dereference, uses
  a10-second context cap and3-second transaction-local lock timeout, validates
  owner/current environment/active project under FOR UPDATE, then reads the
  retained internal_project_delete marker before invoking any mutation callback.
- WithLease rejects missing store/DB/callback and reads the same marker under
  the already-held project FOR SHARE lock before function/worker/resource locks
  or callback authority. Its error is lease-lost, not a successful no-op.
- The marker query deliberately does not filter environment or operation state:
  manual native metadata restoration, relabel or a completed retained marker
  cannot reopen authority. Existing project-first lock ordering and DB-clock
  lease checks remain. This change adds no external service effect permission.

The reviewer fixture uses private disposable PostgreSQL and an otherwise valid
metadata graph. A synthetic validator permits a baseline activation only to
reach the transaction seam; this does not prove real artifact/readiness policy.
A baseline physical-lease metadata callback succeeds. A blocker then owns the
project update lock, inserts a retained marker under a different environment and
completed state, and keeps native metadata active. A new WithLease call is
observed actually waiting for that project lock; after blocker commit it denies
without invoking its callback. Thus the marker is read after the wait/current
snapshot, not before it. Both Disable and an otherwise valid second ready
activation deny, leaving the original active deployment/generation unchanged.
The fixture also proves shorter caller deadlines remain effective during a
project lock wait, and nil callbacks fail before identity/token/DB processing.

Limits: worker certificate/token/host values and activation policy in these tests
are synthetic metadata authority fixtures. No real mTLS listener, broker effects,
qualified runtime, sandbox, artifact provider, shared API process, Development/
Staging or Production operation was exercised. The10s/3s additions belong to
projectTransaction; no new internal WithLease timeout beyond its existing caller
context/lease checks is claimed. This is local narrow fence-delta approval only;
full IMP/security/runtime acceptance remains separate. Later changes require
impact review.

Candidate SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/persistence/transactions.go` | `cbc1b0351c62f36da4067790b56670aed0d5489d06c84a6efe809fae6d6a8f3e` |
| `backend/internal/modules/functions/persistence/leases.go` | `ba046623e18fe88d79df582d6b2b0b4e2b8640665aa4aeeebca2654c70156eda` |
| `backend/internal/modules/functions/persistence/transactions_test.go` | `af893e2d0006db870c54612568332238247decb6e421325954f55a58c662ba41` |
| `backend/internal/modules/functions/persistence/fence_review_test.go` | `02e951d561efe86999372a2f5f07b8cf389a7ab4a55fff768782179af99f2dd6` |
