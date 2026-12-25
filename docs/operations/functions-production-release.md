# Functions production deployment and rollback plan

Status: **proposed. Paper preparation only. Not authorized, not executed.** Task [FUNC-PROD-01](../../work/tasks/FUNC-PROD-01.md), 24 December 2026 (revision 2, aligned with integration tip 22bcedc), prepared alongside [ENG-048](../../work/tasks/ENG-048.md) milestones M4 and M10. Owner: project owner (Production authority). The [consolidated owner decision package](../../releases/reports/FUNCTIONS-production-candidate-1.md#consolidated-owner-decision-package) lists the decisions this plan needs (IDs A1–H6) and the milestone tracker. **Release R1** (the storage-fix Core release: integration tip 22bcedc, storage-only delta from 3b1b400, no migrations) follows the same Phases A–I in a short window before this Functions release (R2). Its rollback is 3b1b400 plus `3b1b400-ui-storage2`.

**Superseded in part (25 Dec 2026, decision package revision 5):** where this plan conflicts with [revision 5 of the decision package](../../releases/reports/FUNCTIONS-production-candidate-1.md), revision 5 wins. In particular: production runs on `superso-owner.service` on vmi3850216 (not 13.140.213.128 or the 7 Dec runbook host); R1 is a binary-only swap; R2 is built from merge(main after R1, r2b 4d949dd); the R2 migration restart sets `FUNCTIONS_CONTROL_PLANE_ENABLED` and leaves `SUPERSO_BACKGROUND_WORKERS` unset (the `infrastructure` worker set in G5 below must not be copied); rollback after the migration is scenario B to the R1 binary with `FUNCTIONS_CONTROL_PLANE_ENABLED` on and grants kept (owner gate N8, rehearsed 20/20; package revision 6.1), or roll forward / reverse-migrate; and the production Phase-1 order is qualification → predicate → receipts → readiness → compose → activation. The text below is kept as revision 2 history.

This plan follows the [Master Runbook](SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) phases A–I and rollback scenarios A–E. It adds the Functions-specific steps that the staging activation showed are needed. It grants no Production access, deployment, migration, push or publication. Every state-changing step needs the owner's release approval for the exact candidate, plus the signed host package for that step. Sources: ENG-048 (staging activation record to 24 Dec ~17:15 UTC), and two infrastructure drafts read as evidence, not instructions (`superso_vds/m2-activation/followups/PRODUCTION-DECISION-PACKAGE.md` and `PRODUCTION-OWNER-DECISIONS.md`, items P1–P12). Nobody re-checked any host for this document.

## 1. Entry conditions (all must hold before Phase A)

| # | Condition | Current state (24 Dec) | Blocks |
|---|---|---|---|
| E1 | The staging owner run finishes on the staging candidate: build → readiness → activate → invoke, with logs and result. N2/N3 append latency is recorded. Mandatory acceptance passes. | Build passed 16:53Z. After the policy lifetime change to 300 s, deployments were admitted but readiness jobs were never claimed: the physical observer lacks ReadinessKeys and its 60 s lifetime is too short. The P13 physical package (lifetime 120 + ReadinessKeys) awaits the owner signature. Staging activations and Phase-1 receipts expire **2026-12-25 08:16:12Z**. After that, a re-attest and re-sign is needed (the 24 h cap). | everything below |
| E2 | Consolidated production engineering package: P2/P9, P4, P6, P10, P11, P12 (optional). Built on the reviewed Functions line, reviewed independently, with hosted CI green. | prep/functions-production-candidate b1819e2: renewal, bounded wait, worker heartbeat and **P10 resolved in code** (no in-transaction read-back on log, result, input, broker, trigger or document; independently reviewed; accepted availability risk B3). **960a8690 absent and not needed.** P4 (stale ticket) and P6 (recover verifier) are being implemented by Workstream B. | R2 exact SHA |
| E3 | The owner decides the items in the decision package. | Open | Phase A |
| E4 | The production host is confirmed and its own Phase-1 qualification is planned. Receipts are bound to a host, so staging receipts cannot be reused. | Open (see §2) | Phase G2 |
| E5 | Storage M5 is accepted on production (the Functions artifact bucket depends on it). | Production acceptance PASSED (run 20261224t183435z-12c34c, 35/0/1 per SDK). Storage fix reviewed and merged, not deployed (R1, decision D1). Live checks 10/12 per D2/D3. | Phase G3 |

## 2. Host topology: an unresolved discrepancy

Master Runbook §2 (written 7 Dec) describes Production as VPS `vmi3726906`, `superso-api.service` and `/opt/superso/current`. ENG-048 (20–24 Dec) records a different live Production pattern on "the VDS": `superso-owner` unit, immutable `/opt/superso/owner/<rev>` directories, an owner-mTLS gated dashboard, CRL refresh and watch timers, the api17 agent/deploy package, and Garage on `superso.live:8443`. The infrastructure draft says Functions staging runs on `vmi3850216` and still names the runbook host as Production. On 24 Dec the owner decided "observer on the existing VDS for staging and production, no additional server". That suggests staging and production share one VDS. **Update, 24 Dec (master, DNS only):** superso.live resolves to 84.247.188.51, the same VDS (vmi3850216) that runs Functions staging. Production and staging Functions therefore share one host and kernel, and the runbook hostname is stale. The owner still decides and accepts the shared-host/kernel risk (A1). After that, Master Runbook §2/§3/§6 need a dated refresh so they describe the api17-pattern host. Keep the 7 Dec text as historical.

## 3. What can be reused, and what must be newly qualified

| Item | Reuse from staging | Must be new for production |
|---|---|---|
| Release build recipe | go1.25.0 `-trimpath -buildvcs=false -ldflags='-s -w -buildid='`, two identical builds, CI on `rc/platform-<sha>` | Exact production SHA built twice from a clean clone. Record the hashes. |
| Host packaging pattern | api17 `agent/deploy17` (pins, fresh backup, freeze, promote, swap, watch check, automatic exact rollback); sig2a/2b/2c scripts (`run_sig2b`, `hostcheck.py` order-aware simulator, `install_functions.sh`, `install_clamav.sh`, `generate_keys.sh`, `observer_roles.sh`, `grants.sh`, `place_pools`, `sign_activations`, `api_native`, `ui-deploy.sh`) | Production pins, paths, roles (`superso_production`/`superso_live`/`superso_production_ddl`), unit names and stage strings. `hostcheck.py` must be **all PASS on the production host** before any signature. |
| Owner signature machinery | Approval.swift Secure Enclave covers, predicate script, single-use plans, cover pins over all scripts (G-SIG lesson) | New production covers. A staging signature never authorizes production. |
| Part 1 suites (OP03/04/05/07/09) | Runner v4 design, signed exclusions list, PG18 fixes | Rerun on the production candidate binaries (about 1 h). Infra Q2: Part 1 carries over only while the code is unchanged, and the candidate changes. |
| Part 2 (OP01/OP06/OP02) | containment5 corpus and client design. OP06 "no NIC" result reusable as is (infra Q2). | Production-identity OP01 tenant. Rerun under the **exact G1 production units, not harness units** (P8: harness units hid the work-root, noswap, asset-mode, scratch and CAP_SETUID defects). |
| OP08 alarm/kill switch | Notifier design (Resend, LoadCredential, OnFailure drop-ins); staging drill passed | Production alarm route and key (A5), production drill inside the activation window |
| Images and boot profiles | constructor-v2, python-v1 B′/R′ images (profiles to 2027-01-20), offline build policy v3 | Production issuance only if production pins differ. Profiles expire every 28 days, so plan a monthly re-sign. |
| Gateway/readiness qualification | `qualify_gateway.py`, `qualify_readiness.py`, attestor predicate | Production attestor key (one key per stage), production qualification receipts |
| Grant manifests | api17 production full-grant manifest (relations owned by `superso_production_ddl` only, skipping `pg_stat_statements`), staging 05/95 promote/rollback | Functions EXECUTE grants plus a post-migration gate (P5) |
| Rehearsal | `.run/eng048/api18` local 113→123 rehearsal (promote, rollback, unmigrate) | Re-run on the final candidate. Add Linux artifacts and the agent18 package (not yet written). |

## 4. Deployment plan, mapped to Master Runbook §6

Gate rule: as in the runbook, a stop condition ends the run. Record it in the release manifest. Every state-changing step runs from a reviewed, signed package with automatic exact rollback (the api17 pattern), executed by the single live operator who holds the release lock.

### Phase A: Authorization and readiness (workstation, read-only)
1. Record the owner release approval for the exact full SHA in [the candidate manifest](../../releases/reports/FUNCTIONS-production-candidate-1.md). Record the Development and same-candidate Staging evidence: E1 plus a staging rerun of the P4/P6/P10(a) changes, which have not run on staging yet.
2. Review migrations since 3b1b400. This adds Functions `functions_001…010` (113→123 ledger rows). **011–013 stay held** (document-event triggers stay development-only). Use `git diff --stat 3b1b400 <REL> -- backend/**/migrations`. Review new env keys (`git diff` on config). Known keys: `FUNCTIONS_CONTROL_PLANE_ENABLED`, the native-profile EnvironmentFile, `FUNCTIONS_NATIVE_RUNTIME_ENABLED`, and the native profile file/SHA-256. **Do not set `SUPERSO_BACKGROUND_WORKERS` in production**: the API refuses any explicit worker selection when `APP_ENV=production` and exits at startup (`backend/cmd/api/background_workers.go:28-31`, `main.go:154-157`); unset means all workers, including `infrastructure`. The staging drop-in 68 pattern must not be copied. The dashboard needs `VITE_FUNCTIONS_ENABLED=true`.
3. Previous-binary decision (C4). The api18 rehearsal found that after the Functions migrations, 3b1b400 **refuses to start with `FUNCTIONS_CONTROL_PLANE_ENABLED=false`** (ledger check). Scenario B target is therefore 3b1b400 **with the flag on and grants kept**. Migrations are not reversed.
4. Maintenance window and user notice (F1). The API restart drops WebSockets and media. Each native switch includes a 150 s liveness proof. Plan for several API restarts.

Stop if: no exact-SHA approval, a P-item without a decision, an unreviewed engineering package, or a new env key with no value plan.

### Phase B: Pre-flight (read-only)
Check that services are healthy (API, nginx, PostgreSQL, watch/refresh timers, garage, restic timer). Check that the live API hash equals the last release record (3b1b400 api `381ed21d…` today, or the R1 build once R1 ships) and the dashboard root equals the recorded directory (`3b1b400-ui-storage2` today). Disk must be at least 3× dump + 2 GB, plus image/asset space (100G Garage volume already present). Check CRL `nextUpdate` and owner leaf validity (new leaf to 2027-03-23; **confirm the CA validity of `production-portal-ca-20261223`**). Production DB must show 113 migrations and 0 `functions_*` tables. Take the prior-ACL snapshot for rollback SQL.

### Phases C/D: Source and build
Build off-host from a clean clone of the exact SHA, twice, and confirm byte-identical output. Hosted CI must be green on `rc/platform-<sha>`. **Recipe (verified 25 Dec):** the production API recipe is `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath ./cmd/api` with go1.25.0 from a clean clone. It reproduces the deployed api17 binary `381ed21d…` exactly and keeps `vcs.revision`, so the runbook Phase D revision check applies. The staging Functions recipe (`-buildvcs=false -ldflags='-s -w -buildid='`) does not reproduce production binaries. If R2 keeps it, the replacement gate is the reproducible hash plus the CI head SHA, recorded as a deviation. R1 artifacts are in the [candidate manifest](../../releases/reports/FUNCTIONS-production-candidate-1.md#r1-artifacts-built-25-dec-in-the-func-prod-01-worktree-not-uploaded-anywhere). Binaries in scope: `api`, `functions-authority`, `functions-observer`, `functions-gateway`, worker, launcher, the artifact chain (intake/supervisor/publisher/artifact observer), and the migrate tool. Dashboard: one per-environment build, `index.html` hash recorded. GitHub `main` fast-forwards **only after verified activation** (ENG-048 drift lesson).

### Phase E: Pre-check on the host (read-only)
List env key **names** only. Run `nginx -t`. Check migration count. Run `hostcheck.py` (production variant): every step must PASS order-aware. Required items:
- launcher `CapEff ⊇ CAP_SETUID` (P8)
- every receipt digest present in the pool asset root with a matching hash (P7)
- credential modes (0440 root via systemd 255 LoadCredential, observer seed bind 0400 owner)
- launcher-namespace probes (tmpfs exec, noswap, private)
- authority spool write probes
- API socket-write probes as the API user
- `pg_hba` confinement of observer roles to `superso_production` (H1)

### Phase F: Backup and isolated restore gate
Fresh `pg_dump` (custom format) plus a **real restore into a throwaway cluster with per-table count comparison**. Stop on any missing table. The api17 release accepted a "Result=success plus fresh marker" residual because the session could not restore production data. Do not repeat that residual for a schema-changing release (F4). Also: a Garage restic snapshot with its restore check. Back up the binary, dashboard directory, unit, drop-ins, env (key names only in records), nginx `-T`, grants snapshot and the watch/refresh scripts. Before generating production Functions keys, decide key escrow (age recipient, as for the CA key) (F4).

### Phase G: Activation (several signed steps; each auto-rolls back)

| Step | Content | Health and rollback |
|---|---|---|
| G1 API + migrations | Freeze. Install the candidate API. Migrations 113→123 run at startup. Promote grants **in the same window** (api18 trap): DML grants, plus EXECUTE on every DDL-owned public function except `pg_stat_statements_reset`, plus a post-migration gate with no missing EXECUTE and no unlisted SECURITY DEFINER (P5). Control plane on, native off. | 180 s health/ready. Watch check. Functions routes registered (401 without key). On failure: Scenario B to 3b1b400 with flag on, grant rollback SQL, migrations stay. |
| G2 Host inactive install | ClamAV 1.5.5 with frozen definitions, keys (manifest, artifact-observer, reviewer, attestor), roles and roots, Functions binaries (nothing enabled), production observer DB roles plus `pg_hba` confinement, runtime row | Byte-exact rollback per script (all rehearsed on amd64 for staging) |
| G3 Production qualification | Part 1 on the candidate, Part 2 (production units, production-identity tenant), OP08 production alarm plus kill switch, gateway and readiness qualification, attestor approval by the signed predicate | Evidence only, no admission. Stop on any failure. |
| G4 Compose and start | G4 profile, G6 pool/gateway activations (ExpiresAt capped at receipt expiry), G3 authority profiles and pins, observers (lifetimes per B1/B2 plus physical ReadinessKeys, owner/project allowlist per A2), artifact chain, signed G1 units including CAP_SETUID ambient, authority RW paths, tmpfs work root, worker start limits | Units start. Workers stay **draining**. |
| G5 Workers + API native | Workers DML to active. API native switch (second EnvironmentFile, `infrastructure` worker set, authority-client group). Restart workers **after** API native. | 150 s API liveness. Workers 0 restarts. Auto-rollback to control-plane-only. |

### Phase H: Dashboard
Use the `ui-deploy.sh` pattern: new immutable directory `<rev>-ui-functions`, both nginx root lines switched, `nginx -t`, watch check, automatic restore. Keep the previous directory (`3b1b400-ui-storage2`, or the R1 directory once R1 ships) as the rollback target.

### Phase I: Verification and record
External checks: `/health`, `/ready`, `/v1/functions` (401 without key), dashboard behind owner mTLS. Then the **owner-only production run, one per pool, under the production units**: create → upload → validate → build → readiness → activate → invoke → result and logs, with N2/N3 latency recorded. Allowed actors are the owner or a single pinned project key. Also required:
- **zero break-glass DML** (any break-glass means the release failed P6)
- 30 min watch
- alarm test receipt
- authenticated SDK round-trip (`.run/eng048/acceptance`, Functions case only after this step)

Update the release manifest, [release registry](../../releases/RELEASE_REGISTRY.md), PROJECT_STATUS, the handover and ENG-048.

### Production signature ceremony
The owner signs in one sitting where the windows allow it. Each signature is over a cover that pins every script and input hash:
1. release approval and G1
2. G2
3. G3 (Part 1 + Part 2 + OP08 + predicate in one cover, as in staging cover #5)
4. G4 + G5 together

Dashboard H can be folded into G4/G5. In the same sitting, ratify the staging remediation log for **staging only** (C3). Infrastructure estimated about 5 owner hardware signatures, and staging needed far more because packages were assembled before the host simulator existed. The requirement that `hostcheck` is all PASS before signing is what keeps the count down.

## 5. Rollback plan

| Symptom | Scenario | Target | Notes |
|---|---|---|---|
| Dashboard broken, API healthy | A | `3b1b400-ui-storage2` directory (or the previous `<rev>` dir) | Switch the nginx root back, `nginx -t`, reload |
| API fails health/ready after G1 or G5 | B | 3b1b400 binary **with `FUNCTIONS_CONTROL_PLANE_ENABLED` on**, grants kept | Migrations stay applied. The Functions tables stay empty or quiesced. |
| Functions misbehaves, Core healthy | **F (Functions disable, new)** | Control-plane-only | Order from [worker activation](functions-worker-activation.md#acceptance-monitoring-and-recovery): close admission → workers DML to draining → stop workers, launchers, gateway, observers, authorities → prove 0 VMMs/cgroups → reconcile leases/holds → API native off (remove second EnvironmentFile) → keep evidence. No destructive schema rollback. |
| Env key error | C | backed-up drop-in/env | Correct the single key. Never rotate `JWT_SECRET` or `API_KEY_ENCRYPTION_KEY`. |
| nginx error | D | backed-up site files | Test both sites (shared host) |
| Data corruption or failed migration | E (destructive) | Phase F dump | Separate owner approval for that exact action. The api18 `unmigrate` script is a rehearsed tool, not a pre-approved path. |

Rollback triggers: health/ready failure inside 180 s, API liveness below 150 s, any worker crash loop, any break-glass need, an alarm with no known cause, cross-tenant or egress evidence, or a production run failure that the release package does not explain. Every rollback is a production change: record it in the manifest.

## 6. Staging-only exceptions that must not carry over to production

| Staging item | Production rule |
|---|---|
| Observer in-flight open relaxation (P10 option b, observer 960a8690 / f8abc893, ticket ≤120 s, plus stale-ticket rotation) | Excluded from the candidate and **not needed**: the read-backs are removed in code (b1819e2 line, accepted availability risk B3). The stale-ticket half (P4) comes from Workstream B (B4), not from 960a8690. |
| Policy observer lifetime 300 s (P1); physical 120 s (P13, pending signature) | Production values from B1/B2 (both > 61 s; recommended 120 s each, plus physical ReadinessKeys). The revocation-window cost is accepted explicitly. |
| Observer read of `functions_configurations` including `environment_variables` (a master decision, staging only) | Not approved for production (A3) |
| D-remediate bounded repair scope, owner direct staging authorization, the ad-hoc EXECUTE grant, the CAP_SETUID drop-in, scratch image placement, 10 break-glass `finish(WORKER_LOST)` runs | Ratified for staging only (C3). Production gets these as signed units or grant manifests (P5, P8, P7) and allows **no** break-glass (P6). |
| Worker `StartLimitBurst` loosened to 20/10 min | Allowed only until the P2(c) and P6 fixes land, then back to default (A4) |
| Client-only `owner_run.fixed2.py` (unsigned at first) | Folded into the signed production verification client (P3) |
| Staging super-admin credentials in chat. Partial staging control-listener key text in a local transcript. | Rotate on staging (G1, G2). Never reuse staging identities in production. |

## 7. Recurring operations after go-live (decision A6)

These recur: activations and attestor receipts at most 24 h, with the attestor capped at 7 days after owner approval; boot profiles and images at most 28 days (monthly re-sign and guest-receipt rerun); ClamAV definitions frozen per image cycle with an emergency refresh path (proposed); production worker leaf certificates (staging leaves expire 2027-01-16); the owner CA rollover before its expiry; Garage restic nightly backups, and escrow of the restic key (open hardening item). Each one needs a named operator and an alarm on expiry.
