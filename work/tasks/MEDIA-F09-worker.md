# MEDIA-F09-worker — Media Worker Binary

**Status**: done  
**Date**: 2026-12-15

## Scope

Build the `media-worker` binary that polls for processing jobs and executes them.

## Implementation

### Binary: `backend/cmd/media-worker/main.go`

- Reads env vars: `MEDIA_WORKER_DATABASE_URL` (or `MEDIA_TEST_DATABASE_URL`), `MEDIA_WORKER_ID`, `MEDIA_WORKER_POLL_MS`, `MEDIA_WORKER_JOB_TYPES`, `MEDIA_WORKER_OBJECT_STORE_*`
- Connects to PostgreSQL using `database.Connect`
- Runs media migrations on start
- Poll loop: `ClaimNextPendingJob` → `StartJob` → `executeJob` → `FinishJob`/`FailJob`
- Graceful shutdown on SIGTERM/SIGINT
- `executeJob`: returns skipped result if FFmpeg not available; placeholder result if available (real transcoding is infra-gated)

### CDN Token Signing: `backend/internal/modules/media/service/viewer_lease.go`

- `SignViewerURL(baseURL, lease)` — HMAC-SHA256 signed URL using `MEDIA_CDN_SIGNING_SECRET`; unsigned mode if secret unset
- `VerifyViewerURL(rawURL)` — validates signature and expiry; always true in unsigned mode

## Tests

- `TestCDNTokenSigning` in `tests/coverage_test.go` — unsigned mode, signed mode, tampered sig rejection
- `TestProcessingWorkerClaim` in `tests/coverage_test.go` — job lifecycle (claim by ID → start → finish), two-worker isolation

## Infra gates

Actual media transcoding (FFmpeg → object storage) requires:
1. FFmpeg installed on worker node
2. `MEDIA_WORKER_OBJECT_STORE_*` configured with S3-compatible credentials
3. `MEDIA_CDN_SIGNING_SECRET` set for production CDN URLs

## Evidence

- `go build ./cmd/media-worker/` — PASS
- `go build ./...` — PASS
- Full test suite: 491/491 PASS (2026-12-15 final)
- Route count: 290 (final)
- `TestFFmpegHLSPipeline` — PASS: FFmpeg lavfi → HLS, #EXTM3U + #EXT-X-ENDLIST + non-empty .ts segments
- `TestProcessingJobArtifactLifecycle` — PASS: DB lifecycle claim→start→finish, tombstone, hidden from ListJobs
- `TestProcessingJobRetryExhaustion` — PASS: 2 failures → state=failed
- `TestWorkerBinaryEndToEnd` — PASS (2026-12-15, AT-14 full pipeline): compiled worker binary polls DB, claims job, runs FFmpeg, writes real m3u8 + .ts segments, finishes job in DB with result_ref.output_ref pointing to actual file
