# MEDIA-F08 — Distributed placement and node lifecycle

**Status:** approval  
**Owner:** feature/universal-media  
**Architecture ref:** [DELIVERY.md F08](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F07

## Scope
Extract signaling and SFU behind authenticated placement interfaces, relay controllers, inventory, operator drain and epoch-aware SDK reconnect.

## Completed (software — 2026-12-14)

### Migration 023 (media_nodes + live_placements)
- `media_nodes` table: id, project_id, label, state, last_heartbeat_at, metadata
- `live_placements` table: session_id, node_id, epoch, state; constraint unique(session_id, epoch)
- Backfill: embeds `embedded-0` node for existing sessions in single-node mode
- Files: `migrations/023_media_distributed_placement.sql`

### Model (`model/node.go`)
- `MediaNode`, `LivePlacement`, `NodeState` (active/draining/offline), `PlacementState` (live/ended)

### Repository (`repository/placement.go`)
- `GetEmbeddedNode`, `ListNodes`, `UpsertNode`, `SetNodeState`
- `GetActivePlacement`, `EnsurePlacement`, `EndPlacement`

### Service (`service/placement.go`)
- `EnsurePlacement`, `DrainNode`, `GetNodes`, `NodeHeartbeat`, `PlacementEpoch`, `GetPlacementStats`, `NewPlacementForSession`

### Handlers + Routes
- `api/handlers_infra.go`: `ListNodes`, `NodeHeartbeat`, `DrainNode`, `GetSessionPlacement`, `PlacementStats`
- 5 F08 admin routes registered (260 total)

### SDK (JS + Flutter)
- `sessions.getPlacement(sessionId)` in both SDKs
- Tests: 203 JS SDK pass, Flutter full suite pass

### Integration tests
- `TestEmbeddedNodeExists`, `TestPlacementEnsureAndRetrieve`, `TestNodeDrain` — all pass

## Infrastructure gates (pending owner authorization)
- Real multi-node clustering hardware
- Epoch-aware SFU reconnect requires physical device test (AT-17/18)
- Relay controller integration requires network setup

## Evidence
- Integration tests: 58 pass (includes F08 placement tests)
- Backend build: clean
- Route golden file: 260 routes
