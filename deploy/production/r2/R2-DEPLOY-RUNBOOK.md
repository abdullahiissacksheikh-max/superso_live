# R2 production API deploy runbook (Functions schema and control plane)

Status: prepared on 25 December 2026 (ENG-048, agent 04). **Nothing in this package has run against any server.** Every step marked [STATE-CHANGING] is a Production change and needs the owner's R2 authorization for that action. It follows the [Master Runbook](../../../docs/operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) phases A–I on the current host layout, and it reuses the [R1 package](../r1/R1-RUNBOOK.md) guard, locks, invariants and backup code.

## What R2 is

| Item | Value |
|---|---|
| Release | R2 = `release/functions-production-r2-release` `76efa23172044eb24802992c0c2b4255952569bc` (R1 plus Functions). |
| Starting state | R1 live: `/opt/superso/owner/bf98b84c…/api` (exe `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb`) through `r1-release.conf`, `storage.conf`, the unit's `FUNCTIONS_CONTROL_PLANE_ENABLED=false`, ledger **113**. |
| Schema | Functions migrations `functions_001`–`functions_010` (`backend/internal/modules/functions/migrations/migrations.go` `All`) take the ledger to **123**. 011–013 are separate activation migrations and are not part of R2. |
| Who migrates | Only `cmd/migrate`, never the API (`cmd/api/main.go`: "Only cmd/migrate may apply DDL"). The API's startup check (`migrations.CheckRuntime` with `schemacatalog.For(flag)`) requires the exact ledger for its catalog: flag off needs 113, flag on needs 123. **From the migration onwards, every API start needs `FUNCTIONS_CONTROL_PLANE_ENABLED=true`.** |
| Artifacts (infra production-recipe build, pinned in the script and the params) | `api` `263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d` and `migrate` `1117fe505b8ef7706c2d0791ded6fdcb248e940619d5457028eecc287cf87ae8`, from `m2-activation/r2-tools/build-76efa23/` (`build-record.json`: two clean clones, byte-identical, vcs.revision 76efa23…, vcs.modified=false). |
| Infra files ([`r2-tools`](#interface-contracts)) | `promote.sql` `86ba303d587b6239db71c42fa414089b183c9a56f5266767dc3366560222f1f9`, `p5_manifest.json` `f9e54fddd4337c9978ec908ea1503b74036337a970a52e2228f387b5a77d2bde` (both pinned in the script), plus `p5_gate.sql` `3673ce27f0d4756939f8a7cc5ed3fa5ed9bdb54a53498cc560373b0a9f124c66` and `rollback_grants.sql` `b765cd21da9f9b8173bb9a2ada314ab16d610a3c93500368d01e1d73fbda45b0` (the current `gen_p5.py` output, not the earlier 9a9e1a86 draft). All four are pinned in the script, and the params must name the same p5_gate and rollback_grants shas. |
| Catalog equality | `schemacatalog`, `internal/migrations` and the Functions migrations are byte-identical between R1 bf98b84 and R2 76efa23. R1 with the flag on therefore accepts the 123 ledger, which is what makes rollback B possible. The api18 rehearsal showed the same for 3b1b400 (RAN, `.run/eng048/api18/README.md`). |

## Files

- `r2_api_deploy.sh` (`preflight | backup | plan | approve | window | verify | rollback-b`, and `--dry-run <cmd>`)
- `restore_gate.sh` (Master Runbook Phase F isolated restore; `--accept-drift` is an owner decision)
- `test_r2_package.py` (offline self-test)

Params file: `/var/lib/superso-r2-stage/params` (root, 0600). It holds strict `KEY=value` lines and is never sourced. Keys: `R2_API_SHA R2_MIGRATE_SHA PROMOTE_SQL P5_GATE_SQL P5_GATE_SHA P5_MANIFEST ROLLBACK_GRANTS_SQL ROLLBACK_GRANTS_SHA`. The R2 binary shas are pinned in the script and must also appear in the params: api `263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d` and migrate `1117fe505b8ef7706c2d0791ded6fdcb248e940619d5457028eecc287cf87ae8`. Both come from infra's production-recipe build: two clean clones at 76efa23 gave byte-identical output (go1.25.0, `-trimpath`, CGO off, linux/amd64, vcs.modified=false; `build-record.json`). See `params.example`. The staged migrate is re-checked before every `-plan` and `-approval` run, and the running exe must be `263f904d` after start. Staged binaries go to `/var/lib/superso-r2-stage/{api,migrate}`.

## Hazards and how they are handled

| Hazard | Handling |
|---|---|
| A flag-off start after the migration exits ("database schema or runtime grants unavailable") | The flag goes into `70-functions-control-plane.conf` in the same window as the migration and stays there permanently. Rollback B also keeps it. **The old unit bytes or an R1-without-flag state must never be restored once the ledger is 123.** `restore_pre` refuses unless the ledger is still 113. |
| Migrating under a running API turns `/ready` into 503, and the watchdog would disable the service | Freeze first: `ALTER ROLE superso_live NOLOGIN`, stop the unit, wait for zero sessions. Both release locks are held, so the watchdog and the CRL refresh skip. |
| promote.sql's fence requires superso_live to be **able to log in** (rolcanlogin) **and not connected**. With NOLOGIN, promote and rollback_grants both refuse, which infra confirmed with tests. | The freeze sets NOLOGIN so that migrate runs with no runtime sessions. Immediately before promote, with the unit still stopped and both locks held, the script runs `ALTER ROLE superso_live LOGIN`, checks rolcanlogin and zero `superso_live` sessions, and only then runs promote. The RETRY paths reach promote only through the same function. p5_gate has no LOGIN precondition. |
| EnvironmentFile= overrides Environment= | `FUNCTIONS_CONTROL_PLANE_ENABLED` and `FUNCTIONS_NATIVE_RUNTIME_ENABLED` must be absent from every env file of superso-owner (key names only), checked in preflight, before the R2 start and in rollback B. The flag comes only from the unit and its drop-ins. |
| Tables without grants make project update, archive and delete return 42501 | promote.sql and the first P5 gate run before any start. If either fails, nothing starts. |
| SUPERSO_BACKGROUND_WORKERS (an explicit list is fatal in production) | It must be absent from the unit environment and from the env files' key names (names only). This is checked in every invariant check. |
| Unit file pin, storage.conf, Garage nft rule, CRL, watchdog | Same as R1. The unit file is never edited (sha `8a0da396…`). `storage.conf` content must be exact. The 8443 rule must be in `full.nft` and in the live table. The new-CA CRL must be valid for at least 3 h. Watch v2 `0c44053b…` and refresh v2 `211d538c…` are pinned before `check()` runs. |
| The migration credential | It is never opened by the script. `cmd/migrate` and the infra SQL run in `systemd-run` sandboxes with `EnvironmentFile=/etc/superso/db/production.migration`. The SQL runner (agent17 `grants()` pattern) passes the password to psql in the environment, never in argv. SQL goes on stdin. |
| Approval | `cmd/migrate` accepts only `/etc/superso/production/migration-approved/76efa23…`. The file must be root-owned, mode ≤ 0640, in root-only directories. Its plan must be byte-equal to the recomputed one, its backup sha must be that of a backup no older than 1 h, and it expires at most 1 h after the backup. `approve` writes it after interactive owner confirmation. `window` re-plans and re-validates it (at least 10 min left). |
| Failure in the window | One guard with the R1 lock hold. **Before the migration** (or a refused migration with the ledger still 113): automatic return to R1 with the flag off. **After the migration, until promote and the first P5 pass:** STOP. The API stays frozen, nothing starts, and the locks are held. `RETRY` reruns promote (idempotent) and P5, then finishes the window. **After start** (/ready, 150 s settle, second P5): automatic rollback B. An unverified rollback B holds the locks with `RETRY`. |

## Interface contracts

These are infra's contracts as forwarded by the Master on 25 December. Assumptions are marked as such.

- `cmd/migrate` (source at 76efa23, `backend/cmd/migrate/main.go`):
  - flags `-stage production -revision 76efa23… -functions`, then `-plan` (read-only, prints the plan JSON) or `-approval <path>`;
  - the revision must equal the binary's `vcs.revision`;
  - the environment must hold `MIGRATION_DATABASE_URL` = `postgres://superso_production_ddl:…@127.0.0.1:5432/superso_production?sslmode=disable` and **no `PG*` variable**;
  - it takes advisory lock 74321051.

  **Confirmed on the host (25 Dec):** `/etc/superso/db/production.migration` is root:root 0600 and holds only `MIGRATION_DATABASE_URL`, with no `PG*` key. PID 1 reads it before dropping privileges. systemd is 255.4, `superso-owner-ddl` exists, and `--expand-environment=no` is kept.
- `promote.sql`: runs as superso_production_ddl over TCP. It is one transaction: exit 0 means committed, non-zero means nothing changed. It is idempotent. It refuses unless superso_live has LOGIN and zero sessions.
- Backup identity: preflight runs `psql -c 'select 1'` with the same transient superso-backup identity, so the connection itself is proven before the window. After promote, only the new grant can make the schema-only proof fail. If the proof still fails, the hold reports "GRANTS COMMITTED … backup proof failed", and RETRY reruns promote (idempotent), P5 and the proof.
- `cmd/migrate` runs as the named unit `superso-r2-migrate-<ts>-plan` or `-approval`. Before any restore while frozen, the script requires that unit to be inactive, no superso_production_ddl session, and advisory lock 74321051 free.
- Accepted deviation (N5): like R1, the scripts read `systemctl show -p Environment` (the unit's own Environment= lines and drop-ins, never env-file values) to assert the flags and the storage setting. No value from an env file is read or printed. This deviates from the Master Runbook's names-only rule, whose purpose (no secret values printed) it keeps.
- `p5_gate.sql`: read-only (ends in ROLLBACK). Success is exit 0 plus exactly one stdout line, `P5 PASS f9e54fdd…`, compared with the pinned manifest sha. Failure is a non-zero exit with `P5 FAIL: <reason>`. It runs twice: after promote, and again after the 150 s settle.
- `rollback_grants.sql`: pinned and kept, **never run by this package**. It is not part of rollback B. If the owner ever runs it (reverse migration only), it has the same precondition as promote: API unit stopped, both release locks held, superso_live **LOGIN with zero sessions**. It runs as superso_production_ddl through the same runner, with SQL on stdin.
- Backup-grant proof (host facts, 25 Dec): a transient unit with the identity of `superso-local-backup.service`, which is User/Group `superso-backup` with `EnvironmentFile=/etc/superso/local-backup.env`. pg_hba has `local all all peer`, so the OS user maps to the DB role over the socket and no password is used. The proof runs `systemd-run … -p Environment=PGHOST=/var/run/postgresql -p ProtectSystem=strict -p PrivateTmp=yes /usr/bin/pg_dump --schema-only --no-password -d superso_production -f /dev/null`, and it must exit 0.
- DDL runner database: pg_hba line 9 rejects host connections for superso_production_ddl to postgres, template0 and template1. The runner always uses `-d superso_production`, and its helper refuses any credential that does not name `superso_production_ddl@127.0.0.1:5432/superso_production`.

## Order

Run everything on the host inside **tmux or screen**, with a second shell in the same session. While a lock hold is waiting, the second shell can run only `verify`, read-only SQL and the manual steps.

### 0. Owner gates (before the day)
1. Owner R2 authorization for: backup, restore gate, plan, approval, window, and rollback B if needed.
2. Master Runbook A.1 release manifest naming 76efa23, both binary shas and the infra file shas, or an explicit waiver.
3. Same-candidate Staging evidence for 76efa23 (ENG-048 P6/R2 staging) or an explicit waiver.
4. User notice (A.4). The API is **down** from the freeze until R2 is ready: the migration, promote, P5 and the backup-grant proof, which together are expected to take a few minutes. Realtime and WebSocket connections drop. Publish the window time.
5. The owner decision on reverse migration (see below), recorded before the window.
6. **Rollback B validity.** Rollback B rests on source equality: R1 bf98b84 with the flag on should accept ledger 123, because the catalog, the migrations package and the Functions migrations are byte-identical. That has not been run for bf98b84. Either rehearse it on staging (bf98b84, flag true, ledger 123, `/ready` 200), or record an explicit owner waiver.

### 1. Stage [STATE-CHANGING, files only]
Use the established operator SSH method (as for R1). Copy to `/var/lib/superso-r2-stage/` (root 0700): `api`, `migrate`, the four infra files, both scripts, and the params file. Verify all digests on the host.

### 2. Read-only checks
```bash
cd /var/lib/superso-r2-stage
bash r2_api_deploy.sh preflight
```

### 3. Backup and restore gate [STATE-CHANGING; the API stays up]
```bash
bash r2_api_deploy.sh backup                  # /root/superso-r2/backup-<ts>, sha recorded
bash restore_gate.sh                          # temporary instance, counts only; writes restore-gate.pass
```
The restore gate starts a temporary PostgreSQL 18 from `/usr/lib/postgresql/18/bin`, the same major as the live cluster 18/main (18.7). It runs `initdb --encoding=UTF8 --locale-provider=libc --locale=C.UTF-8`, matching the live databases (UTF8, C.UTF-8, libc); it never uses en_US or ICU. It restores as the throwaway cluster's own superuser over its private socket, and loads the globals with every role password stripped, so production password hashes never enter it. Its data directory is `/var/lib/postgresql/superso-r2-restore-<ts>` (postgres cannot traverse `/root`), and its reports go to `/root/superso-r2/restore-<ts>`. It listens on a Unix socket only, in that private directory, with port 55433 and no TCP. It restores the globals and then the dump, and compares the table set, every table's row count, the ledger (count and names digest) and the key tables with the live database inside a read-only transaction. Then it stops the instance and wipes the directory.
- Exit 3 means row counts drifted, which happens when writes land after the dump. Investigate. Then either rerun backup and gate at a quiet moment, or record the owner's acceptance with `restore_gate.sh --accept-drift`. The table set and the ledger must match in every case.

### 4. Plan and approval (within 45 minutes of the backup)
```bash
bash r2_api_deploy.sh plan        # installs /opt/superso/owner/76efa23…/{api,migrate}; migrate -plan; 10 pending
bash r2_api_deploy.sh approve     # owner-authorized; type 76efa23
```

### 5. Window [STATE-CHANGING; API DOWN from step 2 to step 5]
```bash
bash r2_api_deploy.sh window
```
1. preflight. The backup must be younger than 50 min and have passed the restore gate. A fresh `-plan` must equal the approval plan, and the approval needs at least 10 min left. Wait until the minute is outside :04–:09 and :34–:39.
2. **Freeze:** `superso_live` NOLOGIN, unit stopped, zero sessions.
3. `migrate -approval …` brings the ledger to 123.
4. With the unit still stopped: superso_live LOGIN and zero sessions (promote fence). Then promote.sql as superso_production_ddl, then P5 gate #1 (`P5 PASS f9e54fdd…`), then the schema-only `pg_dump` as superso-backup.
5. `r2-release.conf` (ExecStart R2) and `70-functions-control-plane.conf` (flag true) are written, and `r1-release.conf` is removed. Then: superso_live LOGIN, reset-failed, restart, `/ready` as www-data, invariants, exe sha, health, storage 401, watchdog. After a **150 s settle**, the InvocationID and NRestarts must be unchanged and the ledger must still be 123. P5 gate #2 must pass (read-only; it proves the running API changed nothing). Then the locks are released, which turns the watchdog back on.

### 6. Watch window (at least 30 min)
Every 5 min: `bash r2_api_deploy.sh verify` (includes P5 and the InvocationID check) and `test -f /etc/superso/limited/live`. Also check the nginx 5xx and upstream errors for api.superso.live and the dashboard. Then run the owner smoke test: sign in; the projects list loads; project update, archive and restore on a throwaway project work, because they depend on the new grants; Storage still works for `eng048-acceptance`. Functions dashboard visibility depends on the separate dashboard build decision (`VITE_FUNCTIONS_ENABLED`) and is not part of this API package.

### 7. Evidence
Record in ENG-048 and FUNC-PROD, a `releases/` manifest, the release registry, PROJECT_STATUS and the handover, labelled as live evidence:
- the authorizations and waivers
- times: the API-down span is from freeze to ready
- params and digests; the backup path and sha; the restore-gate report (counts only) and pass marker
- the plan JSON sha and the approval sha; the migrate output
- **promote stdout**, **both `P5 PASS` lines** and **the manifest sha**
- the backup-grant proof result
- InvocationID and NRestarts before and after; the `verify` runs
- the final drop-ins and ExecStart
- the `main` fast-forward to 76efa23 (needs separate authorization)
- SDK impact: per the R2 release record

## Rollback B

Rollback B is **the R1 binary 89c84fe2 with `FUNCTIONS_CONTROL_PLANE_ENABLED=true`, no SQL, grants kept, ledger stays 123.** It is valid only after promote has committed; `rollback_b` checks for the `promote-committed` marker written in this deployment.
```bash
bash r2_api_deploy.sh rollback-b
```
This moves `r2-release.conf` aside, rewrites `r1-release.conf`, keeps `70-functions-control-plane.conf`, runs `daemon-reload`, sets LOGIN, restarts, and verifies: ready, invariants at 123, exe `89c84fe2`, storage 401, watchdog. It runs automatically on any post-start failure in the window. If it does not verify, the locks stay held at a `RETRY`/`RELEASE` prompt.

- **Never** restore the old unit bytes, remove the flag drop-in, or run R1 without the flag: production would stay down at 123.
- `rollback_grants.sql` is not part of rollback B and never runs automatically.
- **Partial ledger (114–122).** cmd/migrate commits each migration separately (`backend/cmd/migrate/README.md` step 4 at 76efa23). A failure in 002–010 therefore leaves the ledger between 114 and 122, superso_live NOLOGIN and the API stopped: **a full outage**. The script cannot restore this (113 is gone, and 123 is not reached), so the hold shows "ledger N (PARTIAL)". The hold offers only RETRY/RELEASE. **Do not RELEASE.** Work from a second tmux/screen shell as root, in `/var/lib/superso-r2-stage`, while the hold keeps the locks:
  1. **Quiet check.** `systemctl is-active superso-r2-migrate-<ts>-approval` must not be active. Then run read-only SQL on stdin:
     ```bash
     printf '%s\n' "select count(*) from pg_stat_activity where usename='superso_production_ddl';" \
       "select count(*) from pg_locks where locktype='advisory' and classid=0 and objid=74321051 and objsubid=1;" \
       "select count(*) from public.schema_migrations;" \
       "select id, name, outcome, started_at, finished_at from public.schema_migration_attempts order by id desc limit 12;" \
       | (cd / && runuser -u postgres -- psql -XAtqw -v ON_ERROR_STOP=1 -h /var/run/postgresql -p 5432 -d superso_production)
     ```
     You need 0 sessions and 0 locks. **Check `schema_migration_attempts` for an attempt that started and never finished.** If there is one, stop and escalate to infra: migrate refuses unapproved history, and a changed history needs a new plan and approval.
  2. **Fresh protected dump.** The `backup` command takes the locks, so make the dump by hand:
     ```bash
     D=/root/superso-r2/partial-$(date -u +%Y%m%dT%H%M%SZ); install -d -m 0700 "$D"; date -u +%s > "$D/backup_unix"
     (cd / && runuser -u postgres -- pg_dump -Fc -h /var/run/postgresql -p 5432 -d superso_production) > "$D/superso_production.dump"
     sha256sum "$D/superso_production.dump" | cut -c1-64 > "$D/superso_production.dump.sha256"; chmod 0400 "$D"/*
     ```
  3. **New plan** in the same sandbox (sourcing the script runs no command and takes no lock):
     ```bash
     R2_SOURCE_ONLY=1 bash -c 'source ./r2_api_deploy.sh; migrate_run -plan' > "$D/plan.json"
     ```
     Its pending list must be exactly the remaining tail `functions_0(N+1-113)…functions_010`.
  4. **New owner approval** (owner-authorized; `backup_unix` must be within the last hour). Write it with the same composer, then validate it in partial mode, passing the expected pending count:
     ```bash
     A=/etc/superso/production/migration-approved/76efa23172044eb24802992c0c2b4255952569bc
     mv -f "$A" "$D/approval.replaced"
     R2_SOURCE_ONLY=1 bash -c 'source ./r2_api_deploy.sh; compose_approval "$1" "$(cat "$2")" "$(cat "$3")"' _ \
       "$D/plan.json" "$D/superso_production.dump.sha256" "$D/backup_unix" > "$A.tmp" && chmod 0400 "$A.tmp" && mv -f "$A.tmp" "$A"
     R2_SOURCE_ONLY=1 bash -c 'source ./r2_api_deploy.sh; check_approval "$1" "$2" "$(cat "$3")" "$(date -u +%s)" 600 "$4"' _ \
       "$A" "$D/plan.json" "$D/superso_production.dump.sha256" "$((123 - N))" && echo APPROVAL-OK
     ```
     Replace `N` with the current ledger count.
  5. **Migrate** in the same sandbox:
     ```bash
     R2_SOURCE_ONLY=1 bash -c 'source ./r2_api_deploy.sh; migrate_run -approval "$1"' _ "$A" > "$D/migrate.json"
     ```
     Recheck that the ledger is 123.
  6. In the lock-holding session, type **RETRY**. With the ledger at 123 and the unit stopped, RETRY runs promote (after LOGIN with zero sessions), P5, the backup proof and the R2 start, with rollback B as the fallback.

  Escalate to infra and the Master before step 4. Record every command's output (counts only) as evidence.
- If promote or the first P5 failed after the migration, **rollback B is not valid**. The API stays frozen with the locks held: escalate to the Master and infra, use `RETRY` once the cause is fixed, and release only on their decision. Releasing while the API is stopped lets watch v2 put the site into maintenance within 30–40 s.

## Owner decision: reverse migration

The project has no down migrations. After the window there are two ways forward:
- **(1) Roll forward:** fix R2, or stay on rollback B, and keep the ledger at 123. This is the default.
- **(2) Reverse-migrate:** an owner-approved, separately reviewed change, for example api18's `unmigrate.sql`. It drops the 33 Functions tables and functions and the 10 ledger rows, and is only possible while no Functions row exists (even an owner read writes rate-accounting rows). It is preceded by `rollback_grants.sql` (precondition: unit stopped, locks held, superso_live LOGIN with zero sessions) and followed by R1 with the flag off. This package does **not** implement it.

Restoring the pre-window backup is a third, destructive option (Master Runbook Scenario E). It loses all later writes and needs explicit owner approval.

## Gaps and assumptions (to confirm before the window)
- Confirmed by read-only host reads (25 Dec): the migration env file, systemd 255.4 and `superso-owner-ddl`, the PostgreSQL 18 binaries and the C.UTF-8 locale, the backup unit identity, pg_hba peer and DDL rules. Infra's harness confirmed the PASS line under `-Xqw` byte-exact.
- The restore gate's data directory location differs from the requested `/root/superso-r2/restore-<ts>`, because postgres cannot traverse `/root`. The reports stay there.
