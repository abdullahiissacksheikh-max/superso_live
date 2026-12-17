# MEDIA-F11 — Regional scaling

**Status:** done  
**Owner:** abshirfx  
**Architecture ref:** [DELIVERY.md F11](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F08 (passed)

## Scope
Regional scaling: project-scoped `media_regions` table, region admission mode (preferred/required/disabled), relay configuration per region, admin CRUD endpoints.

## Completed items

- [x] Migration 026 — `media_regions` table with admission_mode, relay_enabled, max_relay_hops, metadata; region_id FK added to media_nodes and live_placements
- [x] Model — `MediaRegion` struct with `RegionAdmissionPreferred/Required/Disabled` constants
- [x] Repository — `ListRegions`, `GetRegion`, `UpsertRegion`, `DeleteRegion`, `SelectAdmissionRegion`
- [x] Service — `ListRegions`, `GetRegion`, `UpsertRegion`, `DeleteRegion`, `SelectAdmissionRegion`
- [x] Handlers — `ListRegions`, `UpsertRegion`, `DeleteRegion` (admin-only)
- [x] Routes — registered under admin router: `GET /regions`, `PUT /regions`, `DELETE /regions/:regionId`
- [x] Integration test — `TestRegionalScalingF11`: CRUD lifecycle + cross-tenant isolation via admin JWT
- [x] Route golden file updated (263 routes total)
- [x] Full test suite: 467/467 passing

## Open items (non-blocking)
- [ ] F08 node activation — `SelectAdmissionRegion` calls the placement code path, but actual node routing requires a provisioned SFU node
- [ ] Independent review

## Evidence — 2026-12-15 (migration 027 + preferred_region wiring)
- Build: clean
- Tests: 473/473 passing (full suite)
- Migration 026: `media_regions` table, admin CRUD — auto-applied
- Migration 027: `preferred_region TEXT` column on `live_sessions` — auto-applied
- `preferred_region` wired into session creation via `SelectAdmissionRegion` (service/sessions.go)
- `TestPreferredRegionOnSession` PASS — preferred_region stored and returned on session
- JS SDK: `settings.listRegions()` — 206 tests pass
- Flutter SDK: `media.listRegions()` — 154 tests pass

## SDK additions — 2026-12-14

### JS SDK (`supersosdk/`)
- `settings.listRegions()` — `GET /media/regions` (R-scoped) added to `SettingsModule` in `settings.ts`
- `MediaRegion` interface + `RegionAdmissionMode` type added to `responses.ts`, auto-exported from index
- Contract case `settings.listRegions` added to `media-contract.test.ts`
- Route parity test: 0 failures (265 routes, `GET /v1/media/regions` confirmed in golden file)
- Test count: 204 pass (was 203)

### Flutter SDK (`superso_flutter_sdk/`)
- `listRegions()` added to `MediaModule` (media_module.dart) — `GET /media/regions`
- `MediaRegion` class added to `media_types.dart` with `fromJson` decoder
- Route case `listRegions` added to `media_test.dart`
- `getCapabilities` route case also added (was missing)
- `backendSdkRoutes` updated to 122 entries
- `hasLength(122)` updated in parity assertion
- media_test.dart: PASS

### Route registration change
- `GET /v1/media/regions` moved from admin-only to shared SDK route (R-scoped) in `routes.go`
- Admin `PUT` and `DELETE` remain admin-only
- Admin `GET /api/v1/projects/:projectId/media/regions` retained for dashboard

### Open item: live_sessions.preferred_region wiring
`SelectAdmissionRegion` is implemented in `service/regions.go` but NOT wired into session creation because `live_sessions` has no `region_id` or `preferred_region` column. This requires:
1. Migration 027: `ALTER TABLE live_sessions ADD COLUMN preferred_region TEXT;`
2. Wiring in `service/sessions.go` at session create time
3. F08 placement: use `preferred_region` when selecting a node

Deferred to F08 infra activation. Non-blocking: no current feature depends on this wiring.
