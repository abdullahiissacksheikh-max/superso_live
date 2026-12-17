# Native Functions migrations

`001` preserves the canonical31 entities and290 constraints/indexes. Later
migrations are implementation extensions, recorded separately in
`work/initiatives/SUPERSO-FUNCTIONS/SCHEMA_EXTENSIONS.json`. The native runner owns
each transaction. API startup applies registered migrations; never start against
an unverified database target.

`004` marks historical object accounting unknown. It does not infer a charge from
an object's size, state or kind. New native publication must use the object ledger;
operator reconciliation requires exact independently verified evidence.

`005` adds forward daily counters in the same transaction as native writes:

- Logical execution insertion adds one `execution_count`; retries of an existing
  execution add none.
- Each physical lease's duration, cold-start, CPU and allocated memory-time meter
  adds its quantity to that function's UTC daily total. Actual lease/job/resource,
  execution/attempt, worker and generation ancestry is required.
- A bounded per-lease marker prevents a second rollup even after a raw record is
  removed. Non-key lease locking remains compatible with concurrent FK checks.
- Raw meter identities and quantities cannot be updated after publication.
  Daily counters remain when function cleanup removes raw histories and retains
  the function tombstone. They are resource accounting, not customer charges.

No historical counters are backfilled. Existing leases retain a NULL rollup
marker and cannot silently settle through the new writer. Before upgrading a
previously enabled candidate with live leases, drain and settle them using its
verified old candidate, or prepare a separately reviewed reconciliation with
actual meter and aggregate evidence. Never turn NULL into an empty marker merely
to unblock work. Fresh leases use an explicit empty marker.

Daily totals do not prove arbitrary time-window precision, hourly quantiles,
broker-call accounting, billing, physical metering qualification or M57/M58
acceptance. Those readers/writers and historical coverage remain separate work.
Tests use owned disposable PostgreSQL clusters. No shared Development/Staging or
Production application is implied by a local migration or restore result.

## Held 011 and 012 proofs

ENG-047 preserves the original SQL through 011. The product registry still ends at 010. The disposable 012 extension depends on 011 and adds a separate signed HTTP proof and execution link to the existing delivery table. It preserves schedule-only validation and rejects retroactive adoption of committed deliveries. A deferred trigger checks current graph ancestry before commit. Terminal cleanup removes guarded deliveries while the settled reservation and terminal job are still available, before their deletion and execution erasure.

`CheckTriggerStage` and `CheckHTTPStage` require pinned registration and the matching installed ledger and guard graph. A rehearsal catalog alone cannot activate either. For disposable validation run the migrations and custody tests using the project Go wrapper. Registration, shared databases and production upgrades remain held. Before any later promotion, validate recovery, drain pending jobs and settle reservations. A rollback must retain proof columns and guarded rows for any outstanding work. Never downgrade by clearing proof data.
