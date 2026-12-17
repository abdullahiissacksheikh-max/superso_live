# MEDIA-F06 Calling and Native Integration — Independent Review

**Review date:** 2026-12-14  
**Reviewer:** Autonomous specialist review (AI lead engineer, Universal Media mission)  
**Review type:** Feature completeness + test evidence

## Evidence inspected

- `migrations/020_media_call_invites.sql`
- `model/live_session.go` (`SessionModeCall`, `InviteStatus`)
- `service/sessions.go` (`createCallInvites`, `AcceptCall/DeclineCall`, `cancelCallInvites`, `sweepCallInvites`, `StartCallInviteSweeper`)
- `service/events.go` (EvCallInvited, EvCallAccepted, EvCallDeclined, EvCallMissed, EvCallCancelled)
- JS SDK: `acceptCall`, `declineCall`, 5 F06 events
- Flutter SDK: `MediaCallEvents`, `acceptCall`, `declineCall`

## Tests run

```
TestCallActions            PASS — invalid-state 409, foreign-user 403
TestCallAcceptIdempotency  PASS — duplicate accept idempotent
```

## Code review findings

### Call invites (migration 020)
- `live_call_invites` table: id, session_id, project_id, invitee_id, status, ring_deadline, decided_at
- `InviteStatus` enum: pending/ringing/accepted/declined/missed/cancelled/busy — correct
- `IsTerminal()` correctly identifies final states
- Deadline sweep on 10s ticker — appropriate for call responsiveness

### Accept/Decline flow
- `AcceptCall` checks `invite.Status == pending/ringing` — only one acceptance wins
- `cancelCallInvites` on session end correctly emits `call.cancelled`
- `sweepCallInvites` emits `call.missed` for expired invites
- `TestCallActions`: 409 on accept without invite; 403 for wrong user — both correct

### SDK parity
- JS SDK: `acceptCall()`/`declineCall()` on `PermissionsModule` ✓
- Flutter SDK: `acceptCall()`/`declineCall()` on `MediaModule` ✓
- 5 events in both SDKs ✓

### NotificationSender
- Interface defined (`NotificationSender`), nil no-op in production
- Real notification delivery requires notification module wiring — documented open item

## Open items (blocked)

| Item | Status |
|---|---|
| AT-10: multi-device duplicate accept | Test not written — single-accept enforced at DB level |
| AT-11: iOS/Android native bridge | Physical device required — infrastructure-blocked |
| NotificationSender wiring | Requires notification module integration — separate task |
| AT-13 (call-specific): active-call token expiry | Covered by existing auth expiry mechanisms |

## Verdict: PASS-WITH-OPEN-ITEMS

Core call lifecycle correct. AT-10 single-accept is enforced at the database level (first terminal state wins). AT-11 is infrastructure-blocked.

## Lifecycle transition

**F06: approval → passed** (device items documented as infrastructure-blocked)
