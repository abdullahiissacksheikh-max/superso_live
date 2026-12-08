# 17 — Migration and rollback plan

All migrations run automatically when the API starts (`docs/operations/migrations.md`); every Production deploy follows the [Master Runbook](../../docs/operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md): gates → backup → isolated restore test → binary swap with automatic rollback → health/ready → smoke. Migrations are additive and idempotent; the previous binary must run on the new schema (rollback = swap binary back).

| Workstream | Migration (new, additive) | Previous binary compatible? | Rollback |
|---|---|---|---|
| A0 | none | yes | swap binary (re-opens F01 — only on a severe outage) |
| A compat alias | none | yes | swap binary |
| B1 payments ownership | `user_id UUID NULL` on `payment_transactions` and the four Stripe tables; `payment_transactions.parent_transaction_id`, `idempotency_key TEXT NULL` | yes (ignores new columns) | swap binary; columns stay |
| B2 idempotency | `CREATE UNIQUE INDEX … (project_id, idempotency_key) WHERE idempotency_key IS NOT NULL` — plain, inside the runner's SERIALIZABLE transaction (`internal/migrations/runner.go:108`; `CONCURRENTLY` is impossible there). A failing migration stops startup (`cmd/api/main.go:141-144`), so Staging migration on a Production-like copy is a hard gate (no data pre-check needed: new column) | yes: the old binary never writes `idempotency_key`, so it cannot hit the index (this is why the key is a new column rather than a unique `reference_id` index, which would make old-binary retries fail and lose rows) | swap binary; index stays (old binary never writes `idempotency_key`; a manual drop would desync `schema_migrations`) |
| B3 enforcement modes | `project_security_settings` table | yes | swap binary |
| B4 Stripe webhooks | reuse `stripe_webhook_events` (exists, `stripe_007`) | yes | disable route by binary swap |
| C1 trusted key | `api_keys.trusted_server BOOLEAN DEFAULT FALSE`; **no** data step (legacy keys are not converted) | yes (old binary still reads `users:admin`) | swap binary; flag ignored |
| C2 policies | `project_policies(project_id, name, expression JSONB, version, updated_by)`; db_rules JSON accepts new forms (no schema change) | **no for evaluation of new forms** — the old binary would treat new expressions as deny (fail-closed, safe) | swap binary; affected rules deny until restored → keep an export of rules before deploy |
| C3 `POST /v1/users` | none | yes | swap binary |

Pre-checks before each migration (read-only, Production, owner sudo): none needed for B2 (new column); count of keys with `users:admin` for C1; rules that already contain non-standard strings (would change meaning) for C2.

Rollback triggers: **automatic** only for `/health` + `/ready` failing within 180 s of the switch (existing deploy script, Runbook lines 456-461). **Manual** (Runbook Scenario B; there is no 5xx monitoring today, Runbook R9 line 901): owner/operator observes login/OTP smoke failure, `GET /v1/payment/gateway` smoke failure (never a payment status call — it would contact WaafiPay), journal error spikes, or owner request.

Data protection: backups per Runbook before each release; restore tested in isolation; no destructive migration in this plan.
