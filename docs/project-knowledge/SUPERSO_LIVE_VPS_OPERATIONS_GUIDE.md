# Superso Live — VPS Operations, Deployment & Recovery Guide

**Document date:** 2026-11-14
**Purpose:** A self-contained handoff/runbook for the owner or a new ChatGPT/Codex/Claude session.
**Language:** Somali with technical English commands.
**Status:** Based on terminal outputs and screenshots shared in the deployment conversation. This document does **not** claim to be a live audit of the VPS.

> **IMPORTANT:** Production is serving a **new frontend** from commit `c26f6ed`, but the **old backend binary** was restored after a 502 during the attempted backend update. Do not assume both are at the same revision. Do not restart/redeploy the backend merely because its new binary exists. Test and diagnose before touching production.

---

## 1. Server & architecture

| Item | Known value / status |
|---|---|
| VPS public IP | `13.140.213.128` |
| SSH login | `deploy@13.140.213.128` |
| Linux hostname | `vmi3726906` |
| Operating system | Ubuntu Linux (exact release not verified in this conversation) |
| Application | Superso Live / Superso Core |
| Frontend domain | `https://superso.live` |
| Backend domain | `https://api.superso.live` |
| GitHub repository | `abdullahiissacksheikh-max/superso_live` |
| Git branch | `main` |
| Last pulled repo commit | `c26f6ed` (2026-11-14 deployment) |
| Frontend | React / TypeScript / Vite |
| Backend | Go / Fiber |
| Database | PostgreSQL; DB connection details deliberately not included |
| Reverse proxy | Nginx, HTTPS certificates managed by Certbot |
| Backend listener | `127.0.0.1:8080` via Nginx (process was observed listening on `0.0.0.0:8080`; see security note) |
| Backend service | `superso-api.service` |
| VPS project checkout | `/home/deploy/apps/superso_live` |
| Production API binary | `/opt/superso/current/api` |
| Nginx frontend document root | `/home/deploy/apps/superso_live/frontend/dist` |
| API Nginx site file | `/etc/nginx/sites-enabled/superso-api` |

**Architecture overview**

```text
Browser
  ├── https://superso.live
  │     └── Nginx → /home/deploy/apps/superso_live/frontend/dist
  └── https://api.superso.live
        └── Nginx HTTPS → http://127.0.0.1:8080
              └── systemd superso-api.service
                    └── /opt/superso/current/api (Go/Fiber)
                          └── PostgreSQL + configured external services
```

The exact PostgreSQL host, database name, secrets, TLS file paths, firewall settings and external integrations must be checked privately on the VPS; they are not documented here.

---

## 2. Current verified production state (as of last conversation outputs)

| Component | State | Evidence |
|---|---|---|
| Frontend build from `c26f6ed` | **LIVE** | `dist-c26f6ed` was renamed to `dist`; website returned HTTP 200; browser screenshot showed the redesigned Project Overview |
| Previous frontend | **Preserved** | Renamed to `frontend/dist-pre-c26f6ed` during switch |
| Previous API binary | **RUNNING after rollback** | systemd active; local `/health`, public `/health`, `/ready` each HTTP 200 |
| New API binary `api-c26f6ed` | **BUILT, NOT LIVE** | Go build/test passed, but attempted production activation returned 502; old API binary restored |
| Nginx upload request limit | **ACTIVE** | `client_max_body_size 4m;` verified in HTTPS API server block, `nginx -t` passed, Nginx reloaded |
| PostgreSQL readiness | **PASS at last check** | `https://api.superso.live/ready` returned `{"database":"ok","status":"ok"}` |
| Full functional test | **NOT COMPLETED** | Browser showed new dashboard, but login/logout, uploads, admin features and full regression suite not yet verified |

**Do not confuse HTTP 200 on the homepage with all features working.**

### Last successful health check output

```text
GET http://127.0.0.1:8080/health  → HTTP 200
GET https://api.superso.live/health → HTTP 200
GET https://api.superso.live/ready  → HTTP 200

/health: {"app":"Superso Core","status":"ok"}
/ready:  {"database":"ok","status":"ok"}
```

---

## 3. Key paths and their roles

```text
/home/deploy/apps/superso_live/
├── frontend/
│   ├── src/                    # Frontend source code
│   ├── dist/                   # CURRENT LIVE frontend (new c26f6ed build)
│   └── dist-pre-c26f6ed/      # Previous frontend kept for rollback
├── backend/
│   ├── cmd/api/main.go         # Go API entry point, migrations, health routes
│   ├── internal/               # Backend modules
│   └── api-c26f6ed            # New compiled binary, NOT live after rollback
└── deploy/                     # Deployment examples, not necessarily live config

/opt/superso/current/api        # CURRENT LIVE API binary (restored older version)
/etc/systemd/system/superso-api.service
/etc/nginx/sites-enabled/superso-api
/home/deploy/backups/superso-deploy-20261114-164246/
```

The backup directory was previously verified at about 32 MB, with:

```text
frontend-dist/
api
nginx-full.conf
nginx-warnings.log
previous-commit.txt
```

The previous Git commit recorded in `previous-commit.txt` was `aed3d5b`. **This backup was not a PostgreSQL database backup.** A complete disaster-recovery plan must also cover the database and external storage.

There was also an older untracked directory `frontend/dist-before-live-switch/`; do not delete it without reviewing its contents.

---

## 4. How to connect to the VPS

On Mac Terminal:

```bash
ssh deploy@13.140.213.128
```

If an SSH key is configured, it may be used automatically. Do not paste private SSH keys, passwords or `.env` files into AI chats.

After login:

```bash
pwd
hostname
cd /home/deploy/apps/superso_live
git status --short --branch
git log -1 --oneline
```

**Terminal tip:** `deploy@vmi3726906:~/apps/superso_live$` is the terminal prompt, **not a command**. Never copy the prompt into the terminal. If `git diff` opens a pager with `:` at the bottom, press **Q** once to exit. Prefer `git --no-pager diff ...`.

---

## 5. Safe GitHub → VPS update workflow

**Principle:** Git pull only updates the source checkout. It does **not** automatically activate a new production frontend or backend. Use separate build, verification, backup and activation steps.

### A. Before pulling

```bash
cd /home/deploy/apps/superso_live

git status --short --branch
git log -1 --oneline
git remote -v

git fetch origin main
git --no-pager log --oneline HEAD..origin/main
git --no-pager diff --stat HEAD..origin/main
```

Review changed files and understand whether updates affect frontend, backend, database migrations, infrastructure, environment variables or dependencies. **Do not blindly run `git reset --hard`, `git clean -fd`, or overwrite untracked production files.**

If the working tree is clean and the incoming commit is approved:

```bash
cd /home/deploy/apps/superso_live
git pull --ff-only origin main
git log -1 --oneline
```

If Git refuses due to local changes, **stop and inspect**; do not force it.

### B. Review differences and potential migrations

```bash
cd /home/deploy/apps/superso_live

git --no-pager diff --name-status OLD_COMMIT NEW_COMMIT -- backend

git --no-pager diff --name-status OLD_COMMIT NEW_COMMIT -- frontend

git --no-pager diff --name-status OLD_COMMIT NEW_COMMIT -- \
  backend/internal/migrations \
  'backend/internal/modules/*/migrations'
```

Replace `OLD_COMMIT` and `NEW_COMMIT` with **actual Git commit IDs**. This is a review step, not proof of schema safety. Check migration registration, startup behavior and DB backup before restarting a new API.

### C. Build frontend without replacing live files

```bash
cd /home/deploy/apps/superso_live/frontend
npm ci
npm run build -- --outDir dist-NEW_COMMIT

test -f dist-NEW_COMMIT/index.html
ls -lh dist-NEW_COMMIT/index.html
```

Use the actual commit ID instead of `NEW_COMMIT`. `npm ci` is appropriate when a valid lockfile is present; inspect project scripts first if uncertain. Confirm production build-time environment variables before building. Avoid exposing their values in chat.

### D. Build and test backend, but do not activate yet

```bash
cd /home/deploy/apps/superso_live/backend
go test ./... -count=1
go build -o api-NEW_COMMIT ./cmd/api
file api-NEW_COMMIT
ls -lh api-NEW_COMMIT
```

A passing build and tests do not guarantee the new API will start in production. Check config, dependencies, migrations and health behavior. **Do not run the compiled binary manually against the production database as an experiment**: startup may execute migrations or background work.

### E. Back up before any production switch

Example safe directory creation:

```bash
BACKUP="/home/deploy/backups/superso-deploy-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$BACKUP"
cp -a /home/deploy/apps/superso_live/frontend/dist "$BACKUP/frontend-dist"
cp -a /opt/superso/current/api "$BACKUP/api"
printf '%s\n' "$BACKUP"
```

The above covers frontend and binary only. Back up current Nginx/systemd config as appropriate, and arrange a **verified PostgreSQL backup** before any database-affecting deployment. Do not include credentials in publicly shared archives.

### F. Frontend activation — only after compatibility review

The 2026-11-14 deployment used:

```bash
cd /home/deploy/apps/superso_live/frontend
mv dist dist-pre-c26f6ed
mv dist-c26f6ed dist
```

This worked but creates a brief gap between the two renames. **For future releases, prefer a tested atomic symlink-based release approach**, after first checking and planning the Nginx root and permissions. Do not change the existing production layout ad hoc.

For a future deployment using the existing layout, choose a **unique** previous-build directory and verify it does not already exist before renaming. Never overwrite `dist-pre-c26f6ed`.

After activation:

```bash
curl -fsS -o /dev/null -w 'Website HTTP: %{http_code}\n' https://superso.live
curl -fsS -o /dev/null -w 'API HTTP: %{http_code}\n' https://api.superso.live/health
```

Also open the website in a browser and verify login, navigation, network calls and expected new UI. A browser hard refresh on Mac Chrome is `Cmd + Shift + R`.

### G. Backend activation — **DO NOT blindly reuse the failed procedure**

The attempted update from the old API binary to `backend/api-c26f6ed` involved:

```text
copy new binary to /opt/superso/current/api.new
chmod 755
rename api.new to api
sudo systemctl restart superso-api.service
```

The immediate public `/health` check returned HTTP 502. The old binary was then restored from backup and subsequent health checks returned HTTP 200. **Root cause of the transient 502 was not established.** A startup readiness delay is one plausible explanation, not a verified fact.

Before attempting another API update:

1. Inspect service configuration and runtime requirements without exposing secrets.
2. Review startup logs around the earlier 502, especially migrations, startup time and bind errors.
3. Ensure a recent binary **and database** backup, with a tested rollback plan.
4. Schedule a maintenance window if downtime risk matters.
5. Use bounded readiness polling after restart rather than interpreting a single immediate `curl` as final failure.
6. Keep frontend/API compatibility in mind; avoid changing a healthy production service solely to make versions match.

**No approved one-line backend restart/deploy command is given here because the 502 was not fully diagnosed.**

---

## 6. Health, logs & diagnostics (read-only)

### Service health

```bash
systemctl is-active superso-api.service
sudo systemctl status superso-api.service --no-pager -l
sudo journalctl -u superso-api.service -n 80 --no-pager
```

### Port and API health

```bash
sudo ss -ltnp | grep -E ':(8080|8081|3000|8000)\b' || true
curl -i --max-time 10 http://127.0.0.1:8080/health
curl -i --max-time 10 https://api.superso.live/health
curl -i --max-time 10 https://api.superso.live/ready
```

**Interpretation:**

- `active (running)` means the service process is running, not necessarily ready to serve traffic.
- `HTTP 200 /health` means the API answered the health route.
- `HTTP 200 /ready` means its database readiness check passed at that moment.
- `curl: (7) Failed to connect` means no successful TCP connection to that address/port at the time.
- `502 Bad Gateway` means Nginx did not receive a valid response from its upstream. Diagnose with timestamps and logs; do not assume a single cause.
- SSH disconnect after an error is not itself proof the VPS crashed.

### Nginx

```bash
sudo nginx -t
systemctl is-active nginx
sudo grep -n 'client_max_body_size' /etc/nginx/sites-enabled/superso-api
```

The production API HTTPS server block had `client_max_body_size 4m;` on line 4, and `listen 443 ssl` on line 23 when verified. After the config change, `sudo systemctl reload nginx` succeeded and the active config showed the 4m limit. Do **not** add this directive only to the HTTP redirect block.

Nginx reload, **only after validating a deliberate config change**:

```bash
sudo nginx -t && sudo systemctl reload nginx
```

### Logs and secrets

System logs can contain request identifiers, project IDs, email addresses or sensitive URLs. Redact sensitive values before sharing. Do not publish private `.env` values, DB URLs, API tokens, TLS private keys or SSH keys.

---

## 7. Website image uploads: what changed

Backend changed files between `aed3d5b` and `c26f6ed`:

```text
backend/internal/modules/admin/routes/website_assets.go
backend/internal/modules/admin/routes/website_settings_integration_test.go
```

In `website_assets.go`, the observed diff changed many error responses from generic `response.Error(...)` to `response.CodedError(...)`, adding identifiers such as:

```text
WEBSITE_IMAGE_INVALID_MULTIPART
WEBSITE_IMAGE_TOO_LARGE
WEBSITE_IMAGE_READ_FAILED
WEBSITE_IMAGE_INVALID
WEBSITE_IMAGE_STORAGE_UNCONFIGURED
WEBSITE_IMAGE_STORAGE_TIMEOUT
WEBSITE_IMAGE_STORAGE_FAILED
WEBSITE_IMAGE_SAVE_FAILED
```

The observed upload success response remained `response.Success(..., "Image uploaded", {id, url})`; the route structure was not shown changing in that diff.

Frontend file `frontend/src/services/websiteSettings.ts` improved handling of 413 and network errors. The old backend remains live and may not emit the new coded errors, so **some error wording may differ**.

The application image size limit seen in the code was **2 MiB**, while Nginx request-body limit was configured to **4 MiB** to allow multipart overhead. These are different limits. An end-to-end image upload test has **not** yet been reported as passing.

---

## 8. Rollback / recovery

### A. Frontend rollback (manual; only if needed)

First verify the old build exists and identify a safe unique holding path:

```bash
cd /home/deploy/apps/superso_live/frontend
ls -ld dist dist-pre-c26f6ed
```

If you deliberately need to revert the frontend and both paths exist, **do not overwrite existing folders**. Example, assuming the destination name is unused:

```bash
cd /home/deploy/apps/superso_live/frontend
test -d dist
test -d dist-pre-c26f6ed
test ! -e dist-failed-rollback
mv dist dist-failed-rollback
mv dist-pre-c26f6ed dist
curl -fsS -o /dev/null -w 'Website HTTP: %{http_code}\n' https://superso.live
```

This can create a brief interruption between renames. Use a controlled maintenance procedure for critical uptime. Browser-check afterward. If any prerequisite fails, stop; do not force-delete.

### B. Backend rollback reference

The previous successful rollback used the saved binary:

```text
/home/deploy/backups/superso-deploy-20261114-164246/api
```

It was copied to `/opt/superso/current/api.rollback`, permissions set to 755, then renamed over `/opt/superso/current/api`, followed by `sudo systemctl restart superso-api.service`. The old API eventually returned HTTP 200 for local/public health and readiness. **Do not repeat this unless a new deployment truly failed and the backup matches the current database schema.** Binary rollback cannot reverse migrations.

### C. Database restore

**Not documented / not tested.** Before a risky migration or production release, establish a real PostgreSQL backup, retention policy, encryption and tested restore procedure. Never infer that the 32MB application backup includes database data.

---

## 9. Security and operational cautions

- SSH key, password, API secrets, `.env`, PostgreSQL credentials and private certificates: **never paste into chat or GitHub**.
- The API process was seen listening on `0.0.0.0:8080`, while Nginx proxies to `127.0.0.1:8080`. Verify firewall exposure (`ufw`, cloud firewall) before assuming port 8080 is private. **Do not change bind/firewall rules blindly.**
- `git pull` alone does not update the live compiled Go binary or Vite build.
- Do not use `sudo systemctl restart` as a generic fix for every 502; check logs and readiness.
- Do not delete old builds/backups until new deployment passes functional checks and retention requirements.
- Keep a known-good release, database backup and clear rollback procedure.
- Prefer staging/canary testing for backend changes that run startup migrations.
- Avoid publishing screenshots with session tokens, project secrets or user data.
- Do not run unreviewed migrations or destructive database commands.

---

## 10. Pending functional acceptance checklist

- [x] New frontend visible on production (browser screenshot)
- [x] Website root returned HTTP 200
- [x] API `/health` returned HTTP 200 after backend rollback
- [x] Database `/ready` returned HTTP 200 after rollback
- [x] Nginx upload body limit 4m active
- [ ] Login and logout tested on new frontend
- [ ] Dashboard navigation across modules tested
- [ ] Project settings and API key workflows tested
- [ ] Admin website settings tested
- [ ] Image upload (PNG/JPEG/WebP, <=2MiB) end-to-end tested
- [ ] Oversize image/error message handling tested
- [ ] Light mode and dark mode tested
- [ ] Browser network/console errors reviewed
- [ ] Mobile responsiveness tested
- [ ] New backend `c26f6ed` investigated and optionally deployed
- [ ] PostgreSQL backup/restore procedure documented and tested
- [ ] API port exposure reviewed

**Note:** The screenshot of Project Overview demonstrates that a page rendered and displayed project data; it does not by itself certify every workflow.

---

## 11. Known deployment incident — 2026-11-14

**Sequence:**

1. Repo `main` updated to commit `c26f6ed` on VPS.
2. Frontend build to `frontend/dist-c26f6ed` succeeded.
3. Go `go test ./... -count=1` and `go build` succeeded.
4. Production backup created at `superso-deploy-20261114-164246`.
5. Nginx API HTTPS `client_max_body_size 4m;` added, validated and reloaded.
6. New Go binary placed at `/opt/superso/current/api`, service restarted.
7. `systemctl is-active` reported active, but an immediate public `/health` returned 502; SSH session then closed.
8. Old binary restored from backup and service restarted.
9. An immediate local `/health` request initially failed to connect; SSH session again closed.
10. Later systemd logs showed `active (running)`, API PID 159299, port 8080 listening, and successful HTTP 200/201 database requests.
11. Subsequent local `/health`, public `/health` and `/ready` all returned HTTP 200.
12. Frontend new build renamed to `dist`, previous `dist` saved as `dist-pre-c26f6ed`.
13. Public website and API returned HTTP 200, and browser screenshot confirmed new Project Overview design live.

**What is known:** The old API was successfully restored and became healthy. The new frontend is live.

**What is NOT known:** Why the new API returned 502 at the first check. The logs captured after rollback show the restored API working, not the failed new API's complete startup sequence. Avoid claiming the new binary is broken or that timing was definitely the cause.

---

## 12. Handoff prompt for a new AI chat

Copy this into a new chat **alongside this Markdown file**:

> Waxaan maamulaa Superso Live production VPS (`deploy@13.140.213.128`). Fadlan akhri dhammaan `SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md` ka hor intaadan amar bixin. Waxaan rabaa inaad i hagto **hal tallaabo markiiba**, adigoo marka hore siinaya read-only verification, ka dibna sugaya output-kayga. Frontend cusub `c26f6ed` waa LIVE, backend-ka hadda waa kii hore ee rollback-ka lagu soo celiyey, `/health` iyo `/ready` waxay ugu dambayn ahaayeen HTTP 200. Ha restart-gareyn backend-ka, ha samayn database migration, ha beddelin Nginx, hana tirtirin backups ilaa aad si cad u sharaxdo sababta, halista iyo rollback-ka. Haddii aad rabto GitHub update cusub, marka hore hubi git status, diff, tests, build, backups, API/frontend compatibility iyo production health. Ha sheegan wax aad server-ka ka xaqiijin weyday.

---

## 13. Quick reference commands

```bash
# SSH from Mac
ssh deploy@13.140.213.128

# Repo status
cd /home/deploy/apps/superso_live
git status --short --branch
git log -1 --oneline

# Check for remote updates WITHOUT pulling
git fetch origin main
git --no-pager log --oneline HEAD..origin/main

# Production health
systemctl is-active superso-api.service
systemctl is-active nginx
curl -i --max-time 10 https://api.superso.live/health
curl -i --max-time 10 https://api.superso.live/ready
curl -I --max-time 10 https://superso.live

# Service logs
sudo journalctl -u superso-api.service -n 60 --no-pager

# Nginx syntax
sudo nginx -t

# Current frontend and API paths
ls -ld /home/deploy/apps/superso_live/frontend/dist
ls -lh /opt/superso/current/api

# Backups (names only)
ls -ld /home/deploy/backups/*
```

**End of guide.** Keep a local copy on your Mac, preferably under a private project documentation folder; do not commit sensitive infrastructure notes to a public GitHub repository.
