# Infrastructure Requirements Report — F08–F12
**Date**: 2026-12-14  
**Branch**: feature/universal-media  
**Status**: Software complete. Infrastructure provisioning required for F08-F10 activation.

---

## Overview

F08–F12 require external infrastructure not available in the local development environment. All service-layer software, migrations, and integration tests are complete. The items below are provisioning and qualification steps the owner must complete before activating each feature in Staging/Production.

---

## F08 — Distributed SFU Placement

**Purpose**: Route WebRTC sessions to the nearest/least-loaded SFU node. Multiple nodes enable geographic distribution and failover.

### Minimum viable setup
- 1 × Hetzner CX32 (4 vCPU x86_64, 8 GB RAM) **or** CAX21 (4 vCPU ARM, 8 GB RAM)
- Ubuntu 22.04 LTS
- UDP ports 10000–20000 open (ICE candidates)
- TCP 443 open (signaling WebSocket)

### Recommended
- 2+ nodes in separate Hetzner DCs (e.g., FSN1 + NBG1) for HA
- CX42 (8 vCPU, 16 GB) if >100 concurrent publishers per node expected

### Dependencies
- PostgreSQL reachable from worker nodes (Neon development or VPS production)
- `media_nodes` + `live_placements` tables — migrations 017 already embedded
- `MEDIA_SFU_LISTEN_ADDR` env var set to node's public IP

### KVM requirement
Pion DTLS requires kernel-level DTLS/crypto support. Hetzner CX (x86) and CAX (ARM) VDS instances expose KVM — verify with:
```
systemd-detect-virt   # must NOT return "none" on bare hypervisor check
```
If the existing production VPS is a container-based VM (OpenVZ/LXC), Pion DTLS will fail silently. **Verify before reuse.**

### Qualification procedure
1. Deploy `backend/cmd/api` to node with `MEDIA_SFU_LISTEN_ADDR=<node-public-ip>`
2. Register node: `POST /api/v1/projects/:projectId/media/nodes`
3. Create session, have two clients join via Pion loopback test against node IP
4. Verify `live_placements` row is created with `node_id` populated
5. Run: `go test ./internal/modules/media/tests/ -run TestNodeRegistration -count=1`

---

## F09 — Recording / Processing

**Purpose**: Record sessions to object storage; run async processing jobs (transcription, archival).

### Minimum viable setup
- 1 × Hetzner CX32 (4 vCPU, 8 GB) for the worker process
- 50 GB attached volume for temporary recording buffer
- Object storage: Hetzner Object Storage (S3-compatible) or Cloudflare R2

### Recommended
- CX42 (8 vCPU, 16 GB) for concurrent jobs (>3 simultaneous recordings)
- Separate bucket per environment (dev/staging/prod) — never share

### Worker binary
`backend/cmd/media-worker` — the Go binary that picks up processing jobs.

> **Open item**: The worker binary entrypoint is not yet implemented. The service-layer skeleton (`service/recording.go`) and state machine (`live_processing_jobs` table) are complete. The worker binary itself (which polls the job queue and calls FFmpeg) requires a separate implementation task authorized by the owner.

### Dependencies
- `live_recording_consents` + `live_processing_jobs` tables — migrations 018+020 already embedded
- FFmpeg available on worker host: `apt install ffmpeg`
- Object store credentials in `MEDIA_WORKER_OBJECT_STORE_ENDPOINT`, `_KEY`, `_SECRET`, `_BUCKET`

### Qualification procedure
1. Deploy worker binary (once implemented)
2. POST `/v1/media/sessions/:id/jobs` with `{"type":"archive"}`
3. Verify job state transitions: `pending → queued → processing → completed`
4. Verify output file appears in object store bucket

---

## F10 — CDN / Viewer Leases

**Purpose**: Issue signed CDN tokens for HLS/DASH viewer access; revocable per-viewer.

### CDN provider options
| Provider | Latency | Cost est. | Notes |
|----------|---------|-----------|-------|
| Bunny.net Stream | ~3–5 s | ~€0.004/viewer-min | Easy signed URLs, edge EU/US |
| Mux | ~2–4 s | ~$0.015/viewer-min | Better analytics, higher cost |
| Cloudflare Stream | ~2–4 s | $5/1000 min stored | Good for archival |

### Dependencies
- `live_viewer_leases` table — migration 019 already embedded
- CDN API key: add to `MEDIA_CDN_API_KEY` in `backend/.env` (never commit)
- `MEDIA_CDN_PROVIDER`, `MEDIA_CDN_BASE_URL` env vars

### Qualification procedure
1. Configure CDN credentials
2. POST `/v1/media/sessions/:id/viewer-leases`
3. Verify `lease_token` returned
4. Use token to access CDN playback URL — verify plays
5. PATCH lease to `revoked` → verify CDN rejects token within TTL

---

## F11 — Regional Scaling

**Purpose**: Route sessions to preferred geographic regions; control admission policy per region.

### Minimum viable setup
- 2+ SFU nodes (see F08) in 2+ regions
- Each node registered with its `region_id` via `PUT /api/v1/projects/:projectId/media/regions`

### Open item: live_sessions.preferred_region
`SelectAdmissionRegion` is implemented but NOT wired into session creation. Required:
1. **Migration 027**: `ALTER TABLE live_sessions ADD COLUMN preferred_region TEXT;`
2. **Wire in service/sessions.go**: Call `SelectAdmissionRegion` at session create time, store result.
3. **Wire in F08 placement**: Use `preferred_region` when selecting a node.

This is a non-blocking open item until F08 multi-node placement is live.

### Qualification procedure
1. Register 2 regions: `PUT /api/v1/projects/:projectId/media/regions` with `name: "eu-west-1"` and `"us-east-1"`
2. Register SFU nodes with `region_id`
3. Create session specifying preferred region (once wiring is done)
4. Verify `live_placements.region_id` is populated with the correct region

---

## F12 — Advanced Integrations

See `work/reports/F12_OPTION_MATRIX.md` for the full option matrix. Summary:

| Option | Infra | Min cost/mo |
|--------|-------|-------------|
| A: E2EE | None (client-side) | €0 |
| B: AI pipeline | GPU node | ~€80+ |
| C: RTMP ingest | 1 × CX21 | €6 |
| D: SIP/PSTN | Twilio/Vonage | ~€20+ (usage) |

---

## VDS Assessment

The planned Hetzner VDS must be verified for:

| Requirement | Check | Why |
|-------------|-------|-----|
| KVM/HVM virtualization | `systemd-detect-virt` | Pion DTLS requires kernel crypto; LXC/OpenVZ will fail |
| ≥4 vCPU | `nproc` | SFU needs at least 4 threads for media forwarding |
| ≥8 GB RAM | `free -h` | Each SFU session uses ~2–10 MB; 8 GB supports ~500 concurrent |
| UDP 10000-20000 open | `nmap -sU -p 10000-10010 <ip>` | ICE candidate reachability |
| TCP 443 open | `curl https://<ip>/health` | WebSocket signaling |

**Recommendation**: Use Hetzner Dedicated (AX series) or verify existing VPS is KVM-based. Do not assume — test before deploying.

---

## Cost Estimates (minimum, single-region, excluding production DB)

| Service | Resource | Monthly est. |
|---------|----------|--------------|
| SFU node (F08) | CX32 | €12 |
| Recording worker (F09) | CX32 | €12 |
| Object storage (F09) | 100 GB | €6 |
| CDN viewer streaming (F10) | 1000 viewer-hours/mo | €15 |
| **Total minimum** | | **~€45/mo** |
| AI pipeline node (F12-B) | GX2-120 GPU | ~€80+ |
| RTMP ingest (F12-C) | CX21 | €6 |

---

## Summary of Owner Actions Required

1. Provision ≥1 Hetzner CX32/CAX21 node — verify KVM
2. Deploy backend/cmd/api to node — test ICE reachability
3. Provision object storage bucket for F09
4. Subscribe to CDN provider for F10
5. Authorize worker binary implementation task (F09 open item)
6. Complete F11 migration 027 and session-wiring
7. Select F12 option(s) — see F12_OPTION_MATRIX.md
