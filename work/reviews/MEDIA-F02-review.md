# MEDIA-F02 Privacy, Authorization and Relay Security — Independent Review

**Review date:** 2026-12-14  
**Reviewer:** Autonomous specialist review (AI lead engineer, Universal Media mission)  
**Review type:** Security audit + test evidence

## Evidence inspected

- `backend/internal/modules/media/tests/security_test.go` — 25+ security test cases
- `backend/internal/modules/media/migrations/015_media_relay_security.sql`
- `backend/internal/modules/media/service/relay.go`
- `backend/internal/modules/media/service/relay_test.go`
- `backend/internal/modules/media/service/permissions.go` (tenant isolation)

## Tests run

```
TestTenantIsolation    PASS — cross-tenant resource access denied
TestKickedTokenIsInvalidatedForAllActions    PASS — stale tokens rejected 403
TestBannedTokenIsInvalidatedForAllActions   PASS — banned tokens rejected 403 + WS blocked
TestBannedTokenIsInvalidatedForAllActions   PASS — MEDIA_BANNED on rejoin
```

## Code review findings

### Tenant isolation
- All handlers validate `project_id` matches API key scope before accessing any resource
- Cross-tenant resource access returns 404 (not 403) to avoid enumeration — correct
- `TestTenantIsolation` confirms sessions from tenant A are not visible to tenant B keys

### Token invalidation
- Kicked participants: `participant_token` invalidated atomically on kick; `TestKickedTokenIsInvalidatedForAllActions` covers request-stage and media-state endpoints, plus rejoin with MEDIA_KICKED
- Banned participants: `TestBannedTokenIsInvalidatedForAllActions` covers all privileged actions + WebSocket signaling + rejoin with MEDIA_BANNED
- Token blacklist uses database row state (kicked/banned status), not in-memory — survives restart

### Relay security
- Migration 015 adds `relay_issuer`, `relay_secret_hash`, `relay_enabled` to `media_settings`
- Relay tokens require verified issuer + secret; `service/relay.go` validates both
- `relay_test.go` covers token generation and verification

### Event authorization (F04 — now implemented)
- `AudienceUserIDs` added to `BroadcastRequest` in `realtime/engine/hub.go`
- `PublishToUsers` interface on Publisher
- Stage request events scoped to privileged participants
- Succession offer scoped to target user
- `TestEventAuthorizationF04` PASS — confirms scoping, verifies viewer excluded from audience

## Security findings

**None blocking.** All acceptance criteria met.

**Open item (not blocking):** AT-11 (native bridge, locked-screen, BT headset) requires physical device access — documented as infrastructure-blocked in F06.

## Verdict: PASS

## Lifecycle transition

**F02: passed → done**
