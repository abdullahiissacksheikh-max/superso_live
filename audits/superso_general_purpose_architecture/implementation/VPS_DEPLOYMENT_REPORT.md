# VPS deployment report

## Release 2438cdd — A0/A0b security fix (ARCH-03, ARCH-04)

| Item | Evidence |
|---|---|
| Owner release approval | 2026-12-08, chat ("Approve A0 release"); immediate enforcement (owner decision 1) |
| GitHub | `main` 69b62a4 → `2438cdd`, verified via `gh api` (no workflows in this repository) |
| Build | on the VPS as `deploy`: `GOFLAGS=-mod=readonly go build -o api-2438cdd ./cmd/api`; `vcs.revision=2438cdd3f2ef…` (`vcs.modified=true` only from untracked old artifacts, AUD-018) |
| Impact assessment | read-only v2 report (owner sudo) — see [BACKWARD_COMPATIBILITY_REPORT](BACKWARD_COMPATIBILITY_REPORT.md#production-impact-assessment-2026-12-08-read-only-owner-sudo) |
| Gates | live API ready; running binary = 69b62a4 build; Nginx valid; 333 rule rows, all deployed, 0 project defaults |
| Backup | `/home/deploy/backups/superso-pre-2438cdd-20261208T042812Z` (dump 94 MB, 103 tables) |
| Restore test | 103/103 tables restored in a throwaway cluster, 0 differing counts |
| Activation | 2026-12-08 04:28:46 UTC; healthy within 2 s; PID 561711; sha `6ac7ea88e740745b`; no migration |
| Smoke | health 200, ready 200, dashboard 200; `/v1/database/collections`, `/v1/payment/gateway`, `/v1/users/`, realtime upgrade without key → 401 |
| Post-check | `go version -m` on the live binary: `vcs.revision=2438cdd…`; `NRestarts=0`; rollback binary `api.prev-69b62a4` present |
| Log | [release-deploy-2438cdd.log](evidence/release-deploy-2438cdd.log) |
| Rollback | `sudo mv /opt/superso/current/api.prev-69b62a4 /opt/superso/current/api && sudo systemctl restart superso-api.service` — re-opens ARCH-F01, only with incident handling |

Not yet verified in Production: rule enforcement with a real project key (needs a disposable Production project/key — owner action, see [PRODUCTION_VERIFICATION_REPORT](PRODUCTION_VERIFICATION_REPORT.md)). Same code verified on Staging 22/22.

## Release f8c71de — temporary /v1/v1 payment alias (ARCH-06)

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve 0.5.3 release") |
| GitHub | `main` 2438cdd → f98ed53 → `f8c71de` |
| Build | VPS, `vcs.revision=f8c71de…`, sha `2c44c67b650f6b0f` |
| Gates | running = 2438cdd build (`6ac7ea88…`); 333 rule rows deployed |
| Backup / restore | `/home/deploy/backups/superso-pre-f8c71de-20261208T081408Z`; 103/103 tables, 0 differences |
| Activation | 2026-12-08 08:14:50 UTC; healthy in 2 s; no migration; `NRestarts=0` |
| Smoke | health/ready/dashboard 200; `/v1/database/collections` 401; `/v1/v1/payment/gateway` 401 via alias with `Deprecation: true`, `Sunset: Wed, 31 Mar 2027`; `/v1/v1/database/collections` 404 |
| Log | [release-deploy-f8c71de.log](evidence/release-deploy-f8c71de.log) |
| Rollback | `sudo mv /opt/superso/current/api.prev-2438cdd /opt/superso/current/api && sudo systemctl restart superso-api.service` |
| Removal | after supersosdk ≥ 0.5.3 has been public 30 days and the alias log is quiet 14 days; no later than 2027-03-31 (ARCH-06) |

## Release 1e8d068 — payment security (ARCH-07) and email login race fix (ARCH-12)

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve ARCH-07 release") |
| GitHub | `main` f8c71de → `1e8d068` |
| Build | VPS as `deploy`, `vcs.revision=1e8d06806f4f…`, sha `db79240f2d80c69e` |
| Gates | running = f8c71de build (`2c44c67b…`); PostgreSQL 18.6 (`180006`); `payment_transactions` 0 rows / 40 kB, `stripe_payment_intents` 0 rows; none of the new migrations applied before; 0 active sessions |
| Backup / restore | `/home/deploy/backups/superso-pre-1e8d068-20261208T085125Z`; dump 94 MB; 103/103 tables restored, 0 count differences |
| Activation | 2026-12-08 08:51:53 UTC; migrations `payment_003_security`, `stripe_009_security`, `stripe_010_webhook_order` applied in 45 ms; healthy in 3 s |
| Post-checks | 3 migrations recorded; 5 new `payment_transactions` columns present |
| Smoke | health/ready/dashboard 200; `/v1/database/collections` 401; `/v1/v1/payment/gateway` 401 (alias); `POST /v1/payment/refund` without key 401; `POST /v1/stripe/webhook/<unknown project>` 404 |
| Log | [release-deploy-1e8d068.log](evidence/release-deploy-1e8d068.log) (no secrets) |
| Rollback | `sudo mv /opt/superso/current/api.prev-f8c71de /opt/superso/current/api && sudo systemctl restart superso-api.service` — binary-only; the additive columns are ignored by f8c71de |

Not yet verified in Production: the `payments:server` gate and read rules with a real project key (no Production key is held by the agent; owner action, see [PRODUCTION_VERIFICATION_REPORT](PRODUCTION_VERIFICATION_REPORT.md)). Same code verified on Staging 23/23.

## Release 790d099 — dashboard tenant isolation hotfix (ARCH-13)

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve ARCH-13 hotfix") |
| GitHub | `main` 8a945f5 → `01e2da9` → `790d099` |
| Build | VPS as `deploy`, `vcs.revision=790d099e2ce0…`, sha `8507966f0ea412e8` |
| Gates | running = 1e8d068 build (`db79240f…`); **exposure assessment (read-only counts): 2 admins, 1 developer account, 1 distinct project owner, 2 projects** → no second developer existed, so no cross-developer access was possible in Production |
| Backup / restore | `/home/deploy/backups/superso-pre-790d099-20261208T131432Z`; dump 95 MB; 103/103 tables, 0 differences |
| Activation | 2026-12-08 13:14:58 UTC; no migration; healthy in 3 s |
| Smoke | health/ready/dashboard 200; `/v1/database/collections` 401; `/v1/v1/payment/gateway` 401; `/api/v1/projects/<id>/payment/gateway` without session 401 |
| Log | [release-deploy-790d099.log](evidence/release-deploy-790d099.log) (no secrets) |
| Rollback | `sudo mv /opt/superso/current/api.prev-1e8d068 /opt/superso/current/api && sudo systemctl restart superso-api.service` (re-opens the exposure) |

Not verified in Production: an authenticated cross-developer attempt (only one developer account exists; Staging verified 23/23 with two accounts).

## Release 20b7625 — project policies, roles and trusted server keys (ARCH-08)

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve C release") |
| GitHub | `main` 790d099 → `20b7625` |
| Build | VPS as `deploy`, `vcs.revision=20b76252…`, sha `f68c824ca1112781` |
| Gates | running = 790d099 build (`8507966f…`); impact counts: 2 projects (→ report-only), **0 `users:admin` keys**, 3 API keys, **0 rule rows** whose meaning changes (`admin/owner/authenticated/deny`); migrations not yet applied |
| Backup / restore | `/home/deploy/backups/superso-pre-20b7625-20261208T133758Z`; dump 95 MB; 103/103 tables, 0 differences |
| Activation | 2026-12-08 13:38:24 UTC; `apikey_003_trusted_server` + `authz_001_policies` applied in 28 ms; healthy in 3 s |
| Post-checks | both migrations recorded; 6 report-only service rows (2 projects × notifications/storage/ai); 0 trusted keys |
| Smoke | health/ready/dashboard 200; SDK and dashboard routes without credentials 401 (incl. `/security/policies`) |
| Log | [release-deploy-20b7625.log](evidence/release-deploy-20b7625.log) (no secrets) |
| Rollback | `sudo mv /opt/superso/current/api.prev-790d099 /opt/superso/current/api && sudo systemctl restart superso-api.service` (binary-only) |

Not yet verified in Production with a project key (owner action, see [PRODUCTION_VERIFICATION_REPORT](PRODUCTION_VERIFICATION_REPORT.md)).

## Release a62c4f7 — dashboard security settings (ARCH-09) + callback-host owner API

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve D and 0.6.0") |
| GitHub | `main` 20b7625 → 7b48b2b (dashboard + API) → `a62c4f7` (Flutter 0.6.0 source, no runtime effect) |
| Build | VPS as `deploy`: backend `vcs.revision=a62c4f78…`, sha `18afa1cad3dee35b`; dashboard `npm ci` + `npm run build --outDir dist-a62c4f7`, index `e07de76d7ad8d7e7` (live before: `1862bdcf…`) |
| Backup / restore | `/home/deploy/backups/superso-pre-a62c4f7-20261208T135449Z`; 105/105 tables, 0 differences |
| Activation | backend 13:55:15 UTC (no migration, healthy in 3 s); dashboard switched by atomic rename at 13:55:18; previous dashboard kept as `dist-before-a62c4f7` |
| Smoke | health/ready 200; dashboard 200 after switch; unauthenticated SDK/dashboard routes 401 (incl. `/security/policies`, `/payment/gateway/callback-hosts`) |
| Log | [release-deploy-a62c4f7.log](evidence/release-deploy-a62c4f7.log) (no secrets) |
| Rollback | backend `sudo mv /opt/superso/current/api.prev-20b7625 /opt/superso/current/api && sudo systemctl restart superso-api.service`; dashboard `cd /home/deploy/apps/superso_live/frontend && sudo -u deploy mv dist dist-failed-a62c4f7 && sudo -u deploy mv dist-before-a62c4f7 dist` |

Not verified: the new dashboard screens in a signed-in browser session (owner sign-in required).

## Release b101644: closure release (2026-12-08, 19:42-19:43 UTC)

| Item | Value |
|---|---|
| GitHub | `main` b82252c → `b101644` (backend, dashboard, Flutter 0.7.0 source); JS SDK repo `03c3b2d` → `395ee80` |
| Build | VPS as `deploy`: backend `vcs.revision=b101644f…`, sha `217bcc48e6ef3ab3` (previous `18afa1cad3dee35b`); dashboard `npm ci` + `npm run build --outDir dist-b101644`, index `4c35c605fba6f9df` (previous `e07de76d7ad8d7e7`) |
| Pre-checks (read-only) | live services ready; payment key-only reads logged in the last 30 days: **0**; `project_policy_would_deny` absent before |
| Backup / restore | `/home/deploy/backups/superso-pre-b101644-20261208T194207Z`; dump 95 MB, 105/105 tables restored, **0 differences** |
| Migration | `authz_002_would_deny` (additive table) applied 19:43:38; no existing data changed |
| Activation | backend healthy in 2 s (PID 582995); dashboard switched by atomic rename 19:43:41; previous dashboard kept as `dist-before-b101644`; startup log: "token legacy acceptance … until natural expiry" |
| Smoke | health/ready/site 200; keyless API routes 401; `/v1/v1` alias 401; `security/would-deny` without session 401; would_deny table present after |
| Log | [release-deploy-b101644.log](evidence/release-deploy-b101644.log) (script output only; contains no secrets) |
| Rollback | backend `sudo mv /opt/superso/current/api.prev-a62c4f7 /opt/superso/current/api && sudo systemctl restart superso-api.service`; dashboard `cd /home/deploy/apps/superso_live/frontend && sudo -u deploy mv dist dist-failed-b101644 && sudo -u deploy mv dist-before-b101644 dist`. **Rolling back invalidates tokens issued since activation (ARCH-14): those users sign in again.** The additive table may stay. |
| Incident (operator) | the deploy account's sudo password was typed a second time while the first read-only check ran and appeared on screen in the terminal tab. It is not in the saved log (verified) or in any repository file. **The owner was asked to change that password.** |
