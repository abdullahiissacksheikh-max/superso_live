# Analytics service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
Read-only project charts aggregated from other services' tables.

## Architecture
Owns no tables.
Source: [backend/internal/modules/analytics](../../backend/internal/modules/analytics).

## API contract
`/api/v1/projects/:projectId/analytics/{overview,activity}`. Reference: [notes](../internal/ANALYTICS.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>2 registrations in <code>backend/internal/modules/analytics/routes/routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/analytics/overview` | 32 |
| GET | `/api/v1/projects/:projectId/analytics/activity` | 33 |

</details>

Source: [backend/internal/modules/analytics/routes/routes.go](../../backend/internal/modules/analytics/routes/routes.go)

## Data model
None of its own.

## Security
Dashboard JWT plus project ownership.

## SDK integration
None; dashboard only.

## Tests
3 Go test files, `frontend/tests/analytics`. Missing measurements must stay unavailable rather than zero.
Historical results and gate rules: [testing](../engineering/testing.md).

Risk acceptance: cross-project denial, correct aggregation against known synthetic data, unavailable values never shown as zero.

## Change history
See `git log -- backend/internal/modules/analytics`. No per-service release history is recorded.
