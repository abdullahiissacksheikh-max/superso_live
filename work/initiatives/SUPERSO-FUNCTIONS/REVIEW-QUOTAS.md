# Independent quota review

Reviewer: artifact_runtime; author: root. Updated: 2026-12-11T19:12:59.744743+00:00.
Candidate feature/superso-functions, base ceae0d359e3d7c0721fc16dd54b6307204ed96dd,
with exact corrected working-tree hashes below. Reviewer authored only this
report and control/quotas_review_test.go. Root corrected production source;
the reviewer did not modify author code.

Scope: root quota service/transport/limits and RegisterOwner quota registration.
The root one-helper buildplane.quota change was inspected ONLY for replacing
identical initial literals with shared limits constants. This review does not
approve the reviewer's earlier buildplane implementation, accounting, deletion,
trigger or supervisor work.

Scoped local review passed after two independently reproduced corrections:

- Q01: normal M56 PUT omitted functions_audit.resource_id, although canonical
  Audit/M59 requires a UUID. TestReviewQuotaAuditHasCanonicalProjectResource
  reproduced failure. Root now records project ID as the policy resource.
- Q02: quota reduction counted queued/retry_wait builds while existing admission
  counted queued/leased/running/retry_wait against the same project limit.
  TestReviewQuotaReductionCountsAllLivePendingBuilds seeds one leased and one
  queued build/job (one live builder), then requires reduction100→1 to fail409.
  It reproduced incorrect acceptance before root aligned the live-state count.
  These are SQL fixture states, not proof of a running qualified worker.

Original failed runs remain historical failures. After root's corrections the
same reviewer SQL tests pass unchanged in their assertions. The initial reviewer
fixture was refined from two simultaneous live builds to one live plus one
queued build, respecting the approved one-live-builder/project rule.

Independently reproduced verification on the corrected candidate:

- `go test -race -count=1 ./internal/modules/functions/control -run TestReviewQuota`:
  PASS, four reviewer cases.
- `go test -race -count=1 ./internal/modules/functions/control ./internal/modules/functions/buildplane`:
  PASS,64 cases across2 packages (includes reviewer cases; do not double count).
- `go vet ./internal/modules/functions/control ./internal/modules/functions/buildplane`:
  PASS. Buildplane execution here is regression evidence for the shared-default
  helper change, not independent approval of the reviewer's original module.

Strict transport tests reject GET query/body, PUT query, duplicate/alias/null
JSON fields and foreign browser origin, and demonstrate rejected requests do not
reach the service. The exact four-field body is accepted. Real native JWT/account
middleware plus SQL RegisterOwner routing verifies static quota path precedence,
no-store headers, missing token401, foreign owner404, denied origin403, current
inactive owner403 and valid owner GET/PUT200. A default GET creates no quota-domain
row. Existing private owner-rate accounting is permitted and separate. The
reviewer's initial inactive-owner expected401 was corrected after inspecting
native middleware's documented ACCOUNT_DISABLED403; that was a fixture
expectation error, not a production defect.

Source and author SQL tests verify revision-CAS racing writers,24h replay of the
original outcome and conflicting payload rejection, atomic audit/replay/policy,
owner/current environment and retained project-delete fencing, diagnostic GET
through the fence, budget-preserving environment retagging, and refusal to lower
below running/queued/storage-plus-reserved or live pending build allocations.
Effective GET defaults use shared constants and do not materialize a resource or
invent zero usage when object/job/reservation rows exist without quota counters.
The fixed ceilings4 concurrency/100 queue/1GiB storage and1MiB minimum match the
canonical QuotaPut contract. Shared defaults retain revision1/concurrency2/queue100/
1GiB storage. Policy limits do not attest actual worker capacity.

Limits: local source/SQL/native in-process HTTP only. No shared API process,
credentials, remote action, actual sandbox/runtime/provider, Development/Staging,
external SDK application, public package or Production verification occurred.
No full IMP task is marked done. Later source changes require impact review.

Corrected candidate SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/control/quotas.go` | `fa525dad12ceecf9d5d5a17fba8ab194ccbcc91c5ee276c1bac5db8fa0f9297c` |
| `backend/internal/modules/functions/control/quotas_http.go` | `7afd1c48196059fddaf50f10976c04d144bc07ae5043113069b4ab9d971393ff` |
| `backend/internal/modules/functions/control/quotas_test.go` | `145ef938261f6bc2f3a43cc03d79f6bd6b379dd4201be32c48df92c533448998` |
| `backend/internal/modules/functions/limits/project.go` | `0a6778e43d190dcfda2dc4d21fedc92cfd7c02273a18aae9e07bfca61f19a340` |
| `backend/internal/modules/functions/control/http.go` | `799f69e7417fed0ded1deca1fae973803f69d71c77ce62fbd21a5617116dfd82` |
| `backend/internal/modules/functions/control/quotas_review_test.go` | `5c2f0d865eb8a89c33c2d44a11eeb15c7d6cc94a8476b263651491132ea56985` |
| `backend/internal/modules/functions/buildplane/store.go` | `e97065d2f3ee7e1d2ef8fb88ab353d95c86b91d9b705b69bfe0e41859788a836` |
