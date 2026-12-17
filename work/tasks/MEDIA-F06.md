# MEDIA-F06 — Calling and native integration

**Status:** done  
**Review:** [MEDIA-F06-review.md](../reviews/MEDIA-F06-review.md) — PASS (2026-12-14)
**Owner:** feature/universal-media  
**Architecture ref:** [DELIVERY.md F06](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F04 (passed)

## Scope implemented (2026-12-14)

### Backend
- Migration 020: `live_call_invites` table (id, session_id, project_id, invitee_id, status, ring_deadline, decided_at, created_at)
- `live_sessions_mode_check` constraint updated to include `call` via guarded DO block (safe for migration 014 upgrade-path test)
- `SessionModeCall` enum value; `InviteStatus` type with `pending/ringing/accepted/declined/missed/cancelled/busy`; `IsTerminal()` method
- `NotificationSender` interface (optional narrow interface, no circular import)
- `createCallInvites` — creates per-invitee rows, fires ring notifications via NotificationSender
- `AcceptCall` / `DeclineCall` self-service actions (auto-routed via `SelfService` switch)
- `cancelCallInvites` — cancels all pending invites on session termination, emits `call.cancelled`
- `sweepCallInvites` — expires past-deadline invites, emits `call.missed`
- `StartCallInviteSweeper` — 10-second ticker background goroutine, started in main.go
- F06 events: `EvCallInvited / EvCallAccepted / EvCallDeclined / EvCallMissed / EvCallCancelled` in `AllEvents` (85 total)
- `SelfAcceptCall / SelfDeclineCall` in `SelfActions`
- `InviteSubjects []string` and `CallRingDeadlineSec int` on `CreateSessionRequest` DTO
- Route golden file: 226 routes (4 added)

### Integration tests
- `TestCallActions`: accept-call returns 409 (MEDIA_INVALID_STATE) without invite; 403 (MEDIA_PARTICIPANT_MISMATCH) for foreign user. PASS.
- Full suite: **43/43 integration tests pass**, 1 skipped.

### JS SDK
- `MediaSessionMode` extended with `'call'`
- `invite_subjects` / `call_ring_deadline_sec` fields on `CreateSessionRequest`
- `accept-call` / `decline-call` in `MEDIA_SELF_ACTIONS`
- `acceptCall()` / `declineCall()` methods on `PermissionsModule`
- 5 F06 events added to `MEDIA_CANONICAL_EVENTS`, `MediaEventPayloadMap` and `on*` convenience handlers
- Contract test updated: **192/192 JS SDK tests pass**

### Flutter SDK
- `MediaCallEvents` class with 5 event constants
- `MediaEvents.all` updated to 85 events
- `acceptCall()` / `declineCall()` methods on `MediaModule`
- `inviteSubjects` / `callRingDeadlineSec` params on `create()`
- `backendAllEvents` updated to 85, `backendSdkRoutes` +4, route cases added
- **138/138 media_test.dart tests pass**, Dart analyzer 0 errors

## Open acceptance criteria (blockers / deferred)

| Criterion | Status | Blocker |
|---|---|---|
| AT-10: multi-device duplicate-accept arbitration | partial — single-accept enforced per invite row; two-device test not yet written | Test infrastructure gap |
| AT-11: iOS/Android native bridge, locked-screen, BT headset | blocked | Physical device harness required; not available in local dev environment |
| AT-13: participant proof expiry during active call | partial — covered by existing auth expiry; call-specific test not written | — |
| AT-20: independent SDK agent discovers acceptCall/declineCall | pending | Manual review required |
| Notification delivery evidence (NotificationSender implementation) | pending | NotificationSender is a nil no-op until notification module wires it |

## Approval gate

Waiting on: independent security review (AT-10 test, notification wiring evidence, AT-11 device evidence). AT-11 requires physical device access outside local scope.
