# Superso Production Infrastructure — Master Runbook

| | |
|---|---|
| Status | Current reference. Produced by a read-only documentation and investigation mission on 2026-12-07. |
| Owner | Project owner (Production authority). Agents may read this document; they do not act on Production without separate, explicit owner authorization for each action. |
| Scope | Production for `https://superso.live` (dashboard/website) and `https://api.superso.live` (API), hosted on one VPS. Development and Staging are covered only where they touch Production isolation. |
| Live state at writing | Release `34d0d57` (deployed 2026-12-07 08:24 UTC). Repository `main` at `16004f3` (documentation-only commits after `34d0d57`). |
| Method | Read-only SSH as `deploy` (no `sudo`), external probes from the owner's workstation, reading the repository, release records and the server-side release scripts and logs. Nothing on the server was changed, restarted, installed, deployed or migrated. |

> **Safety rule for every command in this document.** Commands are documented, **not executed** by this mission. Each command block is labelled:
> **[READ-ONLY]** observes state only · **[STATE-CHANGING]** changes files, services or configuration (needs an approved change) · **[DESTRUCTIVE]** can lose data or availability (needs explicit owner approval for that exact action, an identified backup, and a second person reviewing).
> Never paste secret values into chat, tickets, Git, logs or this document. Where a value would appear, this document shows `[REDACTED]`.

## Evidence tags

| Tag | Meaning |
|---|---|
| **[VERIFIED]** | Observed directly during this mission on 2026-12-07 (read-only), with the evidence reference given. |
| **[HISTORICAL]** | Recorded in dated documents, logs or release records; true at that time; not re-executed now. |
| **[RECOMMENDED]** | Proposed practice or improvement. Not implemented. Requires owner decision. |
| **[UNVERIFIED]** | Not observable with the access used (for example root-only files) or not checked. Do not rely on it until verified. |

Evidence references used below:

| Ref | Source |
|---|---|
| E1 | Read-only SSH inventory as `deploy@13.140.213.128`, 2026-12-07 ~13:02 server time (hostnamectl, lscpu, free, df, timedatectl, ss, systemctl, pg_lsclusters, directory listings, git, tool versions). |
| E2 | Nginx site files `/etc/nginx/sites-available/{superso-api,superso-frontend,default,miftax-public}` and `/etc/nginx/nginx.conf` (world-readable), read 2026-12-07. |
| E3 | External probes from the owner's workstation, 2026-12-07: TCP port checks, TLS certificate inspection (`openssl s_client`), HTTP status checks, `dig`. |
| E4 | Server-side release scripts and logs: `/home/deploy/release-precheck-34d0d57.{sh,log}`, `/home/deploy/release-deploy-34d0d57.{sh,log}`. |
| E5 | [Release manifest 34d0d57](../../releases/reports/AUTHVNEXT-candidate-7.md) and [release registry](../../releases/RELEASE_REGISTRY.md). |
| E6 | Repository source: `backend/internal/config/config.go`, `backend/cmd/api/main.go`, `backend/internal/migrations/runner.go`, `backend/internal/modules/auth/migrations/`, `deploy/production/*`. |
| E7 | Historical documents: [02-PRODUCTION-DEPLOYMENT-GUIDE](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md), [SUPERSO_LIVE_VPS_OPERATIONS_GUIDE](../project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md), `docs/internal/*` reports (2026-11-04 to 2026-11-14). |
| E8 | Git history (local clone and VPS clone): commit dates and subjects. |

---

## Table of contents

1. [Executive summary](#1-executive-summary)
2. [Infrastructure inventory](#2-infrastructure-inventory)
3. [Directory map](#3-directory-map)
4. [Architecture and request flow](#4-architecture-and-request-flow)
5. [Source and GitHub management](#5-source-and-github-management)
6. [Deployment runbook (Phases A–I)](#6-deployment-runbook-phases-ai)
7. [Deployment history and case study](#7-deployment-history-and-case-study)
8. [Rollback runbook (Scenarios A–E)](#8-rollback-runbook-scenarios-ae)
9. [Backup and disaster recovery](#9-backup-and-disaster-recovery)
10. [Future VPS migration plan](#10-future-vps-migration-plan)
11. [Secrets and configuration inventory](#11-secrets-and-configuration-inventory)
12. [Daily operations command reference](#12-daily-operations-command-reference)
13. [Troubleshooting](#13-troubleshooting)
14. [Environment isolation](#14-environment-isolation)
15. [Checklists](#15-checklists)
16. [Known risks and open items](#16-known-risks-and-open-items)
17. [Related documents](#17-related-documents)

---

## 1. Executive summary

- One VPS (`vmi3726906`, public IPv4 `13.140.213.128`, Ubuntu 24.04.5 LTS) runs the whole Production stack: Nginx (TLS termination and static dashboard), the Go API as systemd service `superso-api.service`, and local PostgreSQL 18 (`superso_production`). **[VERIFIED E1, E2]**
- The same VPS also hosts an unrelated application (Miftax: `miftax.com`, `miftax-auth-gateway.service`, loopback ports 3107/4173). Operations on shared components (Nginx, PostgreSQL, the `deploy` user, reboots) affect it. **[VERIFIED E1, E2]**
- Deployment is manual and operator-driven: build on the VPS as `deploy`, then a root script makes a backup, runs an isolated restore test, swaps the binary, restarts the service, polls health, and switches the dashboard directory. **[VERIFIED E4]**
- Database migrations run automatically when the API starts. Deploying a binary applies its migrations. There are no down migrations. **[VERIFIED E6]**
- Backups exist only on the same VPS, made by hand before releases. No scheduled database backup and no off-host copy were found. **[VERIFIED E1 for `deploy` crontab and systemd timers; root crontab UNVERIFIED]**
- The API listens on `0.0.0.0:8080`, but port 8080 is not reachable from the internet (filtered). PostgreSQL listens on loopback only. **[VERIFIED E1, E3]**

---

## 2. Infrastructure inventory

### 2.1 Host

| Item | Value | Tag |
|---|---|---|
| Provider | Hostname pattern `vmi…` matches Contabo VPS naming. Earlier documents also mention Contabo. The provider account and plan were not inspected. | **[UNVERIFIED]** (E1, E7) |
| Hostname | `vmi3726906` | **[VERIFIED E1]** |
| Public IPv4 | `13.140.213.128` (A records for `superso.live`, `www.superso.live`, `api.superso.live`) | **[VERIFIED E1, E3]** |
| Public IPv6 | No AAAA record returned for `superso.live`. Nginx listens on `[::]:80/443`. | **[VERIFIED E3, E1]** |
| Virtualization | KVM (QEMU "Standard PC i440FX + PIIX") | **[VERIFIED E1]** |
| OS | Ubuntu 24.04.5 LTS, kernel `6.8.0-147-generic`, x86_64 | **[VERIFIED E1]** |
| CPU | 8 vCPU, AMD EPYC Processor (with IBPB) | **[VERIFIED E1]** |
| RAM | 23 GiB total, about 1.1 GiB used at inspection | **[VERIFIED E1]** |
| Disk | `/dev/sda1` 145 G (17 G used, 129 G free, 12 %); `/boot` 881 M; `/boot/efi` 105 M. No separate volume for `/home` or `/var/lib/postgresql`. | **[VERIFIED E1]** |
| Swap | Not inspected | **[UNVERIFIED]** |
| Timezone | `Europe/Berlin` (CET, +01:00). NTP active, clock synchronized. **Server logs and `journalctl` use local time; the release scripts log in UTC.** | **[VERIFIED E1]** |
| Uptime at inspection | 32 days | **[VERIFIED E1]** |
| Journald disk usage | 1.7 G | **[VERIFIED E1]** |

### 2.2 Access

| Item | Value | Tag |
|---|---|---|
| SSH endpoint | `ssh deploy@13.140.213.128` (port 22, IPv4 and IPv6) | **[VERIFIED E1, E3]** |
| Authentication | Key-based login works from the owner's workstation (`BatchMode=yes`). `PasswordAuthentication no` appears in readable sshd configuration. | **[VERIFIED E1]** |
| Root login | Readable sshd files contain both `PermitRootLogin yes` and `PermitRootLogin no`; `/etc/ssh/sshd_config.d/50-cloud-init.conf` is root-only. The effective value needs `sudo sshd -T`. | **[UNVERIFIED]** |
| Deploy user | `deploy`, uid/gid 1001, groups `deploy`, `sudo`, `users` | **[VERIFIED E1]** |
| sudo | Password required (`sudo -n true` fails). The password is typed by the owner in the terminal only. | **[VERIFIED E1]** |
| Deploy user SSH keys | `~/.ssh` contains `superso_github_deploy` (by name a GitHub deploy key; its repository scope and read-only status are **[UNVERIFIED]**), `id_ed25519`, and Miftax keys. `~/.ssh/config` sets `Host github.com` with `IdentitiesOnly yes`. Key material was not read. | **[VERIFIED E1]** (names only) |
| Remote desktop | `xrdp` session files exist for `deploy` (Nov 19). xrdp listens on `127.0.0.1:3389` and sesman on `[::1]:3350`, loopback only; not reachable from outside. | **[VERIFIED E1, E3]** |
| fail2ban | Active. `jail.d/defaults-debian.conf` enables `[sshd]` with the nftables ban action and the systemd backend. | **[VERIFIED E1]** |
| Firewall (ufw) | `ufw.service` is active (exited). The rule list is root-only. Effective filtering checked from outside: 22 open; 8080, 5432 and 3389 closed or filtered; 80 and 443 serve HTTP. | **[VERIFIED E1, E3]**; rule list **[UNVERIFIED]** |
| unattended-upgrades | Active | **[VERIFIED E1]** |

### 2.3 Listening sockets

| Address:port | Process | Exposure | Tag |
|---|---|---|---|
| `0.0.0.0:22`, `[::]:22` | sshd | Public | **[VERIFIED E1, E3]** |
| `0.0.0.0:80`, `[::]:80` | nginx | Public (redirects to HTTPS) | **[VERIFIED E1, E3]** |
| `0.0.0.0:443`, `[::]:443` | nginx | Public | **[VERIFIED E1, E3]** |
| `0.0.0.0:8080` | `api` (superso-api, PID 529579 at inspection) | Bound on all interfaces because `BIND_ADDRESS` is not set; filtered externally | **[VERIFIED E1, E3, E6]** |
| `127.0.0.1:5432`, `[::1]:5432` | PostgreSQL 18 | Loopback only (`listen_addresses` not set, default `localhost`) | **[VERIFIED E1]** |
| `127.0.0.1:3107`, `127.0.0.1:4173` | Node (Miftax) | Loopback only | **[VERIFIED E1]** |
| `127.0.0.1:3389`, `[::1]:3350` | xrdp / sesman | Loopback only | **[VERIFIED E1]** |
| `127.0.0.53:53`, `127.0.0.54:53` | systemd-resolved | Local DNS | **[VERIFIED E1]** |

### 2.4 Runtime versions

| Component | Version | Location | Tag |
|---|---|---|---|
| Go | 1.25.14 linux/amd64 | `/usr/local/go/bin/go` (**not on the default PATH**; export it before building) | **[VERIFIED E1]** |
| Node.js / npm | v24.22.2 / 11.19.1 | system PATH | **[VERIFIED E1]** |
| PostgreSQL | 18.6 (PGDG `18.6-1.pgdg24.04+2`), cluster `18/main`, port 5432 | data `/var/lib/postgresql/18/main`, config `/etc/postgresql/18/main`, log `/var/log/postgresql/postgresql-18-main.log` | **[VERIFIED E1]** |
| PostgreSQL settings | `max_connections = 100`, `shared_buffers = 128MB` (defaults) | `postgresql.conf` | **[VERIFIED E1]** |
| Nginx | 1.24.0 (Ubuntu) | `/etc/nginx` | **[VERIFIED E1]** |
| Git | 2.43.0 | | **[VERIFIED E1]** |
| systemd | 255 (255.4-1ubuntu8.18) | | **[VERIFIED E1]** |
| certbot | 2.9.0, `certbot.timer` scheduled | `/etc/letsencrypt` (root-only) | **[VERIFIED E1]** |
| ufw | 0.36.2 | | **[VERIFIED E1]** |

### 2.5 Services and timers

| Unit | State | Purpose | Tag |
|---|---|---|---|
| `superso-api.service` | active (running) | Superso Go API | **[VERIFIED E1]** |
| `nginx.service` | active | Reverse proxy, TLS, dashboard static files (also Miftax) | **[VERIFIED E1]** |
| `postgresql@18-main.service` | active | Production database (shared PostgreSQL instance) | **[VERIFIED E1]** |
| `fail2ban.service` | active | SSH brute-force protection | **[VERIFIED E1]** |
| `ufw.service` | active (exited) | Firewall rule loader | **[VERIFIED E1]** |
| `ssh.service` | active | SSH | **[VERIFIED E1]** |
| `miftax-auth-gateway.service` | active | **Unrelated application** (Node, user `deploy`, `/home/deploy/apps/miftax-web/auth-current`) | **[VERIFIED E1]** |
| `certbot.timer` | scheduled | Let's Encrypt renewal | **[VERIFIED E1]** |
| `dpkg-db-backup.timer` | scheduled | Ubuntu package database backup (not an application backup) | **[VERIFIED E1]** |
| Superso backup timer or cron | **none found** in systemd timers, the `deploy` crontab, or `/etc/cron.d` (`certbot`, `e2scrub_all`, `staticroute`, `sysstat`) or `/etc/cron.daily` | | **[VERIFIED E1]**; root crontab **[UNVERIFIED]** |

### 2.6 systemd unit `superso-api.service`

**[VERIFIED E1]** `/etc/systemd/system/superso-api.service` (matches the template in [`deploy/production/superso-api.service`](../../deploy/production/superso-api.service) in purpose; compare before editing):

```ini
[Unit]
Description=Superso Core API
Wants=network-online.target
After=network-online.target postgresql.service
[Service]
Type=simple
User=deploy
WorkingDirectory=/opt/superso/current
EnvironmentFile=/home/deploy/.config/superso/api.env
ExecStart=/opt/superso/current/api
Restart=on-failure
RestartSec=5
TimeoutStopSec=45
UMask=0077
NoNewPrivileges=true
PrivateTmp=true
[Install]
WantedBy=multi-user.target
```

The API runs as `deploy`, not root. `Restart=on-failure` restarts a crashed process after 5 s. A clean exit is not restarted.

### 2.7 External dependencies and integrations

| Dependency | Use | Configuration location | Tag |
|---|---|---|---|
| DNS — Spaceship (`launch1/launch2.spaceship.net`) | Authoritative nameservers for `superso.live` | Registrar console (not inspected) | **[VERIFIED E3]**; account **[UNVERIFIED]** |
| Let's Encrypt | TLS certificates (see §4.3) | `/etc/letsencrypt` (root-only) | **[VERIFIED E3]** |
| GitHub | Source (`abdullahiissacksheikh-max/superso_live` and the SDK repositories) | Deploy key on VPS | **[VERIFIED E1]** |
| Cloudinary | Website media uploads (`WEBSITE_CLOUDINARY_*`, `VITE_CLOUDINARY_*`) | `api.env`, `frontend/.env.production` | **[VERIFIED E4]** (key names) |
| Resend (email), Africa's Talking and Hormuud (SMS), Google and Facebook OAuth, Stripe and WaafiPay (payments), AI providers, FCM (push) | Per-project integrations | Stored **encrypted in the database** per project (key derived from `JWT_SECRET`), not in `api.env` | **[VERIFIED E6]**; live delivery **[UNVERIFIED]** (see E5 known limitations) |
| npm / pub.dev | SDK distribution (`supersosdk`, `superso_flutter_sdk` 0.5.2) | Publisher accounts | **[HISTORICAL E5]** |

---

## 3. Directory map

### 3.1 Tree (Superso-relevant paths)

```text
/                                               (VPS; single filesystem /dev/sda1)
├── etc/
│   ├── systemd/system/superso-api.service      CONFIG       unit file (root)                     [VERIFIED]
│   ├── nginx/
│   │   ├── nginx.conf                          CONFIG       global (TLSv1–1.3 listed, gzip on)   [VERIFIED]
│   │   ├── sites-available/superso-api         CONFIG       api.superso.live → 127.0.0.1:8080    [VERIFIED]
│   │   ├── sites-available/superso-frontend    CONFIG       superso.live, www → static dist      [VERIFIED]
│   │   ├── sites-available/default             CONFIG       default_server :80, /var/www/html    [VERIFIED]
│   │   ├── sites-available/miftax-public(.backup) OTHER APP                                     [VERIFIED]
│   │   └── sites-enabled/ → symlinks: default, miftax-public, superso-api, superso-frontend    [VERIFIED]
│   ├── letsencrypt/                            SENSITIVE    certificates + private keys (root-only) [VERIFIED perms]
│   ├── postgresql/18/main/                     CONFIG       postgresql.conf, pg_hba.conf          [VERIFIED]
│   └── fail2ban/jail.d/defaults-debian.conf    CONFIG                                            [VERIFIED]
├── opt/superso/current/                        RUNTIME      active API binaries
│   ├── api                                     RUNTIME      ACTIVE binary 34d0d57 (root:root 755, 32 MB) [VERIFIED]
│   ├── api.prev-c167bce                        ARTIFACT     previous release binary (rollback)    [VERIFIED]
│   ├── api-cee9c9d                             ARTIFACT     older release binary                  [VERIFIED]
│   └── api.backup-before-cors                  ARTIFACT     2026-11-06 binary                     [VERIFIED]
├── var/lib/postgresql/18/main/                 PERSISTENT   ALL Production data (postgres 700)     [VERIFIED]
├── var/log/nginx/                              LOGS         access.log/error.log, rotated daily, 14+ kept [VERIFIED]
├── var/log/postgresql/postgresql-18-main.log   LOGS                                              [VERIFIED]
├── var/www/html/                               OTHER        Nginx default page                    [VERIFIED]
└── home/deploy/                                (drwxr-x---+ deploy)
    ├── .config/superso/                        SENSITIVE    (700)
    │   ├── api.env                             SECRET       Production env file (root:root 600)   [VERIFIED perms]
    │   └── api.env.backup                      SECRET       2026-11-04 copy (deploy 600)          [VERIFIED perms]
    ├── superso-owner-setup-secret.txt          SECRET       super-admin setup material (600) — never read [VERIFIED perms]
    ├── .ssh/                                   SECRET       deploy/GitHub keys (700)              [VERIFIED names]
    ├── apps/superso_live/                      SOURCE       Git clone (origin SSH), HEAD 34d0d57  [VERIFIED]
    │   ├── backend/                            SOURCE       Go source + build outputs:
    │   │   └── api-34d0d57, api-c167bce, api-c26f6ed, api-cee9c9d   ARTIFACT (untracked)        [VERIFIED]
    │   └── frontend/
    │       ├── dist/                           RUNTIME      LIVE dashboard (Nginx root)           [VERIFIED]
    │       ├── dist-before-34d0d57/            ARTIFACT     previous live dashboard (c167bce)     [VERIFIED]
    │       ├── dist-before-c167bce/, dist-old-c167bce/, dist-pre-c26f6ed/, dist-before-live-switch/  ARTIFACT [VERIFIED]
    │       ├── .env.production                 CONFIG       VITE_* build values (exists; not read) [VERIFIED E4]
    │       └── node_modules/                   BUILD        dependencies
    ├── backups/                                PERSISTENT   manual backups (same disk!)
    │   ├── superso-pre-34d0d57-20261207T082406Z/   (700; files root 600) 125 M                  [VERIFIED]
    │   │   ├── superso_production.dump (+.sha256), dump.list
    │   │   ├── api-c167bce (+.sha256), frontend-dist-c167bce.tgz
    │   │   ├── api.env                         SECRET copy of the env file
    │   │   ├── superso-api.service, nginx-full.conf (nginx -T output)
    │   │   └── previous-commit.txt
    │   ├── superso-pre-c167bce-20261118-224009/   118 M: database.dump (600), api, frontend-dist  [VERIFIED]
    │   ├── superso-pre-cee9c9d-20261118-201649/   118 M: database.dump (600), backend-api, frontend-dist, nginx-sites-available [VERIFIED]
    │   ├── superso-deploy-20261114-164246/        32 M                                         [VERIFIED]
    │   ├── superso/                               35 M: 2026-11-06/07 binary, frontend and nginx copies [VERIFIED]
    │   └── superso-frontend/                      1.6 M                                         [VERIFIED]
    ├── builds/superso/                         ARTIFACT     2026-11-07 build staging (contents not listed)
    ├── frontend-stage-20261107-012538/         ARTIFACT     2026-11-07 staging copy
    ├── release-precheck-34d0d57.{sh,log}       EVIDENCE     release scripts and logs (no secrets) [VERIFIED]
    ├── release-deploy-34d0d57.{sh,log}         EVIDENCE                                         [VERIFIED]
    ├── .superso-release.ao3qpI/                ARTIFACT     2026-11-04 release staging (700)     [VERIFIED]
    ├── superso-sdk-alias.conf.staged, superso-sdk-test.conf   ARTIFACT  2026-11-07 Nginx drafts (not enabled) [VERIFIED]
    ├── go/                                     BUILD        Go module cache
    └── apps/miftax*, miftax-nginx-backup.conf  OTHER APP    unrelated
```

### 3.2 Classification

| Class | Paths | Handling |
|---|---|---|
| Source | `/home/deploy/apps/superso_live` (Git) | Fast-forward only from `origin/main`. Do not edit on the server. |
| Runtime | `/opt/superso/current/api`, `frontend/dist` | Change only through the deployment runbook. |
| Release artifacts | `backend/api-<sha>`, `frontend/dist-*`, `/opt/superso/current/api.*` | Keep at least the previous release. Prune only with owner approval. |
| Persistent data | `/var/lib/postgresql/18/main` | Back up before every release. Never delete. |
| Sensitive configuration | `api.env`, `api.env.backup`, `/etc/letsencrypt`, `~/.ssh`, `superso-owner-setup-secret.txt`, `backups/*/api.env`, `*.dump` | Root or owner only. Never print, copy off the server unencrypted, or commit. |
| Logs | journald (`superso-api`), `/var/log/nginx`, PostgreSQL log | Read-only. Sanitize before sharing. |

---

## 4. Architecture and request flow

### 4.1 Diagram

```mermaid
flowchart LR
  U[Browser / SDK clients] -->|DNS: Spaceship NS<br/>A 13.140.213.128| N
  subgraph VPS["VPS vmi3726906 — Ubuntu 24.04 — 13.140.213.128"]
    N["Nginx 1.24<br/>:80 → 301 HTTPS<br/>:443 TLS (Let's Encrypt)"]
    D["Static dashboard<br/>/home/deploy/apps/superso_live/frontend/dist"]
    A["superso-api.service (user deploy)<br/>/opt/superso/current/api<br/>Go/Fiber :8080 (0.0.0.0, filtered externally)"]
    P[("PostgreSQL 18<br/>127.0.0.1:5432<br/>DB superso_production<br/>role superso_live")]
    E[/"api.env (root 600)"/]
    M["Miftax (unrelated)<br/>nginx vhost + :3107/:4173"]
    N -->|superso.live, www| D
    N -->|api.superso.live proxy_pass<br/>HTTP/1.1 + WebSocket upgrade| A
    A -->|DATABASE_URL loopback, sslmode=disable| P
    E -. EnvironmentFile .-> A
    N --> M
  end
  A -->|HTTPS| X["External providers:<br/>Resend, Hormuud, Africa's Talking,<br/>Google/Facebook OAuth, Cloudinary,<br/>Stripe, WaafiPay, AI, FCM"]
  G[GitHub superso_live] -->|git fetch via deploy key| VPS
```

### 4.2 Request flow

**`https://superso.live` and `https://www.superso.live`** **[VERIFIED E2, E3]**
1. DNS A record → `13.140.213.128`.
2. Port 80 → Nginx `superso-frontend` server block → `301 https://$host$request_uri` (any other host on port 80 gets `404`, or the `default` server).
3. Port 443 → TLS with certificate `/etc/letsencrypt/live/superso.live/` (SAN `superso.live`, `www.superso.live`).
4. `root /home/deploy/apps/superso_live/frontend/dist`; `try_files $uri $uri/ /index.html` (single-page app fallback); `/assets/` served with `expires 1y` and `Cache-Control: public, immutable`.
5. The dashboard JavaScript calls the API at `https://api.superso.live/api/v1` (the build default when `VITE_API_URL` is not set; the Production build uses `frontend/.env.production`, whose values were not read). **[VERIFIED E6]**; actual built value **[UNVERIFIED]**

**`https://api.superso.live`** **[VERIFIED E2, E3, E6]**
1. DNS A record → `13.140.213.128`. Port 80 → `301` to HTTPS.
2. Port 443 → TLS certificate `/etc/letsencrypt/live/api.superso.live/`.
3. `client_max_body_size 4m`; `proxy_pass http://127.0.0.1:8080`; HTTP/1.1; headers `Host`, `X-Real-IP`, `X-Forwarded-For`, `X-Forwarded-Proto`, `Upgrade`/`Connection "upgrade"` (WebSocket); read and send timeouts 3600 s.
4. Go API routes: dashboard API `/api/v1/...`, SDK API `/v1/...`, `/health` (liveness), `/ready` (checks the database connection).
5. The API trusts proxy headers according to `TRUSTED_PROXIES` / `TRUSTED_PROXY_HEADER` (values not read).
6. The API connects to PostgreSQL on loopback. Provider calls go out over HTTPS with credentials decrypted per project.

The external check on 2026-12-07 returned `200` for `https://superso.live`, `https://api.superso.live/health` and `https://api.superso.live/ready`, and `301` for `http://superso.live`. **[VERIFIED E3]**

Media (WebRTC/SFU): `MEDIA_*` variables are supported by the code, but no UDP listener and no `MEDIA_*` key in the Production env file was observed. Media traversal in Production is therefore **[UNVERIFIED]**.

### 4.3 TLS certificates

| Certificate | SAN | Issuer | Expires | Tag |
|---|---|---|---|---|
| `superso.live` | `superso.live`, `www.superso.live` | Let's Encrypt YE2 | 2027-02-04 13:44:43 GMT | **[VERIFIED E3]** |
| `api.superso.live` | `api.superso.live` | Let's Encrypt YE1 | 2027-02-04 13:07:13 GMT | **[VERIFIED E3]** |

Renewal: `certbot.timer` is scheduled **[VERIFIED E1]**. Whether a renewal has ever succeeded unattended, and the deploy hook that reloads Nginx, are **[UNVERIFIED]** (`sudo certbot renew --dry-run` was not run).

Note: `nginx.conf` still lists `TLSv1 TLSv1.1`; the per-site `options-ssl-nginx.conf` included by Certbot normally overrides this. The effective protocols are **[UNVERIFIED]**.

---

## 5. Source and GitHub management

| Repository | Purpose | Production relationship | Tag |
|---|---|---|---|
| `abdullahiissacksheikh-max/superso_live` | API (Go), dashboard (React/Vite), migrations, docs | Cloned at `/home/deploy/apps/superso_live`, `origin` = `git@github.com:abdullahiissacksheikh-max/superso_live.git` (SSH deploy key). Production runs `34d0d57`. Local `main` = `16004f3` (docs only after `34d0d57`). | **[VERIFIED E1, E8]** |
| `abdullahiissacksheikh-max/superso_sdk` | JavaScript SDK `supersosdk` | Not deployed to the VPS. 0.5.2 published from `d2ef19d`. | **[HISTORICAL E5]** |
| `abdullahiissacksheikh-max/superso_flutter_sdk` | Flutter SDK `superso_flutter_sdk` | Not deployed to the VPS. 0.5.2 published from `a903523`. | **[HISTORICAL E5]** |

Server clone state **[VERIFIED E1]**:
- Branches: `main` (tracking `origin/main`, at `34d0d57`), `fix/production-cors` (`f1cb4e6`, an old merged branch).
- The working tree has **untracked build outputs** (`backend/api-*`, `frontend/dist-*`). They do not block `git merge --ff-only`. Never run `git clean` or `git reset --hard` in this directory: that would delete the rollback artifacts and the live `dist`.

Rules:
- Production builds only from a commit that is on `origin/main` and is named in an approved release manifest. **[HISTORICAL E4, E5]**
- `git fetch` + `git merge --ff-only` only. No force operations, no edits on the server. **[RECOMMENDED]**
- Pushing to GitHub is a separate owner-authorized action. The VPS never pushes. **[RECOMMENDED]**
- No CI/CD deploys to Production. All deployments were manual. **[VERIFIED E4, E7]**

---

## 6. Deployment runbook (Phases A–I)

This is the procedure used for `34d0d57`, written as reusable steps. Replace `<REL>` (new short SHA), `<REL_FULL>` (full SHA) and `<PREV>` (current live short SHA). **This mission ran none of these commands.**

Gate rule: every phase has a stop condition. On a stop, do not continue to the next phase; record the reason in the release manifest.

### Phase A — Authorization and readiness (workstation)

1. Owner release approval recorded in `releases/` for the exact `<REL_FULL>`. Development and Staging evidence on the same candidate ([SDLC](../engineering/sdlc.md)).
2. Review the migrations added since `<PREV>`:

```bash
# [READ-ONLY] workstation
git diff --stat <PREV> <REL> -- backend/internal/modules/*/migrations backend/migrations
git diff <PREV> <REL> -- backend/internal/config/config.go   # new or changed env keys
```

3. Decide whether the previous binary can run on the new schema (needed for Scenario B rollback). Record it.
4. Choose a maintenance window and tell users if a WebSocket or media disruption is expected (a restart drops live connections).

Stop if: no approval, a destructive migration without a reviewed plan, or new required env keys without a value plan.

### Phase B — Pre-flight on the VPS (read-only)

```bash
# [READ-ONLY] as deploy
ssh deploy@13.140.213.128
systemctl is-active superso-api nginx postgresql@18-main
curl -fsS http://127.0.0.1:8080/health; echo; curl -fsS http://127.0.0.1:8080/ready; echo
df -h / ; free -h
cd /home/deploy/apps/superso_live && git status --short | grep -v '^??' ; git rev-parse HEAD
sha256sum /opt/superso/current/api
ls -ld frontend/dist frontend/dist-before-* 2>/dev/null
```

Stop if: services are not healthy, free disk is below about 3× the database dump size plus 2 GB, there are tracked local modifications, or the live binary hash does not match the last release record.

### Phase C — Source synchronization

```bash
# [STATE-CHANGING] (source tree only) as deploy
set -euo pipefail
cd /home/deploy/apps/superso_live
git fetch -q origin
test "$(git rev-parse origin/main)" = "<REL_FULL>" || { echo "STOP: origin/main is not the approved commit"; exit 1; }
git merge -q --ff-only origin/main
git rev-parse HEAD
```

If `origin/main` has moved past the approved commit, use `git merge --ff-only <REL_FULL>` only if `<REL_FULL>` is an ancestor of `origin/main` and the manifest names it. Never deploy unreviewed newer commits.

### Phase D — Build (as `deploy`, never root)

```bash
# [STATE-CHANGING] (creates new artifacts; live traffic not affected)
set -euo pipefail
export PATH=/usr/local/go/bin:$PATH
cd /home/deploy/apps/superso_live/backend
test ! -e api-<REL> || { echo "STOP: artifact name already exists"; exit 1; }
GOFLAGS=-mod=readonly go build -o api-<REL> ./cmd/api
go vet ./...
sha256sum api-<REL>
go version -m api-<REL> | grep -q "vcs.revision=<REL_FULL>" || { echo "STOP: vcs.revision mismatch"; exit 1; }

cd ../frontend
test ! -e dist-<REL> || { echo "STOP: dist-<REL> exists"; exit 1; }
npm ci --no-audit --no-fund
npm run build -- --outDir dist-<REL>
test -s dist-<REL>/index.html || { echo "STOP: index.html missing"; exit 1; }
sha256sum dist-<REL>/index.html
```

Stop if: the build fails, `vcs.revision` does not match, or `index.html` is missing.

### Phase E — Pre-check (read-only, root)

The 34d0d57 release used `/home/deploy/release-precheck-34d0d57.sh` (run with `sudo bash …`). It checks the staged artifacts and lists env key **names**, never values. Equivalent minimal checks:

```bash
# [READ-ONLY] (sudo prompts the owner for the password in the terminal)
sudo awk -F= '/^(export )?[A-Z0-9_]+=/{sub(/^export /,"");print $1}' /home/deploy/.config/superso/api.env | sort   # key names only
sudo nginx -t
sudo -u postgres psql -X -At -d superso_production \
  -c "SELECT count(*) FROM schema_migrations" \
  -c "SELECT pg_size_pretty(pg_database_size('superso_production'))"
```

The `sudo -u postgres` peer login is the standard Ubuntu setup. On this host it is **[UNVERIFIED]** (pg_hba is root-only); the 34d0d57 scripts used `DATABASE_URL` instead.

### Phase F — Backup and isolated restore gate (root)

Template: [`/home/deploy/release-deploy-34d0d57.sh`](#72-case-study-c167bce--34d0d57-2026-12-07) section 1–2. For a new release, copy that script to `release-deploy-<REL>.sh`, change only `REL`/`PREV`, review the diff, then run it with `sudo bash`. What it does: **[VERIFIED E4]**

1. `umask 077`; creates `/home/deploy/backups/superso-pre-<REL>-<UTC timestamp>` (owner `deploy`, mode 700).
2. Saves `previous-commit.txt`, the live binary (`api-<PREV>` + sha256), a tarball of the live `frontend/dist`, a copy of `api.env`, the unit file, and `nginx -T` output. All files mode 600.
3. `pg_dump --format=custom --no-owner --no-acl` of the Production database (reads `DATABASE_URL` from `api.env` inside the script, never printed); `pg_restore --list` → `dump.list`; sha256 of the dump.
4. Restore test: `initdb` of a throw-away cluster as `deploy` under `/home/deploy/restore-test.XXXXXX`, Unix socket only, port 55433, `listen_addresses=''`; `pg_restore --exit-on-error`; compares per-table row counts with live (live queried with `default_transaction_read_only=on`); deletes the test cluster; **stops if any table is missing**.

Stop if: the dump fails, the restore fails, or a table is missing. Differing counts are expected only if writes happened in between; investigate before continuing.

### Phase G — Backend activation (root) — causes a short API restart

```bash
# [STATE-CHANGING] — run only inside the approved script/window (as root)
set -euo pipefail
CUR=/opt/superso/current
test ! -e $CUR/api.prev-<PREV> || { echo "STOP: api.prev-<PREV> already exists"; exit 1; }
install -o root -g root -m 755 /home/deploy/apps/superso_live/backend/api-<REL> $CUR/api.next
cp -p $CUR/api $CUR/api.prev-<PREV>
mv -f $CUR/api.next $CUR/api
systemctl restart superso-api.service        # applies pending migrations at startup
# poll up to 180 s:
ok=0; for i in $(seq 1 90); do curl -fsS -m 3 http://127.0.0.1:8080/health >/dev/null && curl -fsS -m 5 http://127.0.0.1:8080/ready >/dev/null && { ok=1; break; }; sleep 2; done
[ $ok = 1 ] || { echo "HEALTH FAILED - run Scenario B now"; exit 1; }
journalctl -u superso-api --since "-5 min" --no-pager -o cat | grep -E '"migration"|level":"ERROR"|server listening' | tail -20
```

The 34d0d57 script restores `api.prev-<PREV>` and restarts automatically if health does not pass within 180 s. Migrations already applied **stay applied** (they are additive in 34d0d57; check this for each release).

New env keys: 34d0d57 appended `OAUTH_CALLBACK_BASE_URL=https://api.superso.live` only if missing. Add new keys with a reviewed append, never by rewriting the file, and never print the file.

### Phase H — Frontend activation (atomic rename)

```bash
# [STATE-CHANGING]
set -euo pipefail
cd /home/deploy/apps/superso_live/frontend
test ! -e dist-before-<REL> || { echo "STOP: name collision"; exit 1; }   # otherwise mv would move dist INTO it
sudo -u deploy mv dist dist-before-<REL> && sudo -u deploy mv dist-<REL> dist
sha256sum dist/index.html
```

Between the two `mv` commands, the site briefly returns 404 or 500 (milliseconds).

### Phase I — Verification and record

```bash
# [READ-ONLY]
for u in https://api.superso.live/health https://api.superso.live/ready https://superso.live/ ; do
  printf '%s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' -m 10 $u)" "$u"; done
systemctl status superso-api --no-pager | head -5
sudo -u postgres psql -X -At -d superso_production -c "SELECT id, name, applied_at FROM schema_migrations ORDER BY id DESC LIMIT 10"   # peer auth for postgres is [UNVERIFIED], see Phase E
journalctl -u superso-api --since "-15 min" --no-pager -o cat | grep -c '"level":"ERROR"'
```

Then: a browser smoke test of sign-in and core pages with an authorized Production test account (none exists yet; see §16), a watch window of at least 30 minutes, and an update to the release manifest (commit, hashes, backup path, migrations, result, rollback decision), the [release registry](../../releases/RELEASE_REGISTRY.md), [PROJECT_STATUS](../../PROJECT_STATUS.md) and the [handover](../../work/HANDOVER.md).

---

## 7. Deployment history and case study

### 7.1 History (only what records support)

| Date (UTC unless noted) | Commit | Event | Result | Evidence | Tag |
|---|---|---|---|---|---|
| 2026-11-04 | (release archive `b037bff6…` sha256) | First Go API deployment to the VPS; PostgreSQL 18 cluster, env file, Nginx and HTTPS set up | Reported pass | `docs/internal/GO_API_DEPLOYMENT_REPORT.md`, `DATABASE_MIGRATION_REPORT.md`, `DOMAIN_HTTPS_REPORT.md`, `PRODUCTION_DEPLOYMENT_FINAL_REPORT.md` | **[HISTORICAL E7]** |
| 2026-11-06 | `f1cb4e6` (PR #1, CORS) | Production CORS fix; the previous binary was kept as `api.backup-before-cors` | Binary dated Nov 6 present | E1, E8 | **[HISTORICAL]** |
| 2026-11-07 | `219bf3e` | SDK sources and Production API compatibility; backups `backups/superso/*-20261107-*`; SDK Nginx alias drafts staged (not enabled) | Artifacts present | E1, E8 | **[HISTORICAL]** |
| 2026-11-14 | `c26f6ed` | Frontend switched (`dist-pre-c26f6ed` kept); **new API binary returned 502 and the previous binary was restored**; root cause not determined | Frontend live, backend rolled back | [VPS operations guide §11](../project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md) | **[HISTORICAL E7]** |
| 2026-11-18 ~20:17 (server time) | `cee9c9d` | Backup `superso-pre-cee9c9d-20261118-201649` (database dump, binary, frontend, Nginx sites); `api-cee9c9d` installed | Deployed (no written report) | E1 directory evidence, E8 | **[HISTORICAL]** (inferred from artifacts) |
| 2026-11-18 ~22:40 (server time) | `c167bce` | Backup `superso-pre-c167bce-20261118-224009` (database dump, binary, frontend) | `c167bce` became live (the 34d0d57 release recorded `PREV=c167bce`) | E1, E4 | **[HISTORICAL]** |
| 2026-12-07 08:24 | `34d0d57` | AUTH VNEXT release; see §7.2 | **Success** | E4, E5 | **[VERIFIED E4]** |

No written deployment reports exist for `cee9c9d` and `c167bce`; their rows are inferred from timestamps of backup directories and artifacts.

### 7.2 Case study: c167bce → 34d0d57 (2026-12-07)

**[VERIFIED E4, E5]** — from `/home/deploy/release-deploy-34d0d57.log` and the release manifest:

| Step | Time (UTC) | Result |
|---|---|---|
| Build as `deploy` | before 08:19 | `api-34d0d57` (vcs.revision `34d0d57ec297dfdf51610a69db81d27db00ee1be`), `go vet` clean, `dist-34d0d57` built |
| Pre-check | ~08:19 | Artifacts present; env key names listed (§11) |
| Backup start | 08:24:06 | `/home/deploy/backups/superso-pre-34d0d57-20261207T082406Z` |
| Database dump | 08:24:16 | 94 MB custom-format dump, 89 table data entries, sha256 recorded |
| Restore gate | 08:24:44 | 89/89 tables restored, 0 differing counts — **GATE PASSED** |
| Env | 08:24:44 | `OAUTH_CALLBACK_BASE_URL` appended (value is the public API origin, not a secret) |
| Restart | 08:24:45 | Migrations `auth_015` … `auth_023` applied (journal shows 09:24:45 CET) |
| Healthy | 08:24:47 | New PID 529579, binary sha256 `ec13e900…` |
| Frontend | 08:24:48 | `dist` switched; `index.html` sha256 `44cd444b…`; previous dashboard is `dist-before-34d0d57` |
| Public checks | 08:24:48 | `200` for `api.superso.live/health`, `/ready`, `superso.live` — **DEPLOYMENT COMPLETE** |

Migrations applied (ledger names in `schema_migrations`): `auth_015_otp_admission_indexes`, `auth_016_sms_credit_ledger`, `auth_017_identity_fields`, `auth_018_email_otp_policy`, `auth_019_phone_identity_key`, `auth_020_oauth_flow`, `auth_021_sms_ledger_survives_project_deletion`, `auth_022_login_protection`, `auth_023_sms_dispatch_limits`. **[VERIFIED E4, E6]**

Rollback assets kept: `/opt/superso/current/api.prev-c167bce`, `frontend/dist-before-34d0d57`, and the backup directory above. **[VERIFIED E1]**

Lessons:
- The restore gate made the database backup provably usable before activation, which closes the 2026-11-14 gap ("no verified database backup").
- The automatic binary rollback (designed, not triggered in this release) would have limited a failure window to about 3 minutes.
- Total API downtime was about 2 s (restart to healthy).
- Not covered: authenticated Production checks, live SMS/email/OAuth delivery (see §16).

---

## 8. Rollback runbook (Scenarios A–E)

General rules:
- Decide by symptom (§13), and preserve evidence first (logs, hashes, `ls -l`).
- Prefer the smallest rollback. Application rollback does **not** undo migrations.
- Every rollback is a Production change: owner approval, then a record in the release manifest.

### Scenario A — Dashboard (frontend) only

Symptoms: blank page, broken UI, API healthy.

```bash
# [STATE-CHANGING]
cd /home/deploy/apps/superso_live/frontend
ls -ld dist dist-before-<REL>                            # [READ-ONLY] confirm both exist
sudo -u deploy mv dist dist-failed-<REL>-$(date -u +%Y%m%dT%H%M%SZ) && sudo -u deploy mv dist-before-<REL> dist
curl -s -o /dev/null -w '%{http_code}\n' https://superso.live/
```

No Nginx reload needed (same root path). If `dist-before-<REL>` is missing, extract `frontend-dist-<PREV>.tgz` from the backup directory into a new directory and switch to it the same way.

### Scenario B — Backend binary

Symptoms: `/health` or `/ready` fails, 502, a crash loop, a critical regression. Precondition: the previous binary is compatible with the current schema (decided in Phase A; for 34d0d57 the manifest says yes).

```bash
# [STATE-CHANGING] — brief API restart
CUR=/opt/superso/current
sudo cp -p $CUR/api $CUR/api.failed-<REL>
sudo install -o root -g root -m 755 $CUR/api.prev-<PREV> $CUR/api.next && sudo mv -f $CUR/api.next $CUR/api
sudo systemctl restart superso-api.service
curl -fsS http://127.0.0.1:8080/health && curl -fsS http://127.0.0.1:8080/ready
```

If the frontend for `<REL>` needs new API endpoints, roll it back too (Scenario A); otherwise the frontend is newer than the API, which is what happened on 2026-11-14.

### Scenario C — Environment configuration

Symptoms: a startup error naming a configuration key right after an env change.

```bash
# [STATE-CHANGING] — never print the file
BK=/home/deploy/backups/superso-pre-<REL>-<TS>
sudo cp -p /home/deploy/.config/superso/api.env /home/deploy/.config/superso/api.env.failed-$(date -u +%Y%m%dT%H%M%SZ)
sudo install -o root -g root -m 600 $BK/api.env /home/deploy/.config/superso/api.env
sudo systemctl restart superso-api.service
```

Restoring an older env file also removes keys added later (for example `OAUTH_CALLBACK_BASE_URL`). Prefer correcting the single key. **Never change `JWT_SECRET` or `API_KEY_ENCRYPTION_KEY`**: stored provider credentials and repeat-copy API key secrets would no longer decrypt.

### Scenario D — Nginx configuration

Symptoms: `nginx -t` fails, wrong vhost, TLS errors after a config change.

```bash
# [READ-ONLY] first
sudo nginx -t
# [STATE-CHANGING] restore one site file from a known copy, then test before reloading
sudo cp -p /etc/nginx/sites-available/superso-api /etc/nginx/sites-available/superso-api.failed-$(date -u +%Y%m%dT%H%M%SZ)
# edit or restore the file from the backup's nginx-full.conf section (manual extraction), then:
sudo nginx -t && sudo systemctl reload nginx
```

`nginx-full.conf` in each release backup is the `nginx -T` output (all files concatenated). Extract only the relevant server block by hand. `reload` (not `restart`) keeps existing connections. Nginx also serves Miftax: test both sites afterwards.

### Scenario E — Database restore **[DESTRUCTIVE]**

Use only for data corruption or a failed migration that a forward fix cannot repair. **Requires explicit owner approval for this exact action.** All writes after the backup time are lost unless reconciled.

Rule from the release manifest: restore into an isolated copy first; never restore over live data without an owner decision. **[HISTORICAL E5]**

```bash
# 1. [READ-ONLY] identify and verify the backup
BK=/home/deploy/backups/superso-pre-<REL>-<TS>
sudo sha256sum -c $BK/superso_production.dump.sha256
sudo pg_restore --list $BK/superso_production.dump | grep -c 'TABLE DATA'

# 2. [STATE-CHANGING] restore into a NEW database next to production (live data untouched)
NEW=superso_restore_$(date -u +%Y%m%d%H%M)
sudo -u postgres createdb -O superso_live $NEW
sudo cat "$BK/superso_production.dump" | sudo -u postgres pg_restore --exit-on-error --no-owner --no-acl --role=superso_live -d "$NEW"   # postgres cannot read the root-600 file under /home/deploy directly
#    verify counts, schema_migrations and sample reads against expectations

# 3. [DESTRUCTIVE] switch — API stopped (full outage until step 4)
sudo systemctl stop superso-api.service
sudo -u postgres psql -X -c "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname IN ('superso_production','$NEW') AND pid<>pg_backend_pid()"
sudo -u postgres psql -X -c "ALTER DATABASE superso_production RENAME TO superso_production_failed_$(date -u +%Y%m%d%H%M)"
sudo -u postgres psql -X -c "ALTER DATABASE $NEW RENAME TO superso_production"
#    the failed database is KEPT, not dropped

# 4. [STATE-CHANGING] install the binary that matches the restored schema FIRST
#    (normally the previous release: Scenario B install of api.prev-<PREV>), otherwise the
#    current binary re-applies the migrations that may have caused the failure
sudo install -o root -g root -m 755 /opt/superso/current/api.prev-<PREV> /opt/superso/current/api.next && sudo mv -f /opt/superso/current/api.next /opt/superso/current/api
sudo systemctl start superso-api.service
curl -fsS http://127.0.0.1:8080/ready
```

Notes:
- The Production config requires the database name `superso_production`, user `superso_live`, host `127.0.0.1:5432`, `sslmode=disable` (E6). Therefore restore by **rename**, not by pointing `DATABASE_URL` elsewhere.
- `ALTER DATABASE … RENAME` fails while sessions are connected to either database; the API must be stopped and remaining sessions terminated (query in step 3).
- Restoring with `--role=superso_live` (a non-superuser) may fail on `CREATE EXTENSION` or ownership statements. The Phase F gate restored as a cluster superuser, so this path is **not proven**; if it fails, restore as `postgres` and then reassign ownership with `REASSIGN OWNED`/`ALTER … OWNER` in a reviewed script.
- If the restored schema is older than the running binary, starting the binary re-applies the missing migrations. Start the **previous** binary when the goal is the pre-release state.
- This exact rename procedure has **not been rehearsed** on this host. **[UNVERIFIED]** Rehearse it on a non-Production copy first. **[RECOMMENDED]**

---

## 9. Backup and disaster recovery

### 9.1 Current state

| Item | State | Tag |
|---|---|---|
| Database backups | Manual `pg_dump` before releases: 2026-11-18 (two) and 2026-12-07. The 2026-12-07 dump was proven restorable (89/89 tables). | **[VERIFIED E1, E4]** |
| Schedule | **None found** (no timer; no cron in `deploy` crontab, `/etc/cron.d`, `/etc/cron.daily`). Root crontab not checked. | **[VERIFIED]** / root **[UNVERIFIED]** |
| Location | `/home/deploy/backups` on the **same disk** as the database | **[VERIFIED E1]** |
| Off-host copy | None observed | **[UNVERIFIED]** (assume none) |
| Provider snapshots (Contabo or other) | Not inspected | **[UNVERIFIED]** |
| Encryption of backups | None (file permissions only; dumps root or deploy 600) | **[VERIFIED E1]** |
| Encryption keys | `JWT_SECRET` and `API_KEY_ENCRYPTION_KEY` exist only in `api.env` and its copies on the same server. Losing them makes stored provider credentials and repeat-copy API keys unrecoverable even with a good dump. | **[VERIFIED E6]** location; off-host custody **[UNVERIFIED]** |
| WAL archiving / PITR | Not configured as far as observed (default settings) | **[UNVERIFIED]** |

### 9.2 RPO / RTO

| Measure | Current (as observed) | Target |
|---|---|---|
| RPO (data loss window) | Time since the last manual dump; on 2026-12-07 13:00 about 4.5 h, growing until the next release. If the VPS is lost: **everything since the last off-host copy, possibly all data**. | **[RECOMMENDED]** ≤ 24 h first, then ≤ 1 h with WAL archiving. Owner decides. |
| RTO (time to restore service) | Same host, binary rollback: minutes. Database restore on the same host: roughly 15–30 min for a ~94 MB dump (estimate). VPS loss: unknown, no rebuild rehearsed. | **[RECOMMENDED]** ≤ 4 h for VPS loss after the §10 plan is rehearsed. |

### 9.3 Recommended backup policy **[RECOMMENDED — not implemented]**

Per the existing [backup-restore policy proposal](backup-restore.md): a daily logical dump plus a pre-release dump; retention of 7 daily, 4 weekly and 3 monthly; encrypted (for example `age`) **off-VPS** copy with separate key custody; separate secure custody of `api.env` (especially the two encryption keys), the unit file, the Nginx config and the Let's Encrypt account; a quarterly restore drill to an isolated database, including starting the API against it; alerting on failure or staleness.

### 9.4 VPS-loss recovery outline

If the VPS is lost or compromised:
1. Declare a SEV1 ([incidents](incidents.md)). The owner decides on communication.
2. Get the newest usable dump and the env secrets from off-host custody. **Today none exists**: recovery depends on provider snapshots (unverified) or any copy the owner holds.
3. Build a new host following §10 steps 3–15.
4. Restore the database (§10 step 12), start the release binary, switch DNS (§10 step 18).
5. If `JWT_SECRET` or `API_KEY_ENCRYPTION_KEY` are lost: every project must re-enter its provider credentials, and API keys must be reissued; all user sessions become invalid.
6. If the host was compromised: rotate every secret (§11) instead of reusing it.

---

## 10. Future VPS migration plan

Moving Production to a new VPS. **Status: plan only [RECOMMENDED]; no part has been executed.** "V" = the step uses a fact verified on the current host; "P" = proposed.

| # | Step | Basis |
|---|---|---|
| 1 | Owner approval, maintenance window, rollback decision (the old VPS stays intact until step 22) | P |
| 2 | Freeze releases; record the live commit (`34d0d57` today), binary and `index.html` hashes | V (§7.2) |
| 3 | Provision the new VPS: Ubuntu 24.04 LTS, at least 4 vCPU / 8 GB / 80 GB (current use: 1.1 GiB RAM, 17 GB disk) | V sizing, P choice |
| 4 | Base hardening: user `deploy` with sudo by password, key-only SSH, `PermitRootLogin no` (verify with `sshd -T`), ufw allow 22/80/443 only, fail2ban sshd, unattended-upgrades, timezone decision (keep `Europe/Berlin` or use UTC and document it) | V current, P improvements |
| 5 | Install PostgreSQL 18 (PGDG), Nginx, certbot, git; Go 1.25.x at `/usr/local/go`; Node 24 / npm 11 | V versions |
| 6 | Create the role `superso_live` and the database `superso_production` (the config loader requires exactly these names, `127.0.0.1:5432`, `sslmode=disable`) | V (E6) |
| 7 | Create `/opt/superso/current`, `/home/deploy/.config/superso` (700), `/home/deploy/backups` (700) | V layout |
| 8 | Add a new GitHub deploy key for the new host (read-only) and clone `superso_live` into `/home/deploy/apps/superso_live` | V layout, P new key |
| 9 | Build `api-<sha>` and `dist-<sha>` for the frozen commit (Phase D) and compare `vcs.revision` | V procedure |
| 10 | Transfer `api.env` over an encrypted channel (scp between hosts, never through chat or Git); keep **identical** `JWT_SECRET` and `API_KEY_ENCRYPTION_KEY`; set file `root:root 600` | V names, P transfer |
| 11 | Install the unit file (§2.6) and the Nginx site files (§4.2) with HTTP-only first, or copy certificates (see 16) | V content |
| 12 | Rehearsal: copy the latest dump, restore into `superso_production`, start the API, check `/ready`, compare table counts with the source | V method (E4) |
| 13 | Smoke test the new host through a hosts-file override or a temporary hostname (no DNS change yet) | P |
| 14 | Lower the DNS TTL of `superso.live`, `www`, `api` at Spaceship 24 h before the cut-over | P |
| 15 | Configure backups on the new host (§9.3) before it takes traffic | P |
| 16 | TLS: issue certificates on the new host after DNS points there (HTTP-01), or briefly copy the existing `/etc/letsencrypt` lineage. Copying private keys needs owner approval. | P |
| 17 | Cut-over: announce the window; stop `superso-api` on the old host (writes stop); take the final dump; verify sha256; transfer; restore on the new host; start the API | P |
| 18 | Change the DNS A records to the new IP (and AAAA if added) | P |
| 19 | Verify: `/health`, `/ready`, dashboard, sign-in, an SDK call, WebSocket, external provider callbacks (OAuth callback URLs use `OAUTH_CALLBACK_BASE_URL`, unchanged hostname) | V endpoints |
| 20 | Monitor 24–72 h; keep the old host stopped but intact for rollback (rollback = DNS back + restart the old API, after reconciling writes) | P |
| 21 | Update this runbook, PROJECT_STATUS, the handover and the release registry with the new host facts | P |
| 22 | After owner sign-off: delete the old host's secrets and data securely, revoke the old GitHub deploy key and SSH keys, cancel the old VPS (Miftax must be migrated or kept separately first) | P |

---

## 11. Secrets and configuration inventory

Values are never recorded. All values: `[REDACTED]`.

### 11.1 API environment file `/home/deploy/.config/superso/api.env` (root:root 600)

Key names observed in the 2026-12-07 pre-check log **[VERIFIED E4]**:

| Key | Purpose | Secret? | Migration requirement |
|---|---|---|---|
| `APP_ENV` | Must be `production`; enables the Production config guards | No | Same value |
| `PORT` | API listen port (8080) | No | Same unless Nginx changes |
| `DATABASE_URL` | PostgreSQL URI; must be `superso_live@127.0.0.1:5432/superso_production?sslmode=disable` | **Yes** (password) | New password allowed if the role is recreated; same shape |
| `JWT_SECRET` | Signs sessions/JWT; **also derives the AES key encrypting stored provider credentials** | **Yes, critical** | Must be identical, or all stored provider credentials are lost and sessions invalid |
| `API_KEY_ENCRYPTION_KEY` | Encrypts repeat-copy API key secrets | **Yes, critical** | Must be identical |
| `SUPER_ADMIN_SETUP_SHA256` | Hash used for super-admin setup | Sensitive | Same |
| `TRUSTED_PROXIES` | Proxy addresses trusted for client IP | No | Must match the Nginx location (loopback) |
| `TRUSTED_PROXY_HEADER` | Header carrying the client IP | No | Same |
| `WEBSITE_CLOUDINARY_CLOUD_NAME` | Website media cloud | No (identifier) | Same |
| `WEBSITE_CLOUDINARY_UPLOAD_PRESET` | Website upload preset | Low | Same |
| `OAUTH_CALLBACK_BASE_URL` | Public base for OAuth callbacks (`https://api.superso.live`), added 2026-12-07 | No | Same while the hostname stays |

Other keys supported by the code but **not** present in the observed list **[VERIFIED E6]**: `BIND_ADDRESS` (unset → listens on all interfaces), `APP_NAME`, `APP_REGION`, `GO_ENV`, `MEDIA_PUBLIC_IPS`, `MEDIA_UDP_PORT_MIN`, `MEDIA_UDP_PORT_MAX`, `MEDIA_ICE_INCLUDE_LOOPBACK`, `WEBSITE_CLOUDINARY_API_KEY`, `WEBSITE_CLOUDINARY_API_SECRET`, `DATABASE_EXPECTED_HOST` (non-Production only).

### 11.2 Other secrets and sensitive material

| Item | Location | Purpose | Tag |
|---|---|---|---|
| `api.env` copies | `/home/deploy/.config/superso/api.env.backup` (2026-11-04), each `backups/superso-pre-*/api.env` | Rollback | **[VERIFIED E1]** — every copy is a full secret set; include them in any rotation or secure deletion |
| Dashboard build env | `frontend/.env.production` (`VITE_API_URL`, `VITE_CLOUDINARY_CLOUD_NAME`, `VITE_CLOUDINARY_UPLOAD_PRESET`) | Build-time public values (end up in the JavaScript) | **[VERIFIED E4]** names |
| Owner setup secret | `/home/deploy/superso-owner-setup-secret.txt` (600) | Initial super-admin setup | **[VERIFIED]** exists; never read |
| GitHub deploy key | `/home/deploy/.ssh/superso_github_deploy` | Presumed access to `superso_live` | **[VERIFIED]** name; scope/read-only **[UNVERIFIED]** |
| Other SSH keys | `/home/deploy/.ssh/id_ed25519`, Miftax keys | Various | **[VERIFIED]** names |
| TLS private keys | `/etc/letsencrypt/live/*/privkey.pem` (root-only) | HTTPS | **[VERIFIED E2]** paths |
| Database dumps | `backups/*/superso_production.dump`, `database.dump` | Full copies of Production data, including personal data | **[VERIFIED E1]** |
| Per-project provider credentials | PostgreSQL (encrypted columns) | Resend, SMS, OAuth, payments, AI, FCM | **[VERIFIED E6]** |
| sudo password of `deploy` | Owner only | Root actions | Policy: never in scripts/chat/Git |
| Infisical reference `Superso Live / Production / /vps-deployment / VPS_SUDO_PASSWORD` | Owner-requested reference | Not provisioned or used | **[UNVERIFIED]** (see [deployment.md](deployment.md)) |

Safe inspection: print key **names** only (Phase E). Do not use `cat`, `env`, `systemctl show -p Environment`, or `/proc/<pid>/environ` on Production.

---

## 12. Daily operations command reference

Run as `deploy` unless the command uses `sudo` (the owner types the password). Commands using `sudo -u postgres psql` assume Ubuntu peer authentication for the `postgres` OS user, which is **[UNVERIFIED]** on this host (pg_hba.conf is root-only).

### 12.1 Read-only

| Purpose | Command |
|---|---|
| Service status | `systemctl status superso-api --no-pager` |
| All key services | `systemctl is-active superso-api nginx postgresql@18-main fail2ban ufw` |
| Local health / readiness | `curl -fsS http://127.0.0.1:8080/health; curl -fsS http://127.0.0.1:8080/ready` |
| Public checks | `curl -s -o /dev/null -w '%{http_code}\n' https://api.superso.live/ready` |
| API logs (recent) | `sudo journalctl -u superso-api --since "-30 min" --no-pager -o cat \| tail -100` (as `deploy` without `adm`/`systemd-journal` membership, journal access is limited) |
| API errors only | `sudo journalctl -u superso-api --since today -o cat \| grep '"level":"ERROR"' \| tail -50` |
| Nginx logs | `sudo tail -n 100 /var/log/nginx/error.log` ; `sudo tail -n 100 /var/log/nginx/access.log` |
| Nginx config test | `sudo nginx -t` |
| Active binary | `sha256sum /opt/superso/current/api; ls -l /opt/superso/current` |
| Live source commit | `git -C /home/deploy/apps/superso_live rev-parse HEAD` |
| Listening ports | `sudo ss -tlnp` |
| Disk / memory / load | `df -h /; free -h; uptime` |
| Biggest directories | `sudo du -xh --max-depth=2 /home/deploy /var/log /var/lib/postgresql 2>/dev/null \| sort -h \| tail -15` |
| Database size | `sudo -u postgres psql -X -At -d superso_production -c "SELECT pg_size_pretty(pg_database_size(current_database()))"` |
| Applied migrations | `sudo -u postgres psql -X -At -d superso_production -c "SELECT id, name, applied_at FROM schema_migrations ORDER BY id DESC LIMIT 15"` |
| Connections | `sudo -u postgres psql -X -At -c "SELECT datname, usename, state, count(*) FROM pg_stat_activity GROUP BY 1,2,3"` |
| Certificates | `sudo certbot certificates` |
| Firewall | `sudo ufw status verbose` |
| fail2ban | `sudo fail2ban-client status sshd` |
| Effective sshd | `sudo sshd -T \| grep -E 'permitrootlogin\|passwordauthentication'` |
| Backups present | `ls -l /home/deploy/backups; du -sh /home/deploy/backups/*` |

### 12.2 State-changing (approved change only)

| Purpose | Command | Effect |
|---|---|---|
| Restart API | `sudo systemctl restart superso-api` | ~2 s outage; drops WebSockets; applies pending migrations |
| Reload Nginx | `sudo nginx -t && sudo systemctl reload nginx` | Config change without dropping connections (also affects Miftax) |
| Certificate renewal test | `sudo certbot renew --dry-run` | Contacts Let's Encrypt staging; no change to live certs, but pre/post/deploy hooks may still run: check `/etc/letsencrypt/renewal/*.conf` first |
| Manual database backup | `sudo sh -c 'umask 077; sudo -u postgres pg_dump -Fc -d superso_production > /home/deploy/backups/manual-$(date -u +%Y%m%dT%H%M%SZ).dump'` | Load on the database; uses disk; file root 600 |
| Journal vacuum | `sudo journalctl --vacuum-size=1G` | **[DESTRUCTIVE]** for old logs; keep evidence first |

---

## 13. Troubleshooting

Each entry: read-only checks first, then the state-changing fix (approved only).

| Symptom | Read-only diagnosis | Likely cause | Fix (state-changing) |
|---|---|---|---|
| **502 Bad Gateway** on `api.superso.live` | `systemctl status superso-api`; `curl 127.0.0.1:8080/health`; `journalctl -u superso-api -n 100`; `sudo tail /var/log/nginx/error.log` ("connect() failed … 127.0.0.1:8080") | API stopped, crashed, still starting (migrations) or failed after a release | Wait for migrations if they are running; `sudo systemctl restart superso-api`; after a release use Scenario B |
| **503** | Is it from Nginx or the API? `curl -i 127.0.0.1:8080/ready` | `/ready` fails the database ping, or the API rejected the request (rate limit/maintenance) | Fix the database (below); 503 from the API itself: read the log message |
| **API startup failure / crash loop** | `systemctl status` (restart counter); `journalctl -u superso-api -b -o cat \| grep -iE 'error\|fatal\|config' \| tail` | Config validation (missing or invalid env key), database unreachable, migration error, port 8080 in use (`sudo ss -tlnp \| grep 8080`) | Fix the cause; env: Scenario C; binary: Scenario B |
| **Blank dashboard** | `curl -s https://superso.live/ \| head`; `ls frontend/dist/index.html frontend/dist/assets \| head`; browser console (wrong `VITE_API_URL`, missing chunk) | Missing or half-switched `dist`, wrong build env, stale cache after a release | Scenario A; rebuild with the correct `.env.production` |
| **Database failure** | `systemctl status postgresql@18-main`; `pg_lsclusters`; `sudo tail -50 /var/log/postgresql/postgresql-18-main.log`; `df -h /` | Service stopped, disk full, too many connections (`max_connections=100`) | `sudo systemctl start postgresql@18-main` (Miftax may share the instance); free disk; find connection leaks |
| **Migration failure at startup** | `journalctl -u superso-api -o cat \| grep -i migration \| tail`; `schema_migrations` last rows | Data conflict with a new constraint (see the PREFLIGHT SQL in `backend/internal/modules/auth/migrations/`) | Each migration is one transaction, so a failed one is rolled back. Roll back the binary (Scenario B), fix data with a reviewed script or ship a forward fix. Never edit applied migrations. |
| **Environment error** ("required", "refusing", "invalid DATABASE_URL") | Error text in the journal; key names (Phase E) | Missing key, the Production guard rejecting a non-Production DSN, a typo | Correct the single key (Scenario C). Never print values. |
| **CORS errors** in the browser | Browser console origin; `curl -i -H 'Origin: https://superso.live' https://api.superso.live/health` | Origin not allowed (fixed historically in `f1cb4e6`), wrong `VITE_API_URL` origin | Code or config fix through a release; no Nginx header hacks |
| **SSL expiry / TLS error** | `echo \| openssl s_client -connect api.superso.live:443 -servername api.superso.live 2>/dev/null \| openssl x509 -noout -enddate`; `sudo certbot certificates`; `systemctl list-timers certbot.timer` | Renewal failing (port 80 blocked, DNS changed, Nginx config error) | `sudo certbot renew --dry-run`, then `sudo certbot renew` and `sudo systemctl reload nginx` |
| **Disk exhaustion** | `df -h /`; `du` (§12.1); `journalctl --disk-usage` | Backups (125 MB per release), old `dist-*`/`api-*`, journal (1.7 G), Nginx logs, `node_modules`, Go cache | Move or prune old artifacts only after keeping the previous release and the latest proven backup; owner approval for deletions |
| **Memory exhaustion** | `free -h`; `ps aux --sort=-%mem \| head`; `journalctl -k \| grep -i oom` | Leak, Miftax processes, build (`npm ci`/`go build`) during peak | Restart the affected service; build outside peak hours |
| **Git authentication failure** on the VPS | `ssh -T git@github.com` (as `deploy`); `git -C … remote -v` | Deploy key removed or rotated on GitHub, `~/.ssh/config` changed | Owner re-adds the read-only deploy key in GitHub settings; never copy personal keys to the VPS |
| **OAuth callback failure** (Google/Facebook) | Provider error page (redirect_uri mismatch); `grep -c '^OAUTH_CALLBACK_BASE_URL=' api.env` (as root, count only); API log around `/oauth` | Provider console redirect URI not matching `https://api.superso.live/...`, return URL not allow-listed (ADR-0003) | Fix the provider console or project allow-list; Production OAuth is **[UNVERIFIED]** live |
| **SMS failure** (Hormuud / Africa's Talking) | Dashboard SMS logs; API log `africastalking:` / `hormuud`; Hormuud credit ledger balance | Credentials, sender ID, insufficient prepaid credit/package/tariff, number format | Fix per-project integration in the dashboard; Hormuud has **not sent a real SMS** in Production yet **[HISTORICAL E5]** |
| **Email failure** (Resend) | Notification logs; API log for Resend errors | API key, unverified sender domain, provider outage | Fix the integration; live email in Production **[UNVERIFIED]** |

---

## 14. Environment isolation

| Environment | Database | API | Access | Tag |
|---|---|---|---|---|
| Development | Neon project `superso-development` (id `wild-sun-99948240`) | Local (`local/superso-local.sh`) | Owner workstation, `backend/.env` | **[HISTORICAL]** ([ADR-0002](../decisions/ADR-0002-nonproduction-database-isolation.md)) |
| Staging | Separate Neon project `superso-staging` (id `crimson-sound-54049000`) | Local, explicit staging mode | `backend/.env.staging` | **[HISTORICAL]** |
| Production | VPS PostgreSQL 18, `superso_production`, loopback only | This VPS | `deploy` SSH + owner sudo | **[VERIFIED E1]** |

Isolation controls:
- The Production config loader accepts only the loopback Production DSN; non-Production modes refuse the Production identity and check `DATABASE_EXPECTED_HOST`. **[VERIFIED E6]**
- PostgreSQL is not reachable from outside the VPS (loopback, and 5432 filtered externally). Development/Staging cannot connect to it by accident. **[VERIFIED E1, E3]**
- Staging uses a different session cookie name (`superso_session_staging`). **[VERIFIED E6]**
- Separate secrets per stage are policy; that Production `JWT_SECRET`/`API_KEY_ENCRYPTION_KEY` differ from the non-Production values was **not compared** (owner decision 2026-12-04 not to fingerprint Production). **[UNVERIFIED]**
- Never load Development or Staging data into Production, or Production dumps into Neon. **[RECOMMENDED]** (policy)

---

## 15. Checklists

### 15.1 Deployment

- [ ] Owner approval for the exact commit; manifest started
- [ ] Development + Staging evidence on the same candidate; SDK impact recorded
- [ ] Migrations reviewed; previous-binary compatibility decided
- [ ] New env keys identified, values planned (never in chat)
- [ ] Pre-flight healthy; disk sufficient; live hash matches the records
- [ ] `origin/main` = approved commit; `--ff-only` merge
- [ ] Builds as `deploy`; `vcs.revision` matches; `go vet` clean; `index.html` present
- [ ] Backup and restore gate passed; backup path recorded
- [ ] Backend healthy within 180 s; migrations logged
- [ ] Frontend switched; previous `dist` kept
- [ ] Public 200s; authenticated smoke; 30 min watch
- [ ] Manifest, registry, status and handover updated

### 15.2 Rollback

- [ ] Symptom and evidence captured (logs, hashes, times)
- [ ] Scenario chosen (A–E) and owner informed/approved
- [ ] Rollback artifact exists and its hash matches the record
- [ ] Failed artifact kept (renamed, not deleted)
- [ ] Health, readiness and public checks pass
- [ ] Data written since the release assessed (especially for E)
- [ ] Incident/manifest record written; follow-up task registered

### 15.3 Database migration

- [ ] Migration is additive or has a reviewed expand/contract plan
- [ ] PREFLIGHT queries run on a protected copy where relevant
- [ ] Tested twice on a disposable database (idempotent startup)
- [ ] Staging applied with representative data; duration measured
- [ ] Pre-release dump taken and **restore verified**
- [ ] Previous binary runs on the new schema (or rollback means a restore)
- [ ] Post-migration: `schema_migrations`, row counts, constraints, sample reads

### 15.4 Emergency (outage)

- [ ] `curl https://api.superso.live/ready`, `https://superso.live` — which part is down?
- [ ] `systemctl is-active superso-api nginx postgresql@18-main`
- [ ] `df -h /`, `free -h`
- [ ] `journalctl -u superso-api -n 100 -o cat` and the Nginx error log
- [ ] Recent change? → roll it back (§8) before deeper debugging
- [ ] Owner informed (SEV per [incidents](incidents.md)); actions timestamped
- [ ] Do not delete, re-migrate or rotate anything without owner approval

---

## 16. Known risks and open items

| # | Risk / gap | Impact | Tag | Suggested action [RECOMMENDED] |
|---|---|---|---|---|
| R1 | No scheduled or off-host database backup found; all observed backups on the same disk | VPS or disk loss may mean total data loss | **[VERIFIED]** same-disk location; off-host copies, provider snapshots and root cron **[UNVERIFIED]** | Daily encrypted off-host dumps (§9.3) |
| R2 | `JWT_SECRET` / `API_KEY_ENCRYPTION_KEY` only on this host (plus same-host copies) | Losing them makes stored provider credentials unrecoverable | **[VERIFIED]** location | Off-host sealed custody by the owner |
| R3 | API binds `0.0.0.0:8080` | Safe only while the firewall/provider filter holds | **[VERIFIED]** filtered | Set `BIND_ADDRESS=127.0.0.1` in a future approved change |
| R4 | Shared host with Miftax (Nginx, PostgreSQL instance, `deploy` user, reboots) | A change or compromise on one affects the other | **[VERIFIED]** | Separate users or hosts; document the coupling for every change |
| R5 | `sshd` effective `PermitRootLogin` unknown; conflicting lines exist | Possible root SSH exposure | **[UNVERIFIED]** | `sudo sshd -T` check |
| R6 | ufw rule list, root crontab, certbot renewal success, effective TLS protocols not inspected | Unknown | **[UNVERIFIED]** | Owner-run read-only `sudo` checks (§12.1) |
| R7 | Multiple plaintext `api.env` copies and database dumps under `/home/deploy` | Wider secret and personal-data footprint | **[VERIFIED]** | Retention policy; secure deletion of superseded copies (owner-approved) |
| R8 | Build tools, source and runtime artifacts on the Production host; manual, untested-by-CI deploys | Supply chain and human error | **[VERIFIED]** | Build in CI; deploy signed artifacts |
| R9 | No external monitoring or alerting | Outages noticed by users | **[HISTORICAL]** ([monitoring.md](monitoring.md)) | External `/ready` probe and alerts |
| R10 | Live SMS (Hormuud/AT), email (Resend), Google/Facebook sign-in, authenticated Production smoke not verified; no authorized Production test account | Functional failures unnoticed | **[HISTORICAL E5]** | Owner-run live checks |
| R11 | Servers calling `/v1/users/*` need `users:admin` API keys since 34d0d57 | Breaking change for integrators | **[HISTORICAL E5]** | Communicate and verify |
| R12 | Database restore by rename (Scenario E) never rehearsed | Slower or failed recovery | **[UNVERIFIED]** | Rehearse on a copy |
| R13 | xrdp desktop installed on a server | Extra attack surface (loopback-only today) | **[VERIFIED]** | Remove if unused (owner decision) |
| R14 | Untracked rollback artifacts in the Git working tree | `git clean` would delete rollback assets and the live `dist` | **[VERIFIED]** | Move artifacts outside the repo in a future layout |
| R15 | Neon credentials were pasted in chat during an earlier session | Non-Production credential exposure | **[HISTORICAL]** | Rotate Neon passwords |

---

## 17. Related documents

- Existing short runbooks: [deployment](deployment.md), [backup-restore](backup-restore.md), [migrations](migrations.md), [monitoring](monitoring.md), [incidents](incidents.md), [release](release.md), [CI/CD](cicd.md)
- Historical guides: [Production deployment guide](../project-knowledge/02-PRODUCTION-DEPLOYMENT-GUIDE.md), [VPS operations guide](../project-knowledge/SUPERSO_LIVE_VPS_OPERATIONS_GUIDE.md)
- Templates: [`deploy/production/`](../../deploy/production/) (unit, Nginx example, env example, restore rehearsal)
- Release evidence: [release registry](../../releases/RELEASE_REGISTRY.md), [34d0d57 manifest](../../releases/reports/AUTHVNEXT-candidate-7.md)
- Policy: [ADR-0002](../decisions/ADR-0002-nonproduction-database-isolation.md), [SDLC](../engineering/sdlc.md), [documentation policy](../engineering/documentation-policy.md), [security](../security/security.md)

**Historical registration note (originating mission; superseded by the dated registration update below):**

*This document was produced without any change to Production. Registration in `PROJECT_INDEX.md` and the operations index is pending owner approval (the mission authorized only this single file).*

**Registration update — 7 December 2026:** the owner now authorizes permanent registration. [Project index](../../PROJECT_INDEX.md), [operations index](README.md), engineering entrypoints, SDLC and release/deployment references register this as the authoritative Production operational runbook. Original evidence tags/observations/commands above remain unchanged; this integration performed no Production checks or commands. The owner-described Infisical/secure-clipboard sudo workflow is documented separately in [credential policy](../engineering/tools/infisical-and-clipboard.md#owner-described-production-credential-workflow); its runtime safety and scoped machine-identity enforcement are not inferred from existing owner authentication.
