# Data architecture

Status: current implementation, including uncommitted work.

Owner: project owner. Last verified: 2026-12-04 (static reading, base `c167bce` + working tree). Source of truth: embedded SQL migrations, applied at startup by the [runner](../../backend/internal/migrations/runner.go) and recorded in `schema_migrations`. Order is assembled in [main.go](../../backend/cmd/api/main.go) (External Auth is interposed between Auth 004 and 005).

- PostgreSQL is the system of record; table families are listed per [service](../services/README.md).
- Tenant key: project ID from authenticated context, never from untrusted input.
- Runner: one transaction per migration, no down migrations. Earlier migrations stay applied if a later one fails.
- Historical discrepancy: OAuth 020 was originally unregistered. Current static registry includes it; see the canonical AUTH status and migration registry for later additions. Registration is not evidence of application to any environment.
- Lifecycle rules: [migrations](../operations/migrations.md).
