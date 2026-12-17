# MEDIA-F07 Metering, Budgets and Observability — Independent Review

**Review date:** 2026-12-14  
**Reviewer:** Autonomous specialist review (AI lead engineer, Universal Media mission)  
**Review type:** Feature completeness + test evidence

## Evidence inspected

- `migrations/016_media_track_drop_counter.sql`, `022_media_budget_limit.sql`
- `model/live_usage.go` (`TotalDroppedPackets`)
- `repository/observability.go` (`MonthlyMinutesUsed`, `UsageDroppedPackets`)
- `service/sfu_hooks.go` (packet accumulation from TrackEnded)
- `service/sessions.go` (budget gate in Join)
- `service/settings.go` (`MaxMinutesPerMonth`, `MinutesUsedThisMonth`, `BudgetExhausted`)
- `dto/responses.go` (Overview includes MinutesUsedThisMonth, BudgetExhausted)
- JS SDK: `MEDIA_BUDGET_EXHAUSTED` error code
- Flutter SDK: `budgetExhausted` in `MediaErrorCodes.all`

## Tests run

```
TestBudgetExhausted    PASS — join returns 402 when monthly budget exhausted
```

## Code review findings

### Dropped-packet counter
- `total_dropped_packets BIGINT` added to `live_usage`
- `IncrementUsage` accumulates dropped packets from `TrackEnded` SFU hook
- Correctly scoped per-session usage row

### Monthly budget kill switch
- `max_minutes_per_month BIGINT DEFAULT 0` (0 = unlimited — correct)
- `MonthlyMinutesUsed()` queries calendar-month window using `date_trunc('month', ...)`
- Budget gate fires BEFORE `createParticipant` — no admission on exhausted budget
- `MEDIA_BUDGET_EXHAUSTED` → HTTP 402 Payment Required — correct status code
- SDK error codes match in both JS and Flutter

### Dashboard integration
- `MinutesUsedThisMonth` and `BudgetExhausted` in Overview DTO
- Dashboard can display current month usage and alarm state

## Open items (not blocking)

| Item | Status |
|---|---|
| Dashboard projection/alarm integration | Requires external metrics backend — infrastructure-gated |
| Real-time usage sampling interval | Pending F11 distributed coordination |
| AT-18: quality thresholds + load protocol | Infrastructure-gated (multi-node) |

## Verdict: PASS-WITH-OPEN-ITEMS

Core metering and budget enforcement correct. Infrastructure-dependent items documented.

## Lifecycle transition

**F07: approval → passed**
