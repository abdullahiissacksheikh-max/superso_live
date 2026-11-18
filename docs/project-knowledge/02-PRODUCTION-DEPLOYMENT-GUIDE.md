# Superso Live production and deployment guide

**Operational snapshot as of November 14, 2026, Africa/Nairobi.** Reported deployment history is distinct from the source audit. Re-establish the active frontend, binary, vhost and database identity before acting. [Project architecture and development](01-PROJECT-MASTER-GUIDE.md).

## 1. Infrastructure and directory map

| Item | Location or identity | Evidence |
|---|---|---|
| GitHub | [abdullahiissacksheikh-max/superso_live](https://github.com/abdullahiissacksheikh-max/superso_live), branch `main` | VERIFIED. Local and remote refs matched `c26f6ed67fd574a6338808ee75e695e244a01db5` during audit. |
| VPS | Ubuntu Linux, `vmi3726906`, `13.140.213.128`, `deploy` SSH user | REPORTED. Earlier infrastructure reports document Ubuntu and key-based access. Active host configuration was outside this audit. |
| Checkout | `/home/deploy/apps/superso_live` with `frontend` and `backend` | REPORTED. Confirm checkout and ownership. |
| Live frontend | `https://superso.live`, root reported as `/home/deploy/apps/superso_live/frontend/dist` | REPORTED. The repository API vhost example carries a different static root for its own fallback. Preserve the effective frontend vhost. |
| Live API | `https://api.superso.live`, upstream `http://127.0.0.1:8080` | VERIFIED in repository template and REPORTED active. |
| API vhost | `/etc/nginx/sites-enabled/superso-api` | REPORTED. Resolve whether it is a symlink and identify all matching includes privately. |
| API binary and unit | `/opt/superso/current/api`, `superso-api.service` | VERIFIED in [unit template](../../deploy/production/superso-api.service) and REPORTED active. |
| API runtime environment | Template references `/home/deploy/.config/superso/api.env` | VERIFIED template. Effective unit and environment path are UNKNOWN. |
| Production DB | Repository targets local PostgreSQL in production. PostgreSQL 18.6 was historically provisioned. | Active DB identity, real Neon data continuity and backup freshness are UNKNOWN. [Migration evidence](../internal/DATABASE_MIGRATION_REPORT.md) |
| Deployment backups | `/home/deploy/backups/superso-deploy-20261114-164246` | REPORTED artifact backup. No verified PostgreSQL backup included. |

```mermaid
flowchart LR
    GH[GitHub main] -->|Approved commit and fast-forward| SRC[VPS source checkout]
    SRC -->|Vite build and staged activation| WEB[Frontend dist]
    SRC -->|Go build and staged activation| API[systemd API binary]
    B[Browser and SDK] --> NG[Nginx HTTPS]
    NG --> WEB
    NG -->|Loopback 8080| API
    API --> DB[(PostgreSQL)]
    API --> EXT[Configured providers]
```

No tracked GitHub Actions workflow establishes automated deployment at this baseline. A push updates GitHub, a pull updates the source, and artifact activation changes runtime independently. Keep a release record with checkout commit, frontend index/asset hashes, intended API commit and hash, running executable hash, Nginx revision, database migration status and time.

## 2. November 14, 2026 deployment and incident

**All operational outcomes in this section are REPORTED.**

1. GitHub main advanced to `c26f6ed`; the VPS pulled the change.
2. Frontend build, Go tests and Go binary build completed. The API vhost upload limit was configured to 4 MiB.
3. The new API binary was activated. The first public health request returned **502**.
4. The previous binary was restored. The immediate local health check returned connection refused. Later systemd/socket checks showed the API listening on 8080. Local health, public health and database readiness then returned 200.
5. The new frontend build was activated. The frontend and API returned 200, and a browser screenshot showed the updated design.

**Reported end state:** frontend from `c26f6ed` live, previous API executable running, 4 MiB ingress limit active, and the newly built binary inactive. Full workflow verification remained open. The artifact backup lists `previous-commit.txt` as `aed3d5b`. Treat that as a recorded prior source reference, pending verification of the old binary provenance. Startup timing is a plausible explanation for the temporary 502. Its root cause was undetermined. Recheck the mixed release before applying any further updates.

## 3. GitHub update and release preparation

A developer reviews and commits changes locally, pushes an approved branch, and integrates through the repository’s review process. The operator selects an exact main commit for deployment. Verify repository and branch identity over approved key-based access. Example login is `ssh deploy@13.140.213.128`; verify host key through the approved operator record.

On the VPS, inspect first. `git fetch` updates remote refs, then compare the intended target. Production-changing commands below are operator runbook examples, to be executed only after approval.

```bash
cd /home/deploy/apps/superso_live
git status --short --branch
git remote -v
git rev-parse HEAD
git fetch origin
git log --oneline HEAD..origin/main
git diff --stat HEAD..origin/main
git log --left-right --oneline HEAD...origin/main
```

Review migration registrations, changed API contracts, environment keys, and proxy changes. Confirm a clean worktree and verified fast-forward before `git pull --ff-only origin main`. If upstream has advanced beyond the approved target, stop and stage exactly the approved commit. If dirty or diverged, obtain operator review or use an isolated release checkout. Preserve local changes. Avoid a reset, forced checkout, or ad hoc merge during a release. Compare current artifacts with a release ledger and binary/asset hashes since Git cannot establish what is running.

## 4. Frontend deployment

1. Confirm the effective Nginx root, current entry point, previous hashed assets, space and build environment. Verify browser-safe `VITE_API_URL` and applicable public build values without printing private config. Check compatibility with the active API, especially response codes relied on by new screens.
2. In a clean staging copy of the approved source, install locked dependencies, build to a distinct destination, and inspect assets and URLs.

```bash
cd /home/deploy/apps/superso_live/frontend
npm ci
npm run build -- --outDir dist-NEW_COMMIT
test -s dist-NEW_COMMIT/index.html
find dist-NEW_COMMIT/assets -maxdepth 1 -type f
sha256sum dist-NEW_COMMIT/index.html
```

3. Confirm referenced JS/CSS exist, build has expected public API destination, and routes render against a compatible staging API. Back up live `dist` with permissions preserved and record its hash. Keep older hashed assets available through cache and rollout overlap.
4. Activate the verified directory according to the effective root. If the operator uses a release symlink, stage the new symlink and atomically rename it on the same filesystem. For a physical `dist` directory, stage siblings and use a managed switch or advance an approved symlink layout in a separate change. Avoid emptying the serving directory in place.
5. Verify HTTPS index, JS/CSS status and types, direct dashboard route fallback, role landing and user flows with approved fixtures. Roll back to the retained previous root if assets fail or new frontend contracts are incompatible. Recheck fresh browser and cached client behavior.

## 5. Go deployment and readiness gate

1. Compare migrations, runtime requirements, and frontend compatibility before building. Use a disposable database and non-production configuration for new-binary checks, including first startup and a second startup against the same disposable schema. Avoid production env files in staging. Go startup runs migrations.
2. Test and compile the exact approved commit for the target architecture. Save provenance and checksums.

```bash
cd /home/deploy/apps/superso_live/backend
go test ./... -count=1
go build -o api-NEW_COMMIT ./cmd/api
file api-NEW_COMMIT
sha256sum api-NEW_COMMIT
go version -m api-NEW_COMMIT
```

3. Confirm backups and migration/rollback review. Resolve the effective unit, release symlink and executable. Keep the previous binary. Stage the new binary beside the real executable or in a new release directory with correct ownership and executable mode. Activate by same-filesystem rename or approved release pointer switch. Preserve the unit and private environment. After operator approval, restart `superso-api.service`.
4. Wait for readiness before changing frontend or declaring the API available. Check process and listeners while polling loopback. A transient non-200 on the first probe alone does not establish failure or root cause.

```bash
systemctl is-active superso-api.service
ss -ltn '( sport = :8080 )'
for attempt in $(seq 1 30); do
  if curl -fsS --max-time 3 http://127.0.0.1:8080/health &&
     curl -fsS --max-time 3 http://127.0.0.1:8080/ready; then
    break
  fi
  if [ "$attempt" -eq 30 ]; then
    printf '%s\n' 'Readiness deadline exceeded. Inspect logs and rollback criteria.'
    exit 1
  fi
  sleep 2
done
curl -fsS --max-time 5 https://api.superso.live/health
curl -fsS --max-time 5 https://api.superso.live/ready
```

5. Verify the running artifact using `systemctl show -p MainPID --value superso-api.service` and a private operator check of `/proc/<pid>/exe` and its checksum. Check restart count and sanitized journal messages. Run functional smoke tests before final release.
6. If startup fails persistently, readiness stays unavailable, or critical behavior regresses, restore the previous binary/release after confirming current schema compatibility, restart with approval, wait for readiness and verify both loopback and public checks. If migrations prevent running the previous binary safely, stop and use the approved database recovery plan.

## 6. Nginx and systemd

[Repository vhost](../../deploy/production/api.superso.live.conf.example) shows TLS cert paths, HTTP redirect and ACME, health routes, `/api/v1`, `/v1` and explicit SDK compatibility aliases. Verify active routing with a private `sudo nginx -T` review. Preserve unrelated vhosts, static roots and forwarding headers. Retain WebSocket upgrade and SSE behavior. Keep HTTPS origin policy exact. The template applies `client_max_body_size 4m;` in the HTTPS API server. Confirm the upload location does not override that limit. A 2 MiB file needs multipart overhead. The Go handler enforces the file limit independently. Preserve the template JSON 413 response and approved-origin CORS when applying its edge handling. Active aliases and JSON edge errors are UNKNOWN. [Upload handoff](../internal/WEBSITE_SETTINGS_UPLOAD_ROOT_CAUSE_AND_FIX.md) · [Nginx directive](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size)

```bash
sudo nginx -t
sudo systemctl reload nginx
systemctl is-active nginx
systemctl status superso-api.service --no-pager
systemctl is-active superso-api.service
sudo journalctl -u superso-api.service -n 60 --no-pager
systemctl show superso-api.service -p FragmentPath -p EnvironmentFiles -p MainPID -p NRestarts
```

Validate before an approved reload. Restrict log and config output to the operator session and share redacted findings. The [unit template](../../deploy/production/superso-api.service) uses `User=deploy`, working directory `/opt/superso/current`, restart on failure, a 5-second retry interval and restrictive umask. `active` confirms systemd state. A listening socket and the application's health and readiness checks establish more.

## 7. Health and functional smoke tests

```bash
curl -fsS --connect-timeout 3 --max-time 5 http://127.0.0.1:8080/health
curl -fsS --connect-timeout 3 --max-time 5 https://api.superso.live/health
curl -fsS --connect-timeout 3 --max-time 5 https://api.superso.live/ready
curl -fsS --connect-timeout 3 --max-time 8 -o /dev/null -w '%{http_code}\n' https://superso.live/
```

Local health checks API reachability from the VPS. Public health adds proxy and TLS. Readiness checks PostgreSQL connectivity, with 503 on a failed ping. HTML 200 confirms delivery. Verify asset contents, correct version, role-specific login and representative read paths. Check browser CORS, authenticated project detail, upload validation and WebSocket handshakes where affected. Use approved staging for edits, publication and provider writes. Readiness alone cannot identify the database or verify row integrity, migrations, authorization, or providers.

## 8. Migration safety, backups and recovery

Review `backend/cmd/api/main.go` migration order, every pending registered SQL batch, and the active `schema_migrations` ledger before startup. [Runner](../../backend/internal/migrations/runner.go) commits the SQL and its ledger entry per migration. A startup failure can leave earlier migrations applied. Inspect backward compatibility, extensions, expected locks and runtime role privileges. Rehearse with representative data in an isolated PostgreSQL environment. Executable rollback does not undo schema changes.

The reported deployment backup contains `frontend-dist`, `api`, `nginx-full.conf`, `nginx-warnings.log`, and `previous-commit.txt`. Verify readability, owner/mode, integrity and ability to restore each artifact. A full Nginx dump may contain confidential data and is sensitive. Retain the previous compatible release, unit files and protected configuration separately from source. Do not overwrite the only rollback copy.

For an approved database backup, verify actual source database and server version through a private operator connection. Use compatible PostgreSQL tools, with credentials supplied through protected configuration. Choose a consistent snapshot and a writer coordination policy if the operation needs a cutover guarantee. Store an encrypted copy off VPS with separately recoverable key material and a checksum. Rehearse restore into an isolated database, compare table and critical row counts, migration ledger, extension state, grants, sequences and application readiness. A dump listing alone does not prove recovery. Establish retention, alerts and measured RPO/RTO with the operator.

```bash
# Run only with approved private libpq service definitions.
pg_dump --dbname=service=APP_BACKUP_SOURCE --format=custom --file=approved-backup.dump
pg_restore --list approved-backup.dump
sha256sum approved-backup.dump
# Restore to an explicitly disposable, pre-created target.
pg_restore --exit-on-error --single-transaction \
  --dbname=service=DISPOSABLE_RESTORE_TARGET approved-backup.dump
```

This archive does not capture cluster roles or global objects by default. Review those separately. During recovery, decide whether post-backup writes need reconciliation before switching database targets. [PostgreSQL pg_dump](https://www.postgresql.org/docs/18/app-pgdump.html) · [Restore rehearsal](../../deploy/production/rehearse-restore.sh) · [Data comparison manifest](../../deploy/production/restore-data-manifest.sql) · [Backup history](../internal/VPS_SECURITY_BACKUP_REPORT.md)

## 9. Troubleshooting

Collect timestamps, active revision, HTTP status, sanitized response code, and whether the request reached the upstream. Record evidence before changing the system. Use the following read-only checks as the first step.

| Symptom | Possible cause and diagnosis | Remediation, rollback and verification |
|---|---|---|
| 502 from public API | No listener, wrong upstream, restart cycle, startup blocked or socket failure. Compare loopback health, `ss -ltn`, unit state, journal and private Nginx config/errors. | Correct the proven configuration or allow the planned readiness window. Roll back on sustained failure with compatible schema. Verify loopback and public health and readiness. |
| 413 | Ingress body limit or application file validation. Inspect effective `nginx -T`, status, JSON error code and CORS privately. | Apply reviewed 4 MiB API request limit where needed, retain the 2 MiB image limit and allowlisted edge CORS. Restore vhost on syntax/routing regressions. Use small and boundary multipart fixtures. |
| 500 or failed provider request | Handler, database, or upstream provider failure. Compare sanitized application error code, journal and ready status. | Fix the identified adapter, data, or environment issue through the approved change process. Roll back if tied to release and previous artifact compatible. Reproduce with matching staging input. |
| Service fails to start | Wrong binary architecture, permissions, environment, bind conflict or migration failure. Use `file`, `stat`, `systemctl show`, `journalctl`, `ss`. | Correct the demonstrated dependency. Preserve evidence if migration partially applied. Restore prior release if compatible and verify readiness. |
| Database connection fails | Server unavailable, wrong private runtime target or grants. Inspect `pg_isready`, loopback listener and redacted application logs. Privately verify effective database and role with approved read-only credentials. | Recover connectivity/credentials or apply the approved database recovery plan. Verify readiness and authorized reads. |
| Nginx validation failure | Wrong include context, duplicate listener/name, missing cert or unreadable paths. Run `sudo nginx -t` and review private config. | Restore saved site/include if needed, validate before reload, confirm TLS, frontend, API and WebSockets. |
| Old frontend or missing assets | Serving wrong root, cached index, missing hashed JS/CSS, partial artifact switch. Compare index refs and hashes to live requests, browser Network, effective root. | Activate verified artifact and retain older hashed assets. Roll back on mixed/missing artifacts. Verify fresh and cached sessions and asset content types. |
| CORS failure | Origin mismatch, error before backend, duplicate headers, rejected preflight. Inspect Network and send approved-origin OPTIONS with expected method/headers. | Fix effective exact-origin policy or edge error response. Preserve credentials and deny unapproved origins. Check POST status and headers on success and errors. |
| Auth failure | Expired or revoked session, wrong OAuth/user token, missing cookie or role/scope. Compare 401/403 and browser domains without logging credentials. | Use correct sign-in role and host and inspect account policy. Avoid weakening authorization. Verify authorized and denied routes plus logout. |
| Image upload failure | File signature, dimensions, 2 MiB cap, opaque proxy 413, missing provider or provider failure. Inspect size, code, request layer and preflight. | Confirm server-side Cloudinary mode, preset and output limits privately. Recheck 4 MiB ingress and all four roles on approved staging. Preserve current branding on failures. |
| Configuration or permissions | Wrong build-time/runtime variable, missing environment file, executable or path ownership. Use `systemctl show`, `stat`, `readlink`, `namei -l` where available. | Correct reviewed ownership or configuration with least privilege. Restore prior artifact/config if broader regression. Recheck readiness and feature-specific behavior. |
| Git conflict or dirty checkout | Local edits, divergence, wrong branch, or an active worktree. Use `git status`, `git worktree list`, and `git log --left-right HEAD...origin/main`. | Stop activation and resolve outside serving checkout. Use clean release staging and verify commit before retrying. |
| Low space or inodes | Retained artifacts, temp files, logs or database growth. Use `df -h`, `df -i` and scoped `du -sh`. | Expand space or prune only approved, verified redundant files. Preserve current and rollback artifacts and backups. Verify headroom before restarting deployment. |

## 10. Security and change controls

Use verified host keys and least-privilege SSH access. Keep PostgreSQL and the upstream port private, and confirm the cloud firewall as well as the host firewall. Keep current certificates and renewals verified. Separate TLS/WSS from any approved Media UDP range. Maintain restrictive permissions for runtime configuration and encrypted backups. Avoid logging bearer values, cookies, provider secrets, query strings carrying socket credentials, uploaded content and private customer data.

A historical review flagged a credential-shaped value in a tracked environment example. Investigate privately and rotate any valid or reused value under approval. Treat the example as a variable-name reference. Preserve signing and encryption key continuity during a routine deployment. Use an explicit rotation plan when keys must change. [Backup and security history](../internal/VPS_SECURITY_BACKUP_REPORT.md)

## 11. Operator checklist and AI handoff

- [ ] Verify live health, effective paths, loaded revisions and database identity.
- [ ] Identify exact target commit, review incoming changes and check clean checkout.
- [ ] Review migration impact and frontend/backend compatibility.
- [ ] Verify previous artifacts, configuration backups and applicable DB recovery evidence.
- [ ] Fast-forward safely after approval, run tests, and build isolated artifacts.
- [ ] Validate config, activate in the reviewed order, and wait for service readiness.
- [ ] Confirm HTTPS assets, API, CORS, representative workflow and healthy logs.
- [ ] Record artifact hashes, release times, open verification and rollback location.
- [ ] Retain backups under policy and update this guide when operations or paths change.

> Read both project knowledge guides. Inspect actual Git, runtime paths, revision and current service checks. Redact secrets and separate reported state from verified evidence. Prepare backups and staging verification before each change. Wait for explicit operator approval between production-changing steps, especially configuration changes, migrations, process restarts, data operations and release activation. Verify after each step. Record rollback criteria and stop when evidence is insufficient.
