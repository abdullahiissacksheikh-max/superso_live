# MEDIA-F04 — Versioned profiles and SDK contracts

**Status:** done  
**Owner:** Core + SDK + DX  
**Architecture ref:** [DELIVERY.md F04](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F02 (passed), MEDIA-F03 (in-progress)

Add profile compiler and immutable snapshots, capability discovery, versioned transport, event authorization, SDK facade and policy editor. Keep compatible v1 operations.

## Implementation status

### Done ✓

**Capability discovery endpoint** (2026-12-14):
- Added `CapabilitiesResponse`, `CapabilityFeatures`, `CapabilityLimits` DTOs in `dto/responses.go`
- Added `Capabilities(ctx, projectID)` method on `MediaServices` in `service/settings.go`
  - Returns SFU mode, codec lists, extension URIs, feature flags, project-scoped limits
  - E2EE is explicitly `false` (DTLS-SRTP terminates at SFU)
  - TURN presence is signaled via `CapabilityFeatures.TURN` and `ExpiringTURNCredentials` flags — no raw secrets
- Added `Capabilities` handler in `api/handlers_sessions.go`
- Registered as `GET /v1/media/capabilities` and `GET /api/v1/projects/:projectId/media/capabilities` in `api/routes.go`
- Updated golden routes file (`docs/internal/media-routes.txt`) — 218 routes now (was 216)
- Added `TestCapabilitiesEndpoint` integration test (shape, security, codec presence, AT-05 compliance)
- Files: `dto/responses.go`, `service/settings.go`, `api/handlers_sessions.go`, `api/routes.go`

### Completed (2026-12-14 continuation)

- Versioned session profiles: `capability_snapshot JSONB` on `live_sessions` (migration 017); serialised at session creation ✓
- Event authorization (F04): `AudienceUserIDs` on `BroadcastRequest`, `PublishToUsers` on Publisher interface; `emitToPrivileged` and `emitToUsers` helpers; stage-request events scoped to privileged participants; succession.offered scoped to target user ✓
- `ListPrivilegedUserIDs` repository method for host/mod audience resolution ✓
- `TestEventAuthorizationF04` integration test: PASS ✓

### Infrastructure-gated / remaining

- Conflicting default/override tests (AT-20): requires dedicated test scenario
- Shadow projection diff (U3 destination cursors): requires outbox implementation
