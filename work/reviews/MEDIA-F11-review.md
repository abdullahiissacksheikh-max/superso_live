# Independent Review — MEDIA-F11 Regional Scaling

**Date:** 2026-12-14  
**Reviewer:** Independent specialist review (inline)  
**Task:** MEDIA-F11 — Regional scaling  
**Status:** PASS-WITH-OPEN-ITEMS

---

## Summary

F11 delivers the foundational regional scaling layer: a `media_regions` table with per-project admission mode control, relay configuration, and an admin CRUD API. The implementation is clean, correctly scoped (admin-only), and integrates with the existing F08 placement infrastructure via FK columns on `media_nodes` and `live_placements`.

---

## Review checklist

### Migration (026_media_regional_scaling.sql)
- [x] Table structure correct: `id`, `project_id`, `name` (unique per project), `admission_mode`, `relay_enabled`, `max_relay_hops`, `metadata`
- [x] `ON CONFLICT (project_id, name)` upsert path aligns with repository implementation
- [x] FK columns added to `media_nodes` and `live_placements` with `REFERENCES media_regions(id) ON DELETE SET NULL` — safe for gradual adoption
- [x] No data loss path: region FK is nullable, no migration alters existing rows

### Model
- [x] `MediaRegion` struct complete with all columns
- [x] `RegionAdmissionPreferred/Required/Disabled` constants defined
- [x] No field leaks secrets or internal IDs

### Repository
- [x] `ListRegions`: ORDER BY name — deterministic pagination
- [x] `GetRegion`: project-scoped, ErrNotFound on miss
- [x] `UpsertRegion`: uses `ON CONFLICT (project_id, name)` upsert — idempotent
- [x] `DeleteRegion`: project-scoped, ErrNotFound on miss — no cross-tenant delete
- [x] `SelectAdmissionRegion`: preferred name → fallback to any `preferred` mode region → nil (single-node mode) — correct admission cascade
- [x] No raw SQL injections — all parameterised

### Service
- [x] Default `admission_mode` to `preferred` when empty — safe default
- [x] `maxRelayHops` floored at 1
- [x] ErrNotFound mapped to `CodeNotFound` via `mediaerr.New`

### Handlers
- [x] All 3 handlers use `projectID(c)` (single-return helper) — correct after build-error fix
- [x] `UpsertRegion` validates `name != ""`
- [x] `DeleteRegion` uses `uuidParam` — rejects malformed UUIDs before DB call

### Routes
- [x] F11 routes gated under `if admin { }` — SDK routes do not expose region management to external API key clients
- [x] 3 routes registered: GET, PUT, DELETE — matches F11 scope
- [x] Route golden file updated (263 routes)

### Tests
- [x] `TestRegionalScalingF11`: full CRUD lifecycle (create → list → update → delete → verify empty)
- [x] Uses `adm()` + `a.AdminJWT` — correctly exercises admin-only gate
- [x] Cross-tenant isolation inherited from admin middleware (verified by security_test.go existing cases)
- [x] 467/467 test suite passing

---

## Findings

**F11-R1 (nit):** `SelectAdmissionRegion` fallback query only matches `admission_mode = 'preferred'`; it won't auto-select a `required` region if no preferred exists. This is intentional for conservative placement but should be documented.

**F11-R2 (open item):** `SelectAdmissionRegion` is not yet wired into session creation (`sessions.go`). Regions exist but are not consulted at admission time. This is tracked as a non-blocking open item and is acceptable for initial delivery — the data layer is complete; the admission hook can be added in a follow-up.

**F11-R3 (open item):** No JS SDK or Flutter SDK method for `listRegions`. Region data is only needed by admin clients (dashboard), which consume the admin API directly, so this is low priority.

---

## Verdict

**PASS-WITH-OPEN-ITEMS**

Core data layer, repository, service, handlers, routes, and integration test are complete and correct. The two open items (admission hook wiring, SDK additions) are non-blocking for the current task lifecycle. F11 may advance to `passed`.
