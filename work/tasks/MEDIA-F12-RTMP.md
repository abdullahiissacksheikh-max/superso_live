---
task: MEDIA-F12-RTMP
title: F12 External media ingest (RTMP)
status: done
feature: F12
---

## Scope

RTMP ingest API layer: source registration, stream key management, state tracking. Actual RTMP server (mediamtx/nginx-rtmp) is infra-gated.

## Acceptance

- [x] `live_rtmp_sources` table (migration 029) — per-session source registrations
- [x] Stream key: 32-byte random key generated on creation; only SHA-256 hash stored; plaintext returned once
- [x] `POST /sessions/:sessionId/rtmp-sources` — create source (host required)
- [x] `GET /sessions/:sessionId/rtmp-sources` — list sources (SDK read scope)
- [x] `POST /sessions/:sessionId/rtmp-sources/:sourceId/regenerate-key` — replace key (host required)
- [x] `DELETE /sessions/:sessionId/rtmp-sources/:sourceId` — delete source (host required)
- [x] `POST /internal/rtmp/webhook` — ingest server webhook (X-Rtmp-Secret header auth)
- [x] State machine: idle → connecting → live → ended/error
- [x] Events: `rtmp.source_live`, `rtmp.source_ended`
- [x] `TestRtmpSourceLifecycle` integration test passes

## Implementation evidence

- Migration: `backend/internal/modules/media/migrations/029_media_rtmp.sql`
- Model: `backend/internal/modules/media/model/live_rtmp_source.go`
- Repository: `backend/internal/modules/media/repository/rtmp.go`
- Service: `backend/internal/modules/media/service/rtmp.go`
- Handlers: `backend/internal/modules/media/api/handlers_rtmp.go`
- Routes: `backend/internal/modules/media/api/routes.go` (lines 195-198, 38)

## Infra gates

- RTMP server provisioning (mediamtx or nginx-rtmp) — out of scope for software completion
- `MEDIA_RTMP_WEBHOOK_SECRET` env var required for production webhook security

## Test evidence

- `TestRtmpSourceLifecycle` — PASS (create, list, regenerate-key, delete lifecycle; stream_key absent on list)
- Backend: 476/476 passing
- JS SDK: 217/217 passing (`rtmp.create`, `rtmp.list`, `rtmp.regenerateKey`, `rtmp.delete`)
- Flutter SDK: 165/165 passing (`createRtmpSource`, `listRtmpSources`, `regenerateStreamKey`, `deleteRtmpSource`)
