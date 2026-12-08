# 13 — Dual SDK parity matrix

Machine-readable matrix: [`evidence/parity_matrix.json`](evidence/parity_matrix.json) — one row per backend `/v1` route (denominator **273**, from AUDIT-01's corrected route table) with: service, verb, backend route and source line, authorization middleware, JS methods, Flutter methods, JS/Flutter request-schema and response-schema references (from the published-artifact skill manifests), error contract, test evidence, status. Plus `sdk_calls_without_route` (the four dashboard-only queue paths). Human-readable 273-row table: AUDIT-01 [SDK_FEATURE_PARITY_MATRIX](../superso_core_sdk_architecture/SDK_FEATURE_PARITY_MATRIX.md).

## Status counts (2026-12-08, published 0.5.2)

| Status | Routes |
|---|---:|
| parity (both SDKs, correct path and verb) | 226 |
| defect (JS `/v1/v1` ×19, Flutter verb ×1) | 20 |
| gap — no SDK method in either | 23 |
| navigation/redirect only (OAuth) | 4 |
| **total** | **273** |

## Verification level — stated honestly

| Level | Coverage |
|---|---|
| Generated HTTP request observed at runtime against the published package | JS: 19 payment/Stripe + login + users (171 cases); Flutter: 13 payment/Stripe + login + users (114 cases) |
| Path and verb from published-artifact manifests, joined to the backend route table | 273/273 |
| Request/response schema | references only (manifest → reference document); not field-by-field validated |

Matching method names was **not** used as evidence: rows are joined on verb + normalized path.

## Disposition of the 23 gap routes (to be recorded in `parity-exceptions.json`)

| Routes | Proposed disposition |
|---|---|
| `/v1/auth/devices*` (3) | add to both SDKs in 0.6.0 (end-user feature) |
| legacy `/v1/database/:collection*` (8) | intentionally excluded (aliases of the canonical routes) |
| `POST /v1/notifications/queue/:id/retry`, events update/templates/test, channels, preferences categories/languages/preview/user, inbox by user (12) | owner decision per route: add with a policy, or move to the owner router |

## Plan to make the matrix fully machine-verified (Workstream E)

1. Export the backend route table at build time (a small `go test`-driven generator walking `app.GetRoutes()` — replaces the static parser and fixes its known limits).
2. In each SDK test suite, iterate over every public request-issuing method with a recording transport and assert `(verb, path)` ∈ route table and the base contract (10).
3. Generate `parity_matrix.json` from the two recorded outputs + route table; CI fails on any undocumented difference. Intentional differences live in `parity-exceptions.json` with a reason.
