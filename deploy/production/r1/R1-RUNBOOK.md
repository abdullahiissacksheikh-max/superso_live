# R1 storage release: production runbook

Status: prepared on 25 December 2026 (ENG-048, execution board item 04). **Nothing in this package has run against any server.** Every step marked [STATE-CHANGING] is a Production change and needs the owner's R1 authorization for that action. This runbook applies the [Master Runbook](../../../docs/operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) phases (backup, activation, verification, watch window, record) to the current host layout. The Master Runbook's `superso-api.service` and `/opt/superso/current` examples describe an older layout. The current service is `superso-owner.service`.

## What R1 is

| Item | Value |
|---|---|
| Release | R1 = PR #17 head `bf98b84c5edb28744bd4ef2b308cae6fd1699f22`. Backend changes are storage-only (7 files). It has **0 migrations**. |
| API artifact | `.run/eng048/r1-bf98b84/out/api-vcs.1`, sha256 `89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb`. It uses the production recipe (`-trimpath`, linux/amd64, CGO off). `go version -m` reports `vcs.revision=bf98b84c…`, `vcs.modified=false`. It was built twice with identical output. |
| Dashboard artifact | `.run/eng048/r1-bf98b84/dist-fe1`. Its manifest `out/dist.sha256` has sha256 `ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67` (6 files). |
| Live now (rollback target) | API `3b1b40010ebc0d70bad5cfe122edcffceaae843c`, exe sha256 `381ed21d918a7f3f5c8e389f5d21516b820c93a6c7751790ec481e649a8e930b`. Dashboard `/opt/superso/owner/3b1b400…-ui-storage2/public`. |
| What R1 fixes | Re-saving the S3 form with a blank secret keeps the stored secret (3848197). A blank secret combined with a changed endpoint or key ID returns 400 (c600d7a). Tenant endpoints on private addresses are refused (G10 test). The dashboard adds the "Saved (leave blank to keep it; re-enter if endpoint or key ID changes)" placeholder (02a955e, ef5f85f) and the S3 endpoint and path-style fields (6d3a35d). |

Dashboard build flags: the R1 bundle has no Functions navigation, route or overview card. The strings `Functions` nav label, `functions/new` and "Manage server functions" are absent. So `VITE_FUNCTIONS_ENABLED` was unset at build time. Its feature fingerprints (`/api/v1` base, Storage, path-style, owner strings) match the deployed `ui-storage2` bundle. The exact build environment is not recorded with the artifact. The browser smoke test below is the confirmation.

## Hazards and how the package handles them

| Hazard | Handling |
|---|---|
| The unit file is pinned. `superso-owner-refresh` refuses to run if `/etc/systemd/system/superso-owner.service` is not sha `8a0da396…`. | The unit file is never edited. ExecStart is replaced by a new drop-in, `superso-owner.service.d/r1-release.conf` (`ExecStart=` reset, then the R1 path). storage-golive used the same mechanism for `storage.conf`. The pin is checked before and after the swap. |
| `storage.conf` (storage live) must survive. | Preflight requires it to exist with exact content. DropInPaths for this unit must be exactly storage.conf, plus r1-release.conf after the swap. The unit environment must still contain `SUPERSO_STORAGE_ENABLED=true`. Its sha is compared before and after. `/v1/storage/buckets` without a key must return 401 (route registered). |
| The Garage nft egress rule (`ip daddr 84.247.188.51 tcp dport 8443 accept`) must survive. agent17 reinstalled `full.nft` without it. | Nothing writes `/etc/superso/limited/full.nft`. On restart, ExecStartPre `superso-api-fence` reloads the table from that file. The script checks for the rule in the file and in the live chain, and compares the file sha and the stateless table listing (`nft -s`) before and after. |
| `next.service.in` hard-codes `SUPERSO_STORAGE_ENABLED=false`. | It is not used. No unit file is rendered. |
| Migrations | R1 has none. `schema_migrations` must be 113 before and after. The runtime role has no CREATE. |
| Database backup | `backup` (also run inside `apply`) does the following. It checks free space first (more than 3 × database size + 2 GiB). It runs `pg_dump -Fc superso_production` (owners and ACLs kept) and `pg_dumpall --globals-only` (roles and grants; contains role password hashes) as `postgres` over the local socket into `/root/superso-r1/backup-<ts>/` (directory 0700, files 0400). It also saves `systemctl cat superso-owner.service` and `nginx -T` there. It checks that the `pg_restore --list` TOC has a TABLE DATA entry for every live table, then records the sha256. If `superso-local-backup.service` exists, it also runs that on-host restic snapshot, as api17 did. The Master Runbook's Phase F isolated-restore rehearsal is not run. It is listed as an owner gate or waiver below. |
| The watchdog (`superso-owner-watch`) rolls the site back to maintenance if its check fails while the locks are free. | Every state-changing command holds `/opt/superso/.release.lock` and `/opt/superso-staging/.release.lock`, so the watchdog and the CRL refresh skip. Before the watchdog's `check()` runs as part of a verification, the script pins the watchdog to watch v2 (sha256 `0c44053b…3df03e`) and the refresh to refresh v2 (`211d538c…f09ea0`). `apply`, `rollback`, `check12-off` and `check12-on` share one failure guard. `apply` and `check12-off` first run their restore automatically. If a restore does not verify, or `rollback`/`check12-on` itself fails, the script keeps holding both locks and prompts for `RETRY` (rerun the restore inside the lock holder and re-verify) or `RELEASE`. |
| CRL refresh timer at :07 and :37 | Restarts and site switches wait until the minute is outside :04–:09 and :34–:39. |
| Owner client trust (trust3a, dual CA). The live `owner-ca.crl` is the old CA's CRL (while the old leaf is valid) followed by the new CA's CRL, so `openssl crl -in` sees only the first block. | The 18:07:28Z expiry hazard of the old refresh was removed by watch v2 and refresh v2 (trust3a, 23 December). Watch v2 verifies the current owner leaf only while it is valid, and an expired leaf never rolls back the API. Preflight reads `new_ca_dir` from `/etc/superso/limited/trust3a.json` and checks four things: the new CA's CRL verifies against the new CA, it is byte-identical to the tail of the live CRL file, its `nextUpdate` is at least 2 h away, and the live bundle plus CRL set verify `owner-current.pem`. Only public CA, CRL and leaf files are read. |
| Secrets | The scripts never read env-file values or key files. Step 5.2 reads env-file key names only, and nothing prints a value. SQL goes to `psql` on stdin (never `psql -f` under runuser). `secret-fp` prints only present/SAME/DIFFERENT. Its fingerprint stays in a root-only file. |
| Failure during apply | An EXIT trap moves the R1 drop-in aside, then runs `daemon-reload` and `reset-failed`, restarts 3b1b400 and runs the full verification. The R1 release directory is kept. NRestarts is recorded before and after the restart and must not change during the settle period. |

## Files

- `r1_api_swap.sh` (`preflight | backup | apply | verify | rollback | check12-off | check12-on | secret-fp`)
- `r1_ui_deploy.sh` (`preflight | apply | verify | rollback`)
- `test_r1_package.py` is the offline self-test. Add `--dry-run` before any command to print its plan without root.

## Order

Times are UTC. Allow about 90 minutes, including the 30-minute watch window. **Run everything on the host inside `tmux` or `screen`.** A dropped SSH connection must not kill `apply`, its automatic rollback, or a lock hold that is waiting for the operator. Keep a second shell open in the same session. While a lock hold is waiting, that shell can run only `verify` and the manual steps, not the scripts' state-changing commands.

### Owner gates and waivers (decide before the window)

The Master takes these to the owner. Each must be either satisfied or explicitly waived, with the decision recorded:
1. **Master Runbook A.1 release manifest** naming `bf98b84c5edb28744bd4ef2b308cae6fd1699f22`, with artifact digests and the rollback target.
2. **Same-candidate Staging evidence.** No Staging deploy of this exact candidate was done. The browser navigation smoke test moved into the production watch window (5.4).
3. **Master Runbook Phase F isolated restore rehearsal.** The package takes a verified `pg_dump` (TOC check and sha) plus globals, but it does not restore into a throwaway cluster.
4. **User notice (Master Runbook A.4)** for the short API restarts. Check 12's two extra restarts drop realtime connections and disable storage for every tenant while it runs.

### 0. Before the window (workstation, read-only)

1. Get the owner's R1 authorization for: API swap, dashboard switch, live checks 10 and 12 (check 12 only if O-S3 is approved), and the rollback if needed.
2. Confirm that PR #17 head is still `bf98b84c…` and that the package commit is the reviewed one.
3. Verify the artifacts and run the self-test:
   ```bash
   A=.run/eng048/r1-bf98b84; P=deploy/production/r1
   shasum -a 256 $A/out/api-vcs.1 $A/out/dist.sha256        # 89c84fe2…, ecc6347b…
   (cd $A/dist-fe1 && shasum -a 256 -c ../out/dist.sha256)
   go version -m $A/out/api-vcs.1 | grep -E 'vcs.revision|vcs.modified|GOOS|GOARCH'
   R1_ARTIFACTS=$PWD/$A python3 -I $P/test_r1_package.py   # 28 tests, 0 failures
   ```

### 1. Stage [STATE-CHANGING, files only; live traffic unaffected]

Use the established operator SSH invocation (`SSH=(…)` in `.run/eng048/api17/deploy17.sh`):
```bash
S=$(mktemp -d); mkdir "$S/dist"
cp $A/out/api-vcs.1 "$S/api"; cp $A/out/dist.sha256 "$S/dist.sha256"; cp -R $A/dist-fe1/. "$S/dist/"
cp $P/r1_api_swap.sh $P/r1_ui_deploy.sh "$S/"
tar -C "$S" -cf - . | "${SSH[@]}" 'set -euo pipefail; umask 077; test "$(hostname)" = vmi3850216;
  test ! -e /var/lib/superso-r1-stage; install -d -m 0700 /var/lib/superso-r1-stage;
  tar --no-same-owner -C /var/lib/superso-r1-stage -xf -; chown -R root:root /var/lib/superso-r1-stage;
  sha256sum /var/lib/superso-r1-stage/api /var/lib/superso-r1-stage/dist.sha256 /var/lib/superso-r1-stage/r1_*.sh'
```
Compare the printed digests with step 0 and with `shasum -a 256 $P/r1_*.sh`.

### 2. Preflight (host, read-only)

```bash
cd /var/lib/superso-r1-stage
bash r1_api_swap.sh preflight      # also records baseline hashes in /root/superso-r1/record-<ts>.env
bash r1_ui_deploy.sh preflight
```
Stop if any check fails. Do not work around a failed check.

### 3. API swap [STATE-CHANGING, one short API restart]

```bash
bash r1_api_swap.sh apply
```
This runs preflight, the backup (record the printed path and sha256), the install of `/opt/superso/owner/bf98b84c…/api` (0555 root, sha checked), the drop-in, `daemon-reload` and the restart. After that it checks: InvocationID changed, unit, storage.conf, full.nft and the nft table unchanged, migrations 113, exe sha `89c84fe2…`, `/health` and `/ready` locally and through nginx, storage 401, and the watchdog check. It then waits 30 s and checks that the InvocationID has not changed again. Any failure rolls back to 3b1b400 automatically.

Then run `bash r1_api_swap.sh verify`.

### 4. Dashboard switch [STATE-CHANGING, static files]

Do this only after step 3 has passed. The new dashboard text promises that a blank secret is kept, and only the R1 API keeps that promise.
```bash
bash r1_ui_deploy.sh apply && bash r1_ui_deploy.sh verify
```

### 5. Post-deploy live checks (owner session, with the owner client certificate)

Run these in order. Run `bash r1_api_swap.sh verify` just before 5.1. **If verify does not pass, do not save any S3 form**, because 3b1b400 would wipe the stored secret.

**5.1 Secret preservation, keep case (`eng048-acceptance`)**
1. Host: `bash r1_api_swap.sh secret-fp record <eng048-acceptance project UUID>`. It must print `secret present: true`.
2. Owner: open Storage → Providers → S3. The secret field shows "Saved (leave blank to keep it; re-enter if endpoint or key ID changes)". Change nothing and leave the secret blank. Click Save Configuration. Expect success ("provider config saved").
3. Host: `bash r1_api_swap.sh secret-fp compare <uuid>`. Expect `SAME`.
4. Confirm storage still works: the owner uploads and downloads one small file in that project, or the master reruns the SDK acceptance `./run.sh` (full mode; ENG-048-SF SDK row).

**5.2 Check 10 (G10 / O-S2): private tenant endpoints. This is a configuration check, not a live discriminator.**
A failed upload to `https://127.0.0.1:3900` proves nothing. `full.nft` already rejects uid 997 traffic to 127.0.0.0/8, except :5432 and 127.0.0.53:53. Port 3900 speaks plain HTTP. The SDK reports a generic 500 for any failure. So the upload fails whether or not the guard works.

The evidence for check 10 is three facts together:
1. The opt-in key is absent. On the host, check key names only:
   ```bash
   for f in $(systemctl show -p EnvironmentFiles --value superso-owner.service | grep -o '/[^ ]*'); do
     awk -F= '/^(export )?[A-Z0-9_]+=/{sub(/^export /,"");print $1}' "$f"; done | grep -c '^STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS$'   # must print 0
   systemctl show -p Environment superso-owner.service | grep -c STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS                           # must print 0
   ```
   This is the Master Runbook's key-names-only pattern. It never prints values.
2. The R1 code reads only that key to allow private endpoints (`AllowPrivateEndpoint: os.Getenv("STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS") == "true"`, `backend/internal/modules/storage/service/storage_service.go:960` at bf98b84).
3. The bf98b84 unit test `TestTenantEndpointCannotReachPrivateAddress` (`backend/internal/modules/storage/provider/s3/private_endpoint_test.go`) passes, and fails under mutation (ENG-048-SF G10).

Optional live discriminator (owner option, not required). Use a throwaway project, never `eng048-acceptance`, with dummy key ID and secret values (**never the Garage credentials**). Save the S3 endpoint `http://127.0.0.1:5432`, which nft permits, and try one upload. It must fail. Then confirm that the PostgreSQL log has **no** `invalid startup packet` (or similar protocol-error) entry at that time. No entry means the request never reached the socket, so the guard refused it before any connection. Record the time window and the result of the log search, not log contents that belong to other sessions.

The throwaway project's S3 row is also used by 5.3. Save it with dummy values even if the owner skips the discriminator.

**5.3 Secret preservation, refusal case (same throwaway project)**
1. Host: `bash r1_api_swap.sh secret-fp record <throwaway UUID>`.
2. Owner: change the endpoint (for example from the saved value to `https://198.51.100.10:3900`), leave the secret blank and save. Expect **400** `VALIDATION_ERROR` "secret required when the endpoint or access key changes".
3. Owner: restore the endpoint, change only the Access Key ID, leave the secret blank and save. Expect **400** again.
4. Host: `secret-fp compare <throwaway UUID>`. Expect `SAME` (nothing was written).

**5.4 Browser navigation smoke (Functions hidden)**
In the owner browser, on superso.live:
1. Sign in. Open the projects list, open a project, and visit each sidebar section (ProjectLayout at bf98b84): Overview, API Keys, Authentication, Database, Realtime, Media, Storage (including Providers), Notifications, Payment Gateways, AI Gateway, Analytics, Settings.
2. The sidebar and the Overview service cards have **no Functions entry**. Opening `/…/projects/<id>/functions` directly shows no Functions page. The router has no such route.
3. The S3 provider form shows the endpoint and path-style fields.
4. The browser console shows no errors on these pages, and no request returns 5xx.
5. Record a screenshot of the sidebar and the S3 form.

**5.5 Live check 12 (G12 / O-S3): storage disabled, and the delete fence holds.** Run this only if the owner approved O-S3. Otherwise record the risk acceptance (local `TestStorageGate`).
1. Prerequisite for the fence part: a throwaway project with at least one row in `storage_files`, `storage_uploads` or `storage_upload_intents`. The failed upload in the optional 5.2 discriminator may have left one. Check it read-only with a count query on stdin. If there is no such project, do the disable/enable part only and record the fence as risk-accepted.
2. `bash r1_api_swap.sh check12-off`. This restarts with `SUPERSO_STORAGE_ENABLED=false` through a temporary drop-in. `/v1/storage/buckets` must return **404**, health and the watchdog must pass, and the exe must still be R1. It restores automatically on failure. If that restore does not verify, the locks stay held at a `RETRY`/`RELEASE` prompt. **Storage is down for every tenant until step 4, so keep this short.** Both restarts (off and on) drop realtime and WebSocket connections, so give the user notice first (Master Runbook A.4).
3. Owner: try to delete that throwaway project. It must fail ("storage cleanup unavailable"). The project and its storage rows remain (count query again).
4. `bash r1_api_swap.sh check12-on`. This removes the override and restarts. Storage must return 401, all invariants must pass, and the new InvocationID is saved for the watch window.

### 6. Watch window: at least 30 minutes after the last restart

Every 5 minutes:
```bash
bash r1_api_swap.sh verify      # includes: no restart since apply/check12-on (InvocationID)
bash r1_ui_deploy.sh verify
test -f /etc/superso/limited/live   # the watchdog has not rolled the site back
```
Also check the nginx error log for upstream errors since the swap, and the api.superso.live access log for 5xx responses (log paths come from `nginx -T`). The API's own stdout and stderr go to null, so nginx and the probes are the signal.

Roll back (below) if any of these happen: verify fails; the InvocationID changes; 5xx responses appear on `/v1/storage/*` or on the dashboard API; a storage upload fails for `eng048-acceptance`; the owner reports a UI error.

### 7. Evidence to record

Record this in ENG-048 and ENG-048-SF, a release manifest under `releases/`, the release registry, PROJECT_STATUS and the handover, and label it as live evidence:
- the authorization reference, the owner gate and waiver decisions, the operator and the UTC times of each step
- the `main` fast-forward to `bf98b84c…` (PR #17), which needs separate merge authorization
- the staged digests (api, dist manifest, both scripts) and the package commit
- `/root/superso-r1/record-<ts>.env` values: preflight and R1 InvocationIDs, full.nft sha, stateless nft table sha, storage.conf sha, NRestarts before and after, backup path, dump sha256, globals sha256 and table count, result
- the restic unit result, if one ran
- the output of each `verify`, including the counts and timestamps of the watch-window runs
- the 5.1–5.5 results: HTTP statuses, `SAME` lines, the check-10 failure message, the check-12 404/401 and the fence result (or the risk acceptance), and the browser screenshots
- the final state: ExecStart, DropInPaths, site root lines, kept rollback directories
- SDK impact: JS none, Flutter none (wire contract unchanged; ENG-048-SF). Skills: none.

## Rollback

Prefer the smallest rollback, but **an API rollback always includes the dashboard rollback**. The R1 dashboard tells the owner that a blank secret is kept, and 3b1b400 wipes it instead. After an API rollback, never re-save an S3 form without re-entering the secret.

| Situation | Commands (root, in `/var/lib/superso-r1-stage`) |
|---|---|
| Dashboard only (blank page, UI error, API healthy) | `bash r1_ui_deploy.sh rollback`. This switches the two root lines back to `3b1b400…-ui-storage2/public`, then runs nginx -t, reload and the watchdog check. |
| API problem | `bash r1_ui_deploy.sh rollback`, then `bash r1_api_swap.sh rollback`. The API rollback moves `r1-release.conf` (and any check-12 override) to `/root/superso-r1/`, runs `daemon-reload`, restarts 3b1b400 and verifies exe sha `381ed21d…`, storage.conf, the nft rule, migrations 113, health, storage 401 and the watchdog. |
| check12-off left storage disabled (its own restore verified nothing and you released) | `bash r1_api_swap.sh check12-on`. If that fails, it holds the locks at the prompt: type `RETRY`. If it still fails, first start `bash r1_api_swap.sh rollback` in a second tmux/screen shell (it waits up to 30 s for the locks), then type `RELEASE` in the holding shell, so the rollback takes the locks before watch v2 can act (watch v2 may switch to maintenance within 30–40 s of an unlocked, unverified state). |
| A restore did not verify (the script is holding the locks) | The script prints its PID, the new-CA CRL `nextUpdate` deadline and a `RETRY`/`RELEASE` prompt. **While it holds the locks, none of this package's state-changing commands (`apply`, `rollback`, `check12-on`, `check12-off`) can run from another shell: they wait 30 s for the locks and fail.** From a second tmux/screen shell you can run only read-only checks and the manual steps. `bash r1_api_swap.sh verify` applies to check-12 holds (it checks the R1 state); after a failed `apply` or `rollback` the target is 3b1b400, so use the manual inspections instead: inspect `systemctl show -p ExecStart,DropInPaths superso-owner.service`, `ls /etc/systemd/system/superso-owner.service.d/` and `nft list chain inet superso_api_full local_out`; move a stray drop-in (`r1-release.conf` or `zz-r1-check12.conf`) to `/root/superso-r1/`; run `systemctl daemon-reload`; run `systemctl restart superso-owner.service`. Then type `RETRY` at the prompt. The script reruns the same restore inside the lock holder and re-verifies. It releases the locks only after the restore verifies, or when you type `RELEASE`. `kill <pid>` also releases. The target state is the unit ExecStart (3b1b400) with storage.conf as the only drop-in for a rollback, or R1 with storage.conf and r1-release.conf for check 12, plus the Garage rule present and full.nft unchanged. Do not hold past the printed CRL deadline: the CRL refresh cannot run while the locks are held, and an expired CRL makes the watchdog check fail as soon as they are released. Once the locks are released, watch v2 may run its full rollback within about 30–40 s if its check fails: it switches the site to maintenance, disables the service and sets `superso_live` NOLOGIN. Do not run the watchdog's own `rollback`. Keep the evidence. |

The R1 release directories (`/opt/superso/owner/bf98b84c…` and `…-ui-r1`), the backup and the staged files are kept. The database is never restored for R1, because nothing in R1 writes the schema.

## Open items (not determined by this package)

- That the host runs watch v2 and refresh v2 with the pinned digests, and that `trust3a.json` has the `new_ca_dir` field (taken from the trust3a installer source). If either does not hold, preflight fails safely before any change.
- The exact output format of `nft list` for the Garage rule (the pattern used is `84.247.188.51 tcp dport 8443 accept`). storage-golive only matched `dport 8443 accept`. A format mismatch fails preflight safely and does not cause a partial apply.
- That `superso-local-backup.service` still exists and succeeds. The script uses it only if the unit exists.
- That `/v1/storage/buckets` returns 404 when storage is disabled. This is inferred from route registration, and check12-off fails safely and restores storage if the status differs.
- The R1 dashboard build environment, other than the Functions flag. Bundle fingerprints match the deployed build.
- R2 must later replace `r1-release.conf` with its own ExecStart drop-in, or fold it into its reviewed unit change, and keep storage.conf and the Garage rule.
