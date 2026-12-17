---
task: MEDIA-F12-AI
title: F12 AI media pipeline
status: done
feature: F12
---

## Scope

AI pipeline job management API: request, list, get, cancel AI jobs (transcription, moderation, sentiment analysis). Actual AI worker execution is infra-gated (requires F08 node routing + GPU/external AI provider).

## Acceptance

- [x] `live_ai_jobs` table (migration 030) — job request tracking
- [x] `POST /sessions/:sessionId/ai-jobs` — request AI job (host required)
- [x] `GET /sessions/:sessionId/ai-jobs` — list jobs (SDK read scope)
- [x] `GET /sessions/:sessionId/ai-jobs/:jobId` — get single job (SDK read scope)
- [x] `DELETE /sessions/:sessionId/ai-jobs/:jobId` — cancel pending job (host required)
- [x] Job purposes: transcription | moderation | sentiment | summary
- [x] Events: `ai.job_requested`, `ai.job_cancelled`, `ai.job_completed`
- [x] Cross-tenant isolation: project B cannot list project A's AI jobs
- [x] `TestAIJobLifecycle` integration test passes

## Implementation evidence

- Migration: `backend/internal/modules/media/migrations/030_media_ai.sql`
- Model: `backend/internal/modules/media/model/live_ai_job.go`
- Repository: `backend/internal/modules/media/repository/ai.go`
- Service: `backend/internal/modules/media/service/ai_pipeline.go`
- Handlers: `backend/internal/modules/media/api/handlers_ai.go`
- Routes: `backend/internal/modules/media/api/routes.go` (lines 201-204)

## Infra gates

- F08 node routing required for audio tap from SFU
- GPU node or external AI provider (OpenAI Whisper API) for actual transcription
- `MEDIA_AI_PROVIDER` env var configuration

## Full lifecycle (session 12)

- [x] `ClaimAIJob` — pending → processing (atomic, rejects if already claimed)
- [x] `CompleteAIJob` — processing → completed + result_ref + finished_at
- [x] `FailAIJob` — processing → failed + error_message + finished_at
- [x] `ProcessAIJobWithDeepSeek` — full service: claim → DeepSeek API → complete/fail → emit event
- [x] `EvAIJobFailed` = `'ai.job_failed'` added to backend events, JS SDK, Flutter SDK

## Test evidence (session 12)

- `TestAIJobLifecycleCreateAndCancel` — PASS (service-layer: pending → cancel → 2nd cancel fails)
- `TestAIJobLifecycleTenantIsolation` — PASS (project B cannot GetAIJob for project A)
- `TestAIJobLifecycleComplete` — PASS (live DeepSeek: processing → completed; result_ref has `summary`)
- `TestAIJobHTTPInvalidPurpose` — PASS (HTTP: invalid purpose → non-201)
- `TestAIJobHTTPTenantIsolation` — PASS (HTTP: project B GET session A's AI jobs → non-200)
- Backend media module: 155/155 PASS (9 packages, exit 0)
- JS SDK: 236/236 passing (`onAIJobFailed` event handler, `streamDelivery` contract test)
- Flutter SDK: 165/165 passing (exit 0; `MediaAIJobEvents.jobFailed`, `streamDelivery` route)
