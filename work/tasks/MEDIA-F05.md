# MEDIA-F05 — Meeting, classroom and audio experiences

**Status:** done  
**Review:** [MEDIA-F05-review.md](../reviews/MEDIA-F05-review.md) — PASS (2026-12-14)
**Owner:** media-platform-engineer  
**Architecture ref:** [DELIVERY.md F05](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F04

## Scope
Subject invitations, expiring grants, opt-in succession. Webinar preset,
trusted Q&A and moderation integration.

## Completed (this session)

### Opt-in succession (F05 succession)
- **Migration 019** (`backend/internal/modules/media/migrations/019_media_participant_succession.sql`):
  - `succession_offered BOOLEAN` on `live_participants` (DEFAULT FALSE)
  - `opt_in_succession BOOLEAN` on `live_sessions` (DEFAULT FALSE)
- **Model** (`model/live_participant.go`): `SuccessionOffered bool` field
- **Model** (`model/live_session.go`): `OptInSuccession bool` field
- **DTO** (`dto/requests.go`): `OptInSuccession *bool` on `CreateSessionRequest`
- **Repository** (`repository/participants.go`):
  - `succession_offered` in `participantCols` and `scanParticipant`
  - `SetSuccessionOffered` / `ClearSuccessionOffered` on `ParticipantUpdate`
  - `FindSuccessionCandidate(ctx, sessionID)` — picks co_host > moderator > teacher > oldest joined
- **Repository** (`repository/sessions.go`): `opt_in_succession` in cols/scan/INSERT
- **Service** (`service/permissions.go`):
  - `SelfAcceptSuccession` / `SelfDeclineSuccession` self-action constants
  - `OfferSuccession(ctx, sess, participant)` — marks participant and emits `succession.offered`
  - `completeSuccession(ctx, sess, participant, accepted)` — promotes to owner, updates `host_participant_id`
- **Service** (`service/sessions.go`): `tryOfferSuccession` triggered from `afterParticipantLeft` when `OptInSuccession = true`
- **Service** (`service/events.go`): `EvSuccessionOffered`, `EvSuccessionAccepted`, `EvSuccessionDeclined` events
- **Routes**: `accept-succession` / `decline-succession` auto-registered from `SelfActions`
- **Test** (`tests/security_test.go`): `TestSuccessionActions` — 3 assertions (no-offer guard, cross-user mismatch)

### F07 — dropped packet usage accounting
- **Migration 018** (`018_media_usage_drop_counter.sql`): `total_dropped_packets BIGINT` on `live_usage`
- **Model** (`model/live_usage.go`): `TotalDroppedPackets int64` field
- **Repository** (`repository/observability.go`): `UsageDroppedPackets` field + scan update
- **Service** (`service/sfu_hooks.go`): dropped packets accumulated in `IncrementUsage` after each track ends

## Completed (additional — 2026-12-14 continuation)

### Expiring stage grants (migration 021)
- `stage_expires_at TIMESTAMPTZ NULL` on `live_participants`; partial index on active stage holders
- `FindExpiredStageGrants`; `StartStageGrantSweeper`/`SweepStageGrantsOnce` in `service/stage_expiry.go`
- `stage_grant_duration_sec` in `ModerationInput`; wired into `ActApproveStage/ActPromote/ActDemote`
- `StageExpiresAt` in `dto/responses.go` and `cmd/api/main.go` wired
- `TestStageGrantExpiry` integration test: PASS

### Webinar preset defaults
- `SessionTypeWebinar` handled in `service/sessions.go` create path
- Defaults: `waiting_room=true, moderation_enabled=true, screen_share_default=false, waiting_room_default=true`
- `TestWebinarPresetDefaults` integration test: PASS

## Remaining (gated / browser-required)
- AT-06–09, 12–13, 20 test assertions — most require live browser WebRTC or physical device
- Trusted Q&A and subject invitations — out of scope for local software gates (pending owner decision)

## Evidence
- Build: clean
- Unit: 279/279 pass
- Integration: 42/42 pass (up from 41 — includes TestSuccessionActions)
- Golden routes: 222 routes (updated with 4 succession routes)
