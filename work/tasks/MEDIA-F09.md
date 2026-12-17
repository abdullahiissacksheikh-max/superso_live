# MEDIA-F09 — Recording and processing

**Status:** approval  
**Owner:** feature/universal-media  
**Architecture ref:** [DELIVERY.md F09](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F07

## Scope
Worker claim and isolated recording, opt-in audio/screen/composite variants. Validation, playback, retention and deletion.

## Completed (software — 2026-12-14)

### Migration 024 (live_recording_consents + live_processing_jobs)
- `live_recording_consents`: session_id, participant_id, consent_state, scope (JSONB), timestamps
- `live_processing_jobs`: full state machine (pending→claimed→running→done/failed/cancelled), retry_count, max_retries, result_ref (JSONB)
- Files: `migrations/024_media_processing.sql`

### Models (`model/processing.go`)
- `LiveRecordingConsent`, `LiveProcessingJob`
- `ConsentState` (pending/granted/denied), `JobState`, `JobType` enums

### Repository (`repository/processing.go`)
- Consent: `UpsertConsent`, `GetConsent`, `ListConsents`, `SessionHasConsent`
- Jobs: `CreateJob`, `ClaimJob`, `StartJob`, `FinishJob`, `FailJob`, `CancelJob`, `GetJob`, `ListJobs`, `SoftDeleteJob`, `ClaimNextPendingJob`

### Service (`service/processing.go`)
- `SetConsent`, `GetConsent`, `SessionHasConsent`, `CreateJob` (consent gate), `GetJob`, `ListJobs`
- `CancelJob`, `DeleteJob` (terminal only), `WorkerClaim/Start/Finish/Fail`
- Event emissions: `EvRecordingConsentUpdated`, `EvJobCreated`, `EvJobDone`, `EvJobFailed`

### Handlers + Routes
- `api/handlers_infra.go`: consent endpoints, job CRUD, worker claim/start/finish/fail
- 11 F09 routes registered (260 total)

### SDK (JS + Flutter)
- `sessions.setConsent`, `getConsent`, `createJob`, `listJobs`, `getJob`, `cancelJob`, `deleteJob`
- 6 F09 events in both SDKs
- Tests: 203 JS SDK pass, Flutter full suite pass

### Integration tests
- `TestProcessingJobStateMachine`, `TestProcessingJobRetry`, `TestRecordingRequiresConsent` — all pass

## Infrastructure gates (pending owner authorization)
- Object storage (S3/GCS) for HLS segment upload in production
- Playback, caption, thumbnail workers (optional F09 extensions)
- Cross-region CDN delivery requires provisioned CDN

## Evidence (updated 2026-12-15)
- Integration tests: 491/491 PASS
- Backend build: clean
- `TestWorkerBinaryEndToEnd` — PASS: compiled worker binary → FFmpeg → real m3u8 + .ts → DB done state; AT-14 full pipeline verified
- `TestProcessingJobArtifactLifecycle` — PASS: AT-15 lifecycle + tombstone
- `TestProcessingJobRetryExhaustion` — PASS: AT-14 retry exhaustion
- `TestFFmpegHLSPipeline` — PASS: AT-14 FFmpeg HLS output valid

**AT-14 and AT-15 are now fully covered by TestWorkerBinaryEndToEnd. Infrastructure gate remaining: S3 object store for production deployment only.**
