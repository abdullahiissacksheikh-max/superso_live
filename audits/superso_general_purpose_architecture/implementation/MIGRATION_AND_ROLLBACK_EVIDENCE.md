# Migration and rollback evidence

Every Production release followed the established operator method: read-only gates → full `pg_dump` backup → isolated restore test (all tables, row counts compared) → binary activation with automatic rollback on failed health/readiness → smoke checks. Details and logs: [VPS_DEPLOYMENT_REPORT](VPS_DEPLOYMENT_REPORT.md).

## Migrations applied in Production

| Release | Migration | Type | Applied | Pre-check |
|---|---|---|---|---|
| `1e8d068` | `payment_003_security` | additive columns, unique partial index, callback_hosts | 2026-12-08 08:51 UTC | PostgreSQL 18.6; `payment_transactions` 0 rows (no lock risk) |
| `1e8d068` | `stripe_009_security` | additive `user_id` columns | 08:51 | — |
| `1e8d068` | `stripe_010_webhook_order` | additive `last_event_created` | 08:51 | split out of 009 after review so a database that ran 009 still gets it |
| `20b7625` | `apikey_003_trusted_server` | additive boolean (default false; no key converted) | 13:38 | 0 `users:admin` keys, 3 keys |
| `20b7625` | `authz_001_policies` | new tables + report-only rows for existing projects | 13:38 | 2 projects → 6 report-only rows |

All migrations ran inside the SERIALIZABLE runner (no `CONCURRENTLY`), are idempotent, and were first applied on the separate Staging database. Staging applied the same set before each release.

## Backups and restore tests (Production)

| Release | Backup directory (`/home/deploy/backups/`) | Restore test |
|---|---|---|
| `2438cdd` | `superso-pre-2438cdd-20261208T042812Z` | 103/103 tables, 0 differences |
| `f8c71de` | `superso-pre-f8c71de-20261208T081408Z` | 103/103, 0 |
| `1e8d068` | `superso-pre-1e8d068-20261208T085125Z` | 103/103, 0 |
| `790d099` | `superso-pre-790d099-20261208T131432Z` | 103/103, 0 |
| `20b7625` | `superso-pre-20b7625-20261208T133758Z` | 103/103, 0 |
| `a62c4f7` | `superso-pre-a62c4f7-20261208T135449Z` | 105/105, 0 |

## Rollback

| Layer | Method | Compatibility |
|---|---|---|
| Backend | `sudo mv /opt/superso/current/api.prev-<PREV> /opt/superso/current/api && sudo systemctl restart superso-api.service` (previous binary kept at each step) | every migration is additive; older binaries ignore the new columns/tables; new rule forms evaluate as deny in older binaries (fail closed) |
| Dashboard | `cd /home/deploy/apps/superso_live/frontend && sudo -u deploy mv dist dist-failed-<REL> && sudo -u deploy mv dist-before-<REL> dist` | static files only |
| Database | restore from the release backup (only for data corruption; not needed for any release) | — |
| SDKs | npm/pub.dev versions cannot be unpublished; a defect is fixed by the next patch | — |

No rollback was needed for any release. Automatic rollback was never triggered (every activation became healthy within 3 s).

## b101644 (2026-12-08)

Migration `authz_002_would_deny`: `CREATE TABLE IF NOT EXISTS project_policy_would_deny (project_id, policy, day, count)`; additive; applied once on Production, healthy. Pre-release backup `superso-pre-b101644-20261208T194207Z` (restore test 105/105, 0 differences). Rollback procedure and the ARCH-14 session consequence are in the [VPS report](VPS_DEPLOYMENT_REPORT.md).
