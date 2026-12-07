# Notifications service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Overview
Templates, send/broadcast/trigger, inbox, preferences, schedules, queue, logs.

## Architecture
Queue worker and schedule runner start with the API process. Providers: Resend email, in-app, FCM push, SMS (see limits).
Source: [backend/internal/modules/notification](../../backend/internal/modules/notification).

## API contract
Dashboard `/api/v1/projects/:projectId/notifications/*`; SDK `/v1/notifications/*`. Reference: [docs/notification.md](../notification.md). Known SDK mismatches are listed in the compatibility inventory.
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>72 registrations in <code>backend/internal/modules/notification/routes/notification_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/api/v1/projects/:projectId/notifications/overview` | 65 |
| POST | `/api/v1/projects/:projectId/notifications/send` | 68 |
| POST | `/api/v1/projects/:projectId/notifications/broadcast` | 69 |
| POST | `/api/v1/projects/:projectId/notifications/trigger` | 70 |
| GET | `/api/v1/projects/:projectId/notifications/providers` | 73 |
| GET | `/api/v1/projects/:projectId/notifications/push/config` | 76 |
| POST | `/api/v1/projects/:projectId/notifications/push/config` | 77 |
| DELETE | `/api/v1/projects/:projectId/notifications/push/config` | 78 |
| POST | `/api/v1/projects/:projectId/notifications/push/test` | 81 |
| GET | `/api/v1/projects/:projectId/notifications/templates` | 84 |
| POST | `/api/v1/projects/:projectId/notifications/templates` | 85 |
| GET | `/api/v1/projects/:projectId/notifications/templates/:templateId` | 86 |
| PATCH | `/api/v1/projects/:projectId/notifications/templates/:templateId` | 87 |
| DELETE | `/api/v1/projects/:projectId/notifications/templates/:templateId` | 88 |
| GET | `/api/v1/projects/:projectId/notifications/logs` | 91 |
| GET | `/api/v1/projects/:projectId/notifications/queue` | 94 |
| GET | `/api/v1/projects/:projectId/notifications/queue/statistics` | 95 |
| GET | `/api/v1/projects/:projectId/notifications/queue/worker` | 96 |
| GET | `/api/v1/projects/:projectId/notifications/queue/history` | 97 |
| GET | `/api/v1/projects/:projectId/notifications/queue/:itemId` | 98 |
| DELETE | `/api/v1/projects/:projectId/notifications/queue/:itemId` | 99 |
| GET | `/api/v1/projects/:projectId/notifications/analytics` | 102 |
| GET | `/api/v1/projects/:projectId/notifications/settings` | 105 |
| PATCH | `/api/v1/projects/:projectId/notifications/settings` | 106 |
| GET | `/api/v1/projects/:projectId/notifications/settings/verify-email-domain` | 107 |
| GET | `/api/v1/projects/:projectId/notifications/devices` | 110 |
| DELETE | `/api/v1/projects/:projectId/notifications/devices/:deviceId` | 111 |
| GET | `/api/v1/projects/:projectId/notifications/preferences/all` | 115 |
| GET | `/api/v1/projects/:projectId/notifications/preferences/categories` | 116 |
| GET | `/api/v1/projects/:projectId/notifications/preferences/timezones` | 117 |
| POST | `/api/v1/projects/:projectId/notifications/preferences/reset` | 118 |
| POST | `/api/v1/projects/:projectId/notifications/preferences/preview` | 119 |
| GET | `/api/v1/projects/:projectId/notifications/preferences/users/:userId` | 121 |
| GET | `/api/v1/projects/:projectId/notifications/preferences` | 123 |
| PATCH | `/api/v1/projects/:projectId/notifications/preferences` | 124 |
| GET | `/api/v1/projects/:projectId/notifications/schedules` | 127 |
| POST | `/api/v1/projects/:projectId/notifications/schedules` | 128 |
| GET | `/api/v1/projects/:projectId/notifications/schedules/:scheduleId` | 129 |
| PATCH | `/api/v1/projects/:projectId/notifications/schedules/:scheduleId` | 130 |
| DELETE | `/api/v1/projects/:projectId/notifications/schedules/:scheduleId` | 131 |
| GET | `/api/v1/projects/:projectId/notifications/events` | 139 |
| POST | `/api/v1/projects/:projectId/notifications/events` | 140 |
| GET | `/api/v1/projects/:projectId/notifications/events/:eventId` | 141 |
| PATCH | `/api/v1/projects/:projectId/notifications/events/:eventId` | 142 |
| PUT | `/api/v1/projects/:projectId/notifications/events/:eventId` | 143 |
| DELETE | `/api/v1/projects/:projectId/notifications/events/:eventId` | 144 |
| GET | `/api/v1/projects/:projectId/notifications/events/:eventId/templates` | 145 |
| PUT | `/api/v1/projects/:projectId/notifications/events/:eventId/templates` | 146 |
| PATCH | `/api/v1/projects/:projectId/notifications/events/:eventId/templates` | 147 |
| PATCH | `/api/v1/projects/:projectId/notifications/events/:eventId/status` | 148 |
| GET | `/api/v1/projects/:projectId/notifications/events/:eventId/history` | 149 |
| POST | `/api/v1/projects/:projectId/notifications/events/:eventId/test` | 150 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/all` | 154 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/count` | 155 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/categories` | 156 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/history` | 157 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/search` | 158 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/read-all` | 159 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/archive-all` | 160 |
| DELETE | `/api/v1/projects/:projectId/notifications/inbox/delete-all` | 161 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/users/:userId` | 163 |
| GET | `/api/v1/projects/:projectId/notifications/inbox` | 165 |
| GET | `/api/v1/projects/:projectId/notifications/inbox/:id` | 166 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/read` | 167 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/unread` | 168 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/star` | 169 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/unstar` | 170 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/archive` | 171 |
| PATCH | `/api/v1/projects/:projectId/notifications/inbox/:id/restore` | 172 |
| POST | `/api/v1/projects/:projectId/notifications/inbox/:id/click` | 173 |
| DELETE | `/api/v1/projects/:projectId/notifications/inbox/:id/permanent` | 174 |
| DELETE | `/api/v1/projects/:projectId/notifications/inbox/:id` | 175 |

</details>

Source: [backend/internal/modules/notification/routes/notification_routes.go](../../backend/internal/modules/notification/routes/notification_routes.go)

<details><summary>68 registrations in <code>backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| POST | `/v1/notifications/send` | 102 |
| POST | `/v1/notifications/broadcast` | 103 |
| POST | `/v1/notifications/trigger` | 104 |
| GET | `/v1/notifications/inbox/all` | 108 |
| GET | `/v1/notifications/inbox/count` | 110 |
| GET | `/v1/notifications/inbox/categories` | 111 |
| GET | `/v1/notifications/inbox/history` | 112 |
| GET | `/v1/notifications/inbox/search` | 113 |
| PATCH | `/v1/notifications/inbox/read-all` | 114 |
| PATCH | `/v1/notifications/inbox/archive-all` | 115 |
| DELETE | `/v1/notifications/inbox/delete-all` | 116 |
| GET | `/v1/notifications/inbox/users/:userId` | 118 |
| GET | `/v1/notifications/inbox` | 120 |
| GET | `/v1/notifications/inbox/:id` | 121 |
| PATCH | `/v1/notifications/inbox/:id/read` | 123 |
| PATCH | `/v1/notifications/inbox/:id/unread` | 124 |
| PATCH | `/v1/notifications/inbox/:id/star` | 125 |
| PATCH | `/v1/notifications/inbox/:id/unstar` | 126 |
| PATCH | `/v1/notifications/inbox/:id/archive` | 127 |
| PATCH | `/v1/notifications/inbox/:id/restore` | 128 |
| POST | `/v1/notifications/inbox/:id/click` | 129 |
| DELETE | `/v1/notifications/inbox/:id/permanent` | 131 |
| DELETE | `/v1/notifications/inbox/:id` | 132 |
| GET | `/v1/notifications/templates` | 135 |
| POST | `/v1/notifications/templates` | 136 |
| GET | `/v1/notifications/templates/:id` | 137 |
| PUT | `/v1/notifications/templates/:id` | 138 |
| DELETE | `/v1/notifications/templates/:id` | 139 |
| GET | `/v1/notifications/schedules` | 142 |
| POST | `/v1/notifications/schedules` | 143 |
| GET | `/v1/notifications/schedules/:id` | 144 |
| PATCH | `/v1/notifications/schedules/:id` | 145 |
| DELETE | `/v1/notifications/schedules/:id` | 146 |
| GET | `/v1/notifications/queue` | 149 |
| POST | `/v1/notifications/queue/:id/retry` | 150 |
| DELETE | `/v1/notifications/queue/:id` | 151 |
| POST | `/v1/notifications/devices` | 154 |
| GET | `/v1/notifications/devices` | 155 |
| PATCH | `/v1/notifications/devices/:deviceId` | 156 |
| DELETE | `/v1/notifications/devices/:deviceId` | 157 |
| GET | `/v1/notifications/preferences/all` | 161 |
| GET | `/v1/notifications/preferences/defaults` | 162 |
| GET | `/v1/notifications/preferences/categories` | 163 |
| GET | `/v1/notifications/preferences/timezones` | 164 |
| GET | `/v1/notifications/preferences/languages` | 165 |
| GET | `/v1/notifications/preferences/frequencies` | 166 |
| POST | `/v1/notifications/preferences/reset` | 167 |
| POST | `/v1/notifications/preferences/preview` | 168 |
| GET | `/v1/notifications/preferences/users/:userId` | 170 |
| GET | `/v1/notifications/preferences` | 172 |
| PATCH | `/v1/notifications/preferences` | 173 |
| GET | `/v1/notifications/events` | 179 |
| POST | `/v1/notifications/events` | 180 |
| GET | `/v1/notifications/events/:id` | 181 |
| PATCH | `/v1/notifications/events/:id` | 182 |
| PUT | `/v1/notifications/events/:id` | 183 |
| DELETE | `/v1/notifications/events/:id` | 184 |
| GET | `/v1/notifications/events/:id/templates` | 185 |
| PUT | `/v1/notifications/events/:id/templates` | 186 |
| PATCH | `/v1/notifications/events/:id/templates` | 187 |
| PATCH | `/v1/notifications/events/:id/status` | 188 |
| GET | `/v1/notifications/events/:id/history` | 189 |
| POST | `/v1/notifications/events/:id/test` | 190 |
| GET | `/v1/notifications/channels` | 193 |
| GET | `/v1/notifications/channels/:channel` | 194 |
| GET | `/v1/notifications/providers/status` | 197 |
| GET | `/v1/notifications/providers` | 198 |
| GET | `/v1/notifications/analytics` | 201 |

</details>

Source: [backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go](../../backend/internal/modules/notification/sdk/routes/sdk_notification_routes.go)

## Data model
`notification_*` tables.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `notification_analytics` | yes | projects |
| `notification_batches` | yes | notification_templates, projects |
| `notification_devices` | yes | projects |
| `notification_event_templates` | no | notification_events, notification_templates |
| `notification_events` | yes | notification_templates, projects |
| `notification_inapp` | yes | notification_logs, projects |
| `notification_inbox` | yes | notification_logs, projects |
| `notification_logs` | yes | notification_templates, projects |
| `notification_preferences` | yes | projects |
| `notification_push_providers` | yes | projects |
| `notification_queue` | yes | notification_logs, projects |
| `notification_schedules` | yes | notification_templates, projects |
| `notification_settings` | yes | projects |
| `notification_templates` | yes | projects |
| `notification_webhooks` | yes | projects |

## Security
SDK routes use API key only. SMS: Hormuud delivery deliberately fails closed in the working tree; non-OTP SMS is not covered by the OTP credit gate. Non-production must use capture or sandbox.

## SDK integration
JS: [supersosdk/src/notification](../../supersosdk/src/notification). Flutter: [superso_flutter_sdk/lib/src/notification](../../superso_flutter_sdk/lib/src/notification). Existing reference: [docs/notification.md](../../docs/notification.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
`service/sms_routing_test.go`, `provider/sms/hormuud_disabled_test.go`. Gap: queue/scheduler tests.

Risk acceptance: no real send outside production, preference opt-out, queue retry and duplicate behaviour, template escaping.
Historical results and gate rules: [testing](../engineering/testing.md).

## Change history
See `git log -- backend/internal/modules/notification`. No per-service release history is recorded.
