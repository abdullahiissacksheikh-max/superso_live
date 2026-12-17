# MEDIA-F10 — Passive delivery (viewer leases)

**Status:** approval  
**Owner:** feature/universal-media  
**Architecture ref:** [DELIVERY.md F10](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F09

## Scope
Packaging, rendition ladder, authorized origin and edge playback. Passive, speaker transition and replay rights across apps.

## Completed (software — 2026-12-14)

### Migration 025 (live_viewer_leases)
- `live_viewer_leases`: lease_token (UUID PK), session_id, participant_id, delivery_type, state, expires_at, cdn_url, metadata (JSONB)
- Files: `migrations/025_media_viewer_leases.sql`

### Model (`model/viewer_lease.go`)
- `LiveViewerLease`, `DeliveryType` (hls/dash), `ViewerLeaseState` (active/expired/revoked)

### Repository (`repository/viewer_lease.go`)
- `CreateViewerLease`, `GetViewerLeaseByToken`, `RenewViewerLease`, `RevokeViewerLease`
- `ExpireViewerLeases` (batch sweep), `RevokeSessionLeases` (session-end cleanup)

### Service (`service/viewer_lease.go`)
- `IssueViewerLease`, `RenewViewerLease`, `RevokeViewerLease`, `StartViewerLeaseSweeper` (30s ticker)

### Session-end cleanup
- `service/sessions.go`: `RevokeSessionLeases` called on session end

### Handlers + Routes
- `api/handlers_infra.go`: `IssueViewerLease`, `RenewViewerLease`, `RevokeViewerLease`
- 3 F10 routes registered (260 total)

### Events
- `EvViewerLeaseExpiring` added to AllEvents (AllEvents = 92)

### SDK (JS + Flutter)
- `sessions.issueViewerLease`, `renewViewerLease`, `revokeViewerLease`
- `ViewerLease` type in both SDKs
- Tests: 203 JS SDK pass, Flutter full suite pass

### Integration tests
- `TestViewerLeaseLifecycle` (issue→renew→revoke→verify renew fails)
- `TestViewerLeaseRevokedOnSessionEnd` — both pass

## Infrastructure gates (pending owner authorization)
- CDN + packaging worker activation
- Real HLS/DASH stream testing (AT-15/16)
- Egress measurement

## Evidence
- Integration tests: 58 pass (includes F10 lease tests)
- Backend build: clean
