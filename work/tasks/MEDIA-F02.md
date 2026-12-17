# MEDIA-F02 — Privacy, authorization and relay security

**Status:** done  
**Review:** [MEDIA-F02-review.md](../reviews/MEDIA-F02-review.md) — PASS (2026-12-14)  
**Owner:** Security + Backend  
**Authorization:** [OWNER_AUTHORIZATION.md](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/OWNER_AUTHORIZATION.md)  
**Architecture ref:** [DELIVERY.md F02](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md#execution-graph), [DATA_AND_TRUST.md](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DATA_AND_TRUST.md)  
**Depends on:** MEDIA-F01 (approval)

## Scope

Narrow reads and actor policies across handlers, Realtime, SSE and old/new client projections. Enforce creator trust, grants, revocation, relay issuer, node acknowledgment and security audit before private enablement.

**Security boundary:** No unsafe capability must pass through this package. F03-F12 depend on this closure.

## Implementation status

### Done ✓

**Settings credential redaction** (2026-12-14):
- Added `SettingsResponse` DTO to `dto/responses.go` — excludes `TURNUsername`/`TURNCredential`; replaces them with `turn_configured: bool`
- Added `ToSettingsResponse()` mapper
- Updated `GetSettings` and `UpdateSettings` handlers to use the safe DTO
- Added `TestSettingsCredentialRedaction` integration test in `tests/security_test.go`
- Files changed: `backend/internal/modules/media/dto/responses.go`, `backend/internal/modules/media/api/handlers_sessions.go`, `backend/internal/modules/media/tests/security_test.go`

**Expiring relay grants** ✓ (implemented 2026-12-14, pending migration execution):
- Added `TURNSecret *string` to `model.MediaSettings` (field: `db:"turn_secret" json:"-"`)
- Added migration `015_media_relay_security.sql` — idempotent `ALTER TABLE media_settings ADD COLUMN IF NOT EXISTS turn_secret TEXT`
- Added `service/relay.go` with `ExpiringICEServersFor(st, participantID)` and `expiringTURNCredentials(secret, identifier, ttl)`
- Uses HMAC-SHA1 with format `{expiry_unix}:{participant_id}` as username — 4-hour TTL per join
- Fallback: when `TURNSecret` is nil, returns static credentials as before
- Updated join handler to use `ExpiringICEServersFor(res.Settings, res.Participant.ID)`
- Added `turn_secret` to `UpdateSettingsRequest` DTO and service wiring
- Added `TURNSecretConfigured bool` to `SettingsResponse`
- Added 2 relay unit tests in `service/relay_test.go` — both pass
- **Blocker**: migration 015 needs owner pre-approval and Development Neon database start

**Realtime room-scoped subscription filtering** ✓ (implemented 2026-12-14):
- Added `MediaChannelAuthorizer` func type to Hub (`realtime/engine/hub.go`)
- Added `mediaAuthz` field + `SetMediaChannelAuthorizer` / `mediaChannelAllowed` to Hub
- Added media channel check in `Dispatcher.Handle` before subscribe: UUID validation + authorizer call with 3s timeout
- Added `MediaChannelAllowed(ctx, projectID, sessionID, userID)` method on MediaServices (`service/relay.go`)
  - Public sessions: open to all project clients
  - Non-public sessions: only active participants (not left/kicked/banned)
  - Anonymous (nil userID): denied for non-public sessions
- Wired via `rtSvcs.Hub().SetMediaChannelAuthorizer(mediaSvcs.MediaChannelAllowed)` in `cmd/api/main.go`
- New tests: `TestMediaChannelSubscriptionRequiresAuthorization`, `TestMediaChannelMalformedID` (realtime/engine), `TestMediaChannelSubscriptionScope` (integration)

**Event recipient authorization** ✓:
- `service/events.go` and `api/stream.go` verified — both scoped correctly by projectID/sessionID
- No additional work needed

## Acceptance criteria

- [x] No TURN credentials in settings read or update responses (TestSettingsCredentialRedaction ✓)
- [x] Join response uses expiring TURN credentials (ExpiringICEServersFor wired in handlers_participants.go)
- [x] Cross-project session access denied on all 12 read paths (TestTenantIsolation ✓)
- [x] Cross-project admin write attempts denied (TestTenantIsolation ✓)
- [x] Settings write requires delete scope (TestKeyScopes ✓)
- [x] TURN credential redaction verified in integration test (38→39 integration tests pass ✓)
- [x] Room-scoped realtime subscription filtering (TestMediaChannelSubscriptionRequiresAuthorization ✓)
- [ ] Independent security review (pending — required to move to done)

## Evidence

| Item | Value |
|---|---|
| Changed files | `dto/responses.go`, `dto/requests.go`, `api/handlers_sessions.go`, `api/handlers_participants.go`, `service/relay.go`, `service/relay_test.go`, `service/settings.go`, `model/media_settings.go`, `migrations/015_media_relay_security.sql`, `migrations/migrations.go`, `repository/observability.go`, `tests/security_test.go`, `realtime/engine/hub.go`, `realtime/engine/dispatcher.go`, `realtime/engine/dispatcher_media_test.go`, `cmd/api/main.go` |
| Build status | Clean (`go build ./...`) |
| Unit tests | 278/278 pass |
| Integration tests | 39/39 pass (disposable local PostgreSQL, `MEDIA_TEST_DATABASE_URL=postgres://postgres@localhost/superso_media_test`) |
| New tests | `TestTURNSecretRedaction`, `TestExpiringTURNCredentials`, `TestExpiringTURNCredentialsDifferentSecrets`, `TestMediaChannelSubscriptionRequiresAuthorization`, `TestMediaChannelMalformedID`, `TestMediaChannelSubscriptionScope` |

## Blockers

1. **Expiring TURN credentials**: requires migration with owner pre-approval and Development Neon access
2. **Realtime room filtering**: requires Realtime module changes (cross-service boundary, coordination required)
3. **Integration tests**: require `MEDIA_TEST_DATABASE_URL` to run against real DB
