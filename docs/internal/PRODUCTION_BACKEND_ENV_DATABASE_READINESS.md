# Production backend environment and database readiness

**PASS for the repository configuration and staged target. BLOCKED for authenticated production verification and cutover.** No production database or VPS configuration was changed. The local development connection was inspected without printing its credentials or connecting to Neon.

| Scope | Status | Evidence |
|---|---|---|
| Development environment | PASS | `backend/.env` is Git ignored and set to development. It contains one Neon pooler database reference; no other assignment referenced Neon. It was left unchanged. `frontend/.env` and `frontend/.env.production` contain no database connection or Neon setting. |
| Production environment | PASS, staged | `deploy/production/api.env.example` and `deploy/production/superso-api.service` were inspected. The unit's sole environment file is `/home/deploy/.config/superso/api.env`; the staged file has one matching PostgreSQL URL and zero Neon references. Directory/file are deploy-owned and mode 0700/0600. |
| Target and loopback | PASS, reachability only | Strict-host-key SSH on 2026-11-06 at 10:41:47 EAT showed PostgreSQL `18/main` online and `pg_isready -h 127.0.0.1 -p 5432` accepting. The installed server, dump and restore executables all report 18.6. `ss` showed 5432 listening on IPv4 and IPv6 loopback only. The independent public TCP probe to 5432 timed out (exit 1). Running server version has not been authenticated with SQL. |
| Production credentials and process | BLOCKED | The staged URL retains the intentional password placeholder. Existing signing and encryption values are absent. `systemctl show superso-api` returned `LoadState=not-found`, `ActiveState=inactive` and empty `FragmentPath`. There is no running production API to validate. |
| Target identity, grants and catalog | BLOCKED | The intended database is `superso_production`, role `superso_live`, host `127.0.0.1`, port `5432`, `sslmode=disable`. The database's existence/ownership, effective application privileges, schema, extensions and migration history cannot be authenticated with the placeholder. Noninteractive sudo also requires a password. No production queries or application starts were attempted. |
| Startup protections and readiness | PASS locally | An injected production environment skips dotenv. Production validation rejects missing/placeholder passwords, remote or mismatched database targets and additional URL options. Startup connection errors are redacted. `/health` reports process health; `/ready` checks database connectivity and can return HTTP 503. |
| Registered migrations and restore | PASS on synthetic data | Current Go executable applied the exact 65 names to an isolated database; restart skipped all 65. A separate synthetic dump and atomic restore matched schema, 89 table counts, sequence state, migration history and project ownership. |
| Neon source/target data comparison | NOT TESTED | Source credentials were not used. No real backup, restore, source write freeze, data comparison or cutover was performed. |

The staged and template files keep `YOUR_PASSWORD` as a placeholder. The operator must replace it privately with the VPS role password, percent-encoding URI-reserved characters in the password component, and provide the existing signing/encryption key material. Keep the production environment file private and separate from development. No production Neon setting was present to remove in this pass.

## Migration inventory and integrity

Inspected all 59 on-disk migration SQL files: 58 under module migration directories and the historical `backend/migrations/001_create_admins_table.sql`. The runner embeds 57 of those files and registers eight inline Stripe statements. The historical top-level copy is not used by the Go runner. Notification SQL 010 is intentionally unregistered because notification SQL 011 replaces it; the gap is not a missing migration.

| Module | Registered versions |
|---|---|
| Admin | 001–004 |
| AI | 001 |
| API key | 001–002 |
| Auth | 001–014 |
| Database | 001–004 |
| External auth | 004 |
| Media | 001–014 |
| Notification | 001–009, 011–012 |
| Payment | 001–002 |
| Project | 001 |
| Realtime | 001, 003 |
| Storage | 001 |
| Stripe | 001–008, inline |

`backend/cmd/api/main.go` orders the migrations, with external auth 004 between auth 004 and 005 to create the table that auth 005 alters. `backend/internal/migrations/runner.go` uses a unique migration name in `schema_migrations` and commits each migration's SQL and history row in one transaction. The runner does not store or verify checksums. The log message “migration already applied — skipping” is expected, and does not prove schema integrity by itself. Do not replay SQL or insert history records to resolve a mismatch: some existing media migrations explicitly remove obsolete objects, and the target's actual catalog and history must first be compared.

The new local fixture ran on PostgreSQL 16.13 with the real built Go binary as a disposable non-superuser database owner. Catalog counts were 89 public tables, 328 indexes, 356 constraints and one sequence. All inspected tables/indexes/sequences were owned by the fixture app role. Installed extensions were `uuid-ossp` 1.1, `pgcrypto` 1.3 and default `plpgsql` 1.0. The sorted history matched the registered source names exactly. The second startup returned HTTP 200 from both `/health` and `/ready` again and logged 65 skips. These fixture counts are a comparison baseline for the current code, not an inventory of production.

## Commands and evidence

- **PASS** `go test -count=1 -v ./internal/config ./cmd/api -run 'Production|Readiness'`: both selected tests passed, including all 10 production URL rejection subtests.
- **PASS** `go vet ./internal/config ./internal/database ./internal/migrations ./cmd/api`: exited 0 with no diagnostics.
- **PASS** `bash /tmp/superso-readiness-inventory-current.sh`: built Go, applied and verified all 65 names, checked catalogs, verified both health endpoints and confirmed all skips on a second startup. Cluster/data were created on a private Unix socket and removed on exit.
- **PASS** `bash deploy/production/rehearse-restore.sh`: schema, all 89 table counts, sequences, migration history and project ownership matched. Disposable dump SHA-256 was `daecc91f0a77aa5a94467da8f588a6fa7613a2e131d04eb71b8ba15816277d0e`. This is a synthetic dump digest, not a production data checksum.
- **PASS** Strict-host-key SSH read-only checks: `pg_lsclusters`, `pg_isready`, `ss`, executable versions, service state and redacted environment validation. No VPS writes.
- **Independent evidence** The previous independent targeted tests covered URL validation, encoded passwords and redacted readiness responses. See [Superso Live login and database report](SUPERSO_LIVE_LOGIN_AND_DATABASE_REPORT.md). The prior VPS PostgreSQL 18.6 synthetic rehearsal is documented in [database migration evidence](DATABASE_MIGRATION_REPORT.md). Neither is a review of authenticated production data.

## Remaining production gates

1. Privately provision the target credential and existing key material. Use an authorized read-only connection to verify `current_database()`, `current_user`, the running server version, schema ownership and effective grants. Compare extensions, relations, indexes, constraints, sequences and migration names against the release and source catalogs. Missing production migrations are undetermined until this comparison.
2. Privately rotate and provision the source credential and confirm the encrypted off-VPS backup destination. Keep Neon authoritative until an approved migration is complete.
3. After approval, take and verify the real backup, rehearse the restore with PostgreSQL 18, then freeze writers for the final backup/restore. Compare source and target schema and private row/sequence manifests before any cutover. The [migration report](DATABASE_MIGRATION_REPORT.md) records the restore, data manifest and approval gates.
4. After separate cutover approval, install/start the production API using the injected environment. Confirm application-role connectivity, startup migrations and `/ready` against the restored production database. No active connection was switched in this task.
