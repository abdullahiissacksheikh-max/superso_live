# Native log read service candidate

Author sdk; status approval, independent review pending. Scope M16 build,
M36 execution and M61 deployment/readiness read services plus additive migration
007 only. There is no HTTP registration, W03 writer, public SDK addition, default
custody implementation or runtime execution in this package.

The approved wire clarification preserves LogPage exactly. One item represents
one verified stored UTF-8 chunk, including its exact message/newlines; no invented
JSONL parsing or line splitting. Timestamp is PostgreSQL ingestion time, source
is `worker` (physical-lease provenance), severity is `unspecified` because W03's
content string has no severity/console-channel authority. It never guesses info,
stderr, guest event time or provider provenance from untrusted message content.
Only appropriately redacted chunks may be published by the future writer;
this reader does not retrieve tenant secrets or pretend to qualify redaction.

Raw sequence is scoped to physical lease and can restart at zero. Private signed
cursor order is job(created_at,id), then lease(generation,id), then chunk(sequence,
id). No dense row_number, packed integer, global renumbering or extra public field
is introduced. Bare after_sequence is permitted only for zero/one physical lease;
multiple leases require cursor traversal and return invalid request for ambiguous
bare filters. The initial filter pins its job/lease. All continuations repeat the
exact same filter (including absent versus zero); changing/adding/removing it is
invalid. Later ordered leases include sequence0 regardless of the older anchor's
filter. Retention of an anchor's metadata row is unnecessary for keyset progress;
job/lease provenance must remain valid. Never deduplicate by public sequence.

More pages retain a fixed logical database-time snapshot. An exhausted open
collection returns a signed poll bookmark at its last position, or an explicit
empty bookmark with no invented row. The next poll refreshes its snapshot while
retaining scope/filter/position. A collection closed after a prior fixed snapshot
cannot report complete while newer eligible chunks remain; it returns a poll
boundary. This is logical keyset pagination, not a retained MVCC transaction or
exactly-once delivery promise. Producer writes must be monotonic and cannot append
behind closed leases/older overlapping jobs. Ambiguous physical timelines, late
out-of-order ingestion or invalid live current pointers fail unavailable.

Complete means collection closed AND page exhausted, not lossless delivery.
Closure requires terminal parent and jobs plus explicit terminal physical lease
closure. Truncated ORs known parent/log/lease incomplete flags. Migration007 adds
nullable logs_closed_at/logs_incomplete as a paired finite observation. Historical
NULLs remain unknown: terminal physical history missing closure returns unavailable
rather than inventing pending/truncated/success. Pristine terminal resources with
no jobs/leases/chunks are actually empty and can complete without a reader.
No age-based guess claims retention occurred. Future retention must preserve
known omission flags before removing chunk indices/custody.

Native current owner/project/environment are checked under the project lock,
then native quota is locked BEFORE function/resource/job/lease/object rows. This
order matches shared-project native ledger writers. A missing quota row returns
unavailable even for an empty stream; this reader never inserts a quota/default.
Function/resource ancestry is checked before history. Archived/deleting owner history remains readable until native purge;
deleted/mismatched resources deny. Raw indexed rows are selected by either declared parent OR owning physical
lease, then both references are checked rather than hidden by a parent filter: job/resource/pool, physical execution attempt/worker,
lease generation/current live pointer, object tenant/kind/state/digest/known
charge and bounded size must agree. All current metadata is validated even if a
filter skips a row. Unknown legacy charges and missing objects are unavailable.
Selected objects are inspected again through native accounting under quota-before-
object order, then mandatory Reader.Read receives the same tx and verified scope.
That adapter must verify current revocation/encrypted custody and MUST NOT
reacquire caller-held project/quota/object locks through another SQL connection.
Missing reader on any real indexed chunks, failed fetch, invalid UTF-8, size mismatch
or digest mismatch never becomes an empty successful page. No plaintext filesystem
fallback or engineering credentials are provided.

Operation budget10seconds; lock/statement budget3seconds; page limit1..100,
default20; cursor<=2048bytes; chunk<=64KiB, retained stream<=1MiB/lease. A bounded
10000-row metadata safety guard for jobs, leases and indices fails unavailable
rather than truncating history. Sequence values must be nonnegative exact JSON
safe integers; the actual qualified writer must coalesce bounded chunks and keep
its monotonic counters within that range. These are defensive reader constraints,
not a measured production throughput or retention promise. Physical log lifetime
limits (1MiB/stream,16KiB/s), redaction, empty-frame abuse prevention, worker
mTLS/lease authorization and closure signing/finalization remain writer gates.

Actual native HTTP/main integration, qualified same-transaction custody reader,
private W03 writer, workerengine closure persistence, unknown-history reconciliation,
retention scheduler and real storage/host/load/Development/Staging acceptance are
unimplemented/unverified. A reader mock in tests is explicitly trusted synthetic
custody only; actual SQL and ledger run, but no source, worker or provider executes.
The API must not be enabled by substituting a mock/default reader or closure.

Author local evidence:20 disposable PostgreSQL test/subtest cases passed with
race detector, including all three parent kinds, empty watch→new data→closed,
fixed snapshot→poll extension before complete, retry sequence reset and strict
anchored filter, anchor retention deletion, ordered new jobs, invalid physical
ancestry/current owner/purpose/MAC, typed-nil/failing/corrupt custody, invalid UTF8,
unknown charge, unknown terminal closure, finite/paired schema checks, actual
pre007 terminal-row upgrade without backfill, and chunk/stream byte caps. No HTTP,
provider or real execution qualification is inferred. A combined migration test
initially failed in the root-owned pre005 fixture's last-migration assumption after
006 registration; root corrected that separate test. Its failure is retained in
logs-author-final.jsonl, not labeled passed. Final combined rerun is separate.

Final frozen author rerun: go test -race -count=1 logs+migrations passed46cases
(logs20,migrations26),0fail/0skip; targeted vet both packages passed. Evidence
.run/functions/logs-migrations-author-freeze.jsonl. Native migration registry
still awaits root wiring; fixture executes exact007 SQL explicitly when absent.
Independent review required; this author has not approved implementation.

Independent review returned LR01/LR02 to implementation. Corrected ordering is
project→quota→function/resource→job/lease/chunk/object; a nonlocking ancestry
preflight preserves missing-resource404 without taking resource locks before
quota. A real missing quota returns unavailable even on empty history and is
never initialized. Index selection includes declared parent OR physical lease
ownership, then validates both, so FK-legal parent relabeling cannot hide a row.
Frozen reviewer tests are unchanged. Added author regressions cover all three
mismatched parent kinds and missing-quota/no-default behavior. Final corrected
race run logs+migrations passed53cases (logs27 including2independent reviewer
fixtures,migrations26),0fail/0skip, targeted vet both passed. Evidence
.run/functions/logs-review-corrections-final.jsonl. Author corrections are
resubmitted for independent re-review; no selfapproval or full log acceptance.

LR03 independent review found that terminal jobs with positive consumption but no
physical rows were incorrectly treated as pristine. Correction reads job
assignment/counter metadata. No-lease history is pristine only at generation0,
attempt_count0, all worker/lease/expiry/attempt pointers NULL and no live phase.
Physical counts must equal consumed attempts; generation cannot regress below
physical history, but terminal fencing may advance it above the last lease.
Execution parent attempt_count must match its total physical history, including
positive-consumption/no-job denial. Present pointers must stay within owning
history. No zero usage or synthetic closed lease is fabricated. Author fixture
now increments counters just as native Claim does; reviewer code is unchanged.
Positive terminal-fence and pristine cancellation tests preserve legitimate
historical reads. Final LR03 correction run passed63cases (logs37 including3
independent reviewer cases,migrations26),0fail/0skip and vet both packages. Log
.run/functions/logs-lr03-author-final.jsonl. Status approval again; independent
re-review pending, not self-approved.
