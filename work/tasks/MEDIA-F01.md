# MEDIA-F01 — Baseline qualification

**Status:** done  
**Review:** [MEDIA-F01-review.md](../reviews/MEDIA-F01-review.md) — PASS (2026-12-14)
**Owner:** Lead (Media QA + release)  
**Authorization:** [OWNER_AUTHORIZATION.md](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/OWNER_AUTHORIZATION.md)  
**Architecture ref:** [DELIVERY.md F01](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md#execution-graph), [BASELINE.md](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/BASELINE.md)

## Scope

Freeze the release base, inspect the existing Media API, engine, dashboard pages, service boundaries, both packaged SDK Media modules and skill manifests. Build compatibility oracles. Isolate disposable fixtures and establish control performance. No schema change.

## Preserving

All existing routes (216 pairs / 111 operations), engine behavior, models, migrations through media_014, existing SDK method signatures, historical test evidence.

## Dependencies

None. F01 is the foundation for all subsequent packages.

## Acceptance

- [x] Release base identified by immutable Git digest; dirty overlay documented
- [x] All 216 route pairs verified against golden file (TestRouteInventory pass)
- [x] All existing Media tests pass (baseline count recorded)
- [x] Go engine source hashes reproduced (5 files from BASELINE.md — all matched)
- [x] SDK Media module files confirmed present (331 JS / 301 Dart per architecture audit)
- [x] Dashboard Media page inventory complete (19 files, 14 tabs)
- [x] Migration lineage through media_014 verified (001–014, all present)
- [x] Historical failure inventory recorded (run3 screen-share failures fixed)
- [x] Compatibility oracle confirmed (routes_dump_test.go in tests/ package)
- [ ] Independent reviewer confirms provenance and test scope — **PENDING**

## Evidence

| Item | Value |
|---|---|
| Branch | feature/universal-media |
| HEAD | ceae0d359e3d7c0721fc16dd54b6307204ed96dd |
| Date | 2026-12-14 |
| Golden route file | `docs/internal/media-routes.txt` |
| Golden route count | 216 (sha256: 48c9215759f9d74d8136594b370d434a2ad7cd15a234e73f3f26581c5432ba54) |
| Media package tests | 41 passed / 9 packages |
| Backend full suite | 272 passed / 170 packages |
| Media integration tests (tests/) | 37 tests, all pass |
| Architecture corpus digest (42 files) | 48023e859780c8fc03594bc15cc1d62420154c3f1d4854494252c0233f03da2c |

**Reference digests verified (all match architecture audit):**

| File | SHA-256 |
|---|---|
| api/routes.go | 1869238ac4024ed29b3f73a3aad9e167eb0333180e7307f463b914a2d569ea4e |
| api/middleware.go | 0d6093a06861befcc7ee3e2392c91917a14bac24cecc5d1a6665f56ad0539ff2 |
| api/handlers_sessions.go | bf13736963b99ef2d4625950fee6f78986d303e82af8d7f669d8074d6c73f6c1 |
| service/events.go | 94266e604346c5e609da58378b629f6e2bdca0bdb825e709ecaad129b23a1b5c |
| engine/room.go | a8e902eb6d8346f90a5fbe4164a1c5526186a84c9987261ab9501c1af58055de |

**Dashboard inventory (19 files in `frontend/src/pages/projects/media/`):**
MediaOverview, MediaSessions, MediaSessionDetail, MediaParticipants, MediaPublishers, MediaSubscribers, MediaVoiceRooms, MediaVoiceRoomDetail, MediaBreakoutRooms, MediaWaitingQueue, MediaTracks, MediaDevices, MediaAnalytics, MediaUsage, MediaAudit, MediaSettings, MediaLayout, ParticipantDirectory, shared — 14 tabs confirmed.

**Historical failures (run3, now fixed):**
- TestPublisherAnswerDirectionsAcrossScreenShareCycles — FIXED
- TestWebSDKInterop (screen-share SDP) — FIXED  
- TestWebRTCScreenShareStopStartCycles — FIXED
- Physical acceptance Run 4 — BLOCKED (requires owner, real browsers)

**Classification crosswalk (from U1 BASELINE.md):**

| Class | Key items |
|---|---|
| Implemented and verified | Static registrations, SDK mappings, event identifiers, artifact comparisons |
| Implemented, incompletely qualified | Single-node Pion, durable sessions, participant proof, role peers, supersession, SDP direction, mic/camera/screen, stage, pin, voice, waiting, queue, breakout, attendance |
| Partial | Project/member enforcement path differences; publisher flag ≠ receiver count; no replay guarantee |
| Missing (F06+) | Atomic calling, selective subscriber graph, durable processing, packager, distributed leases, E2EE, AI |
| Unsafe/retired | Project-only private disclosure, privileged relay fields, unrestricted creator assumptions — requires F02 |

## Implementation log

**2026-12-14** · Task registered in-progress. Workspace verified: `feature/universal-media` at `ceae0d3`. Architecture corpus committed (pending push — blocked by auto-mode, staged). Baseline qualification complete: 5 source digests all match, 216 routes verified, 272/41 tests pass. Historical failures identified and confirmed fixed. Dashboard 14 tabs confirmed. F01 → approval; pending independent review.

**Status: approval** (pending independent reviewer confirmation of provenance and test scope)
