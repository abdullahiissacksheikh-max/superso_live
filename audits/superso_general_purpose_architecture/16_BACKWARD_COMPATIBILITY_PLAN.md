# 16 — Backward compatibility plan

## Principle

Existing applications keep working unless they depend on a security defect; where they do, the owner sees the impact before enforcement. New projects start secure.

## Per change

| Change | Who could break | Compatibility mechanism |
|---|---|---|
| A0 database rules enforced | apps that read/write collections with only the key while rules say `auth`/`false` (default for SDK-created collections is `auth`) | **Owner decision 1**: immediate enforcement, no report-only window; affected apps see `403 ACCESS_DENIED`. Before release: independent review, read-only Production impact query of `db_audit_logs` (owner sudo), compatibility guidance to affected owners, Staging verification, owner release approval |
| JS 0.5.3 payment paths | none (requests start working) | backend alias (owner decision 4) `/v1/v1/payment|stripe/*` → `/v1/...` for un-upgraded 0.5.2 apps, with deprecation header |
| Base URL warning (0.5.3) → error (0.6.0) | apps with an unversioned base, including the skill's two-client workaround | warning in 0.5.3 names the fix; error only in 0.6.0 |
| Phantom queue/logs methods | none (they always failed) | deprecate in 0.5.3, remove in 0.6.0 |
| Error `backendCode` | none | additive |
| `users:admin` → trusted server key | none | no automatic conversion; legacy keys keep `/v1/users/*` only; owner opt-in to `trusted_server` |
| Role-source protection | apps whose role collection is user-writable | never report-only; enforced at first deploy of C; pre-existing role documents listed for review |
| User policies (`users.*`) | none | defaults deny = today's behavior for client keys |
| Payment mutations need policy or trusted key | apps refunding/reversing from clients (unlikely) | enforced on deploy unless the owner chooses report-only; would-deny counts via a read-only owner query until D adds the UI |
| Purchases need user token; own-transaction reads | apps paying with the key alone | per-project report-only → enforced; new projects enforced |
| Notifications send/broadcast need policy/trusted key; inbox from token | apps sending from clients; apps reading inbox by `user_id` | same transition; inbox: when a user token is present, `user_id` must match or is ignored |
| Storage management policy | apps creating/deleting buckets from clients | same transition |
| WaafiPay idempotency | none (index on a new nullable column; historical rows untouched) | retries with the same key replay instead of charging twice |

## Enforcement switch

`project_security_settings(project_id, service, mode {report_only|enforced}, enforced_at)`; evaluation always runs; in report-only the decision is logged and the request proceeds. Switching to enforced is an owner action per service (Project Settings → Security). A deadline per service is announced in the changelog.

## SDK version compatibility matrix

| Backend | JS/Flutter 0.5.2 | 0.5.3 | 0.6.0 |
|---|---|---|---|
| after A0 | works (payments JS broken unless alias) | works | n/a |
| after B (report-only) | works | works | n/a |
| after C (report-only) | works | works | works |
| after C enforced | works where policies allow the calls | same | required for new typed errors/`users.create` |

An SDK is never published before the backend behavior it depends on is in Production (0.6.0 waits for C).
