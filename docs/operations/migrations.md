# Database migration lifecycle

Status: process specification; no migration was run. Owner: project owner. Last verified: 2026-12-04 (static reading).

1. Design: expand/contract preferred; state lock risk, table size, backfill plan.
2. Backward compatibility: old binary must run on the new schema, or say it cannot.
3. Development: apply on a disposable database, twice (startup idempotence).
4. Staging: representative synthetic data; preflight queries; measure duration.
5. Backup taken and **restore verified**.
6. Owner approval.
7. Controlled application. Note: the API applies pending migrations at startup, so deploying a binary is applying its migrations.
8. Post-migration integrity: ledger, row counts, constraints, sample reads.

Rules: never edit an applied migration; never load development data into production. No down migrations exist: prefer forward fix; restore loses writes made after the backup and needs reconciliation.

## Current source and historical evidence

Static review 2026-12-06: the [auth registry](../../backend/internal/modules/auth/migrations/migrations.go) registers later vNext migrations including 020 OAuth, 021 retained ledger, 022 login protection and 023 dispatch limits. The old `auth_014` Development/empty Staging finding is superseded by historical local readiness and AUTH records. Source registration does not prove what a database has applied; this mission executes no migration or database check. See [canonical AUTH status](../../AUTH_VNEXT_STATUS.md) for dated fixture and upgrade results.

For a separately authorized upgrade, run the read-only [identity](../../backend/internal/modules/auth/migrations/PREFLIGHT_identity_duplicates.sql) and [phone](../../backend/internal/modules/auth/migrations/PREFLIGHT_phone_identity.sql) preflights on a protected synthetic/sanitized copy; never silently merge identities. Record source/target migration IDs, constraints, stable IDs, preserved policy, lock time and recovery evidence. Never edit already-applied migrations. Rehearse restoring a pre-upgrade snapshot to a separate disposable target and applying forward migrations; preserve the original snapshot. Backward binary compatibility must be demonstrated before application rollback.

Database backups and encryption-key custody must be coordinated: restoring ciphertext without the correct historical key is not recovery. Owner-approved Production work remains separate; no credentials, host fingerprints or Production access are requested here.
