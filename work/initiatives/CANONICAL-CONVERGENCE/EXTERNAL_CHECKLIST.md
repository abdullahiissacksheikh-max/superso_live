# VDS activation, external qualification and release checklist

Everything local work cannot close, in the order to do it. Nothing here is done
and no infrastructure is assumed to exist. Local evidence is in
[QUALIFICATION_RECEIPT.md](QUALIFICATION_RECEIPT.md). Production follows the
[Master Runbook](../../../docs/operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md)
and needs separate owner authorization for each action.

## 0. Before buying

- [ ] The VDS must expose hardware virtualization. Ask Contabo to confirm
      `/dev/kvm` on the chosen plan; the current VPS does not have it
      ([record](../../../deploy/functions/INFRASTRUCTURE_COMPATIBILITY.md)).
- [ ] Sizing starting point, an estimate to confirm by load test: 8 dedicated
      vCPU, 32 GB RAM, 250 GB NVMe. Recording composites (libx264) and FFmpeg
      capture are CPU and disk bound; each recorded track is one FFmpeg process
      plus a temporary file until the recording stops.
- [ ] Public IPv4. Object storage: one application bucket and one separate
      backup bucket with unrelated keys.

## 1. Owner decisions and accounts

- [ ] Behaviour changes to announce to integrators (approved in principle,
      16 December 2026): download tokens need `storage.manage`; recording leases,
      processing jobs, consent and SIP leg lists are restricted to participants,
      hosts or trusted server keys; job sources need a trusted server key; media
      node routes are super-admin only; Storage Engine sources replace direct
      Cloudinary or `aws` uploads by the worker; Cloudinary-only projects cannot
      record; private AI and S3 endpoints need an operator opt-in.
- [ ] Each project that records needs an S3 (Contabo) storage provider, and each
      project that uses AI an AI Gateway provider. The `DEEPSEEK_API_KEY`
      fallback for Media no longer exists.
- [ ] Repair the agent Infisical credential: the `TOKEN` in the engineering shell
      is rejected (HTTP 403) by US Cloud. Needed for scoped live checks.
- [ ] Functions migration 011 stays unregistered pending its own review.

## 2. Host baseline (Ubuntu 24.04 LTS)

- [ ] Non-root deploy user, SSH keys only, unattended security updates, NTP.
- [ ] `ufw`: allow 22 (restricted source), 80, 443, the media UDP range, and TURN
      (3478 tcp/udp, 5349 tcp and its relay range) on the TURN host. Deny
      everything else; PostgreSQL and the API port stay on loopback.
- [ ] TLS with automatic renewal. Nginx proxies `/v1/media/signal` and
      `/v1/realtime` with WebSocket upgrade, and sets the header named by
      `TRUSTED_PROXY_HEADER` (start from
      [the example](../../../deploy/production/api.superso.live.conf.example)).
- [ ] Packages: PostgreSQL 18, FFmpeg (with libx264, libopus, libvpx), GNU
      coreutils, restic 0.17 or newer.
- [ ] systemd limits (`MemoryMax`, `CPUQuota`, `TasksMax`, `LimitNOFILE`) on the
      API and media worker; a size-limited `TMPDIR` for recording and transcoding.

## 3. Stages and secrets

- [ ] Development and Staging stay on their separate Neon projects; Production is
      the VDS PostgreSQL. No shared credentials, buckets or `JWT_SECRET`.
- [ ] Production env: `APP_ENV=production`, `DATABASE_URL` (loopback),
      `JWT_SECRET`, `API_KEY_ENCRYPTION_KEY`, `MEDIA_PUBLIC_IPS`,
      `MEDIA_UDP_PORT_MIN`/`MAX`, `TRUSTED_PROXIES`. Off unless set:
      `STORAGE_LOCAL_ROOT`, `MEDIA_WORKER_SOURCE_ROOT`,
      `MEDIA_SIP_CARRIER_PROJECTS`, `STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS`,
      `AI_ALLOW_PRIVATE_ENDPOINTS`, `MEDIA_SIP_WEBHOOK_SECRET`,
      `MEDIA_RTMP_WEBHOOK_SECRET`, `FUNCTIONS_CONTROL_PLANE_ENABLED` (leave off).
- [ ] Moving an existing Production database needs the same `JWT_SECRET` and
      `API_KEY_ENCRYPTION_KEY`, or stored provider keys become unreadable.

## 4. Database, migrations and rollback

The API applies migrations at startup, and the media worker applies Media
migrations when it starts, so **the first start of a new binary is the
migration**.

1. [ ] Dump the current database and verify a restore (section 6).
2. [ ] Apply to a disposable copy twice; record duration and `schema_migrations`.
3. [ ] Staging on the same candidate.
4. [ ] Stop the old API and worker, start the new API, wait for `/ready`, then
       start the media worker.
5. [ ] Rollback: keep the previous binary and dashboard build. This branch adds
       tables and columns (Media up to 031 and the programmable platform) and was
       not tested with an older binary on the new schema, so plan a database
       restore as the rollback unless that is proven first.

## 5. Services

- [ ] API (`superso-api.service`), checks `/health` and `/ready`.
- [ ] Media worker:
      [unit](../../../deploy/production/superso-media-worker.service), its own
      environment file (`MEDIA_WORKER_DATABASE_URL`, `MEDIA_WORKER_ID`, the same
      `STORAGE_*` settings as the API), FFmpeg on `PATH`. Never run on Linux.
- [ ] SFU: it runs inside the API. Open the UDP range, set `MEDIA_PUBLIC_IPS`,
      test from outside the network with and without TURN.
- [ ] TURN: coturn from
      [the example](../../../deploy/production/turnserver.conf.example), relay
      range open in the firewall, then `turn_url` and the secret in the project's
      media settings.
- [ ] Functions workers: follow
      [the activation runbook](../../../deploy/functions/ACTIVATION_RUNBOOK.md).
      Its software gates ACT-SW01 to SW10 are open; there is **no worker daemon
      to install yet**. Run `qualify-host.sh` first. No microVM has been run.
- [ ] Linux build and full regression on the host (local runs were macOS arm64).

## 6. Contabo Object Storage, backups and recovery

- [ ] Application bucket: rerun `TestStorageDeliveryQualification/s3` with
      `S3_QUAL_*` set to a disposable Contabo bucket (presigned URLs, ACLs, path
      style, so far shown only on MinIO). CORS for browser playback.
- [ ] Backups: activation steps and deletion protection are in
      [backup-restore](../../../docs/operations/backup-restore.md). Then a timed
      restore of a real backup and `restic check --read-data`.
- [ ] Local-provider files are not in the database backup; back them up, or do
      not use the local provider in Production.

## 7. Monitoring

- [ ] External checks of `/ready` and the dashboard; certificate expiry.
- [ ] Disk (PostgreSQL, `TMPDIR`), memory, CPU, FFmpeg process count, media UDP
      reachability.
- [ ] Alerts for failed jobs, backup failure and staleness, restart loops.
      Deliver one test alert end to end.

## 8. Shared environment and provider acceptance

- [ ] Neon Development and Staging: connectivity, migrations, same-candidate
      acceptance (PROG-21).
- [ ] Live evidence: WaafiPay Direct-only (PROG-16/17), Cloudinary storage,
      Africa's Talking (confirm the account is `sandbox` before any test dial),
      AI providers through the Gateway.
- [ ] Physical iOS and Android media tests (AT-11); playback in Safari and
      hls.js; browser acceptance of the dashboard against this candidate
      (PROG-18/20).
- [ ] Web SDK interop (`TestWebSDKInterop`): rebuild the reviewed fixture from
      this candidate's SDK under the programme's runner, then run it.

## 9. Release sequence

1. [ ] Independent security audit of the whole combined candidate.
2. [ ] Reconcile `TASK_REGISTRY.md` (PROG-10 to 24 and the Media rows).
3. [ ] Choose SDK versions (both at least minor), finish changelogs, synchronize
       both official skills
       ([policy](../../../docs/engineering/sdk-skills.md)), verify archives.
4. [ ] Decide whether to rewrite history before pushing: earlier commits tracked
       compiled binaries.
5. [ ] Owner release approval (PROG-23); push; CI.
6. [ ] Deploy Core to Staging, then Production, with backup and rollback ready.
7. [ ] Publish `supersosdk` (first npm OIDC release) and `superso_flutter_sdk`,
       then the skills.
8. [ ] Smoke, 30-minute watch, records (PROG-24).

## Local engineering still open

Not blocked by infrastructure; not done in this candidate.

- Functions: no worker host daemon; the API cannot store secrets or admit
  invocations (custody and input publisher unassembled); no maintenance loop;
  signed HTTP triggers and event producers are not wired (IMP items remain open).
- Telephony audio bridging and RTMP media ingest do not exist.
- Breakout rooms are not recorded, and a recording in progress is lost if the
  API instance hosting the room restarts.
- Chunked uploads can be created but never completed (no chunk route).
- Flutter has no end-to-end encryption frame cryptor (JavaScript has one).
