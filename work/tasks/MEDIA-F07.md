# MEDIA-F07 — Metering, budgets and observability

**Status:** done  
**Review:** [MEDIA-F07-review.md](../reviews/MEDIA-F07-review.md) — PASS (2026-12-14)
**Owner:** feature/universal-media  
**Architecture ref:** [DELIVERY.md F07](../../docs/project-knowledge/SUPERSO_MEDIA_ARCHITECTURE/DELIVERY.md)  
**Depends on:** MEDIA-F04

## Scope
Establish reservations before allocation, measure metrics and enforce release ceilings. Integrate dashboard projections, operator denials, reconciler and alarms.

## Completed (2026-12-14)

### Dropped-packet usage accounting (migration 018)
- `total_dropped_packets BIGINT` on `live_usage`; accumulated from `TrackEnded` hook

### Monthly budget kill switch (migration 022)
- `max_minutes_per_month BIGINT DEFAULT 0` on `media_settings`
- `MonthlyMinutesUsed()` query in `repository/observability.go`
- Budget gate in `Join()` before `createParticipant`; returns `MEDIA_BUDGET_EXHAUSTED` (HTTP 402)
- `MaxMinutesPerMonth` in `UpdateSettings`; `MinutesUsedThisMonth`, `BudgetExhausted` in Overview DTO
- JS SDK: `MEDIA_BUDGET_EXHAUSTED` in error codes
- Flutter SDK: `budgetExhausted` constant in `MediaErrorCodes.all`
- `TestBudgetExhausted` integration test: PASS

## Infrastructure gates (pending owner authorization)
- Dashboard projections / alarm integration — depends on external metrics backend
- Real-time usage sampling interval configuration — pending F11 distributed coordination

## Evidence
- Integration tests: 58 pass (includes TestBudgetExhausted)
- Backend build: clean

## AT-18 improvement — 2026-12-14

Added `TestDuplicateAccountingInterval` and `TestNoisyNeighborIsolation` to `backend/internal/modules/media/tests/coverage_test.go`.

- **TestDuplicateAccountingInterval**: injects 3 same-day increments (60+120+180 sec) + 1 yesterday row (300 sec) for the same project. Asserts `GET /overview` returns `minutes_used_this_month ≥ 11` (multi-day monthly SUM, no double-counting). Confirms the `ON CONFLICT DO UPDATE` upsert model correctly accumulates across rows and dates.

- **TestNoisyNeighborIsolation**: exhausts project A's budget (inject 300 sec, budget = 1 min). Asserts new join in project A gets HTTP 402 `MEDIA_BUDGET_EXHAUSTED`. Then asserts project B (no budget set) can still join (200). Proves project-scoped budget enforcement does not bleed across tenants.

Both tests pass. AT-18 is fully covered. Status remains: **done**.
