# Exact forward Functions analytics

Status: implementation candidate; independent review pending. Author:
build_recovery. M57/M58 keep the approved Usage/Metrics JSON contracts. Root must
separately register008 and static HTTP routes after review and lifecycle guards.
No shared database, Production, provider, guest or tenant code is contacted/run.

Only `from`, `to`, `function_id` are accepted. Environment comes from the current
active owner project. Timestamps accept RFC3339 offsets and return normalized UTC
with their original nanosecond precision. Missing `to` uses database wall time;
missing `from` uses `to−24h`. Require `from<to<=DBnow`, span<=31days. Every query is
exactly `[from,to)`, never rounded to whole days/hours. Since stored timestamps
lie on PostgreSQL's microsecond grid, BOTH SQL bounds are rounded UP to that
grid, preserving exact nanosecond half-open comparisons. UTC hourly output has
at most745buckets, including partial first/last hours.

M57 semantics approved for this implementation:

- execution_count counts committed logical admissions at execution.created_at.
- cpu_ms and memory_mib_ms sum original trusted physical meters at their actual
  occurred_at across build, readiness and execution pools. No wall-clock
  prorating is invented. Memory is configured allocatedMiB×actualduration_ms.
- storage_bytes counts NEW logical object charges at storage_charged_at. It is
  neither the current occupancy gauge (M55), net storage, byte-days nor a refund
  after erasure. Exact charged dedup does not count twice. Attribution resolves
  actual reservation/references at end of the charging transaction, including
  the source upload's charge-before-reference order. Missing/ambiguous function
  attribution remains NULL: project totals are known, but any overlapping
  function-filtered Usage response is unavailable.
- broker_calls counts each distinct durably initiated service_operations row
  once at created_at, regardless of known outcome. Denied-before-ledger calls
  and HTTP/idempotent retries are excluded. This is not provider billing proof.

M58 success/failed/timed_out count logical execution terminal transitions at
terminal_at with exactly those states; canceled/dead_letter are not folded into
failed. Queue samples count ONE first execution lease only (attempt.number1),
using floor((leased_at−execution.created_at) in ms), identified by executionUUID.
Retries never include previous running time as queue. Duration samples are
physical execution duration_ms meters at their actual occurred_at, all attempts;
build/readiness durations are excluded. P95 uses exact integer nearest-rank
percentile_disc(.95). Null means genuinely no observations, never unknown data.

008 is an additive implementation extension: TWO new entities, not a rewrite
of the canonical31 entities/290 constraints. Fixed typed event kinds have
separate timestamp/quantity/outcome/pool/source UUID columns; no event metadata
is encoded in meter strings, JSON or unbounded arrays. Unique(kind,sourceUUID)
prevents replay increments; conflicting identities/values fail. Native producer
ancestry and finite/nonfuture event clocks are checked. Immutable observers
preserve observations after raw records/executions/leases are deleted.

Forward coverage begins at explicit clock_timestamp AFTER watched-table locks,
observer installation and strict legacy event-clock preflight. Runner.applied_at
uses transaction-start NOW() and cannot prove this boundary. Preexisting future
or nonfinite EVENT/admission/terminal/meter/leased/charged/broker timestamps abort
the entire upgrade; legitimate future deadlines/schedules are not event clocks.
The install clock must be strictly greater than every legacy finite event time.
No row is repaired/backfilled and coverage is never moved artificially forward.
Missing original meter/typed-sample history on a later physical finish creates
physical_unknown, causing unavailable responses rather than fake zero/P95.

Exact typed observations have32day retention, covering a31day query span despite
30day raw detail expiry. Existing daily13month rollups remain untouched and are
not falsely used for partial-day/hourly exactness. Earlier/expired coverage
returns ErrUnavailable/503. Internal explicit Prune advances the durable floor
BEFORE deleting a bounded batch (1..10000), atomically. Reads never prune. A
background maintenance owner/assembly remains a separate integration gate.

Reads take a repeatable-read snapshot with native current owner/project/fence
checks, optional same-scope function (including retained tombstones), indexed
time/function ranges, five-second context/three-second SQL limits and1MiB sort
work_mem. Timeout/overflow/unknown history fails closed. There is no application
cache; HTTP returns Cache-Control:no-store. No global coverage operation is
inserted into projects and no false relabel resource is created.

Migration/recovery runbook:008 is deliberately NOT in migrations.All until root
review/integration. Apply only through authorized owned disposable fixtures now.
Watched-table NOWAIT locks require quiescent writers; contention fails atomically
and needs a separately controlled retry after writers drain. A legacy-clock
failure is an operator verification blocker, not permission to alter timestamps,
retrieve credentials, run a shared migration or manufacture historical coverage.
Owned pg_dump/restore tests prove a quiescent snapshot retains exact samples,
coverage and observers; they do not prove Production RPO, missing-WAL recovery
or acceptance of unverified restore history.

Tests use real owned disposable PostgreSQL and trusted synthetic native producer
rows. Host/runtime meter provenance remains a separate qualification gate. The
earlier unknown terminal restriction ("This content can't be shown") remains
UNRESOLVED; no rejected action or hidden content is reproduced/reconstructed.
