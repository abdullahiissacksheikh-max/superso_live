# MEDIA-F03 — Interactive Media reliability

**Status:** done  
**Owner:** WebRTC + JS + Flutter  
**Architecture ref:** [DELIVERY.md F03](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F01 (done), MEDIA-F02 (done)

Qualify current roles and SDP first. Repair teardown and restart in Go engine, browser and native adapters. Instrument per-receiver queues. After F04 capability availability separately qualify selection, repair cache, pacing, simulcast and SVC per codec.

## Implementation status

### Done ✓

**Policy-dropped packet counter** (2026-12-14):
- Added `dropped atomic.Int64` to `PubTrack` in `engine/room.go`
- `pump` loop increments `t.dropped.Add(1)` when a track policy (muted/hidden/force-muted) blocks forwarding
- `TrackEnded` hook passes `Dropped: t.dropped.Load()` to `TrackStats`
- Added `Dropped int64` field to `TrackStats` struct in `engine/sfu.go`
- Unit test `TestPolicyDropCounterIncrement` added in `engine/engine_test.go`
- Files: `backend/internal/modules/media/engine/room.go`, `engine/sfu.go`, `engine/engine_test.go`

**Per-receiver queue depth instrumentation** ✓ (2026-12-14):
- Added `ReceivedPackets atomic.Int64` and `ReceivedBytes atomic.Int64` to `Conn` struct in `engine/room.go`
- `pump()` increments subscriber counters on each forwarded packet (after policy check, after `t.local.Write`)
- Added `ReceiverStats` struct and `SFU.SessionReceiverStats(sessionID)` method in `engine/sfu.go`
- Provides application-layer proxy for per-subscriber forwarding depth without internal Pion queue access
- Files: `backend/internal/modules/media/engine/room.go`, `engine/sfu.go`

**AT-08 reconnect/supersede unit test** ✓ (2026-12-14):
- Added `TestAT08SupersedeOnReconnect` in `engine/engine_test.go`
- Verifies: newer same-role connection of the same participant replaces the old one
- Verifies: superseded connection is closed exactly once; newest connection is not closed prematurely
- Verifies: third reconnect also supersedes the second

**AT-06 mic/camera mute/unmute cycle** ✓ (2026-12-14):
- `TestWebRTCMuteAndScreenShareLifecycle` in `tests/webrtc_e2e_test.go`
- Pion Go clients publish mic+camera+screen over loopback ICE
- 3 mute/unmute cycles verified with RTP delivery confirmation
- Mute + reconnect + mute state preserved (server-authoritative) verified
- Audio resumes correctly after reconnect + unmute

**AT-07 screen share stop/restart, ghost track** ✓ (2026-12-14):
- Same test (`TestWebRTCMuteAndScreenShareLifecycle`)
- Screen share stop → server cleanup (flag off, track row ended, event emitted) verified
- Screen share restart after stop verified
- Ghost track detection: old screen share NOT forwarded after stop

**AT-09 concurrent breakout moderation** ✓:
- `TestConcurrentBreakoutModeration` in `security_test.go` — PASS

**AT-13 banned-token invalidation** ✓:
- `TestBannedTokenIsInvalidatedForAllActions` in `security_test.go` — PASS

## Test evidence
All 7 WebRTC tests pass: TestWebRTCEndToEnd, TestWebRTCBreakoutIsolation, TestWebRTCVoiceRoomIsAudioOnly, TestWebRTCIdentityTravelsWithMedia, TestWebRTCReconnectSupersedesStaleConnection, TestWebRTCMuteAndScreenShareLifecycle (+ 1 more).

## Pending independent review
Needs independent review to advance from approval → passed.
