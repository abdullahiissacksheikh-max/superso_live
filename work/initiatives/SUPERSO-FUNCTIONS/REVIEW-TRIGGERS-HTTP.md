# Independent trigger HTTP wrapper review

Reviewer: artifact_runtime. Author: root. Updated: 2026-12-11T20:02:33.038358+00:00.
Candidate feature/superso-functions, base
ceae0d359e3d7c0721fc16dd54b6307204ed96dd, with exact working-tree hashes below.
Reviewer authored only control/triggers_http_review_test.go and this record.
No production code correction occurred. This review covers only M39–M47 HTTP
wrappers and RegisterOwner assembly. The reviewer authored the core triggers
package earlier and does not approve its own store/scheduler/admission behavior;
that separate review belongs to SDK/other reviewers.

No blocking scoped wrapper defect found. Independently reproduced:

- `go test -race -count=1 ./internal/modules/functions/control -run 'TestReviewTrigger|TestReviewSchedule|TestNativeTriggerHTTP|TestTriggerHTTP'`:
  PASS,19 cases (16 author cases plus3 reviewer cases).
- `go vet ./internal/modules/functions/control`: PASS.

The first reviewer fixture compile attempt used an import name colliding with an
existing control package symbol. Only the reviewer fixture import alias was
corrected before the passing run; this was not a production finding or pass.

Verified route mapping, exact schemas and boundaries:

- M39 create, M40 list, M41 get, M42 patch, M43 delete; M44 put schedule,
  M45 get schedule, M46 remove schedule, M47 list deliveries. All inherit native
  owner JWT/current account checks, project request accounting, no-store and
  encoded-body rejection through RegisterOwner. No H01 or private worker route
  was added by this adapter.
- Real native JWT/account lookup and disposable SQL verify no-token401, foreign
  existing owner404, denied browser origin403, missing idempotency key400,
  successful disabled metadata creation, original replay and changed-body409.
  Request JSON cannot install a qualifier: an extra qualified flag is rejected.
- input_template JSON null is intentionally valid JSONValue. It survives the
  response and persists as JSONB null, distinct from SQL NULL. Other optional
  event_type/resource_filter/http_secret_version_id nulls are rejected. Exact
  key whitelists reject case aliases, duplicates, unknown/missing fields and
  malformed JSON before reaching the store.
- List reads use bounded existing query parsing; unknown/duplicate queries and
  GET bodies are rejected. Non-list reads accept no query/body. Native data
  remains ancestry-scoped by the independently reviewed store.
- M44 requires the explicit expected_revision field even when zero. Actual SQL
  schedule creation and same-key replay preserve revision; a new key with stale
  zero returns409. Deletes accept neither a body nor an invented revision query;
  rejected deletes leave the schedule intact, and valid delete returns exact
  accepted:true Ack. Trigger tombstone retains owner-readable delivery history.
- RegisterOwner intentionally builds a metadata-only trigger store with no
  producer qualifier or transactional admission adapter. Enable attempts return
  real503 and leave enabled/revision unchanged. Nothing in owner request input
  installs runtime/producer qualification or produces a simulated success.

Limits: in-process native HTTP and self-owned disposable PostgreSQL only. Some
schema-only reviewer fixtures inject trusted locals and a disconnected store;
those fixtures prove early request rejection, not authentication. Native identity
claims are supported by the separate real JWT+SQL fixture. No live browser,
Development/Staging API, actual trigger producer, cron polling worker, external
provider, tenant source/runtime, signed HTTP ingress, private sandbox or public
release was exercised. This is scoped local wrapper approval only, not IMP16,
full core-trigger approval or T-PLATFORM-FULL acceptance. Later source changes
require impact review.

Candidate SHA256:

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/control/triggers_http.go` | `28a1a88f35590abb9974b7eb1324a09bc506af777ebc26e0dcfc968bfa4a8720` |
| `backend/internal/modules/functions/control/triggers_http_test.go` | `732770b87fa20731c798b332cfc2bf7a29b4f563af31a7c703a5f309d4083ef8` |
| `backend/internal/modules/functions/control/triggers_http_review_test.go` | `ee778a8dee2aa5a92c6f549eb65f7c92724ad8fa4cb9bd666875efcb8ae78a22` |
| `backend/internal/modules/functions/control/http.go` | `dcc9314517204d9701ef34e7e092091ed9a41eecf97cd8856fd9073b7ff946bf` |
| `backend/internal/modules/functions/control/management_http.go` | `391e28900a4d3b81c3a5b76f7a6e45e0c12ff1c32aaf3e28ffe3e8727ab456a9` |
