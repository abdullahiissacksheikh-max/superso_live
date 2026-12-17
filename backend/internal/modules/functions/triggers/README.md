# Trigger and scheduling implementation checkpoint

Task TRIGGERS-M39-M47: pending registered2026-12-11 → inprogress.
Author: artifact_runtime. Ownership: triggers/** only. Canonical M36–M38 remain
execution logs/cancel/retry; no duplicate routes. Dependencies: native owner auth,
project/tenant fencing, cursor.Signer, qualified producer/secret policy and actual
transactional execution admission. H01 is separately gated; no public route is
implemented here. Acceptance requires private SQL races/ancestry/replay/CAS,
cron/time/dedup/overlap tests and independently reviewed fail-closed hooks.
Root owns actual HTTP/main/producer integration. No task completion is claimed.

Review candidate (local service foundations only)

- M39/M40/M41 create/list/get triggers; M42 revision-CAS update; M43 tombstone;
  M44/M45/M46 set/read/remove schedules; M47 delivery history. Mutations commit
  owner/current-environment/function ancestry, durable project-deletion fencing,
  replay and sanitized before/after audit together. Input templates are hashed
  in audit, never interpreted as host code. Trigger lists omit tombstones;
  delivery history remains owner-readable for tombstoned triggers.
- Triggers default disabled. Enabling event/schedule triggers requires a current
  enabled function and injected qualified producer/admission policy. Schedule
  enablement also requires a validated schedule. Signed HTTP trigger metadata
  may be stored disabled, but enabling it always fails unavailable: actual H01
  signature/timestamp/replay/rotation/ingress implementation remains absent.
  Secret-version references are project/environment-bound and must be current,
  nonrevoked and unpurged. No secret bytes are read or projected.
- Cursor pagination uses existing cursor.Signer and binds operation purpose,
  owner, project, function, trigger, filters, sort and logical creation snapshot.
  Public projections omit private payload hashes, snapshots and object locators.
- Numeric five-field cron supports lists/ranges/steps, DOM/DOW standard OR rules,
  UTC and IANA zones. Physical UTC-minute iteration distinguishes fall-back
  instants and skips spring-forward nonexistent minutes. Searches are bounded to
  five years with cancellation checks; macros, seconds fields, host Local zone
  and unrecognized syntax are rejected. No new dependency was added.
- TickSchedule locks project→function→trigger→schedule; delivery insertion,
  transactional native admission hook and occurrence cursor advance are atomic.
  Occurrence identity binds trigger and scheduled UTC instant, without revision
  churn creating duplicate effects. Misfires coalesce to one latest occurrence
  within5min; a bounded representative skipped record records an older missed
  range. Overlap skip inspects that schedule's live admitted executions; queue
  requires the native admission hook's full quota checks. Admission failure
  rolls the occurrence and cursor back together rather than fake acceptance.
- Existing orchestration.AppendOutbox/DispatchOutbox remain the producer/domain
  transaction and immutable delivery ingestion services. ConsumeDelivery does
  not replace them: it rechecks owner/current project/function fence, trigger
  revision, exact event payload hash, maximum depth3 and recursive origin, age,
  and qualified current admission. Delivery policy expires at24h or5 attempts.
  A SQL savepoint rolls back partial admission writes before bounded1/2/4/8-second
  transient admission retries. Unknown/auth/validation errors dead-letter rather
  than automatically retry. Next-attempt time is honored. Dead-letter metadata
  retains no raw provider payload/error. Successful admission is accepted only
  when its returned execution has matching native SQL job and reservation rows.

Actual integration gaps remain software, not merely missing hardware:

The native execution service currently owns its transaction and has no qualified
trigger-identity transactional adapter. The schedule-only NativeAdmission,
execution.TriggerStore and custody.TriggerInputs now implement that native
same-transaction graph and encrypted literal input path; see
[NATIVE_ADMISSION_DESIGN](NATIVE_ADMISSION_DESIGN.md) and the scoped independent
review in work/initiatives/SUPERSO-FUNCTIONS/REVIEW-NATIVE-TRIGGER-ADMISSION.md.
Actual producer/host/key/physical custody qualification, private scheduler
operations, event rendering and H01 integration remain open; no operational
provider or route is enabled by that local software review.
Producer normalization/outbox hooks for all actual Superso domains, resource
filter matching, input-template resolution, tenant signing-secret policy,
registry/current grant qualification and private scheduler polling/operations
must be implemented and independently qualified before enabling triggers. The
existing orchestration dispatcher rejects nonempty resource filters. No durable
Realtime substitute, raw SQL/admin privilege, provider call or guest execution is
introduced. No live signed-HTTP ingress or producer is declared operational.

Author verification:9 disposable-PostgreSQL/pure-cron race cases and go vet pass.
Coverage includes replay/CAS/tenant/deletion fences, disabled default, missing
qualification, shared native rows from explicitly SIMULATED admission hooks,
six concurrent schedule ticks producing one execution, misfire coalescing,
overlap skip, failed admission rollback, existing outbox ingestion/dedup,
disable suppression/tombstone history, pagination scope, audit redaction,
recursive-origin denial, delivery-age dead-letter, five transient failures with
partial SQL rollback and durable retry counters, leap days and both DST edges.
Fixture hooks do not perform native quota/auth/runtime/artifact qualification,
source execution or provider actions; inserted graph/artifact data is synthetic.
No Development/Staging, worker polling, H01, actual producer, full trigger
lifecycle, T-PLATFORM-FULL or IMP16 acceptance is claimed. Independent review is
pending; task remains approval, not passed/done.

```sh
go test -race -count=1 ./internal/modules/functions/triggers
go vet ./internal/modules/functions/triggers
```
