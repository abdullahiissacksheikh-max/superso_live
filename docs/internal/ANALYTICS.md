# Analytics — architecture, metrics and sources

Project Analytics (dashboard: **Project → Analytics**) shows the activity a project's services have recorded. It is read-only. It owns **no tables, no migrations and no background jobs**, and it does not modify any other module. Every number is computed on request from the per-event tables that the other services already write.

## 1. Architecture

| Layer | Path |
|---|---|
| Source map (what each service's activity is) | `backend/internal/modules/analytics/model/sources.go` |
| Parameter validation and time buckets | `backend/internal/modules/analytics/validator/params.go` |
| SQL (read-only, project-scoped, time-bounded) | `backend/internal/modules/analytics/repository/repository.go` |
| Aggregation, partial-data handling | `backend/internal/modules/analytics/service/service.go` |
| HTTP handlers | `backend/internal/modules/analytics/handler/handler.go` |
| Routes and ownership middleware | `backend/internal/modules/analytics/routes/routes.go` |
| Wiring | `backend/cmd/api/main.go` (after the Payment admin routes) |
| Page | `frontend/src/pages/projects/analytics/ProjectAnalytics.tsx` |
| Page logic (pure, tested) | `frontend/src/pages/projects/analytics/analyticsModel.ts` |
| API client | `frontend/src/services/analytics.service.ts` |

There is no central request log in the platform, and no request-logging middleware persists anything. Analytics therefore counts **recorded events** per service, not HTTP requests.

## 2. API

Both endpoints require the admin JWT (`Authorization: Bearer …`) and that the caller owns the project. A project that does not exist and a project owned by someone else both return `404 ANALYTICS_PROJECT_NOT_FOUND`, so existence is never revealed.

| Endpoint | Parameters |
|---|---|
| `GET /api/v1/projects/:projectId/analytics/overview` | `from`, `to`, `services` |
| `GET /api/v1/projects/:projectId/analytics/activity` | `from`, `to`, `services`, `outcome`, `limit`, `offset` |

**Parameters:**
- `from` / `to`: RFC 3339, or `YYYY-MM-DD` interpreted in the project timezone. A date `to` is inclusive (it ends at the next local midnight).
  - The window is `[from, to)`.
  - Default: the last 7 days ending now.
  - At most **90 days**; `to` may be at most 24 h in the future.
- `services`: a comma-separated list of service IDs (`auth`, `database`, `realtime`, `media`, `storage`, `notifications`, `payments`, `ai`, `api_keys`). Empty means all.
- `outcome`: `success` | `failure` (activity only).
- `limit`: 1–100, default 50.
- `offset`: 0–5000.

**Errors:**
- Invalid parameters → `422 {success:false, errors:{param: message}}`.
- No JWT or an invalid JWT → 401.
- Every requested source failed → `503 ANALYTICS_QUERY_FAILED`.

**Buckets:** hourly for ranges up to 48 h, otherwise daily. Boundaries are computed in the **project timezone** (`projects.timezone`).
- Daily buckets are local calendar days, so they follow DST.
- Hourly buckets are local hour starts computed in absolute time. The two wall-clock 01:00 hours of a DST fall-back stay separate, and :30/:45-offset zones are handled.
- An empty timezone, `Local`, or a zone PostgreSQL does not know (checked against `pg_timezone_names`, cached) falls back to UTC. The response then sets `range.timezone_fallback = true`, and the UI shows this.
- A 90-day date range that crosses a DST change is allowed one extra hour. Every bucket in the range is returned, so a bucket with no events is a measured zero.

**Response fields:** `range`, `project{environment,timezone}`, `partial`, `kpis`, `services[]`, `series[]`, `generated_at`. Fields that cannot be computed are `null`, never 0:
- `kpis.total_events` is `null` when no selected service has a readable source (e.g. API Keys only).
- `successes`, `failures`, `outcome_tracked_events` and `failure_rate` are `null` when no selected readable service records outcomes.
- The project lookup failing with a database error returns 500, not 404.

## 3. Sources

Each service has one row in the table below. "Outcome" says whether the source records success/failure reliably.

| Service | Source table | One event is | Success / failure | Context shown in activity |
|---|---|---|---|---|
| Authentication | `auth_activity` | an end-user auth event (register, login, refresh, OTP/email verified, password reset, device changes) | **not recorded** (failed sign-ins are never stored) | — |
| Database | `db_audit_logs` | a document/collection operation | **not recorded** (only successes are written) | collection name |
| Realtime | `rt_audit`, excluding `MESSAGE_DELIVERED` | a hub event (connect, subscribe, publish, presence…). Per-recipient deliveries are excluded so a publish counts once | `result='success'` / `result IN ('failure','denied')`. Failures exist only for subscription denials and dispatcher errors | — (channel names are not shown) |
| Media | `live_session_events` | a session timeline event | **not recorded** | — |
| Storage | `storage_activity_logs` | an upload or delete (downloads are not logged) | **not recorded** (always written as success) | — |
| Notifications | `notification_logs` | a delivery attempt (per device for push) | `sent`/`delivered` / `failed`/`bounced`. Queued, sending, skipped and unsubscribed are "other" | channel |
| Payment Gateways | `payment_logs` | a WaafiPay API call | `status='success'` / `'error'` (the API call result, not the payment's business result) | gateway |
| AI Gateway | `ai_usage_logs` | a provider chat call | `success` true / false (pre-provider rejections are not logged) | provider / model |
| API Keys | — | **No data source.** Keys keep only `last_used_at` | — | — |
| Stripe | — | no per-call log; not included (state tables only) | — | — |

## 4. Metric dictionary

All metrics cover the window `[from, to)`, are scoped to `project_id`, and include only sources whose status is `ok`.

| Metric | Definition |
|---|---|
| Recorded events | Σ rows of every included source |
| Successes / Failures | Σ success / failure rows, over **outcome-tracked sources only** (Realtime, Notifications, Payment Gateways, AI Gateway) |
| Failure rate | Failures ÷ (Successes + Failures). `null` when that sum is 0. "Other" outcomes are excluded from the denominator |
| Active end users | `COUNT(DISTINCT user_id)` in `auth_activity`: end users with at least one recorded auth event |
| New end users | `auth_users` rows with `created_at` in the window. This includes soft-deleted accounts; hard-deleted ones disappear |
| Usage by service | Per-source event / success / failure counts, plus status `ok` \| `error` \| `unavailable` |
| Activity | Newest-first union of the sources' rows: `occurred_at`, service, action, safe context, outcome (`success` \| `failure` \| `other` \| `not_tracked`) |

**Previous-period comparison is not implemented.** The sources have no retention markers, so the platform cannot tell "no activity in the previous period" from "data did not exist yet".

**Environment:** a project has exactly one environment (`projects.environment`). It is shown as context. There is no per-environment split of data to filter on.

## 5. Reliability

- **Source failures:** each source is queried independently (at most 4 in parallel per request, 15 s timeout per request; there is no process-wide cap, so many concurrent dashboards share the 25-connection pool).
  - A failing source is returned with status `error` and `null` counts, is excluded from totals, and the response sets `partial: true`. The UI names the failed sources.
  - SQL error text is logged server-side and never returned.
- **Unavailable sources:** reported as "No data source", never as zero.
- **Timestamps:** every source's `created_at` is `NOT NULL DEFAULT NOW()`; there are no missing timestamps to handle.
- **Late arrivals:** nothing is cached, so a late row appears on the next load.
- **Double counting:**
  - Realtime `MESSAGE_DELIVERED` rows are excluded.
  - Each source row is counted once, by its primary key; activity IDs are `service:id`.
  - Notification status is updated in place, so each attempt is one row.
- **Pagination:** each source returns at most `offset+limit+1` rows (newest first), and the merged page is exact. `offset` is capped at 5000.

## 6. Security

- The admin JWT is required, and the ownership check runs on every request (`projects.FindByID(projectID, adminID)`). It returns 404 for both non-owners and unknown projects.
- Every query is bound to `project_id = $1` and the validated time window. Table and column names come only from constants in `sources.go`.
- **Never selected:** IP addresses, user agents, actor/user IDs, recipient addresses, message bodies, request/response payloads, metadata, error messages, channel names.
- Analytics adds no permissions and changes no other module's routes, schema or behaviour.

## 7. Performance and limitations

- Time windows are capped at 90 days. Queries use the existing `(project_id, created_at)` indexes on:
  - `db_audit_logs`
  - `rt_audit`
  - `live_session_events`
  - `notification_logs`
  - `payment_logs`
  - `ai_usage_logs`
  - `auth_users`
- **Not covered by a project-leading index:**
  - `auth_activity`: its only index is `(user_id, project_id, created_at)`.
  - `storage_activity_logs`: it has separate `(project_id)` and `(created_at)` indexes.

  On very large tables these two queries scan more. Recommended **owner-approved** additions (not made, because those schemas belong to Auth and Storage):
  - `CREATE INDEX CONCURRENTLY … ON auth_activity (project_id, created_at DESC)`
  - `CREATE INDEX CONCURRENTLY … ON storage_activity_logs (project_id, created_at DESC)`
- **Media:** events of purged sessions are removed with the session (FK cascade).
- **Retention:** no source table has automated retention; Analytics follows whatever the sources keep.
- **Timezone edge cases:**
  - Australia/Lord_Howe has a 30-minute DST shift. After that shift, hourly zero-fill buckets fall on local :30 while the SQL buckets fall on :00. Counts stay correct, because unknown buckets are added; the chart may show extra zero points.
  - Go (`time/tzdata` + system zoneinfo) and PostgreSQL must ship the same IANA data version. Otherwise rule changes can misalign daily buckets for the affected zones.

## 8. Tests

| Suite | Command (from `backend/` or `frontend/`) |
|---|---|
| Go unit (validator, service) | `go test ./internal/modules/analytics/...` |
| Go integration (real routes + Postgres) | `MEDIA_TEST_DATABASE_URL=<disposable> go test ./internal/modules/analytics/... -p 1` |
| Frontend model + navigation | `node node_modules/typescript/bin/tsc -p tests/analytics && node node_modules/.tmp/analytics-tests/tests/analytics/analyticsModel.test.js && node node_modules/.tmp/analytics-tests/tests/analytics/navigation.test.js` |
| Frontend page UI (jsdom) | `UI_TOOLS=<node_modules with jsdom@25 + esbuild@0.25> node tests/analytics/ui/run_ui_tests.mjs` |

`acceptance/media/run_automated.sh` runs all four suites. It installs jsdom and esbuild into `acceptance/media/.tools-ui/`, not into the project's dependencies.
