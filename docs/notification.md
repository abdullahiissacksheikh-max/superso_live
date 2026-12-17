# Notification Engine — SDK Reference

> **Authentication: `X-API-Key` only.**  
> Every endpoint on this page uses your project's API key. No `Authorization: Bearer` token is ever required.

The Notification Engine lets your application send, schedule, and track notifications across multiple channels — in-app, push (FCM/APNs), email (Resend), and SMS (Africa's Talking / Hormuud) — from a single API.

---

## Authentication

All SDK endpoints authenticate via the `X-API-Key` header. The key identifies your project; no per-request JWT is needed.

```http
X-API-Key: sk_live_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

API keys are created and managed from the Superso Dashboard under **Settings → API Keys**.  
Keys carry a permission level: `read` or `write`. Endpoints that mutate data require a `write` key.

---

## Base URL

```
https://api.superso.live/v1/notifications
```

All endpoints below are relative to this base.

---

## Engine Architecture

### Queue-First Pipeline

Every notification source — Send, Broadcast, Events, and Schedules — follows the same internal lifecycle. The engine is responsible for persistence, queueing, logging, and delivery. Administrators and external applications compose the notification; the engine handles the rest.

```
Application
    │
    ▼
POST /v1/notifications/send  (or /broadcast, or /trigger)
    │
    ▼
Notification Engine
    │
    ├─ Validate request
    ├─ Resolve template (if template_id supplied)
    ├─ Render subject + body with context/variables
    │
    ▼
notification_queue   ← enqueued immediately (atomic)
    │
    ▼
Queue Worker   ← background goroutine, polls every second
    │
    ├─ Preference Gate  (global switch → quiet hours → category → channel → device)
    ├─ Device Resolver  (for push: loads registered tokens from notification_devices)
    ├─ Provider Resolver  (email → Resend, sms → Africa's Talking / Hormuud, push → FCM/APNs)
    │
    ▼
Delivery
    │
    ▼
notification_logs   ← permanent record written for every outcome
```

### Table Responsibilities

The engine uses three dedicated tables. Their responsibilities are strictly separated.

#### `notification_queue`

Temporary processing table. Every notification starts here and is consumed by a worker.

| Status | Meaning |
|---|---|
| `pending` | Waiting to be claimed by a worker |
| `processing` | Claimed — worker is attempting delivery |
| `completed` | Successfully delivered — worker has moved on |
| `failed` | All retry attempts exhausted |

Queue items are not permanent history. Once completed or permanently failed, the analytic record lives in `notification_logs`.

#### `notification_logs`

Permanent delivery history. Every notification from every source — Send, Broadcast, Events, Schedules — writes a record here on completion (success or failure). This is the single source of truth for:

- Analytics
- History view
- Logs page
- Per-user delivery audit

#### `notification_schedules`

Schedule definitions only. This table stores:

- Schedule name, channel, template
- Cron expression or one-time `run_at` timestamp
- Next calculated execution time
- Status (`active`, `paused`, `completed`)
- Run counter and limits

It never stores delivery history. When a schedule fires, the engine creates a queue item in `notification_queue`. The delivery record is written to `notification_logs` as normal.

---

## Send

### Pipeline

```
Application
    │
    ▼
POST /v1/notifications/send
    │
    ▼
Notification Engine
    │
    ├─ Validate + render
    │
    ▼
notification_queue
    │
    ▼
Queue Worker → Provider Resolver → Delivery
    │
    ▼
notification_logs
```

### Send a Notification

```http
POST /v1/notifications/send
X-API-Key: <key>
Content-Type: application/json
```

**Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `channel` | string | ✓ | `inapp` · `push` · `email` · `sms` |
| `recipient_id` | string | ✓ | Your application's user ID |
| `recipient_ref` | string | | Override delivery address. Not required for `email` or `sms` — the engine auto-resolves the address from the recipient's Auth record. Only relevant for `push` (explicit FCM token override) or advanced use-cases. |
| `template_id` | uuid | | Use a saved template by ID |
| `subject` | string | | Email subject or push title (overrides template) |
| `body` | string | | Message body (overrides template) |
| `variables` | object | | Flat template variable substitutions (legacy) |
| `context` | object | | Structured context object (recommended — see [Template System](#template-system)) |
| `action_url` | string | | In-app deep-link URL |
| `image_url` | string | | In-app thumbnail |
| `icon` | string | | In-app icon identifier |
| `category` | string | | In-app category tag |
| `scheduled_for` | ISO 8601 | | Deliver at a future time |
| `metadata` | object | | Arbitrary key/value stored with the log |

**Example — in-app**

```bash
curl -X POST https://api.superso.live/v1/notifications/send \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "inapp",
    "recipient_id": "user_abc123",
    "subject": "Your order shipped",
    "body": "Order #1042 is on its way.",
    "action_url": "/orders/1042"
  }'
```

**Example — push**

```bash
curl -X POST https://api.superso.live/v1/notifications/send \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "push",
    "recipient_id": "user_abc123",
    "subject": "Flash Sale",
    "body": "50% off ends in 1 hour"
  }'
```

For push notifications the engine automatically loads all registered device tokens for the `recipient_id` from `notification_devices` and queues one notification per device. You never supply tokens directly.

**Example — email with template and structured context (recommended)**

The engine automatically resolves the recipient's email address from the Authentication module — you only supply `recipient_id`. No `recipient_ref` needed.

```bash
curl -X POST https://api.superso.live/v1/notifications/send \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "email",
    "recipient_id": "user_abc123",
    "template_id": "tmpl_xxxxxxxx",
    "context": {
      "user": {
        "full_name": "Alice"
      },
      "app": {
        "name": "School App"
      },
      "urls": {
        "verify": "https://yourapp.com/verify?token=abc123"
      }
    }
  }'
```

**Response**

```json
{
  "success": true,
  "message": "notification queued",
  "data": {
    "log_id": "log_xxxxxxxx",
    "queue_id": "q_xxxxxxxx",
    "status": "queued",
    "provider": "resend",
    "provider_response": "msg_abc123",
    "execution_time_ms": 142
  }
}
```

---

### Address Resolution

The Notification Engine uses `recipient_id` as the single source of truth for delivery addresses. You never supply raw email addresses or phone numbers — the engine resolves them automatically from the Authentication module.

| Channel | Resolution |
|---|---|
| `email` | Engine queries `auth_users.email` for the `recipient_id`. If the user has no email on record, delivery is skipped with `reason: recipient_email_missing`. |
| `sms` | Engine queries `auth_users.phone` for the `recipient_id`. If the user has no phone on record, delivery is skipped with `reason: recipient_phone_missing`. |
| `push` | Engine loads all registered device tokens from `notification_devices` for the `recipient_id`. |
| `inapp` | Engine writes directly to the inbox using `recipient_id` as the `user_id`. |

This means:

- Your application only needs `recipient_id` — the user's ID in your system.
- Skipped deliveries are recorded in `notification_logs` with `status: skipped` and the reason code.
- Skips do not count as failures and are not retried — they reflect missing profile data, not transient errors.
- Logs: `resolved_email=user@example.com` when resolved, `status=skipped, reason=recipient_email_missing` when not.

---

### Broadcast

Broadcast notifications to multiple recipients using the Notification Engine. The engine queues one item per recipient, resolves each delivery through the same shared pipeline as single-user sends, and writes a permanent record to `notification_logs` for every outcome.

The only difference between broadcast modes is **how the recipient list is built** before entering the shared pipeline.

#### Pipeline

```
Application
    │
    ▼
POST /v1/notifications/broadcast
    │
    ▼
Recipient Resolver  ←  target_mode selects which resolver runs
    │
    ▼
Variable Rendering + Preference Engine
    │
    ▼
notification_queue   ← one item per recipient (batch)
    │
    ▼
Queue Worker → Provider Resolver → Delivery
    │
    ▼
notification_logs   ← one log per recipient
```

#### Broadcast Targets

Three `target_mode` values control recipient resolution. Everything after resolution is shared and unchanged.

**`device_users`** (default)

Broadcast to users that currently have registered notification devices.

- Resolves from `notification_devices` where `is_active = TRUE`
- Best for push and in-app notifications
- Omitting `target_mode` uses this mode (backward-compatible)

**`auth_users`** (new)

Broadcast to every active, non-disabled user registered in the Auth module. Recipients are resolved from `auth_users` — independent of push device registration.

Channel-specific resolution:

| Channel | Recipient resolved from |
|---|---|
| `email` | `auth_users.email` — skipped if NULL |
| `sms` | `auth_users.phone` — skipped if NULL |
| `push` | Active devices in `notification_devices` for each auth user — skipped if none |
| `inapp` | `auth_users.id` — always delivered to inbox |

Use this mode for product announcements, policy updates, or any communication that must reach all registered users regardless of their push device status.

**`selected_users`**

Broadcast only to the user IDs supplied in `recipient_ids`. The resolver is not invoked — the caller controls the exact list.

#### Request

```http
POST /v1/notifications/broadcast
X-API-Key: <key>
Content-Type: application/json
```

| Field | Type | Required | Description |
|---|---|---|---|
| `target_mode` | string | | `device_users` · `auth_users` · `selected_users` — default: `device_users` |
| `channel` | string | ✓ | `inapp` · `push` · `email` · `sms` |
| `recipient_ids` | string[] | selected_users only | Target user IDs — required for `selected_users` mode |
| `template_id` | uuid | | Use a saved template |
| `subject` | string | | Subject / push title |
| `body` | string | | Message body |
| `variables` | object | | Template variables |
| `metadata` | object | | Stored with each log entry |

#### Examples

**Broadcast email to all Auth users**

```bash
curl -X POST https://api.superso.live/v1/notifications/broadcast \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "target_mode": "auth_users",
    "channel": "email",
    "subject": "Important update to our Terms of Service",
    "body": "Hello {{full_name}},\n\nPlease review the updated terms at https://yourapp.com/terms."
  }'
```

**Broadcast push to all device users (default behavior)**

```bash
curl -X POST https://api.superso.live/v1/notifications/broadcast \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "target_mode": "device_users",
    "channel": "push",
    "subject": "New feature launched",
    "body": "Check out what'\''s new in v2.0"
  }'
```

**Broadcast to specific users**

```bash
curl -X POST https://api.superso.live/v1/notifications/broadcast \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "target_mode": "selected_users",
    "channel": "email",
    "recipient_ids": ["user_abc", "user_def", "user_ghi"],
    "subject": "Your invoice is ready",
    "body": "Invoice #{{invoice_id}} for {{amount}} is ready to download.",
    "variables": { "invoice_id": "INV-1042", "amount": "$99.00" }
  }'
```

**Response**

```json
{
  "success": true,
  "message": "broadcast queued",
  "data": {
    "batch_id": "batch_xxxxxxxx",
    "status": "queued",
    "total_count": 1240,
    "sent_count": 0
  }
}
```

`total_count` reflects the number of queue items created. `sent_count` is 0 at queue time — delivery happens asynchronously. Check `GET /v1/notifications/logs` for final delivery results.

---

### Trigger Event

The Trigger API is the **primary integration point** for external applications. It activates a pre-configured event by its key. The engine resolves all channel template mappings internally, renders placeholders using the supplied context, and dispatches notifications across every configured channel simultaneously.

Your application code never references template IDs, template slugs, or channel names. You only send:
- **what happened** (`event_key`)
- **who it happened to** (`recipient_id`)
- **the data to render** (`context`)

```http
POST /v1/notifications/trigger
X-API-Key: <key>
Content-Type: application/json
```

**Request body**

| Field | Type | Required | Description |
|---|---|---|---|
| `event_key` | string | ✓ | The event's unique key, e.g. `user.registered` |
| `recipient_id` | string | ✓ | Your application's user ID |
| `recipient_ref` | string | | Override delivery address. Not required for `email` or `sms` — the engine auto-resolves the address from the recipient's Auth record. Only relevant for advanced overrides. |
| `context` | object | | Structured context object passed to the template renderer. Uses the same namespace conventions as `/v1/notifications/send` |
| `dry_run` | bool | | If `true`, renders templates and validates context but does not deliver. Returns the rendered output for inspection |
| `channels` | string[] | | Restrict delivery to a subset of the event's configured channels. E.g. `["push","email"]` skips `sms` and `inapp` for this trigger |

**Multi-channel delivery**

When an event maps to multiple channels (e.g. `push` + `email` + `sms`), the trigger delivers to all configured channels in parallel. Each channel delivery is independent — an email failure does not prevent the push from being sent. Skipped channels (user opted out, no provider, inactive template, no device token) are reported in `channels_skipped`.

**Example — trigger registration event**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.registered",
    "recipient_id": "user_abc123",
    "context": {
      "user": { "full_name": "Ahmed Hassan", "email": "ahmed@example.com" },
      "app":  { "name": "School App" },
      "urls": { "verify": "https://school.app/verify?token=abc123xyz" }
    }
  }'
```

**Response — successful multi-channel trigger**

```json
{
  "success": true,
  "message": "event triggered",
  "data": {
    "event_id": "ev_xxxxxxxxxxxxxxxx",
    "event_key": "user.registered",
    "recipient_id": "user_abc123",
    "channels_triggered": ["email", "push", "inapp"],
    "channels_skipped": [],
    "deliveries": [
      {
        "channel": "email",
        "template_slug": "register-success-email",
        "log_id": "log_aaa",
        "status": "sent",
        "provider": "resend"
      },
      {
        "channel": "push",
        "template_slug": "register-success-push",
        "log_id": "log_bbb",
        "status": "sent",
        "provider": "fcm"
      },
      {
        "channel": "inapp",
        "template_slug": "register-success-inapp",
        "log_id": "log_ccc",
        "status": "sent",
        "provider": "inapp"
      }
    ],
    "execution_time_ms": 187
  }
}
```

**Response — dry run**

```json
{
  "success": true,
  "message": "dry run complete — no notifications sent",
  "data": {
    "event_id": "ev_xxxxxxxxxxxxxxxx",
    "event_key": "user.registered",
    "is_dry_run": true,
    "deliveries": [
      {
        "channel": "email",
        "template_slug": "register-success-email",
        "rendered_subject": "Welcome to School App, Ahmed Hassan!",
        "rendered_body": "Hi Ahmed Hassan,\n\nYour account has been created...",
        "status": "dry_run",
        "warnings": []
      }
    ]
  }
}
```

**Trigger error codes**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No active event with this `event_key` exists in the project |
| `event_inactive` | 422 | The event exists but `is_active` is `false` |
| `event_no_templates` | 422 | The event exists and is active but has zero channel→template mappings. Map at least one channel (`POST`/`PATCH .../events`, `templates: [...]`) before triggering — an event with no mappings cannot deliver anything |
| `template_not_found` | 422 | A mapped template slug does not resolve to an existing template |
| `template_inactive` | 422 | A mapped template exists but `is_active` is `false` |
| `channel_not_configured` | 422 | A mapped channel has no active provider in this project |
| `recipient_required` | 400 | `recipient_id` is missing |
| `render_error` | 422 | A required context key is missing and has no default value |

**Channel skipping rules**

The engine automatically skips a channel delivery (and reports it in `channels_skipped`) when:

- The user has opted out of that channel (`preferences.{channel}_enabled = false`)
- The channel has no configured provider in the project
- The mapped template is `inactive` or does not exist
- A device token is required (push) but no registered device exists for the user
- The Auth user record has no `email` on file (`reason: recipient_email_missing`) — email channel only
- The Auth user record has no `phone_number` on file (`reason: recipient_phone_missing`) — SMS channel only

Skipped deliveries are never retried. They are recorded in `notification_logs` with `status: skipped` and the reason code so you can identify users who need to complete their profile.

---

## In-App Inbox

The inbox stores in-app notifications for individual users. Every item in `notification_inbox` is created only after a successful in-app delivery (i.e., the queue worker processed the item and wrote a `sent` record to `notification_logs`).

The inbox API supports two access modes:

| Mode | Endpoint | Use case |
|---|---|---|
| **Project-wide (explicit)** | `GET /v1/notifications/inbox/all` | Admin Dashboard — unambiguous project-wide listing, no `user_id` ever required |
| **Project-wide (flexible)** | `GET /v1/notifications/inbox` (no `user_id`) | Administrators browsing all notifications across all users |
| **User-specific** | `GET /v1/notifications/inbox?user_id=<id>` or `GET /v1/notifications/inbox/users/<id>` | Client apps fetching a single user's inbox |

The `/all` endpoint is the recommended path for the Admin Dashboard. It makes the intent explicit and can never accidentally narrow results to a single user.

---

### List Inbox — All Items (`/all`)

Returns in-app notifications for **every user** in the project. No `user_id` is accepted or required.

**Intended for:** Admin Dashboard and project-wide administrative tooling.

```http
GET /v1/notifications/inbox/all
X-API-Key: <key>
```

| Query param | Type | Default | Description |
|---|---|---|---|
| `limit` | int | `50` | Max 200 |
| `offset` | int | `0` | Pagination offset |
| `unread` | bool | `false` | Return only unread items |
| `archived` | bool | `false` | Return archived items instead of active |
| `starred` | bool | — | Return only starred items |
| `category` | string | — | Filter by category label |
| `search` | string | — | Full-text search on title and body |
| `sort` | string | `created_at_desc` | Sort order: `created_at_desc`, `created_at_asc`, `priority_desc`, `priority_asc` |
| `created_after` | ISO 8601 | — | Return items created after this timestamp |
| `created_before` | ISO 8601 | — | Return items created before this timestamp |

**Examples**

```http
# All items, newest first (default)
GET /v1/notifications/inbox/all
X-API-Key: sk_live_abc123

# Only unread, sorted by priority
GET /v1/notifications/inbox/all?unread=true&sort=priority_desc
X-API-Key: sk_live_abc123

# Date range, second page
GET /v1/notifications/inbox/all?created_after=2024-01-01T00:00:00Z&limit=50&offset=50
X-API-Key: sk_live_abc123
```

**Response**

```json
{
  "success": true,
  "message": "inbox retrieved",
  "data": {
    "items": [
      {
        "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
        "user_id": "user_001",
        "project_id": "proj_xyz",
        "log_id": "log_abc123",
        "source": "send",
        "title": "Your export is ready",
        "body": "Click to download your report.",
        "category": "system",
        "priority": "normal",
        "action_url": "https://app.example.com/downloads/export-123",
        "icon_url": "https://cdn.example.com/icons/download.png",
        "image_url": null,
        "metadata": { "export_id": "exp_789" },
        "is_read": false,
        "is_archived": false,
        "is_starred": false,
        "is_deleted": false,
        "click_count": 0,
        "read_at": null,
        "archived_at": null,
        "deleted_at": null,
        "expires_at": null,
        "created_at": "2024-06-01T10:00:00Z",
        "updated_at": "2024-06-01T10:00:00Z"
      }
    ],
    "total": 412,
    "unread_count": 31,
    "limit": 50,
    "offset": 0
  }
}
```

**Response schema**

| Field | Type | Description |
|---|---|---|
| `data.items` | array | Page of inbox items |
| `data.total` | int | Total items matching the filter (across all pages) |
| `data.unread_count` | int | Number of unread items in the matching set |
| `data.limit` | int | Page size used |
| `data.offset` | int | Offset used |

**Inbox item fields**

| Field | Type | Description |
|---|---|---|
| `id` | UUID | Unique inbox item ID |
| `user_id` | string | Recipient user ID |
| `project_id` | UUID | Project the item belongs to |
| `log_id` | string | Delivery log reference |
| `source` | string | Origin pipeline: `send`, `broadcast`, `trigger`, `schedule` |
| `title` | string | Notification title |
| `body` | string | Notification body text |
| `category` | string | Custom category label (e.g. `system`, `orders`) |
| `priority` | string | `low`, `normal`, `high`, `urgent` |
| `action_url` | string \| null | CTA URL opened when the user clicks the notification |
| `icon_url` | string \| null | Icon image URL |
| `image_url` | string \| null | Hero image URL |
| `metadata` | object \| null | Arbitrary key/value payload attached at send time |
| `is_read` | bool | Whether the user has read the item |
| `is_archived` | bool | Whether the item is archived |
| `is_starred` | bool | Whether the item is starred |
| `is_deleted` | bool | Whether the item is soft-deleted |
| `click_count` | int | Number of times the CTA was clicked |
| `read_at` | ISO 8601 \| null | Timestamp when the item was first read |
| `archived_at` | ISO 8601 \| null | Timestamp when the item was archived |
| `deleted_at` | ISO 8601 \| null | Timestamp of soft deletion |
| `expires_at` | ISO 8601 \| null | Timestamp after which the item should be hidden |
| `created_at` | ISO 8601 | When the inbox item was created |
| `updated_at` | ISO 8601 | Last state change timestamp |

---

### List Inbox — Project-wide (Admin)

Returns in-app notifications for **all users** in the project. No `user_id` is required.

```http
GET /v1/notifications/inbox
X-API-Key: <key>
```

| Query param | Type | Default | Description |
|---|---|---|---|
| `limit` | int | `50` | Max 200 |
| `offset` | int | `0` | Pagination offset |
| `unread` | bool | `false` | Return only unread items |
| `archived` | bool | `false` | Return archived items instead of active |
| `starred` | bool | — | Return only starred items |
| `category` | string | — | Filter by category label |
| `search` | string | — | Full-text search on title and body |
| `sort` | string | `created_at_desc` | Sort order: `created_at_desc`, `created_at_asc`, `priority_desc`, `priority_asc` |
| `created_after` | ISO 8601 | — | Return items created after this timestamp |
| `created_before` | ISO 8601 | — | Return items created before this timestamp |

**Examples**

```http
# All unread notifications across all users
GET /v1/notifications/inbox?unread=true

# Search across all users
GET /v1/notifications/inbox?search=invoice

# Filter by category
GET /v1/notifications/inbox?category=orders

# Date range
GET /v1/notifications/inbox?created_after=2025-01-01T00:00:00Z&created_before=2025-02-01T00:00:00Z

# Highest-priority first
GET /v1/notifications/inbox?sort=priority_desc

# Combine filters
GET /v1/notifications/inbox?unread=true&category=security&sort=priority_desc&limit=25
```

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "3f8a1c2d-...",
        "project_id": "proj_xxx",
        "user_id": "user_abc123",
        "log_id": "log_yyy",
        "title": "Your order shipped",
        "body": "Order #1042 is on its way.",
        "action_url": "/orders/1042",
        "category": "orders",
        "priority": "normal",
        "is_read": false,
        "is_archived": false,
        "is_starred": false,
        "clicked": false,
        "created_at": "2025-01-15T10:30:00Z",
        "updated_at": "2025-01-15T10:30:00Z"
      }
    ],
    "total": 248,
    "unread_count": 31,
    "limit": 50,
    "offset": 0
  }
}
```

---

### List Inbox — User-specific

Two equivalent ways to fetch a single user's inbox.

**Option A — query parameter**

```http
GET /v1/notifications/inbox?user_id=user_abc123
X-API-Key: <key>
```

Supports all the same query parameters as the project-wide endpoint (`unread`, `archived`, `starred`, `category`, `search`, `sort`, `created_after`, `created_before`, `limit`, `offset`).

**Option B — URL parameter**

```http
GET /v1/notifications/inbox/users/user_abc123
X-API-Key: <key>
```

Supports the same query parameters (except `user_id` which is in the URL).

**Examples**

```http
# User's unread inbox
GET /v1/notifications/inbox?user_id=user_abc123&unread=true

# User's starred messages
GET /v1/notifications/inbox/users/user_abc123?starred=true

# User's archived messages
GET /v1/notifications/inbox/users/user_abc123?archived=true

# Search in a user's inbox
GET /v1/notifications/inbox?user_id=user_abc123&search=payment
```

---

### Get Inbox Item

```http
GET /v1/notifications/inbox/:id
X-API-Key: <key>
```

Returns a single in-app notification by ID.

---

### Mark as Read

```http
PATCH /v1/notifications/inbox/:id/read
X-API-Key: <key>
```

---

### Mark as Unread

```http
PATCH /v1/notifications/inbox/:id/unread
X-API-Key: <key>
```

---

### Mark All as Read

```http
PATCH /v1/notifications/inbox/read-all
X-API-Key: <key>
Content-Type: application/json

{ "user_id": "user_abc123" }
```

---

### Star / Unstar

```http
PATCH /v1/notifications/inbox/:id/star
PATCH /v1/notifications/inbox/:id/unstar
X-API-Key: <key>
```

---

### Archive / Restore

```http
PATCH /v1/notifications/inbox/:id/archive
PATCH /v1/notifications/inbox/:id/restore
PATCH /v1/notifications/inbox/archive-all
X-API-Key: <key>
Content-Type: application/json

{ "user_id": "user_abc123" }   ← required for archive-all
```

---

### Track Click

```http
POST /v1/notifications/inbox/:id/click
X-API-Key: <key>
```

Records a CTA click on an inbox item. Sets `clicked = true` and `clicked_at` to the current time.

---

### Inbox Counts

```http
GET /v1/notifications/inbox/count?user_id=<id>
X-API-Key: <key>
```

`user_id` is optional — omit it for a project-wide count.

```json
{ "success": true, "data": { "total": 248, "unread": 31 } }
```

---

### Inbox Categories

```http
GET /v1/notifications/inbox/categories?user_id=<id>
X-API-Key: <key>
```

Returns the distinct category strings present in the inbox. `user_id` is optional.

---

### Inbox History (includes deleted)

```http
GET /v1/notifications/inbox/history?user_id=<id>&limit=50&offset=0
X-API-Key: <key>
```

Returns all inbox items including soft-deleted ones. Useful for audit views.

---

### Full-text Search

```http
GET /v1/notifications/inbox/search?user_id=<id>&q=invoice&limit=25&offset=0
X-API-Key: <key>
```

Searches title and body. `user_id` is optional for project-wide search.

---

### Delete Inbox Item

```http
DELETE /v1/notifications/inbox/:id           ← soft-delete (hidden from inbox)
DELETE /v1/notifications/inbox/:id/permanent ← permanent removal from DB
DELETE /v1/notifications/inbox/delete-all    ← soft-delete all for a user
X-API-Key: <key>
Content-Type: application/json

{ "user_id": "user_abc123" }   ← required for delete-all
```

---

### Inbox Item Schema

| Field | Type | Description |
|---|---|---|
| `id` | UUID | Inbox item ID |
| `project_id` | UUID | Project that owns this item |
| `user_id` | string | End-user ID the item belongs to |
| `log_id` | UUID? | Link to `notification_logs` delivery record |
| `batch_id` | UUID? | Broadcast batch this item was part of |
| `title` | string | Notification title |
| `body` | string | Notification body |
| `action_url` | string? | CTA link |
| `image_url` | string? | Header image URL |
| `icon` | string? | Icon identifier |
| `category` | string? | Category label (e.g. `orders`, `security`) |
| `priority` | `low\|normal\|high\|urgent` | Item priority |
| `is_read` | bool | Whether the user has read this item |
| `read_at` | timestamp? | When it was read |
| `is_archived` | bool | Whether the item is archived |
| `archived_at` | timestamp? | When it was archived |
| `is_starred` | bool | Whether the item is starred |
| `starred_at` | timestamp? | When it was starred |
| `clicked` | bool | Whether the CTA was clicked |
| `clicked_at` | timestamp? | When the CTA was clicked |
| `deleted_at` | timestamp? | Set on soft-delete; null for active items |
| `metadata` | object | Arbitrary JSON from the send payload |
| `created_at` | timestamp | When the item was created (delivery time) |
| `updated_at` | timestamp | Last state change |

---

## Template System

The Template System is the core of the Notification Engine's power. Understanding it deeply allows you to build applications that are truly decoupled from notification logic.

### Philosophy

A template is **a blueprint, not a record**.

The Notification Engine is a platform — not a single application. It does not know about your users, your business domain, or your data model. It only knows how to render a template using data you supply.

This means the engine will never ask you to configure:

- Who your users are
- What your application does
- What an order, booking, or school looks like

Those concepts belong entirely to your application. The engine only renders templates from data your application provides at runtime.

---

### Placeholders

Placeholders are **merge variables**, not database fields.

A placeholder is a slot in your template body or subject that the renderer fills in at send time. Placeholders use double-brace `{{ }}` syntax:

```
Hello {{user.full_name}},

Your order {{order.id}} has shipped.
Track it here: {{urls.track}}
```

The engine does not know what `user.full_name`, `order.id`, or `urls.track` mean. It simply replaces those slots with whatever values your application provides in the request.

**Supported dot-notation depth:** unlimited. `{{a.b.c.d}}` resolves the nested path `a → b → c → d` inside your context object.

---

### Structured Context vs Flat Variables

#### Legacy — flat variables (still supported)

```json
{
  "variables": {
    "full_name": "Ahmed",
    "order_id": "ORD-1042",
    "track_url": "https://..."
  }
}
```

Template uses: `{{full_name}}`, `{{order_id}}`, `{{track_url}}`

This works, but breaks down as your templates grow. Flat keys collide, become ambiguous, and turn unmanageable across dozens of templates.

#### Recommended — structured context

```json
{
  "context": {
    "user": {
      "id": "user_abc123",
      "full_name": "Ahmed",
      "email": "ahmed@example.com"
    },
    "app": {
      "name": "School App",
      "support_email": "help@school.app"
    },
    "order": {
      "id": "ORD-1042",
      "total": "$149.00",
      "items_count": 3
    },
    "urls": {
      "track": "https://yourapp.com/track/ORD-1042",
      "invoice": "https://yourapp.com/invoices/ORD-1042",
      "support": "https://yourapp.com/support"
    }
  }
}
```

Template uses: `{{user.full_name}}`, `{{order.id}}`, `{{urls.track}}`

**Why structured context scales:**

- **No key collisions.** `user.id` and `order.id` are unambiguous; `id` alone is not.
- **Self-documenting.** A developer reading the template immediately understands that `user.full_name` is the user's name, not a setting or order field.
- **Reusable across channels.** The same context object renders cleanly in email, push, SMS, and in-app templates. Each template simply ignores keys it doesn't use.
- **Safe partial context.** Missing keys render as an empty string by default, so templates don't break when optional context is omitted.
- **No backend changes needed.** Add new placeholders to a template and start passing the new key in context — no code changes required on the engine side.

---

### Variable Definitions

Variable definitions are **template metadata**, not runtime data.

When you create a template, you may optionally declare the variables that template expects. These definitions:

1. Document what data your template requires
2. Specify which fields are required vs optional
3. Set default fallback values for optional fields
4. Power template testing and previewing in the Dashboard

Variable definitions do **not** store runtime values. They never hold actual user data. They are a schema — a description of what the send request should provide.

**Variable definition schema**

| Field | Type | Description |
|---|---|---|
| `key` | string | Dot-notation path matching the placeholder. E.g. `user.full_name` |
| `description` | string | Human-readable explanation of what this value is |
| `required` | bool | If `true`, the renderer logs a warning when this key is absent |
| `default` | string | Fallback value used when key is absent or null |

**Example — welcome email variable definitions**

```json
{
  "variables": [
    {
      "key": "user.full_name",
      "description": "User's full name",
      "required": true,
      "default": ""
    },
    {
      "key": "user.email",
      "description": "User's email address",
      "required": true,
      "default": ""
    },
    {
      "key": "app.name",
      "description": "Name of the application sending this notification",
      "required": false,
      "default": "Superso"
    },
    {
      "key": "urls.verify",
      "description": "Email verification link",
      "required": true,
      "default": ""
    },
    {
      "key": "urls.support",
      "description": "Support page URL",
      "required": false,
      "default": "https://support.yourapp.com"
    }
  ]
}
```

At send time, none of these definitions are read by the renderer. The renderer only reads your `context` object. Definitions exist purely for documentation and dashboard tooling.

---

### The Renderer Pipeline

When a send request arrives with a template, the following pipeline runs:

```
External Application
        │
        ▼
  POST /v1/notifications/send
  {
    template_id: "tmpl_xxx",
    recipient_id: "user_123",
    context: {
      user: { full_name: "Ahmed" },
      app:  { name: "School App" },
      urls: { verify: "https://..." }
    }
  }
        │
        ▼
  Template Fetched
  Subject: "Welcome to {{app.name}}, {{user.full_name}}!"
  Body:    "Hello {{user.full_name}}, click {{urls.verify}}"
        │
        ▼
  Context Merged
  {{user.full_name}} → "Ahmed"
  {{app.name}}       → "School App"
  {{urls.verify}}    → "https://..."
        │
        ▼
  Rendered Output
  Subject: "Welcome to School App, Ahmed!"
  Body:    "Hello Ahmed, click https://..."
        │
        ▼
  Delivery
  ┌─────────┬──────┬─────┬───────┐
  │  inapp  │ push │email│  sms  │
  └─────────┴──────┴─────┴───────┘
```

The renderer performs a single-pass merge. Every `{{key}}` in the subject and body is replaced with the resolved value from the context object. If a key is not found, it is replaced with the variable's `default` value (from the definition), or an empty string if no default is configured.

---

### URL Variables

URLs should **never be hardcoded** in a template.

A template is reused across staging, production, and future environments. A hardcoded URL breaks portability. Instead, always supply URLs through the context object:

**Recommended URL keys**

| Key | Purpose |
|---|---|
| `urls.verify` | Email verification link |
| `urls.reset` | Password reset link |
| `urls.login` | Login page |
| `urls.invoice` | Invoice download |
| `urls.receipt` | Payment receipt |
| `urls.payment` | Payment link |
| `urls.download` | File or report download |
| `urls.track` | Order or shipment tracking |
| `urls.booking` | Booking confirmation page |
| `urls.cancel` | Cancellation page |
| `urls.support` | Support / help page |
| `urls.unsubscribe` | Unsubscribe link |

**Template body**

```
Your invoice is ready.

View invoice: {{urls.invoice}}
Download PDF: {{urls.download}}

Need help? {{urls.support}}
```

**Context at send time**

```json
{
  "context": {
    "urls": {
      "invoice": "https://yourapp.com/invoices/INV-2025-001",
      "download": "https://yourapp.com/invoices/INV-2025-001/pdf",
      "support": "https://yourapp.com/support"
    }
  }
}
```

This keeps templates **environment-agnostic** and **reusable** regardless of where your application is deployed.

---

## Placeholder Engine — Complete Reference

The Notification Engine uses a single-pass string interpolation renderer. Every placeholder is a `{{dot.notation.path}}` traversal into the context object. Understanding the renderer's exact behavior prevents silent failures.

### Supported value types

| Placeholder value type | Rendered output |
|---|---|
| `string` | Rendered as-is |
| `number` | Converted to string (`42` → `"42"`) |
| `boolean` | Converted to string (`true` → `"true"`, `false` → `"false"`) |
| `null` | Renders empty string `""` |
| `undefined` / missing key | Renders empty string `""` |
| `array` | Renders empty string `""` — arrays are not iterable in templates |
| `object` | Renders empty string `""` — nested objects must be accessed via dot-notation |

### Key resolution rules

The renderer traverses the context object left-to-right by dot segments. Given `{{order.items.count}}`:

1. Look up `order` in the root context
2. Look up `items` in the `order` object
3. Look up `count` in the `items` object
4. If any segment is missing or null, render `""`

### Escaped braces

To render a literal `{{` or `}}` in output, double-escape the brace:

```
Template:  The cost is \{{price}} (taxes included)
Output:    The cost is {{price}} (taxes included)
```

### Repeated placeholders

A placeholder may appear multiple times in a template. Each occurrence is replaced independently:

```
Hello {{user.first_name}}, your order for {{user.first_name}} is ready.
→ Hello Ahmed, your order for Ahmed is ready.
```

### Array and object values

Do not pass arrays or nested objects as placeholder values. Pre-format them in your application:

```json
{
  "order": {
    "item_list": "2× T-Shirt, 1× Hoodie",
    "items": ["T-Shirt", "T-Shirt", "Hoodie"]
  }
}
```

`item_list` (a string) renders correctly. `items` (an array) renders as `""`.

### Subject line rendering

Subject lines follow the same rules as body placeholders. The renderer applies the same single-pass interpolation to every string field (subject, body).

---

## Template Lifecycle

### States

```
created ──► active ──► updated ──► active
                  │
                  ▼
               inactive ──► deleted
```

| State | Description |
|---|---|
| `active` | Template is enabled and will be selected by the engine |
| `inactive` | Template exists but will not be sent; engine skips it |
| `deleted` | Soft-deleted; retained for audit history, never sent |

### Key rules

- A template is `active` on creation by default.
- Updating a template (body, subject, variables) does not change its state. The new version takes effect immediately on the next send.
- Setting `is_active: false` marks it `inactive`. In-flight sends already dispatched to the queue are not recalled.
- Deleting a template (`DELETE /v1/notifications/templates/:id`) is a soft delete. The row is retained for audit log lookups. Event mappings that reference a deleted template will fail delivery with `template_not_found`.
- There is no version history — each update overwrites the current body. Use slug versioning (`register-success-v2`) for major rewrites.

---

## Template Validation Rules

The engine enforces the following constraints at write time. Violations return HTTP 422.

| Field | Constraint |
|---|---|
| `slug` | Required · max 128 chars · lowercase alphanumeric + hyphens only · unique per project |
| `name` | Required · max 255 chars |
| `channel` | Required · one of `inapp` · `push` · `email` · `sms` |
| `subject` | Required when `channel=email` · max 998 chars (RFC 5322) |
| `body` | Required · max 65,535 chars |
| `variables` | Optional object · each key max 128 chars · each description max 512 chars |

### Slug format

Slugs follow kebab-case convention: `[a-z0-9][a-z0-9\-]*`. Examples:

```
✓ register-success
✓ order-confirmed-email
✓ payment-failed-v2
✗ Register_Success   (uppercase, underscore)
✗ -starts-with-dash (leading hyphen)
✗ order confirmed    (space)
```

---

## Template Preview (Test Send)

Before wiring a template to production events, test the rendered output by sending to a controlled recipient. Use a real user ID from your auth database — the engine resolves their email from `auth_users` automatically.

```http
POST /v1/notifications/send
X-API-Key: <key>
Content-Type: application/json
```

```json
{
  "channel":      "email",
  "template_id":  "tmpl_xxx",
  "recipient_id": "internal-test-user",
  "context": {
    "user":  { "full_name": "Test User" },
    "order": { "id": "TEST-001", "total": "$0.00" },
    "urls":  { "track": "https://yourapp.com/test/track" },
    "app":   { "name": "My App" }
  }
}
```

The response returns the full diagnostic payload including rendered subject, delivery provider response, and any placeholder resolution warnings. Use a staging API key to prevent test sends from appearing in production delivery logs.

---

## Templates — API

### List Templates

```http
GET /v1/notifications/templates?channel=email&limit=50&offset=0
X-API-Key: <key>
```

| Query param | Description |
|---|---|
| `channel` | Filter by channel: `inapp` · `push` · `email` · `sms` |
| `limit` | Max 200 (default 50) |
| `offset` | Pagination offset |

---

### Create Template

```http
POST /v1/notifications/templates
X-API-Key: <key>
Content-Type: application/json
```

**Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `name` | string | ✓ | Human-readable template name |
| `slug` | string | ✓ | Unique identifier within the project + channel (used in event mappings) |
| `channel` | string | ✓ | `inapp` · `push` · `email` · `sms` |
| `subject` | string | | Email subject or push title. Supports `{{placeholder}}` syntax |
| `body` | string | ✓ | Message body. Supports `{{placeholder}}` syntax |
| `variables` | array | | Variable definitions (see [Variable Definitions](#variable-definitions)) |
| `is_active` | bool | | `true` to enable immediately (default `false`) |

**Example — registration success email**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Registration Success",
    "slug": "register-success",
    "channel": "email",
    "subject": "Welcome to {{app.name}}, {{user.full_name}}!",
    "body": "Hi {{user.full_name}},\n\nYour account has been created successfully.\n\nVerify your email:\n{{urls.verify}}\n\nWelcome to {{app.name}}!\n\n{{app.support_email}}",
    "variables": [
      { "key": "user.full_name", "description": "User full name", "required": true },
      { "key": "user.email", "description": "User email", "required": true },
      { "key": "app.name", "description": "Application name", "required": false, "default": "Superso" },
      { "key": "app.support_email", "description": "Support email", "required": false, "default": "support@yourapp.com" },
      { "key": "urls.verify", "description": "Email verification URL", "required": true }
    ],
    "is_active": true
  }'
```

**Response**

```json
  "success": true,
  "data": {
    "id": "tmpl_xxxxxxxx",
    "name": "Registration Success",
    "slug": "register-success",
    "channel": "email",
    "subject": "Welcome to {{app.name}}, {{user.full_name}}!",
    "body": "Hi {{user.full_name}}...",
    "variables": [...],
    "is_active": true,
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T10:00:00Z"
  }
}
```

---

### Get Template

```http
GET /v1/notifications/templates/:id
X-API-Key: <key>
```

---

### Update Template

```http
PUT /v1/notifications/templates/:id
X-API-Key: <key>
Content-Type: application/json
```

All fields are optional; only provided fields are updated.

---

### Delete Template

```http
DELETE /v1/notifications/templates/:id
X-API-Key: <key>
```

---

## Template Examples

The following examples cover the most common notification types. Each example shows the template definition, the expected context, and the rendered output.

---

### 1. Registration / Welcome

**Template slug:** `register-success`  
**Channel:** email

**Subject**
```
Welcome to {{app.name}}, {{user.full_name}}!
```

**Body**
```
Hi {{user.full_name}},

Your account has been created successfully.

Please verify your email address to get started:
{{urls.verify}}

If you didn't create this account, you can safely ignore this email.

Welcome aboard!
The {{app.name}} Team
{{app.support_email}}
```

**Variable Definitions**

| Key | Description | Required |
|---|---|---|
| `user.full_name` | User's full name | ✓ |
| `user.email` | User's email address | ✓ |
| `app.name` | Application name | ✗ (default: Superso) |
| `app.support_email` | Support email | ✗ |
| `urls.verify` | Email verification URL | ✓ |

**Context at send time**

```json
{
  "context": {
    "user": {
      "full_name": "Ahmed Hassan",
      "email": "ahmed@example.com"
    },
    "app": {
      "name": "School App",
      "support_email": "help@school.app"
    },
    "urls": {
      "verify": "https://school.app/verify?token=abc123xyz"
    }
  }
}
```

**Rendered output**

> **Subject:** Welcome to School App, Ahmed Hassan!
>
> Hi Ahmed Hassan,
>
> Your account has been created successfully.
>
> Please verify your email address to get started:  
> https://school.app/verify?token=abc123xyz
>
> If you didn't create this account, you can safely ignore this email.
>
> Welcome aboard!  
> The School App Team  
> help@school.app

---

### 2. Password Reset

**Template slug:** `password-reset`  
**Channel:** email

**Subject**
```
Reset your {{app.name}} password
```

**Body**
```
Hi {{user.full_name}},

We received a request to reset your password.

Click the link below to choose a new password:
{{urls.reset}}

This link expires in {{meta.expires_in}}.

If you didn't request a password reset, you can ignore this email. Your password will not change.

{{app.name}} Security Team
```

**Variable Definitions**

| Key | Description | Required |
|---|---|---|
| `user.full_name` | User's full name | ✓ |
| `app.name` | Application name | ✗ (default: Superso) |
| `urls.reset` | Password reset URL with token | ✓ |
| `meta.expires_in` | Token expiry description | ✗ (default: 24 hours) |

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "app": { "name": "School App" },
    "urls": { "reset": "https://school.app/reset?token=xyz789" },
    "meta": { "expires_in": "1 hour" }
  }
}
```

---

### 3. OTP Verification

**Template slug:** `otp-verification`  
**Channel:** sms · email

**Subject** (email only)
```
Your {{app.name}} verification code
```

**Body**
```
Your verification code is:

{{otp.code}}

This code expires in {{otp.expires_in}}.

Do not share this code with anyone.
```

**Context at send time**

```json
{
  "context": {
    "otp": {
      "code": "847291",
      "expires_in": "10 minutes"
    },
    "app": { "name": "School App" }
  }
}
```

**Rendered output (SMS)**

```
Your verification code is:

847291

This code expires in 10 minutes.

Do not share this code with anyone.
```

---

### 4. Welcome — Post-Onboarding

**Template slug:** `welcome-onboarding`  
**Channel:** inapp · push

**Subject**
```
You're all set, {{user.first_name}}!
```

**Body**
```
Your {{app.name}} account is ready. Explore your dashboard to get started.
```

**Context at send time**

```json
{
  "context": {
    "user": { "first_name": "Ahmed" },
    "app": { "name": "School App" }
  }
}
```

---

### 5. Order Confirmation

**Template slug:** `order-confirmed`  
**Channel:** email · inapp

**Subject**
```
Order {{order.id}} confirmed — {{app.name}}
```

**Body**
```
Hi {{user.full_name}},

Thank you for your order! Here's your summary:

Order:      {{order.id}}
Date:       {{order.date}}
Items:      {{order.items_count}} item(s)
Total:      {{order.total}}

View your order:
{{urls.order}}

We'll send you a shipping notification as soon as your order is on its way.

{{app.name}} Team
```

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "order": {
      "id": "ORD-2025-1042",
      "date": "January 15, 2025",
      "items_count": "3",
      "total": "$149.00"
    },
    "app": { "name": "My Shop" },
    "urls": {
      "order": "https://myshop.com/orders/ORD-2025-1042"
    }
  }
}
```

---

### 6. Invoice

**Template slug:** `invoice-ready`  
**Channel:** email

**Subject**
```
Invoice {{invoice.number}} from {{app.name}}
```

**Body**
```
Hi {{user.full_name}},

Your invoice is ready.

Invoice #:  {{invoice.number}}
Date:       {{invoice.date}}
Due:        {{invoice.due_date}}
Amount:     {{invoice.amount}}

Download your invoice:
{{urls.invoice}}

Pay online:
{{urls.payment}}

Questions? {{urls.support}}

{{app.name}} Billing
```

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "invoice": {
      "number": "INV-2025-001",
      "date": "January 15, 2025",
      "due_date": "January 30, 2025",
      "amount": "$299.00"
    },
    "app": { "name": "My Shop" },
    "urls": {
      "invoice": "https://myshop.com/invoices/INV-2025-001",
      "payment": "https://myshop.com/pay/INV-2025-001",
      "support": "https://myshop.com/support"
    }
  }
}
```

---

### 7. Payment Success

**Template slug:** `payment-success`  
**Channel:** email · inapp · push

**Subject** (email)
```
Payment of {{payment.amount}} received — {{app.name}}
```

**Body**
```
Hi {{user.full_name}},

Your payment of {{payment.amount}} was received successfully.

Reference:  {{payment.reference}}
Method:     {{payment.method}}
Date:       {{payment.date}}

View receipt:
{{urls.receipt}}

Thank you for your business.
{{app.name}} Team
```

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "payment": {
      "amount": "$149.00",
      "reference": "PAY-20250115-XYZ",
      "method": "Visa ending in 4242",
      "date": "January 15, 2025"
    },
    "app": { "name": "My Shop" },
    "urls": {
      "receipt": "https://myshop.com/receipts/PAY-20250115-XYZ"
    }
  }
}
```

---

### 8. Booking Confirmation

**Template slug:** `booking-confirmed`  
**Channel:** email · sms

**Subject** (email)
```
Booking {{booking.id}} confirmed — {{app.name}}
```

**Body**
```
Hi {{user.full_name}},

Your booking is confirmed!

Service:    {{booking.service}}
Date:       {{booking.date}}
Time:       {{booking.time}}
Location:   {{booking.location}}
Reference:  {{booking.id}}

View or manage your booking:
{{urls.booking}}

Cancel (if needed):
{{urls.cancel}}

See you soon!
{{app.name}} Team
```

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "booking": {
      "id": "BK-20250115-001",
      "service": "Haircut & Styling",
      "date": "January 20, 2025",
      "time": "2:00 PM",
      "location": "Downtown Branch"
    },
    "app": { "name": "Salon App" },
    "urls": {
      "booking": "https://salon.app/bookings/BK-20250115-001",
      "cancel": "https://salon.app/bookings/BK-20250115-001/cancel"
    }
  }
}
```

---

### 9. Appointment Reminder

**Template slug:** `appointment-reminder`  
**Channel:** push · sms

**Subject** (push)
```
Reminder: {{appointment.service}} in {{appointment.time_until}}
```

**Body**
```
Hi {{user.first_name}}, your {{appointment.service}} is scheduled for {{appointment.time}} on {{appointment.date}} at {{appointment.location}}.
```

**Context at send time**

```json
{
  "context": {
    "user": { "first_name": "Ahmed" },
    "appointment": {
      "service": "Dental Checkup",
      "date": "January 20, 2025",
      "time": "10:00 AM",
      "time_until": "2 hours",
      "location": "Smile Clinic, Floor 3"
    }
  }
}
```

---

### 10. Weekly Digest

**Template slug:** `weekly-digest`  
**Channel:** email

**Subject**
```
Your {{app.name}} weekly summary — {{digest.week}}
```

**Body**
```
Hi {{user.full_name}},

Here's your activity for the week of {{digest.week}}:

New items:        {{digest.new_items}}
Completed:        {{digest.completed}}
Pending:          {{digest.pending}}

View full report:
{{urls.report}}

Have a great week!
{{app.name}} Team
```

**Context at send time**

```json
{
  "context": {
    "user": { "full_name": "Ahmed Hassan" },
    "digest": {
      "week": "Jan 13 – Jan 19, 2025",
      "new_items": "12",
      "completed": "8",
      "pending": "4"
    },
    "app": { "name": "Task Manager" },
    "urls": {
      "report": "https://taskmanager.app/reports/week/2025-03"
    }
  }
}
```

---

### 11. Marketing Campaign

**Template slug:** `promo-flash-sale`  
**Channel:** push · email

**Subject**
```
{{promo.headline}} — ends {{promo.ends_at}}
```

**Body**
```
Hi {{user.first_name}},

{{promo.headline}}

{{promo.description}}

Shop now:
{{urls.shop}}

Offer ends: {{promo.ends_at}}

{{urls.unsubscribe}}
```

**Context at send time**

```json
{
  "context": {
    "user": { "first_name": "Ahmed" },
    "promo": {
      "headline": "50% Off Sitewide",
      "description": "Use code SAVE50 at checkout. Valid on all items.",
      "ends_at": "January 20, 2025 at midnight"
    },
    "app": { "name": "My Shop" },
    "urls": {
      "shop": "https://myshop.com/sale",
      "unsubscribe": "https://myshop.com/unsubscribe?token=abc"
    }
  }
}
```

---

## Events

### Platform Architecture

Events are **orchestration objects**. They define which notification workflow fires when something happens in your application. Events never contain message content — templates contain message content.

The engine does not know your domain. It knows:

```
Event Key          →  a named application action
Template Mapping   →  which templates to render per channel
Context            →  structured data supplied at trigger time
Placeholder Engine →  renders context into template subjects and bodies
Delivery Pipeline  →  dispatches rendered notifications to providers
```

**This separation is intentional:**

- Your application owns domain logic. The engine renders and delivers.
- When you redesign a template, you change one template record — no application code changes.
- When you add a new channel (e.g., add SMS to an event that only had email), you add one template mapping — no application code changes.
- When you rename a template, you update the event mapping — your `trigger('user.registered', ...)` call is unchanged.

**Flow diagram**

```
External App fires:
  POST /v1/notifications/trigger
  { event_key: "order.shipped", recipient_id: "...", context: {...} }
                │
                ▼
  Notification Engine
  Looks up event "order.shipped"
  → Finds mapping: email → "order-shipped-email"
  → Finds mapping: push  → "order-shipped-push"
                │
                ▼
  Renderer merges context into each template in parallel
                │
                ▼
  Email + Push delivered to recipient simultaneously
```

---

### Trigger Pipeline

When `POST /v1/notifications/trigger` is called, the engine executes a deterministic 12-stage pipeline. Each stage is isolated — a failure in one channel does not block others.

```
Stage 1  ─ Load Event
Stage 2  ─ Validate Event
Stage 3  ─ Resolve Template Mappings
Stage 4  ─ Load Templates
Stage 5  ─ Channel Filter
Stage 6  ─ Placeholder Engine
Stage 7  ─ Provider Resolver
Stage 8  ─ Queue
Stage 9  ─ Delivery
Stage 10 ─ Log
Stage 11 ─ Analytics
Stage 12 ─ Trigger Response
```

**Stage 1 — Load Event**

The engine looks up the event by `project_id + event_key`. If no matching record exists or the event belongs to a different project, the pipeline halts with `event_not_found` (HTTP 404).

**Stage 2 — Validate Event**

Checks `is_active`. If `false`, the pipeline halts with `event_inactive` (HTTP 422). No notifications are sent. The caller receives a clear error — not a silent no-op.

**Stage 3 — Resolve Template Mappings**

Loads `notification_event_templates` joined with `notification_templates`. For each mapping row, retrieves `template_slug`, `template_id`, `is_active`, and the rendered template record. Mappings that reference a deleted template are resolved with a `template_not_found` skip reason recorded for that channel.

If the event has **zero** mappings — a valid, storable state since template mapping is optional at creation (see Workflow A under "Template Mapping Rules") — the pipeline halts here with `event_no_templates` (HTTP 422). Nothing is enqueued, no history record is written, no inbox record is written. Like Stage 2, this is a deliberate failure, not a silent no-op with an empty success response.

**Stage 4 — Load Templates**

For each active mapping, loads the full template body, subject (if applicable), and channel metadata. Templates are loaded in parallel.

**Stage 5 — Channel Filter**

Applies three filters in order:

1. **Request filter** — If `channels` was set in the trigger request, only mappings for those channels proceed. Other mappings are recorded as `Skipped (request_filter)`.
2. **Preference filter** — Checks the recipient's notification preferences. If `{channel}_enabled: false`, the channel is recorded as `Skipped (user_preference_disabled)`.
3. **Template active filter** — If the mapped template has `is_active: false`, the channel is recorded as `Skipped (template_inactive)`.

The `dry_run` flag short-circuits here: if set, the pipeline skips stages 7–9 and returns rendered output without delivering.

**Stage 6 — Placeholder Engine**

For each channel that passed the filter, the engine merges the trigger context into the template subject and body. Placeholder syntax: `{{namespace.key}}`. Missing keys are replaced with an empty string — no errors are thrown for missing placeholders.

Context merging order (highest priority first):
1. Top-level keys from `context`
2. Keys from `payload` (deprecated; merged for backward compatibility)

**Stage 7 — Provider Resolver**

Determines which provider to use for each channel:

| Channel | Provider resolution |
|---|---|
| `email` | Reads Resend API key from project integration settings |
| `sms` | Reads Africa's Talking or Hormuud credentials from project settings |
| `push` | Reads FCM server key from notification push config; resolves recipient's device tokens from `notification_devices` |
| `inapp` | No external provider; writes directly to `notification_logs` |

If a provider is not configured, the channel is recorded as `Skipped (channel_not_configured)` and delivery continues for other channels.

**Stage 8 — Queue**

Each channel that passed all filters is enqueued as an independent delivery item in `notification_queue`. Items are enqueued atomically. Delivery failures do not affect other channels.

**Stage 9 — Delivery**

The queue worker picks up each item and dispatches it to the resolved provider:

- **Email** — Calls Resend `POST /emails` with the rendered subject and body.
- **SMS** — Calls Africa's Talking or Hormuud send API.
- **Push** — Calls FCM `POST /messages:send` with the rendered title and body.
- **In-App** — Writes the rendered notification directly to `notification_logs` with `channel=inapp`.

Failed deliveries are retried up to 3 times with exponential backoff (30s, 5m, 30m). After 3 failures the item is marked `failed` and no further retries occur.

**Stage 10 — Log**

Each delivery attempt (success or failure) is written to `notification_logs`:

- `recipient_id`, `channel`, `provider`, `status`, `error`, `latency_ms`
- `rendered_subject`, `rendered_body` (snapshot of what was delivered)
- `event_id`, `event_key`, `template_id`, `template_slug`
- `trigger_id` (UUID grouping all channels from one trigger call)
- `context_keys` (top-level keys present in the trigger context)

**Stage 11 — Analytics**

On each delivery status change, the engine increments the corresponding analytics counter:

- `total_triggered`, `total_success`, `total_failed`, `total_skipped`
- Per-channel breakdowns
- Delivery latency histogram (used to compute Avg Delivery Time)
- Last trigger timestamp, last error message

**Stage 12 — Trigger Response**

The pipeline returns a `TriggerEventResponse` with one record per channel:

```json
{
  "success": true,
  "data": {
    "event_id": "ev_xxxxxxxx",
    "event_key": "order.confirmed",
    "recipient_id": "user_abc123",
    "channels_triggered": ["email", "push"],
    "channels_skipped": [
      { "channel": "sms", "reason": "user_preference_disabled" }
    ],
    "deliveries": [
      { "channel": "email", "template_slug": "order-confirmed-email", "log_id": "log_aaa", "status": "queued", "provider": "resend" },
      { "channel": "push",  "template_slug": "order-confirmed-push",  "log_id": "log_bbb", "status": "queued", "provider": "fcm"   }
    ],
    "is_dry_run": false,
    "execution_time_ms": 42
  }
}
```

> `status` in each delivery reflects the queue state at response time. Final delivery status (delivered / failed) is available via `GET /v1/notifications/logs?event_key=order.confirmed`.

---

### Event Object

`active` is an alias of `is_active` — both are always present and always equal; read whichever your integration prefers. `mapped_channels` is derived server-side from `templates[].channel` so you never need to map over `templates` yourself just to get the channel list.

```json
{
  "id": "ev_xxxxxxxxxxxxxxxx",
  "project_id": "proj_xxx",
  "event_key": "user.registered",
  "name": "User Registered",
  "description": "Fires when a new user completes registration. Delivers welcome email, push notification, and in-app message.",
  "category": "auth",
  "is_active": true,
  "active": true,
  "mapped_channels": ["email", "push", "inapp"],
  "templates": [
    {
      "channel": "email",
      "template_slug": "register-success-email",
      "template_id": "tmpl_aaaaaaaa",
      "template_name": "Registration Success Email",
      "is_template_active": true
    },
    {
      "channel": "push",
      "template_slug": "register-success-push",
      "template_id": "tmpl_bbbbbbbb",
      "template_name": "Registration Success Push",
      "is_template_active": true
    },
    {
      "channel": "inapp",
      "template_slug": "register-success-inapp",
      "template_id": "tmpl_cccccccc",
      "template_name": "Registration Success In-App",
      "is_template_active": true
    }
  ],
  "created_at": "2025-01-10T08:00:00Z",
  "updated_at": "2025-01-15T12:00:00Z"
}
```

**Why `template_slug` instead of `template_id`?**

Slugs are stable, human-readable identifiers you control. UUIDs (`template_id`) are internal identifiers that change when a template is recreated. Using slugs means:

- You can recreate a template (new UUID) without breaking any event mapping.
- You can version templates by slug (`register-success-email-v2`) and update the mapping without touching application code.
- Event configurations are readable as plain text, not lists of opaque UUIDs.

Both `template_slug` and the resolved `template_id` are returned in the event response so the engine can resolve templates efficiently at trigger time.

### Template Mapping Rules

Two supported workflows for creating an event:

- **Workflow A — create first, map later.** `POST /events` with no `templates` (or `"templates": []`). The event is created successfully with zero mappings. Attach channels afterward with `PUT`/`PATCH .../events/:id/templates`.
- **Workflow B — create fully mapped.** `POST /events` with `templates` populated, exactly as shown in the example above. Both workflows use the same endpoint and the same validation — `templates` is simply optional.

An event with zero mappings is a valid, storable state — it just cannot be triggered yet (see **Trigger error codes** below: `event_no_templates`, HTTP 422). Creation and update never require or reject an empty `templates` array; only `POST /trigger` enforces that at least one active mapping exists.

- Each channel (`email`, `push`, `sms`, `inapp`) may appear **at most once** per event.
- A template can be mapped by multiple events.
- A channel not mapped is never triggered, even if templates exist for it.
- Maximum **4 mappings** per event (one per channel).
- At trigger time, channels whose template is `inactive` or deleted are skipped automatically. Other channels still deliver.

---

### List Events

```http
GET /v1/notifications/events?is_active=true&category=auth&limit=50&offset=0
X-API-Key: <key>
```

**Query parameters**

| Param | Default | Description |
|---|---|---|
| `is_active` | — | Filter: `true` or `false` |
| `category` | — | Filter by category string |
| `limit` | `50` | Max 200 |
| `offset` | `0` | Pagination offset |

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "ev_xxxxxxxx",
        "event_key": "user.registered",
        "name": "User Registered",
        "description": "Fires when a new user completes registration.",
        "category": "auth",
        "is_active": true,
        "active": true,
        "mapped_channels": ["email", "push", "inapp"],
        "templates": [
          { "channel": "email", "template_slug": "register-success-email", "is_template_active": true },
          { "channel": "push",  "template_slug": "register-success-push",  "is_template_active": true },
          { "channel": "inapp", "template_slug": "register-success-inapp", "is_template_active": true }
        ],
        "created_at": "2025-01-10T08:00:00Z",
        "updated_at": "2025-01-15T12:00:00Z"
      }
    ],
    "total": 24,
    "limit": 50,
    "offset": 0
  }
}
```

The Events list backing the dashboard's Events table returns everything the table needs directly — `mapped_channels` for the channel column, `templates.length` for the templates count, `active` for status, `updated_at` for the last-modified column — with no client-side derivation required.

**Example**

```bash
curl https://api.superso.live/v1/notifications/events?limit=50&offset=0 \
  -H "X-API-Key: sk_live_xxx"
```

---

### Get Event

```http
GET /v1/notifications/events/:id
X-API-Key: <key>
```

Returns the full event record including all channel template mappings with resolved template metadata.

**Response**

```json
{
  "success": true,
  "data": {
    "id": "ev_xxxxxxxxxxxxxxxx",
    "project_id": "proj_xxx",
    "event_key": "order.confirmed",
    "name": "Order Confirmed",
    "description": "Fires when a customer completes a purchase.",
    "category": "transactional",
    "is_active": true,
    "active": true,
    "mapped_channels": ["email", "inapp"],
    "templates": [
      {
        "channel": "email",
        "template_slug": "order-confirmed-email",
        "template_id": "tmpl_aaaaaaaa",
        "template_name": "Order Confirmation Email",
        "template_subject": "Order {{order.id}} confirmed — {{app.name}}",
        "is_template_active": true
      },
      {
        "channel": "inapp",
        "template_slug": "order-confirmed-inapp",
        "template_id": "tmpl_bbbbbbbb",
        "template_name": "Order Confirmation In-App",
        "template_subject": "Order confirmed!",
        "is_template_active": true
      }
    ],
    "created_at": "2025-01-10T08:00:00Z",
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |

**Example**

```bash
curl https://api.superso.live/v1/notifications/events/ev_xxxxxxxx \
  -H "X-API-Key: sk_live_xxx"
```

---

### Create Event

```http
POST /v1/notifications/events
X-API-Key: <key>
Content-Type: application/json
```

**Request body**

| Field | Type | Required | Description |
|---|---|---|---|
| `event_key` | string | ✓ | Unique dot-notation key, e.g. `user.registered`. Immutable after creation |
| `name` | string | ✓ | Human-readable event name |
| `description` | string | | When this event fires and what it delivers |
| `category` | string | | Organizational category, e.g. `auth`, `transactional`, `marketing` |
| `is_active` | bool | | `true` to enable immediately (default `true`) |
| `templates` | array | | Channel template mappings. **Optional** — omit entirely, or send `[]`, to create the event first and map channels later (Workflow A). The event is stored either way; only `POST /trigger` requires at least one mapping to exist |
| `templates[].channel` | string | ✓ (per item) | `inapp` · `push` · `email` · `sms` |
| `templates[].template_slug` | string | ✓ (per item) | Slug of an existing template in this project with matching channel |

**Example — create without mappings (Workflow A)**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.registered",
    "name":      "User Registered",
    "category":  "auth"
  }'
```

Returns `201` with `"templates": []`, `"mapped_channels": []`. Map channels later with `PUT`/`PATCH .../events/:id/templates`.

**Example — multi-channel event, mapped at creation (Workflow B)**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "event_key":   "user.registered",
    "name":        "User Registered",
    "description": "Fires when a new user completes registration.",
    "category":    "auth",
    "is_active":   true,
    "templates": [
      { "channel": "email", "template_slug": "register-success-email" },
      { "channel": "push",  "template_slug": "register-success-push"  },
      { "channel": "inapp", "template_slug": "register-success-inapp" }
    ]
  }'
```

**Response**

```json
{
  "success": true,
  "message": "event created",
  "data": {
    "id": "ev_xxxxxxxxxxxxxxxx",
    "project_id": "proj_xxx",
    "event_key": "user.registered",
    "name": "User Registered",
    "description": "Fires when a new user completes registration.",
    "category": "auth",
    "is_active": true,
    "active": true,
    "mapped_channels": ["email", "push", "inapp"],
    "templates": [
      {
        "channel": "email",
        "template_slug": "register-success-email",
        "template_id": "tmpl_aaaaaaaa",
        "template_name": "Registration Success Email",
        "is_template_active": true
      },
      {
        "channel": "push",
        "template_slug": "register-success-push",
        "template_id": "tmpl_bbbbbbbb",
        "template_name": "Registration Success Push",
        "is_template_active": true
      },
      {
        "channel": "inapp",
        "template_slug": "register-success-inapp",
        "template_id": "tmpl_cccccccc",
        "template_name": "Registration Success In-App",
        "is_template_active": true
      }
    ],
    "created_at": "2025-01-15T10:00:00Z",
    "updated_at": "2025-01-15T10:00:00Z"
  }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_key_exists` | 422 | An event with this `event_key` already exists in the project |
| `invalid_event_key` | 422 | `event_key` format is invalid |
| `template_not_found` | 422 | A `template_slug` does not match any template in the project |
| `channel_mismatch` | 422 | A template exists but its channel does not match the mapping's `channel` |
| `duplicate_channel` | 422 | The same channel appears more than once in `templates` |

---

### Update Event

```http
PUT /v1/notifications/events/:id
PATCH /v1/notifications/events/:id
X-API-Key: <key>
Content-Type: application/json
```

`PUT` and `PATCH` are both accepted and route to the exact same handler — neither is deprecated. Use whichever fits your HTTP client conventions.

All fields are optional. Only provided fields are updated. To update template mappings, supply the complete `templates` array — it **replaces** the existing mappings entirely. To remove all mappings, supply `"templates": []` (this is allowed — see Workflow A above; the event simply becomes untriggerable, not invalid).

The `event_key` is **immutable** after creation. To change an event key, create a new event and delete the old one.

**Example — add an SMS mapping to an existing event**

```bash
curl -X PUT https://api.superso.live/v1/notifications/events/ev_xxxxxxxx \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "templates": [
      { "channel": "email", "template_slug": "register-success-email" },
      { "channel": "push",  "template_slug": "register-success-push"  },
      { "channel": "inapp", "template_slug": "register-success-inapp" },
      { "channel": "sms",   "template_slug": "register-success-sms"   }
    ]
  }'
```

**Example — disable event without deleting it**

```bash
curl -X PUT https://api.superso.live/v1/notifications/events/ev_xxxxxxxx \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{ "is_active": false }'
```

This still works, but for activate/deactivate specifically, prefer the dedicated **Update Event Status** endpoint below — it can't accidentally touch name, description, category, or template mappings.

Returns the updated event object in the same shape as Create Event.

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |
| `template_not_found` | 422 | A `template_slug` does not match any template in the project |
| `channel_mismatch` | 422 | Template channel does not match mapping channel |
| `duplicate_channel` | 422 | Same channel appears more than once in `templates` |

---

### Update Event Status

Activates or deactivates an event without touching any other field. The single most common admin action (pause/resume delivery) as its own endpoint, rather than requiring a full Update Event body.

```http
PATCH /v1/notifications/events/:id/status
X-API-Key: <key>
Content-Type: application/json
```

**Request body**

| Field | Type | Required | Description |
|---|---|---|---|
| `active` | bool | ✓ | `true` to activate, `false` to deactivate |

**Example**

```bash
curl -X PATCH https://api.superso.live/v1/notifications/events/ev_xxxxxxxx/status \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{ "active": false }'
```

**Response**

Returns the full updated event object, same shape as Get Event.

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |

---

### Delete Event

```http
DELETE /v1/notifications/events/:id
X-API-Key: <key>
```

Permanently deletes the event and all its template mappings. In-flight triggers already dispatched to the delivery queue are not recalled.

After deletion, any call to `POST /v1/notifications/trigger` with this `event_key` returns `event_not_found` (HTTP 404) and no notification is sent.

**Recommendation:** Before deleting, set `is_active: false` and wait for any in-flight queue to drain. Remove the `trigger(event_key)` call from your application code first. Then delete the event record.

**Response**

```json
{
  "success": true,
  "message": "event deleted"
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |

**Example**

```bash
curl -X DELETE https://api.superso.live/v1/notifications/events/ev_xxxxxxxx \
  -H "X-API-Key: sk_live_xxx"
```

---

### Get Event Templates

Returns all template mappings for a specific event, including resolved template metadata.

```http
GET /v1/notifications/events/:id/templates
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "channel": "email",
        "template_slug": "register-success-email",
        "template_name": "Registration Success Email",
        "is_template_active": true
      },
      {
        "channel": "push",
        "template_slug": "register-success-push",
        "template_name": "Registration Success Push",
        "is_template_active": true
      },
      {
        "channel": "inapp",
        "template_slug": "register-success-inapp",
        "template_name": "Registration Success In-App",
        "is_template_active": true
      }
    ],
    "total": 3
  }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |

**Example**

```bash
curl https://api.superso.live/v1/notifications/events/ev_xxxxxxxx/templates \
  -H "X-API-Key: sk_live_xxx"
```

---

### Update Event Templates

Replaces **all** template mappings for an event atomically. The existing mappings are deleted and the supplied mappings are inserted in a single transaction. This is how Workflow A attaches channels to an event that was created with none.

```http
PUT /v1/notifications/events/:id/templates
PATCH /v1/notifications/events/:id/templates
X-API-Key: <key>
Content-Type: application/json
```

`PUT` and `PATCH` both route to the same handler and fully replace the mapping set (there is no partial-merge PATCH semantics here — see "Why PUT and not PATCH?" below, which still applies to why this is a full-replace operation regardless of which verb you use).

**Request body**

| Field | Type | Required | Description |
|---|---|---|---|
| `templates` | array | ✓ | New complete set of channel → template mappings |
| `templates[].channel` | string | ✓ | `email` · `push` · `sms` · `inapp` |
| `templates[].template_slug` | string | ✓ | Slug of an existing template in the project |

To clear all mappings, supply `"templates": []`.

**Example — replace mappings, add SMS**

```bash
curl -X PUT https://api.superso.live/v1/notifications/events/ev_xxxxxxxx/templates \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "templates": [
      { "channel": "email", "template_slug": "register-success-email" },
      { "channel": "push",  "template_slug": "register-success-push"  },
      { "channel": "inapp", "template_slug": "register-success-inapp" },
      { "channel": "sms",   "template_slug": "register-success-sms"   }
    ]
  }'
```

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      { "channel": "email", "template_slug": "register-success-email", "template_name": "Registration Success Email",   "is_template_active": true },
      { "channel": "push",  "template_slug": "register-success-push",  "template_name": "Registration Success Push",    "is_template_active": true },
      { "channel": "inapp", "template_slug": "register-success-inapp", "template_name": "Registration Success In-App", "is_template_active": true },
      { "channel": "sms",   "template_slug": "register-success-sms",   "template_name": "Registration Success SMS",    "is_template_active": true }
    ],
    "total": 4
  }
}
```

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |
| `template_not_found` | 422 | A `template_slug` does not match any template in the project |
| `channel_mismatch` | 422 | Template's `channel` field does not match the mapping channel |
| `duplicate_channel` | 422 | Same channel appears more than once in `templates` |

> **Why does PATCH fully replace instead of merging?** Template mappings have set semantics — each channel appears at most once. Atomically replacing the full set is simpler and safer than merging partial updates; there is no risk of stale mappings remaining from a failed partial update. Both `PUT` and `PATCH` share this full-replace behavior on this endpoint — `PATCH` here is not a partial merge, despite that being the usual HTTP convention.

---

### Event Lifecycle

```
created ──► active ──► updated ──► active
                │
                ▼
             inactive ──► deleted
```

| State | Description |
|---|---|
| `active` | `is_active: true`. Triggers are processed and delivered |
| `inactive` | `is_active: false`. Trigger calls return `event_inactive` (HTTP 422). No notifications sent |
| `deleted` | Event record removed. Trigger calls return `event_not_found` (HTTP 404) |

**Key rules:**

- Events are `active` by default on creation.
- Setting `is_active: false` takes effect immediately on the next trigger call; in-flight queue items are not cancelled.
- Updating template mappings takes effect immediately on the next trigger call.
- Deleting a template that is mapped to an active event causes that channel to return `template_not_found` at trigger time. The event remains active; other mapped channels continue to deliver.

---

### Event Validation Rules

| Rule | Description |
|---|---|
| Unique event key | `event_key` must be unique within the project |
| Valid event key format | Lowercase letters, numbers, dots, underscores. Pattern: `[a-z][a-z0-9_.]*` |
| Template must exist | Each `template_slug` must resolve to an existing template in the project |
| Channel must match | A mapping's `channel` must match the template's `channel` field |
| No duplicate channels | Each channel may appear at most once per event |
| Maximum 4 mappings | One mapping per channel; 4 channels maximum |
| Name required | `name` is required at creation |
| Event key immutable | `event_key` cannot be changed after creation |
| Template mapping is optional | `templates` may be omitted or empty at creation/update (Workflow A) — see Template Mapping Rules above. Only `POST /trigger` requires at least one mapping to exist |

**Trigger-time conditions** (cause skipped delivery, or a full trigger failure, not validation errors on the event itself):

| Condition | Behavior |
|---|---|
| Event `is_active = false` | Trigger returns `event_inactive` (HTTP 422) |
| Event has zero template mappings | Trigger returns `event_no_templates` (HTTP 422) — nothing is enqueued, no history or inbox record is created |
| Template `is_active = false` | Channel skipped; other channels still deliver |
| Template deleted | Channel skipped with `template_not_found` warning |
| Provider not configured | Channel skipped with `channel_not_configured` warning |
| User opted out of channel | Channel skipped with `user_preference_disabled` reason |
| No registered device (push) | Push skipped with `no_device_token` reason |

---

### Test Event

Send a test trigger for an event to a controlled recipient. The engine renders all mapped templates using your supplied context and optionally delivers the notifications.

```http
POST /v1/notifications/events/:id/test
X-API-Key: <key>
Content-Type: application/json
```

**Request body**

| Field | Type | Required | Description |
|---|---|---|---|
| `recipient_id` | string | ✓ | Test recipient user ID. The engine resolves their email / phone from auth_users — ensure this user has the relevant contact fields populated. |
| `context` | object | ✓ | Sample context — same structure as production trigger |
| `channels` | string[] | | Limit test to specific channels. Default: all mapped channels |
| `dry_run` | bool | | If `true`, renders but does not deliver. Default: `false` |

**Example**

```bash
curl -X POST https://api.superso.live/v1/notifications/events/ev_xxxxxxxx/test \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "recipient_id": "test-user",
    "dry_run": false,
    "context": {
      "user":  { "full_name": "Test User" },
      "order": { "id": "TEST-001", "total": "$149.00", "date": "January 15, 2025", "items_count": "3" },
      "app":   { "name": "My Shop" },
      "urls":  { "order": "https://myshop.com/orders/TEST-001" }
    }
  }'
```

**Response**

```json
{
  "success": true,
  "message": "test delivered",
  "data": {
    "event_id": "ev_xxxxxxxx",
    "event_key": "order.confirmed",
    "dry_run": false,
    "deliveries": [
      {
        "channel": "email",
        "template_slug": "order-confirmed-email",
        "rendered_subject": "Order TEST-001 confirmed — My Shop",
        "rendered_body": "Hi Test User,\n\nThank you for your order!...",
        "status": "sent",
        "provider": "resend",
        "log_id": "log_xxx"
      },
      {
        "channel": "inapp",
        "template_slug": "order-confirmed-inapp",
        "rendered_subject": "Order confirmed!",
        "rendered_body": "Your order TEST-001 has been placed.",
        "status": "sent",
        "provider": "inapp",
        "log_id": "log_yyy"
      }
    ],
    "warnings": []
  }
}
```

When `dry_run: true`, each channel reports `"status": "dry_run"` — no notification is delivered and no log entry is created.

---

### Event History

Returns the event plus every delivery attempt recorded against it — one entry per channel per trigger call. Entries are `notification_queue` rows: the exact same records `POST /trigger` → `Send()` → `EnqueueItem` write, and the exact same records the Queue and Inbox views read from. History can never show something different from what actually happened, because there is nothing separate to drift out of sync.

This endpoint did not exist in earlier releases (the dashboard's Events page had no way to show per-event trigger history); it is new in v0.3.1.

```http
GET /v1/notifications/events/:id/history?limit=50&offset=0
X-API-Key: <key>
```

**Query parameters**

| Param | Default | Description |
|---|---|---|
| `limit` | `50` | Max 200 |
| `offset` | `0` | Pagination offset |

**Response**

```json
{
  "success": true,
  "data": {
    "event": {
      "id": "ev_xxxxxxxxxxxxxxxx",
      "event_key": "order.confirmed",
      "name": "Order Confirmed",
      "category": "transactional",
      "is_active": true,
      "active": true,
      "mapped_channels": ["email", "inapp"],
      "templates": ["... same shape as Get Event ..."]
    },
    "items": [
      {
        "id": "q_xxxxxxxx",
        "project_id": "proj_xxx",
        "log_id": "log_xxx",
        "channel": "email",
        "provider": "resend",
        "recipient_id": "user_abc123",
        "recipient_ref": "ahmed@example.com",
        "subject": "Order #1042 confirmed",
        "template_id": "tmpl_aaaaaaaa",
        "template_name": "Order Confirmation Email",
        "template_slug": "order-confirmed-email",
        "event_id": "ev_xxxxxxxxxxxxxxxx",
        "event_key": "order.confirmed",
        "status": "completed",
        "attempts": 1,
        "created_at": "2025-01-15T10:30:00Z",
        "started_at": "2025-01-15T10:30:00.010Z",
        "completed_at": "2025-01-15T10:30:00.152Z"
      },
      {
        "id": "q_yyyyyyyy",
        "project_id": "proj_xxx",
        "log_id": "log_yyy",
        "channel": "inapp",
        "provider": "inapp",
        "recipient_id": "user_abc123",
        "recipient_ref": "user_abc123",
        "subject": "Order confirmed!",
        "template_id": "tmpl_bbbbbbbb",
        "template_name": "Order Confirmation In-App",
        "template_slug": "order-confirmed-inapp",
        "event_id": "ev_xxxxxxxxxxxxxxxx",
        "event_key": "order.confirmed",
        "status": "completed",
        "attempts": 1,
        "created_at": "2025-01-15T10:30:00Z",
        "started_at": "2025-01-15T10:30:00.011Z",
        "completed_at": "2025-01-15T10:30:00.019Z"
      }
    ],
    "total": 2,
    "limit": 50,
    "offset": 0
  }
}
```

**Item statuses** — same lifecycle as the Queue (see "Queue" section elsewhere in this document): `pending`, `processing`, `completed`, `failed`, `cancelled`.

**Errors**

| Code | HTTP | Description |
|---|---|---|
| `event_not_found` | 404 | No event with this ID in the project |

**Example**

```bash
curl https://api.superso.live/v1/notifications/events/ev_xxxxxxxx/history?limit=20 \
  -H "X-API-Key: sk_live_xxx"
```

---

### Event Analytics

Aggregated delivery metrics for an event over a time window.

```http
GET /v1/notifications/events/:id/analytics?days=30
X-API-Key: <key>
```

**Query parameters**

| Param | Default | Description |
|---|---|---|
| `days` | `30` | Lookback window in days (max 365) |

**Response**

```json
{
  "success": true,
  "data": {
    "event_id": "ev_xxxxxxxx",
    "event_key": "order.confirmed",
    "period_days": 30,
    "totals": {
      "triggered": 1240,
      "delivered": 1198,
      "failed": 28,
      "skipped": 14,
      "success_rate": 0.9661,
      "avg_delivery_time_ms": 134
    },
    "by_channel": {
      "email": {
        "triggered": 1240,
        "delivered": 1220,
        "failed": 18,
        "skipped": 2,
        "success_rate": 0.9839,
        "avg_delivery_time_ms": 201
      },
      "inapp": {
        "triggered": 1240,
        "delivered": 1240,
        "failed": 0,
        "skipped": 0,
        "success_rate": 1.0,
        "avg_delivery_time_ms": 7
      }
    },
    "last_trigger_at": "2025-01-15T10:30:00Z",
    "last_failure_at": "2025-01-14T08:22:00Z",
    "daily": [
      { "date": "2025-01-15", "triggered": 42, "delivered": 41, "failed": 1 },
      { "date": "2025-01-14", "triggered": 38, "delivered": 35, "failed": 3 }
    ]
  }
}
```

---

### Event Logs

Detailed error and diagnostic log for an event. Useful for debugging failed deliveries, render errors, and skipped channels.

```http
GET /v1/notifications/events/:id/logs?level=error&limit=50&offset=0
X-API-Key: <key>
```

**Query parameters**

| Param | Default | Description |
|---|---|---|
| `level` | all | Filter: `error` · `warning` · `info` |
| `channel` | all | Filter by channel |
| `from` | 7 days ago | ISO 8601 start date |
| `to` | now | ISO 8601 end date |
| `limit` | `50` | Max 200 |
| `offset` | `0` | Pagination offset |

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "evlog_xxx",
        "trigger_id": "trg_xxxxxxxx",
        "level": "error",
        "channel": "email",
        "code": "provider_error",
        "message": "Resend: domain not verified for sender address",
        "template_slug": "order-confirmed-email",
        "recipient_id": "user_abc123",
        "occurred_at": "2025-01-14T08:22:00Z"
      },
      {
        "id": "evlog_yyy",
        "trigger_id": "trg_yyyyyyyy",
        "level": "warning",
        "channel": "push",
        "code": "no_device_token",
        "message": "No registered device token for recipient. Push notification skipped.",
        "template_slug": "order-confirmed-push",
        "recipient_id": "user_def456",
        "occurred_at": "2025-01-15T09:15:00Z"
      }
    ],
    "total": 31,
    "limit": 50,
    "offset": 0
  }
}
```

**Log codes**

| Code | Level | Description |
|---|---|---|
| `template_not_found` | error | Mapped template slug does not exist |
| `template_inactive` | warning | Mapped template is inactive; channel skipped |
| `provider_error` | error | Delivery provider returned an error |
| `render_error` | error | Placeholder resolution failed (required key missing, no default) |
| `channel_not_configured` | error | Channel has no active provider |
| `no_device_token` | warning | Push skipped — no device registered for user |
| `user_preference_disabled` | warning | Channel skipped — user opted out |
| `missing_context_key` | warning | Required variable absent from context; default value used |
| `validation_failure` | error | Request payload failed schema validation |

---

## Event Reference — Common Event Keys

| Event key | Typical channels | Use case |
|---|---|---|
| `user.registered` | email · push · inapp | New user registration |
| `user.email_verified` | email · inapp | Email address confirmed |
| `user.password_reset_requested` | email | Password reset link sent |
| `user.password_changed` | email · push | Password successfully changed |
| `user.otp_requested` | sms · email | One-time password sent |
| `user.welcome` | push · inapp | Post-signup onboarding |
| `order.confirmed` | email · inapp | Purchase placed |
| `order.shipped` | email · push · sms | Order dispatched |
| `order.out_for_delivery` | push · sms | Out for delivery |
| `order.delivered` | push · inapp | Order received |
| `order.cancelled` | email · push | Order cancelled |
| `payment.succeeded` | email · push | Payment processed |
| `payment.failed` | email · push | Payment declined |
| `payment.refunded` | email | Refund issued |
| `invoice.ready` | email | Invoice issued |
| `booking.confirmed` | email · sms | Booking placed |
| `booking.reminder` | push · sms | Pre-appointment reminder |
| `booking.cancelled` | email · sms | Booking cancelled |
| `booking.rescheduled` | email · sms | Booking time changed |
| `subscription.started` | email | New subscription activated |
| `subscription.renewed` | email | Subscription auto-renewed |
| `subscription.expiring` | email · push | Subscription expires soon |
| `subscription.cancelled` | email | Subscription cancelled |
| `weekly.digest` | email | Weekly activity summary |
| `promo.campaign` | push · email | Marketing campaign |

---

## End-to-End Workflow Examples

Each example shows the complete workflow: create templates → create event → trigger from application.

---

### 1. User Registration

**Step 1 — Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Registration Success Email", "slug": "register-success-email",
    "channel": "email", "is_active": true,
    "subject": "Welcome to {{app.name}}, {{user.full_name}}!",
    "body": "Hi {{user.full_name}},\n\nYour account is ready.\n\nVerify your email:\n{{urls.verify}}\n\nWelcome!\n{{app.name}} Team"
  }'

# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Registration Success Push", "slug": "register-success-push",
    "channel": "push", "is_active": true,
    "subject": "Welcome to {{app.name}}!",
    "body": "Your account is ready. Verify your email to get started."
  }'

# In-App
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Registration Success In-App", "slug": "register-success-inapp",
    "channel": "inapp", "is_active": true,
    "subject": "Welcome to {{app.name}}!",
    "body": "Your account has been created. Please verify your email."
  }'
```

**Step 2 — Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.registered", "name": "User Registered",
    "description": "Fires when a new user completes registration.", "category": "auth",
    "templates": [
      { "channel": "email", "template_slug": "register-success-email" },
      { "channel": "push",  "template_slug": "register-success-push"  },
      { "channel": "inapp", "template_slug": "register-success-inapp" }
    ]
  }'
```

**Step 3 — Trigger from application**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.registered",
    "recipient_id": "user_abc123",
    "context": {
      "user": { "full_name": "Ahmed Hassan", "email": "ahmed@example.com" },
      "app":  { "name": "School App" },
      "urls": { "verify": "https://school.app/verify?token=abc123xyz" }
    }
  }'
```

**Rendered email subject:** `Welcome to School App, Ahmed Hassan!`

---

### 2. Password Reset

**Create template**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Password Reset Email", "slug": "password-reset-email",
    "channel": "email", "is_active": true,
    "subject": "Reset your {{app.name}} password",
    "body": "Hi {{user.full_name}},\n\nWe received a request to reset your password.\n\nReset link:\n{{urls.reset}}\n\nThis link expires in {{meta.expires_in}}.\n\nIf you did not request this, ignore this email.\n\n{{app.name}} Security"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.password_reset_requested", "name": "Password Reset Requested",
    "category": "auth",
    "templates": [{ "channel": "email", "template_slug": "password-reset-email" }]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.password_reset_requested",
    "recipient_id": "user_abc123",
    "context": {
      "user": { "full_name": "Ahmed Hassan" },
      "app":  { "name": "School App" },
      "urls": { "reset": "https://school.app/reset?token=xyz789abc" },
      "meta": { "expires_in": "1 hour" }
    }
  }'
```

---

### 3. OTP Verification

**Create templates**

```bash
# SMS (keep under 160 chars)
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "OTP Verification SMS", "slug": "otp-verification-sms",
    "channel": "sms", "is_active": true,
    "body": "{{app.name}}: Your verification code is {{otp.code}}. Expires in {{otp.expires_in}}. Do not share this code."
  }'

# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "OTP Verification Email", "slug": "otp-verification-email",
    "channel": "email", "is_active": true,
    "subject": "Your {{app.name}} verification code",
    "body": "Your verification code is:\n\n{{otp.code}}\n\nThis code expires in {{otp.expires_in}}.\n\nDo not share this code.\n\n{{app.name}} Security"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.otp_requested", "name": "OTP Requested", "category": "auth",
    "templates": [
      { "channel": "sms",   "template_slug": "otp-verification-sms"   },
      { "channel": "email", "template_slug": "otp-verification-email" }
    ]
  }'
```

**Trigger (SMS channel only, using `channels` to restrict)**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.otp_requested",
    "recipient_id": "user_abc123",
    "channels": ["sms"],
    "context": {
      "otp": { "code": "847291", "expires_in": "10 minutes" },
      "app": { "name": "School App" }
    }
  }'
```

**Rendered SMS:** `School App: Your verification code is 847291. Expires in 10 minutes. Do not share this code.`

---

### 4. Order Confirmation

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Order Confirmation Email", "slug": "order-confirmed-email",
    "channel": "email", "is_active": true,
    "subject": "Order {{order.id}} confirmed — {{app.name}}",
    "body": "Hi {{user.full_name}},\n\nThank you for your order!\n\nOrder:  {{order.id}}\nDate:   {{order.date}}\nItems:  {{order.items_count}} item(s)\nTotal:  {{order.total}}\n\nView your order:\n{{urls.order}}\n\n{{app.name}} Team"
  }'

# In-App
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Order Confirmation In-App", "slug": "order-confirmed-inapp",
    "channel": "inapp", "is_active": true,
    "subject": "Order {{order.id}} confirmed!",
    "body": "Your order for {{order.total}} has been placed. We will notify you when it ships."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.confirmed", "name": "Order Confirmed", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "order-confirmed-email" },
      { "channel": "inapp", "template_slug": "order-confirmed-inapp" }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.confirmed",
    "recipient_id": "user_abc123",
    "context": {
      "user":  { "full_name": "Ahmed Hassan" },
      "order": { "id": "ORD-2025-1042", "date": "January 15, 2025", "items_count": "3", "total": "$149.00" },
      "app":   { "name": "My Shop" },
      "urls":  { "order": "https://myshop.com/orders/ORD-2025-1042" }
    }
  }'
```

---

### 5. Payment Success

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Payment Success Email", "slug": "payment-success-email",
    "channel": "email", "is_active": true,
    "subject": "Payment of {{payment.amount}} received — {{app.name}}",
    "body": "Hi {{user.full_name}},\n\nYour payment was received.\n\nReference: {{payment.reference}}\nAmount:    {{payment.amount}}\nMethod:    {{payment.method}}\nDate:      {{payment.date}}\n\nView receipt:\n{{urls.receipt}}\n\nThank you!\n{{app.name}} Team"
  }'

# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Payment Success Push", "slug": "payment-success-push",
    "channel": "push", "is_active": true,
    "subject": "Payment received!",
    "body": "{{payment.amount}} payment confirmed. Ref: {{payment.reference}}"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "payment.succeeded", "name": "Payment Succeeded", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "payment-success-email" },
      { "channel": "push",  "template_slug": "payment-success-push"  }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "payment.succeeded",
    "recipient_id": "user_abc123",
    "context": {
      "user":    { "full_name": "Ahmed Hassan" },
      "payment": { "amount": "$149.00", "reference": "PAY-20250115-XYZ", "method": "Visa ending in 4242", "date": "January 15, 2025" },
      "app":     { "name": "My Shop" },
      "urls":    { "receipt": "https://myshop.com/receipts/PAY-20250115-XYZ" }
    }
  }'
```

---

### 6. Booking Confirmation

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Booking Confirmation Email", "slug": "booking-confirmed-email",
    "channel": "email", "is_active": true,
    "subject": "Booking {{booking.id}} confirmed — {{app.name}}",
    "body": "Hi {{user.full_name}},\n\nYour booking is confirmed!\n\nService:   {{booking.service}}\nDate:      {{booking.date}}\nTime:      {{booking.time}}\nLocation:  {{booking.location}}\nReference: {{booking.id}}\n\nManage booking:\n{{urls.booking}}\n\nCancel:\n{{urls.cancel}}\n\n{{app.name}} Team"
  }'

# SMS
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Booking Confirmation SMS", "slug": "booking-confirmed-sms",
    "channel": "sms", "is_active": true,
    "body": "{{app.name}}: Booking {{booking.id}} confirmed. {{booking.service}} on {{booking.date}} at {{booking.time}}, {{booking.location}}."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "booking.confirmed", "name": "Booking Confirmed", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "booking-confirmed-email" },
      { "channel": "sms",   "template_slug": "booking-confirmed-sms"   }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "booking.confirmed",
    "recipient_id": "user_abc123",
    "context": {
      "user":    { "full_name": "Ahmed Hassan" },
      "booking": { "id": "BK-20250115-001", "service": "Haircut & Styling", "date": "January 20, 2025", "time": "2:00 PM", "location": "Downtown Branch" },
      "app":     { "name": "Salon App" },
      "urls":    { "booking": "https://salon.app/bookings/BK-20250115-001", "cancel": "https://salon.app/bookings/BK-20250115-001/cancel" }
    }
  }'
```

---

### 7. Appointment Reminder

**Create templates**

```bash
# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Appointment Reminder Push", "slug": "appointment-reminder-push",
    "channel": "push", "is_active": true,
    "subject": "Reminder: {{appointment.service}} in {{appointment.time_until}}",
    "body": "{{user.first_name}}, your {{appointment.service}} is at {{appointment.time}} on {{appointment.date}} at {{appointment.location}}."
  }'

# SMS
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Appointment Reminder SMS", "slug": "appointment-reminder-sms",
    "channel": "sms", "is_active": true,
    "body": "{{app.name}} reminder: {{appointment.service}} in {{appointment.time_until}} at {{appointment.location}}. Reply CANCEL to cancel."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "booking.reminder", "name": "Appointment Reminder", "category": "transactional",
    "templates": [
      { "channel": "push", "template_slug": "appointment-reminder-push" },
      { "channel": "sms",  "template_slug": "appointment-reminder-sms"  }
    ]
  }'
```

**Trigger (called by your scheduler N hours before the appointment)**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "booking.reminder",
    "recipient_id": "user_abc123",
    "context": {
      "user":        { "first_name": "Ahmed" },
      "appointment": { "service": "Dental Checkup", "date": "January 20, 2025", "time": "10:00 AM", "time_until": "2 hours", "location": "Smile Clinic, Floor 3" },
      "app":         { "name": "Clinic App" }
    }
  }'
```

---

### 8. Weekly Digest

**Create template**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Weekly Digest Email", "slug": "weekly-digest-email",
    "channel": "email", "is_active": true,
    "subject": "Your {{app.name}} weekly summary — {{digest.week}}",
    "body": "Hi {{user.full_name}},\n\nHere is your activity for the week of {{digest.week}}:\n\nNew items:  {{digest.new_items}}\nCompleted:  {{digest.completed}}\nPending:    {{digest.pending}}\n\nView full report:\n{{urls.report}}\n\nHave a great week!\n{{app.name}} Team"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "weekly.digest", "name": "Weekly Digest",
    "description": "Fires every Friday at 9 AM per user.",
    "category": "digest",
    "templates": [
      { "channel": "email", "template_slug": "weekly-digest-email" }
    ]
  }'
```

**Trigger (called per-user by your scheduler)**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "weekly.digest",
    "recipient_id": "user_abc123",
    "context": {
      "user":   { "full_name": "Ahmed Hassan" },
      "digest": { "week": "Jan 13 – Jan 19, 2025", "new_items": "12", "completed": "8", "pending": "4" },
      "app":    { "name": "Task Manager" },
      "urls":   { "report": "https://taskmanager.app/reports/week/2025-03" }
    }
  }'
```

---

### 9. Email Verified

**Create template**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Email Verified", "slug": "email-verified-email",
    "channel": "email", "is_active": true,
    "subject": "Email verified — welcome to {{app.name}}!",
    "body": "Hi {{user.full_name}},\n\nYour email address {{user.email}} has been verified.\n\nYou now have full access to {{app.name}}.\n\nGet started:\n{{urls.dashboard}}\n\n{{app.name}} Team"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.email_verified", "name": "Email Verified",
    "description": "Fires immediately after a user clicks their email verification link.",
    "category": "auth",
    "templates": [{ "channel": "email", "template_slug": "email-verified-email" }]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "user.email_verified",
    "recipient_id": "user_abc123",
    "context": {
      "user": { "full_name": "Ahmed Hassan", "email": "ahmed@example.com" },
      "app":  { "name": "School App" },
      "urls": { "dashboard": "https://school.app/dashboard" }
    }
  }'
```

---

### 10. Order Shipped

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Order Shipped Email", "slug": "order-shipped-email",
    "channel": "email", "is_active": true,
    "subject": "Your order {{order.id}} has shipped — {{app.name}}",
    "body": "Hi {{user.full_name}},\n\nGreat news! Your order is on its way.\n\nOrder:    {{order.id}}\nCarrier:  {{shipment.carrier}}\nTracking: {{shipment.tracking_number}}\nETA:      {{shipment.eta}}\n\nTrack your shipment:\n{{urls.track}}\n\n{{app.name}} Team"
  }'

# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Order Shipped Push", "slug": "order-shipped-push",
    "channel": "push", "is_active": true,
    "subject": "Your order has shipped!",
    "body": "Order {{order.id}} is on its way. ETA: {{shipment.eta}}. Tap to track."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.shipped", "name": "Order Shipped", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "order-shipped-email" },
      { "channel": "push",  "template_slug": "order-shipped-push"  }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.shipped",
    "recipient_id": "user_abc123",
    "context": {
      "user":     { "full_name": "Ahmed Hassan" },
      "order":    { "id": "ORD-2025-1042" },
      "shipment": { "carrier": "FedEx", "tracking_number": "7489234857", "eta": "January 18, 2025" },
      "app":      { "name": "My Shop" },
      "urls":     { "track": "https://fedex.com/track?n=7489234857" }
    }
  }'
```

---

### 11. Payment Failed

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Payment Failed Email", "slug": "payment-failed-email",
    "channel": "email", "is_active": true,
    "subject": "Payment failed — action required",
    "body": "Hi {{user.full_name}},\n\nWe were unable to process your payment.\n\nAmount:  {{payment.amount}}\nMethod:  {{payment.method}}\nReason:  {{payment.failure_reason}}\nDate:    {{payment.date}}\n\nPlease update your payment method:\n{{urls.payment}}\n\nIf you need help, contact us at {{app.support_email}}.\n\n{{app.name}} Team"
  }'

# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Payment Failed Push", "slug": "payment-failed-push",
    "channel": "push", "is_active": true,
    "subject": "Payment failed — action needed",
    "body": "Your {{payment.amount}} payment could not be processed. Tap to update your payment method."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "payment.failed", "name": "Payment Failed", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "payment-failed-email" },
      { "channel": "push",  "template_slug": "payment-failed-push"  }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "payment.failed",
    "recipient_id": "user_abc123",
    "context": {
      "user":    { "full_name": "Ahmed Hassan" },
      "payment": { "amount": "$149.00", "method": "Visa ending in 4242", "failure_reason": "Insufficient funds", "date": "January 15, 2025" },
      "app":     { "name": "My Shop", "support_email": "support@myshop.com" },
      "urls":    { "payment": "https://myshop.com/account/payment-methods" }
    }
  }'
```

---

### 12. Invoice Ready

**Create template**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Invoice Ready Email", "slug": "invoice-ready-email",
    "channel": "email", "is_active": true,
    "subject": "Invoice #{{invoice.number}} ready — {{app.name}}",
    "body": "Hi {{user.full_name}},\n\nYour invoice is ready.\n\nInvoice #: {{invoice.number}}\nDate:      {{invoice.date}}\nDue:       {{invoice.due_date}}\nAmount:    {{invoice.amount}}\nItems:     {{invoice.items_count}} item(s)\n\nView & download:\n{{urls.invoice}}\n\nThank you for your business.\n{{app.name}} Finance"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "invoice.ready", "name": "Invoice Ready",
    "description": "Fires when a new invoice is generated for a customer.",
    "category": "transactional",
    "templates": [{ "channel": "email", "template_slug": "invoice-ready-email" }]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "invoice.ready",
    "recipient_id": "user_abc123",
    "context": {
      "user":    { "full_name": "Ahmed Hassan" },
      "invoice": { "number": "INV-2025-0042", "date": "January 15, 2025", "due_date": "February 15, 2025", "amount": "$1,200.00", "items_count": "5" },
      "app":     { "name": "Billing App" },
      "urls":    { "invoice": "https://billing.app/invoices/INV-2025-0042" }
    }
  }'
```

---

### 13. Subscription Renewed

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Subscription Renewed Email", "slug": "subscription-renewed-email",
    "channel": "email", "is_active": true,
    "subject": "Your {{app.name}} subscription has renewed",
    "body": "Hi {{user.full_name}},\n\nYour {{subscription.plan}} subscription has been renewed.\n\nPlan:       {{subscription.plan}}\nAmount:     {{subscription.amount}}\nRenewal:    {{subscription.renewed_at}}\nNext cycle: {{subscription.next_renewal}}\n\nManage your subscription:\n{{urls.settings}}\n\n{{app.name}} Team"
  }'

# In-App
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Subscription Renewed In-App", "slug": "subscription-renewed-inapp",
    "channel": "inapp", "is_active": true,
    "subject": "Subscription renewed",
    "body": "Your {{subscription.plan}} plan has renewed. Next billing: {{subscription.next_renewal}}."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "subscription.renewed", "name": "Subscription Renewed", "category": "transactional",
    "templates": [
      { "channel": "email", "template_slug": "subscription-renewed-email" },
      { "channel": "inapp", "template_slug": "subscription-renewed-inapp" }
    ]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "subscription.renewed",
    "recipient_id": "user_abc123",
    "context": {
      "user":         { "full_name": "Ahmed Hassan" },
      "subscription": { "plan": "Pro", "amount": "$29.00/month", "renewed_at": "January 15, 2025", "next_renewal": "February 15, 2025" },
      "app":          { "name": "SaaS App" },
      "urls":         { "settings": "https://saasapp.com/settings/billing" }
    }
  }'
```

---

### 14. Subscription Cancelled

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Subscription Cancelled Email", "slug": "subscription-cancelled-email",
    "channel": "email", "is_active": true,
    "subject": "Your {{app.name}} subscription has been cancelled",
    "body": "Hi {{user.full_name}},\n\nWe have cancelled your {{subscription.plan}} subscription as requested.\n\nYour access continues until {{subscription.ends_at}}.\n\nIf you change your mind, you can reactivate anytime:\n{{urls.activate}}\n\nWe are sorry to see you go. If there is anything we could have done better, please let us know:\n{{urls.support}}\n\n{{app.name}} Team"
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "subscription.cancelled", "name": "Subscription Cancelled", "category": "transactional",
    "templates": [{ "channel": "email", "template_slug": "subscription-cancelled-email" }]
  }'
```

**Trigger**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "subscription.cancelled",
    "recipient_id": "user_abc123",
    "context": {
      "user":         { "full_name": "Ahmed Hassan" },
      "subscription": { "plan": "Pro", "ends_at": "February 15, 2025" },
      "app":          { "name": "SaaS App" },
      "urls":         { "activate": "https://saasapp.com/pricing", "support": "https://saasapp.com/support" }
    }
  }'
```

---

### 15. Marketing Campaign

**Create templates**

```bash
# Email
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Marketing Campaign Email", "slug": "promo-campaign-email",
    "channel": "email", "is_active": true,
    "subject": "{{campaign.headline}} — {{app.name}}",
    "body": "Hi {{user.first_name}},\n\n{{campaign.body}}\n\n{{campaign.cta_label}}:\n{{urls.action}}\n\nThis offer expires {{campaign.expires_at}}.\n\nUnsubscribe:\n{{urls.unsubscribe}}\n\n{{app.name}} Team"
  }'

# Push
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Marketing Campaign Push", "slug": "promo-campaign-push",
    "channel": "push", "is_active": true,
    "subject": "{{campaign.headline}}",
    "body": "{{campaign.push_body}} — expires {{campaign.expires_at}}. Tap to learn more."
  }'
```

**Create event**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "promo.campaign", "name": "Marketing Campaign",
    "description": "Fires when a marketing campaign is dispatched to a user segment.",
    "category": "marketing",
    "templates": [
      { "channel": "email", "template_slug": "promo-campaign-email" },
      { "channel": "push",  "template_slug": "promo-campaign-push"  }
    ]
  }'
```

**Trigger (called per-user by your campaign dispatcher)**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "promo.campaign",
    "recipient_id": "user_abc123",
    "context": {
      "user":     { "first_name": "Ahmed" },
      "campaign": {
        "headline":   "50% off all Pro plans this week",
        "body":       "Upgrade to Pro and unlock unlimited events, advanced analytics, and priority support.",
        "push_body":  "Upgrade to Pro — 50% off until Sunday",
        "cta_label":  "Claim your discount",
        "expires_at": "Sunday, January 19 at midnight"
      },
      "app":  { "name": "SaaS App" },
      "urls": {
        "action":      "https://saasapp.com/pricing?promo=HALF50",
        "unsubscribe": "https://saasapp.com/unsubscribe?token=abc123"
      }
    }
  }'
```

---

## Dashboard — Events Page

The Dashboard Events page and the public Events REST API share the **exact same data model**. An event created from the Dashboard is immediately triggerable via the API. An event created via the API appears immediately in the Dashboard.

### Create Event (Dashboard)

When creating an event from the Dashboard, the developer:

1. Enters the **Event Key** (`user.registered`) — immutable after creation.
2. Enters a **Name** and optional **Description** and **Category**.
3. Selects templates from **per-channel dropdowns**:

| Channel | Dropdown |
|---|---|
| Email | ▼ Select email template |
| Push | ▼ Select push template |
| SMS | ▼ Select SMS template |
| In-App | ▼ Select in-app template |

Each dropdown shows only templates that exist in the project for that channel, listed by name with the slug shown as a secondary label. Template IDs are never shown.

4. Sets the **Status** toggle (active / inactive).

### Template Not Found (Dashboard)

If a mapped template is later deleted, the Dashboard displays a warning:

```
⚠ Warning: The push template "register-success-push" mapped to this event no longer exists.
  Create a new template or update this mapping to restore push delivery.
```

### Edit Event (Dashboard)

All fields are pre-populated. Channel dropdowns show the currently selected template. Each mapping is independently editable.

---

## Dashboard — Event Statistics

Every event in the Dashboard displays a statistics panel showing delivery performance over the selected date range (default: last 30 days).

### Statistics Cards

| Card | Value | Description |
|---|---|---|
| **Triggered** | integer | Total number of times this event has been triggered |
| **Success** | integer | Total deliveries that reached the provider without error |
| **Failed** | integer | Total deliveries that exhausted all retries with a provider error |
| **Skipped** | integer | Total channel deliveries skipped (preference off, template inactive, no device token, provider not configured) |
| **Last Trigger** | timestamp | ISO 8601 timestamp of the most recent trigger call |
| **Last Error** | string | Provider error message from the most recent failed delivery |
| **Avg Delivery Time** | ms | Average latency from trigger call to provider acceptance, across all successful deliveries |
| **Success Rate** | % | `total_success / (total_success + total_failed) × 100`, formatted as a percentage |

Statistics are read from the event analytics record maintained at each delivery. The event GET endpoint (`GET /events/:id`) includes a `stats` sub-object so no separate analytics query is needed.

**Example stats shape:**

```json
{
  "id": "ev_xxxxxxxx",
  "event_key": "user.registered",
  "stats": {
    "triggered": 4820,
    "success": 4601,
    "failed": 219,
    "skipped": 88,
    "last_trigger_at": "2025-01-15T10:31:02Z",
    "last_error": "Resend: domain not verified",
    "avg_delivery_time_ms": 234,
    "success_rate": 0.9546
  }
}
```

---

## Dashboard — Event Detail Page

The Event Detail page is the central workspace for managing a single event. It is organized into 8 tabs.

### Tab 1 — Overview

Displays event metadata and the Statistics Cards panel.

Fields shown: Event Key (read-only after creation), Name, Description, Category, Status (active / inactive toggle), Created At, Last Updated, and a summary row showing which channels have template mappings.

### Tab 2 — Template Mapping

Shows the per-channel mapping table and lets developers update mappings without touching code.

| Channel | Template | Template Status | Action |
|---|---|---|---|
| Email | register-success-email | Active | Change |
| Push | register-success-push | Active | Change |
| In-App | register-success-inapp | Active | Change |
| SMS | — | — | Add |

Each **Change** / **Add** button opens a dropdown of templates available in the project for that channel. Templates are loaded from `GET /v1/notifications/templates?channel={channel}` and grouped by active status. The selection is saved immediately via `PUT /events/:id/templates`.

If a mapped template has been deleted, the row shows a warning badge. Clicking the badge opens the template picker to select a replacement.

### Tab 3 — Variables

Displays a reference of all context keys consumed by the mapped templates, inferred from placeholder scanning of each template body and subject.

| Namespace | Key | Used in |
|---|---|---|
| `user` | `full_name` | Email subject, Email body |
| `user` | `email` | Email body |
| `urls` | `verify` | Email body |
| `app` | `name` | Email subject, Email body, Push title |

This tab shows developers exactly what `context` keys to pass when calling `POST /trigger` for this event. Copy-paste the sample context JSON directly into your application code.

### Tab 4 — Testing

Interactive test-fire panel for the event.

Fields:

- **Recipient ID** — test user ID (must exist in the project)
- **Recipient Ref** — override delivery address (email address, phone number, or push token)
- **Channels** — multiselect checkboxes; defaults to all mapped channels
- **Dry Run** — toggle; if enabled, renders templates but does not deliver; returns rendered output in the response
- **Context Editor** — JSON editor pre-filled with a sample context derived from the Variables tab
- **Send Test** button — calls `POST /events/:id/test` and displays the result inline

The result panel shows per-channel delivery status, rendered subject and body, provider response or error, skip reasons (if any), and execution time.

### Tab 5 — History

Paginated delivery history for this event, grouped by trigger call.

| Column | Description |
|---|---|
| Trigger ID | UUID grouping all channels from one trigger call |
| Recipient | `recipient_id` |
| Channels | Channels triggered in this batch |
| Status | Overall batch status (success / partial / failed) |
| Provider | Provider(s) used |
| Latency | End-to-end delivery time |
| Timestamp | ISO 8601 trigger timestamp |

Clicking a row expands to show per-channel detail: rendered template snapshot, provider response, skip reason (if skipped), and error message (if failed).

### Tab 6 — Logs

Full delivery audit log, one row per delivery attempt. Supports filtering by channel, status, and date range. Row data matches `GET /v1/notifications/logs?event_key={key}`.

Additional columns beyond History: Template Slug, Context Keys, Provider Response Code, Retry Count.

### Tab 7 — Analytics

Per-event analytics charts with date range filter (Last 7 days / Last 30 days / Last 90 days / Custom).

- **Daily Triggered** — bar chart, stacked by channel, showing trigger volume over the selected range
- **Success Rate** — line chart showing the 7-day rolling success rate trend
- **Channel Breakdown** — donut chart showing percentage of total deliveries per channel
- **Avg Delivery Time** — line chart per channel, showing latency trend
- **Top Errors** — table of the 10 most frequent provider error messages over the period
- **Most Used Template** — ranked list of mapped templates by delivery count

### Tab 8 — Settings

Editable metadata and danger zone controls.

- **Name** — rename the event (does not change `event_key`)
- **Description** — update the event description
- **Category** — change the category tag
- **Deactivate / Activate** — toggle `is_active` immediately
- **Delete Event** — permanently deletes the event and all template mappings. Requires typing the full `event_key` to confirm. In-flight queue items are not recalled.

---

## SDK Developer Experience

The Notification Engine is designed around a single call. Templates, events, and channel mappings are configured once in the Dashboard or via the setup API. Your application code never changes when you update a template.

### The One-Call Principle

```http
POST /v1/notifications/trigger
X-API-Key: <key>
Content-Type: application/json
```

```json
{
  "event_key":    "order.confirmed",
  "recipient_id": "user_abc123",
  "context": {
    "user":  { "full_name": "Ahmed Hassan" },
    "order": { "id": "ORD-2025-1042", "total": "$149.00" },
    "urls":  { "order": "https://yourapp.com/orders/ORD-2025-1042" }
  }
}
```

That is the entire SDK surface for sending notifications. You supply **what happened** (`event_key`), **who it happened to** (`recipient_id`), and **the data to render** (`context`). The engine resolves which channels to use, which templates to render, and which providers to call.

### Setup — Do Once

Before triggering events, complete this one-time setup per application (via Dashboard or API):

**1. Create templates (one per channel variant)**

```bash
curl -X POST https://api.superso.live/v1/notifications/templates \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "name": "Order Confirmed Email", "slug": "order-confirmed-email",
    "channel": "email", "is_active": true,
    "subject": "Order {{order.id}} confirmed — {{app.name}}",
    "body": "Hi {{user.full_name}}, your order {{order.id}} totalling {{order.total}} is confirmed.\n\nView: {{urls.order}}"
  }'
```

**2. Create an event and map templates**

```bash
curl -X POST https://api.superso.live/v1/notifications/events \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.confirmed",
    "name": "Order Confirmed",
    "templates": [
      { "channel": "email", "template_slug": "order-confirmed-email" },
      { "channel": "push",  "template_slug": "order-confirmed-push"  }
    ]
  }'
```

**3. Trigger from your application — forever**

```bash
curl -X POST https://api.superso.live/v1/notifications/trigger \
  -H "X-API-Key: sk_live_xxx" -H "Content-Type: application/json" \
  -d '{
    "event_key": "order.confirmed",
    "recipient_id": "user_abc123",
    "context": {
      "user":  { "full_name": "Ahmed Hassan" },
      "order": { "id": "ORD-2025-1042", "total": "$149.00" },
      "app":   { "name": "My Shop" },
      "urls":  { "order": "https://myshop.com/orders/ORD-2025-1042" }
    }
  }'
```

This call never changes — even when you update the template, switch email providers, or add a new channel. Step 3 is the only code your application ever runs.

### Why `context`, not `payload`

The `payload` field still works but is deprecated. Use `context` for all new integrations.

| | `payload` (deprecated) | `context` (current) |
|---|---|---|
| Namespace support | flat keys only | nested namespaces (`user.full_name`) |
| Placeholder syntax | `{{full_name}}` | `{{user.full_name}}` |
| Precedence (both present) | lower | higher |

### Recommended Event Keys

Adopt a consistent `noun.verb` convention for event keys across your application:

| Event | Recommended key |
|---|---|
| User registered | `user.registered` |
| Email verified | `user.email_verified` |
| Password reset requested | `user.password_reset_requested` |
| Order confirmed | `order.confirmed` |
| Order shipped | `order.shipped` |
| Payment succeeded | `payment.succeeded` |
| Payment failed | `payment.failed` |
| Invoice ready | `invoice.ready` |
| Booking confirmed | `booking.confirmed` |
| Subscription renewed | `subscription.renewed` |
| Subscription cancelled | `subscription.cancelled` |
| Marketing campaign | `promo.campaign` |
| Weekly digest | `weekly.digest` |

---

## SDK Examples — Templates

The following examples show how to use templates with structured context in each supported language.

> **Note:** The structured `context` field is the recommended approach for all new integrations. Flat `variables` remain supported for backward compatibility.

---

### Flutter (Dart)

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

const baseUrl = 'https://api.superso.live/v1/notifications';
const apiKey  = String.fromEnvironment('SUPERSO_API_KEY');

// Send registration email using a template
// The engine auto-resolves the recipient's email from auth_users — no recipient_ref needed.
Future<void> sendWelcomeEmail({
  required String recipientId,
  required String fullName,
  required String verifyUrl,
}) async {
  final response = await http.post(
    Uri.parse('$baseUrl/send'),
    headers: {
      'X-API-Key': apiKey,
      'Content-Type': 'application/json',
    },
    body: jsonEncode({
      'channel': 'email',
      'recipient_id': recipientId,
      'template_id': 'tmpl_xxxxxxxx',  // register-success
      'context': {
        'user': {
          'full_name': fullName,
        },
        'app': {
          'name': 'School App',
        },
        'urls': {
          'verify': verifyUrl,
          'support': 'https://school.app/support',
        },
      },
    }),
  );

  if (response.statusCode == 200) {
    print('Email sent successfully');
  } else {
    throw Exception('Failed to send email: ${response.body}');
  }
}

// Trigger an event (decoupled approach)
Future<void> onUserRegistered({
  required String userId,
  required String fullName,
  required String email,
  required String verifyUrl,
}) async {
  await http.post(
    Uri.parse('$baseUrl/trigger'),
    headers: {
      'X-API-Key': apiKey,
      'Content-Type': 'application/json',
    },
    body: jsonEncode({
      'event_key': 'user.registered',
      'recipient_id': userId,
      'context': {
        'user': {'full_name': fullName, 'email': email},
        'app': {'name': 'School App'},
        'urls': {'verify': verifyUrl},
      },
    }),
  );
}
```

---

### React (TypeScript)

```tsx
const BASE = 'https://api.superso.live/v1/notifications';
const API_KEY = import.meta.env.VITE_SUPERSO_API_KEY;

const headers = {
  'X-API-Key': API_KEY,
  'Content-Type': 'application/json',
};

interface NotificationContext {
  user?: { full_name?: string; email?: string; first_name?: string };
  app?: { name?: string; support_email?: string };
  order?: { id?: string; total?: string; date?: string };
  urls?: Record<string, string>;
  [key: string]: Record<string, string | undefined> | undefined;
}

// Send a notification using structured context.
// Email/SMS: the engine auto-resolves the delivery address from auth_users.
// No recipient_ref needed for email or SMS.
async function sendNotification(
  templateId: string,
  recipientId: string,
  channel: 'email' | 'push' | 'inapp' | 'sms',
  context: NotificationContext,
) {
  const res = await fetch(`${BASE}/send`, {
    method: 'POST',
    headers,
    body: JSON.stringify({
      channel,
      recipient_id: recipientId,
      template_id: templateId,
      context,
    }),
  });
  if (!res.ok) throw new Error(`Notification failed: ${await res.text()}`);
  return res.json();
}

// Trigger an event
async function triggerEvent(
  eventKey: string,
  recipientId: string,
  context: NotificationContext,
) {
  const res = await fetch(`${BASE}/trigger`, {
    method: 'POST',
    headers,
    body: JSON.stringify({ event_key: eventKey, recipient_id: recipientId, context }),
  });
  if (!res.ok) throw new Error(`Event trigger failed: ${await res.text()}`);
  return res.json();
}

// Usage example — after a user places an order
async function onOrderPlaced(userId: string, order: {
  id: string; total: string; date: string; itemsCount: number;
}) {
  await triggerEvent('order.confirmed', userId, {
    user: { full_name: 'Ahmed Hassan' },
    order: {
      id: order.id,
      total: order.total,
      date: order.date,
      items_count: String(order.itemsCount),
    },
    app: { name: 'My Shop' },
    urls: { order: `https://myshop.com/orders/${order.id}` },
  });
}
```

---

### Vue 3 (TypeScript)

```ts
// composables/useNotifications.ts
import { ref } from 'vue'

const BASE    = import.meta.env.VITE_API_BASE + '/v1/notifications'
const API_KEY = import.meta.env.VITE_SUPERSO_API_KEY

export function useNotifications() {
  const loading = ref(false)
  const error   = ref<string | null>(null)

  async function triggerEvent(
    eventKey: string,
    recipientId: string,
    context: Record<string, unknown>,
  ) {
    loading.value = true
    error.value   = null
    try {
      const res = await fetch(`${BASE}/trigger`, {
        method: 'POST',
        headers: { 'X-API-Key': API_KEY, 'Content-Type': 'application/json' },
        body: JSON.stringify({ event_key: eventKey, recipient_id: recipientId, context }),
      })
      if (!res.ok) throw new Error(await res.text())
      return await res.json()
    } catch (e) {
      error.value = (e as Error).message
      throw e
    } finally {
      loading.value = false
    }
  }

  async function sendTemplate(
    templateId: string,
    channel: string,
    recipientId: string,
    context: Record<string, unknown>,
  ) {
    loading.value = true
    error.value   = null
    try {
      const res = await fetch(`${BASE}/send`, {
        method: 'POST',
        headers: { 'X-API-Key': API_KEY, 'Content-Type': 'application/json' },
        body: JSON.stringify({
          channel,
          recipient_id: recipientId,
          template_id: templateId,
          context,
        }),
      })
      if (!res.ok) throw new Error(await res.text())
      return await res.json()
    } catch (e) {
      error.value = (e as Error).message
      throw e
    } finally {
      loading.value = false
    }
  }

  return { loading, error, triggerEvent, sendTemplate }
}

// Usage in a component
// const { triggerEvent } = useNotifications()
//
// await triggerEvent('user.registered', userId, {
//   user: { full_name: userName, email: userEmail },
//   app:  { name: 'My App' },
//   urls: { verify: verifyUrl },
// })
```

---

### Node.js (TypeScript)

```ts
// lib/notifications.ts
const BASE    = process.env.SUPERSO_BASE_URL + '/v1/notifications'
const API_KEY = process.env.SUPERSO_API_KEY!

// Email and SMS delivery addresses are auto-resolved from auth_users by recipient_id.
// No recipient_ref needed for email or SMS channels.
interface SendOptions {
  channel: 'email' | 'push' | 'inapp' | 'sms'
  recipientId: string
  templateId?: string
  context?: Record<string, unknown>
  subject?: string
  body?: string
}

async function post(path: string, body: unknown) {
  const res = await fetch(`${BASE}${path}`, {
    method: 'POST',
    headers: { 'X-API-Key': API_KEY, 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  const data = await res.json()
  if (!res.ok || !data.success) throw new Error(data.message ?? `HTTP ${res.status}`)
  return data
}

export const notifications = {
  send: (opts: SendOptions) => post('/send', {
    channel:      opts.channel,
    recipient_id: opts.recipientId,
    template_id:  opts.templateId,
    context:      opts.context,
    subject:      opts.subject,
    body:         opts.body,
  }),

  trigger: (eventKey: string, recipientId: string, context: Record<string, unknown>) =>
    post('/trigger', { event_key: eventKey, recipient_id: recipientId, context }),
}

// Usage examples

// Registration success
await notifications.trigger('user.registered', userId, {
  user: { full_name: 'Ahmed Hassan', email: 'ahmed@example.com' },
  app:  { name: 'School App' },
  urls: { verify: `https://school.app/verify?token=${token}` },
})

// Order confirmation
await notifications.trigger('order.confirmed', userId, {
  user:  { full_name: user.name },
  order: { id: order.id, total: order.total, date: order.createdAt, items_count: String(order.items.length) },
  app:   { name: 'My Shop' },
  urls:  { order: `https://myshop.com/orders/${order.id}` },
})

// OTP
await notifications.send({
  channel:     'sms',
  recipientId: userId,
  templateId:  'tmpl_otp_sms',
  context: {
    otp: { code: otpCode, expires_in: '10 minutes' },
    app: { name: 'My App' },
  },
})
```

---

### Go

```go
package notifications

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "os"
)

var (
    baseURL = os.Getenv("SUPERSO_BASE_URL") + "/v1/notifications"
    apiKey  = os.Getenv("SUPERSO_API_KEY")
)

type Context map[string]interface{}

// TriggerEvent fires a named event with context data.
// The engine resolves the template internally — no template IDs in application code.
func TriggerEvent(eventKey, recipientID string, context Context) error {
    body, _ := json.Marshal(map[string]interface{}{
        "event_key":    eventKey,
        "recipient_id": recipientID,
        "context":      context,
    })
    return post("/trigger", body)
}

// Send sends a notification using a template ID and structured context.
func Send(channel, recipientID, templateID string, context Context, recipientRef string) error {
    body, _ := json.Marshal(map[string]interface{}{
        "channel":       channel,
        "recipient_id":  recipientID,
        "recipient_ref": recipientRef,
        "template_id":   templateID,
        "context":       context,
    })
    return post("/send", body)
}

func post(path string, body []byte) error {
    req, _ := http.NewRequest("POST", baseURL+path, bytes.NewReader(body))
    req.Header.Set("X-API-Key", apiKey)
    req.Header.Set("Content-Type", "application/json")
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return fmt.Errorf("notification post: %w", err)
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 400 {
        return fmt.Errorf("notification error: HTTP %d", resp.StatusCode)
    }
    return nil
}

// Usage examples

func OnUserRegistered(userID, fullName, email, verifyURL string) error {
    return TriggerEvent("user.registered", userID, Context{
        "user": map[string]string{
            "full_name": fullName,
            "email":     email,
        },
        "app": map[string]string{
            "name": "School App",
        },
        "urls": map[string]string{
            "verify": verifyURL,
        },
    })
}

func OnOrderConfirmed(userID, userName, orderID, total, date, orderURL string) error {
    return TriggerEvent("order.confirmed", userID, Context{
        "user":  map[string]string{"full_name": userName},
        "order": map[string]string{"id": orderID, "total": total, "date": date},
        "app":   map[string]string{"name": "My Shop"},
        "urls":  map[string]string{"order": orderURL},
    })
}
```

---

### PHP

```php
<?php

class SupersoNotifications
{
    private string $baseUrl;
    private string $apiKey;

    public function __construct(string $baseUrl, string $apiKey)
    {
        $this->baseUrl = rtrim($baseUrl, '/') . '/v1/notifications';
        $this->apiKey  = $apiKey;
    }

    /**
     * Trigger a named event. The engine resolves the template internally.
     * No template IDs in your application code.
     */
    public function triggerEvent(string $eventKey, string $recipientId, array $context): array
    {
        return $this->post('/trigger', [
            'event_key'    => $eventKey,
            'recipient_id' => $recipientId,
            'context'      => $context,
        ]);
    }

    /**
     * Send a notification using a template ID and structured context.
     */
    public function send(
        string  $channel,
        string  $recipientId,
        string  $templateId,
        array   $context,
        ?string $recipientRef = null
    ): array {
        return $this->post('/send', array_filter([
            'channel'       => $channel,
            'recipient_id'  => $recipientId,
            'recipient_ref' => $recipientRef,
            'template_id'   => $templateId,
            'context'       => $context,
        ]));
    }

    private function post(string $path, array $body): array
    {
        $ch = curl_init($this->baseUrl . $path);
        curl_setopt_array($ch, [
            CURLOPT_POST           => true,
            CURLOPT_POSTFIELDS     => json_encode($body),
            CURLOPT_RETURNTRANSFER => true,
            CURLOPT_HTTPHEADER     => [
                'X-API-Key: '    . $this->apiKey,
                'Content-Type: application/json',
            ],
        ]);
        $response = curl_exec($ch);
        $status   = curl_getinfo($ch, CURLINFO_HTTP_CODE);
        curl_close($ch);

        $data = json_decode($response, true);
        if ($status >= 400 || !($data['success'] ?? false)) {
            throw new RuntimeException($data['message'] ?? "HTTP $status");
        }
        return $data;
    }
}

// Usage examples

$notif = new SupersoNotifications(
    $_ENV['SUPERSO_BASE_URL'],
    $_ENV['SUPERSO_API_KEY']
);

// Registration
$notif->triggerEvent('user.registered', $userId, [
    'user' => ['full_name' => $user->fullName, 'email' => $user->email],
    'app'  => ['name' => 'School App'],
    'urls' => ['verify' => $verifyUrl],
]);

// Password reset
$notif->triggerEvent('user.password_reset', $userId, [
    'user' => ['full_name' => $user->fullName],
    'app'  => ['name' => 'School App'],
    'urls' => ['reset' => $resetUrl],
    'meta' => ['expires_in' => '1 hour'],
]);

// Order confirmation
$notif->triggerEvent('order.confirmed', $userId, [
    'user'  => ['full_name' => $user->fullName],
    'order' => ['id' => $order->id, 'total' => $order->total, 'date' => $order->date, 'items_count' => (string)$order->itemsCount],
    'app'   => ['name' => 'My Shop'],
    'urls'  => ['order' => "https://myshop.com/orders/{$order->id}"],
]);
```

---

## Best Practices

### Template Design

**✔ Use structured context, not flat variables**

```json
// Recommended
"context": { "user": { "full_name": "Ahmed" }, "order": { "id": "ORD-1042" } }

// Avoid
"variables": { "user_full_name": "Ahmed", "order_id": "ORD-1042" }
```

Structured context prevents key collisions, is self-documenting, and scales naturally as your templates grow.

**✔ Use generic, domain-agnostic placeholder names**

Templates should use `{{user.full_name}}`, not `{{student_name}}` or `{{patient_name}}`. The Notification Engine does not know your business domain. Generic names let templates be reused across multiple applications or contexts.

**✔ Never hardcode URLs in templates**

Always supply URLs through `urls.*` context keys. This keeps templates portable across development, staging, and production environments.

**✔ Always document variable definitions**

Even if you never use the Dashboard template tester, writing variable definitions makes your templates self-documenting and helps teammates understand what context is required.

**✔ Use event keys in application code, not template IDs**

```ts
// Recommended — event key is stable even when template changes
await trigger('order.confirmed', userId, context)

// Avoid — template ID breaks if you recreate the template
await send({ template_id: 'tmpl_abc123', ... })
```

Event keys are stable identifiers you control. Template IDs change when templates are recreated. Decoupling through events means you can update, replace, or A/B test templates without touching application code.

---

### Template Architecture

**✔ One template per use case, not per application**

Create `register-success` once. All your applications (school app, hospital app, e-commerce app) trigger `user.registered` and supply the appropriate context. The template is shared; the context is application-specific.

**✔ Separate channel variants as separate templates**

A registration email and a registration SMS are separate templates with separate slugs:
- `register-success-email`
- `register-success-sms`

An event can map to multiple templates across channels. Keep each template focused on its channel's constraints (email supports HTML, SMS does not).

**✔ Keep templates independent from your authentication system**

Templates never reference JWT tokens, session cookies, or authentication mechanisms. They only render the context you supply. If a URL requires a token, embed the full URL (with token) in `urls.verify` — the template just prints the URL.

**✔ Keep templates independent from your database schema**

Templates receive rendered values, not database IDs or raw records. Pass `order.total` as a formatted string (`"$149.00"`), not as a number from your database. The Notification Engine is not a database; it renders what you give it.

---

### Context Design

**✔ Pass only what the template needs**

Don't dump your entire user record into context. Pass only the fields the template actually uses. This keeps payloads small and prevents accidental exposure of sensitive fields.

**✔ Pre-format values before passing them**

Format dates, amounts, and counts in your application before passing them to context:

```ts
context: {
  payment: {
    amount: formatCurrency(payment.amountCents, 'USD'), // "$149.00" not 14900
    date: formatDate(payment.createdAt, 'long'),         // "January 15, 2025" not "2025-01-15T..."
  }
}
```

The renderer is not a formatter. It merges strings. Let your application control presentation.

**✔ Backward compatibility — flat `variables` still works**

If you have existing integrations using flat `variables`:

```json
{ "variables": { "full_name": "Ahmed", "verify_url": "https://..." } }
```

And templates using `{{full_name}}` — these continue to work. Flat variables and structured context can be mixed in the same request. Structured context takes precedence for dot-notation keys; flat variables handle top-level keys.

You can migrate incrementally by:
1. Adding structured context keys to new templates
2. Using dot-notation placeholders (`{{user.full_name}}`) in new templates
3. Leaving existing flat-variable templates unchanged

---

## Security

### Never embed secrets in templates

Templates are rendered server-side, but their body content is visible to every recipient. Never include:

- Authentication tokens or session cookies
- API keys or signing secrets
- One-time passwords (OTPs) or verification codes in recoverable form
- Passwords in any form

For email verification flows, generate a short-lived signed URL in your application and pass it as `urls.verify`. The template renders the URL — it never sees the underlying token logic.

**Incorrect**

```json
{ "body": "Your OTP is {{user.otp}}. Your secret key is {{user.api_key}}." }
```

**Correct**

```json
{ "body": "Verify your email: {{urls.verify}}" }
```

```json
{
  "context": {
    "urls": { "verify": "https://yourapp.com/verify?token=<signed-jwt-valid-15min>" }
  }
}
```

### Signed URLs

For actions that require authentication (password reset, email change, account deletion), embed a signed, short-lived URL:

| Use case | Recommended TTL |
|---|---|
| Email verification | 24 hours |
| Password reset | 15 minutes |
| Payment confirmation | 30 minutes |
| Account deletion | 10 minutes |

The URL encodes all necessary state (user ID, action, expiry) in a signed token. The template is stateless — it prints the URL. Your application verifies the token when the user clicks the link.

### Sensitive context data

Filter your context object before passing it to the engine. Do not pass raw database records:

```ts
// ✗ Leaks internal data
context: { user: dbUser }

// ✓ Only pass what the template needs
context: {
  user: {
    full_name: dbUser.full_name,
    email:     dbUser.email,
  }
}
```

### Rate limiting and abuse prevention

The Send and Trigger endpoints are rate-limited per API key. For user-initiated actions (e.g., "resend verification email"), implement your own per-user cooldown before calling the API. The engine does not deduplicate sends triggered in rapid succession.

---

## Channel Constraints

Each channel has hard limits that affect how you design template bodies.

### Email

- HTML is fully supported in the body field.
- Subject lines: max 998 characters (RFC 5322). Practical display limit: 60–70 characters.
- No body length limit enforced by the engine. Provider limits apply (Resend: 10 MB HTML).
- The `recipient_ref` field must be a valid email address.

### Push (FCM / APNs)

| Field | Android (FCM) | iOS (APNs) |
|---|---|---|
| Title | ≤ 65 characters | ≤ 65 characters |
| Body | ≤ 240 characters | ≤ 178 characters |
| Data payload | ≤ 4 KB | ≤ 4 KB |

Push notifications that exceed these limits are truncated by the device OS without error. Design push templates to be brief.

### SMS

| Encoding | Single segment | Multi-segment |
|---|---|---|
| ASCII (GSM-7) | 160 characters | 153 per segment |
| Unicode (UTF-16) | 70 characters | 67 per segment |

Unicode triggers when any character outside the GSM-7 charset is present (Arabic, Chinese, emoji, etc.). A 200-character Unicode SMS is billed as 3 segments by most providers.

Design SMS templates to stay within a single segment (≤ 160 ASCII or ≤ 70 Unicode). The engine does not warn you when a template exceeds segment limits.

### In-App

- `body`: plain text or simple HTML; rendering is controlled by your frontend application.
- `action_url`: optional URL to navigate to when the notification is clicked. Pass as `urls.action` in context.
- No length limits enforced server-side. Design for your UI constraints.

---

## Context Object — Complete Reference

The following namespaces are conventional. The engine has no schema enforcement — you may use any structure — but following these conventions makes templates portable and context payloads self-documenting.

| Namespace | Purpose | Common keys |
|---|---|---|
| `user` | The recipient | `full_name`, `email`, `phone`, `username`, `first_name`, `last_name` |
| `order` | E-commerce order | `id`, `total`, `status`, `item_count`, `item_list`, `currency` |
| `booking` | Appointment or reservation | `id`, `date`, `time`, `location`, `service`, `duration` |
| `payment` | Payment or invoice event | `id`, `amount`, `currency`, `method`, `status`, `date` |
| `invoice` | Invoice document | `id`, `number`, `amount`, `due_date`, `items_count` |
| `shipment` | Logistics / tracking | `id`, `carrier`, `tracking_number`, `status`, `eta` |
| `ticket` | Support or event ticket | `id`, `subject`, `status`, `priority`, `reference` |
| `company` | Sender's company | `name`, `address`, `support_email`, `website` |
| `organization` | Multi-tenant context | `id`, `name`, `plan`, `domain` |
| `urls` | All action links in the notification | See URL namespace table below |
| `app` | Your application | `name`, `logo_url`, `support_email` |
| `meta` | Template metadata | `sent_at`, `notification_id`, `project_id` |
| `settings` | User preference links | `unsubscribe_url`, `preferences_url` |

All `urls.*` values must be fully qualified absolute URLs including scheme (`https://`).

### URL Namespace Reference

The `urls` namespace is the canonical place for every link in a notification. Using consistent key names across all templates makes context objects self-documenting and portable between event types.

| Key | Use case | Example |
|---|---|---|
| `urls.verify` | Email verification link | `https://yourapp.com/verify?token=abc` |
| `urls.reset` | Password reset link | `https://yourapp.com/reset?token=xyz` |
| `urls.login` | Direct login / magic link | `https://yourapp.com/login?token=...` |
| `urls.logout` | Sign out confirmation | `https://yourapp.com/logout` |
| `urls.profile` | User profile page | `https://yourapp.com/profile` |
| `urls.settings` | Account or app settings | `https://yourapp.com/settings` |
| `urls.invoice` | Invoice view / download | `https://yourapp.com/invoices/INV-001` |
| `urls.payment` | Payment method update | `https://yourapp.com/account/billing` |
| `urls.receipt` | Payment receipt | `https://yourapp.com/receipts/PAY-001` |
| `urls.track` | Shipment / delivery tracking | `https://fedex.com/track?n=7489234` |
| `urls.booking` | Booking management page | `https://yourapp.com/bookings/BK-001` |
| `urls.cancel` | Cancellation confirmation | `https://yourapp.com/bookings/BK-001/cancel` |
| `urls.download` | File or document download | `https://yourapp.com/files/report.pdf` |
| `urls.support` | Help / support page | `https://yourapp.com/support` |
| `urls.unsubscribe` | Email unsubscribe (CAN-SPAM / GDPR) | `https://yourapp.com/unsubscribe?token=abc` |
| `urls.activate` | Reactivate account or subscription | `https://yourapp.com/pricing` |
| `urls.deactivate` | Deactivate or pause confirmation | `https://yourapp.com/settings/cancel` |
| `urls.invite` | Team or project invitation | `https://yourapp.com/invite/accept?token=abc` |
| `urls.accept_invite` | Accept invitation link | `https://yourapp.com/invites/abc/accept` |
| `urls.reject_invite` | Decline invitation link | `https://yourapp.com/invites/abc/decline` |
| `urls.report` | Analytics or summary report | `https://yourapp.com/reports/week/2025-03` |
| `urls.dashboard` | Application main dashboard | `https://yourapp.com/dashboard` |
| `urls.help` | Documentation or knowledge base | `https://docs.yourapp.com` |
| `urls.action` | Generic primary CTA | `https://yourapp.com/promo/HALF50` |

Every link that a user may click in any channel — email, push, in-app — should be passed through `urls.*`. This allows the same template context to power multiple channels without duplicating URL logic in template bodies.

---

## Testing Strategy

### Staging environment

Use a separate Superso project for staging. Create the same templates and events in both staging and production projects. Keep the staging API key in your CI/CD environment and the production key protected.

```
Staging project:    SUPERSO_API_KEY=sk_test_xxx
Production project: SUPERSO_API_KEY=sk_live_xxx
```

### Test recipient pattern

For controlled testing, route all notifications to a test recipient address:

```ts
const recipient_ref = process.env.NODE_ENV === 'production'
  ? user.email
  : 'staging-inbox@yourcompany.com';
```

Your staging inbox receives every notification regardless of which user triggered it. This is safer than using real user emails in testing.

### Smoke test on deploy

After deploying a template change, trigger a test send immediately to verify the rendered output:

```bash
curl -X POST https://api.superso.live/v1/notifications/send \
  -H "X-API-Key: $SUPERSO_TEST_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "channel":       "email",
    "template_id":   "tmpl_xxx",
    "recipient_id":  "ci-test",
    "recipient_ref": "ci@yourcompany.com",
    "context": {
      "user": { "full_name": "CI Test", "email": "ci@yourcompany.com" },
      "urls": { "verify": "https://staging.yourapp.com/verify?token=test" },
      "app":  { "name": "My App" }
    }
  }'
```

Check the response for `"success": true` and confirm the rendered subject and body in the notification log.

---

## Naming Conventions

Consistent naming across templates, events, slugs, and context keys is essential for long-term maintainability.

### Template slugs

Format: `{action}-{noun}` with an optional channel suffix for channel-specific variants.

```
register-success            ✓ (single-channel)
order-confirmed-email       ✓ (email variant)
order-confirmed-sms         ✓ (SMS variant)
payment-failed-email        ✓
appointment-reminder-push   ✓
weekly-digest-email         ✓
register-success-v2         ✓ (versioned rewrite)
```

### Event keys

Format: `{noun}.{past_tense_verb}` using dot-notation.

```
user.registered             ✓
user.password_reset         ✓
order.confirmed             ✓
order.shipped               ✓
payment.succeeded           ✓
payment.failed              ✓
booking.confirmed           ✓
booking.cancelled           ✓

notification.sent           ✗ (too generic — what was sent?)
email.trigger               ✗ (too generic — what email?)
```

### Context keys

Use `snake_case` within each namespace. Be consistent across all templates:

```
user.full_name              ✓ (consistent)
user.fullName               ✗ (camelCase — inconsistent)
user.name                   ✗ (ambiguous — first? last? full?)
```

---

## Migration & Versioning

### Migrating from flat variables to structured context

Flat variables and structured context are both supported simultaneously. Migrate incrementally:

**Step 1 — New templates use structured context**

Create all new templates with dot-notation placeholders:

```
Subject: Hello {{user.full_name}},
Body:    Your order {{order.id}} is confirmed.
```

**Step 2 — Update application code to send structured context**

```ts
// Old (flat)
{ variables: { full_name: "Ahmed", order_id: "ORD-001" } }

// New (structured)
{ context: { user: { full_name: "Ahmed" }, order: { id: "ORD-001" } } }
```

**Step 3 — Leave existing templates unchanged**

Templates using `{{full_name}}` (flat) continue to work. Migrate them at your own pace — there is no deadline.

### Template versioning strategy

Never edit a production template body in-place for a major rewrite. Instead:

1. Create a new template with a versioned slug: `register-success-v2`
2. Test the new template using the Event Test panel (Tab 4 on the Event Detail page)
3. Update your event mapping (`PUT /v1/notifications/events/:id/templates`) to point to the new `template_slug`
4. Deactivate the old template: set `is_active: false`

This gives you an instant rollback path: revert the event mapping to the previous slug via `PUT /events/:id/templates`.

### Never hard-delete templates

Even after migrating to a new version, do not delete old templates. They are referenced in delivery logs and audit history. Soft-delete (set inactive) is sufficient.

### Deprecating event keys

1. Set the event `is_active: false` to stop new triggers
2. Wait at least 24 hours to let the in-flight queue drain
3. Remove the `trigger(event_key)` call from application code
4. Optionally delete the event record after confirming zero recent deliveries in the Analytics API

---

## Schedules

### Schedule Engine Overview

The Schedule Engine is a generic, provider-agnostic recurring notification runtime. It executes templates on a cron or one-time basis across all four delivery channels — in-app, push, email, and SMS — without any knowledge of your application's business domain.

The engine is deliberately ignorant of:

- What your application does
- What URLs it generates
- What orders, invoices, bookings, or payments look like
- What users own or have purchased

This ignorance is intentional. The engine's job is exclusively to load schedules, generate engine-owned context, merge external context, render templates, and deliver notifications. Business logic lives in your application, not in the notification engine.

---

### Context Architecture

Every scheduled notification is rendered from a **merged context** — a flat, dot-notation key-value map built from two completely separate sources that never interfere with each other.

```
┌─────────────────────────────────────┐    ┌──────────────────────────────────────┐
│       External Application          │    │         Notification Engine           │
│                                     │    │                                       │
│  Runtime Context                    │    │  Engine Context                       │
│  ─────────────────                  │    │  ─────────────────                    │
│  user.*                             │    │  schedule.*                           │
│  app.*                              │    │  time.*                               │
│  organization.*                     │    │  meta.*                               │
│  urls.*                             │    │  system.*                             │
│  order.*                            │    │  trigger.*                            │
│  invoice.*                          │    │  event.*                              │
│  payment.*                          │    │                                       │
│  booking.*                          │    │  Generated automatically at           │
│  otp.*                              │    │  execution time. Never sent by        │
│  promo.*                            │    │  the external application.            │
│  digest.*                           │    │                                       │
│  preferences.*                      │    │                                       │
│  device.*                           │    │                                       │
│  [any custom namespace]             │    │                                       │
└─────────────────────────────────────┘    └──────────────────────────────────────┘
                   │                                          │
                   └──────────────┬───────────────────────────┘
                                  ▼
                        Context Merge Engine
                       (deep merge, engine wins
                        on engine-owned keys)
                                  │
                                  ▼
                       Placeholder Renderer
                      ({{key}} → resolved value)
                                  │
                                  ▼
                    Rendered Subject  +  Rendered Body
                                  │
                                  ▼
                              Queue
                                  │
                                  ▼
                   Push · Email · SMS · In-App
```

---

#### Runtime Context — External Application

The runtime context is everything your application sends at schedule creation time or at trigger time. The engine never generates, modifies, or validates these values. It renders whatever it receives.

```json
{
  "context": {
    "user": {
      "full_name": "Ahmed Hassan",
      "first_name": "Ahmed",
      "email": "ahmed@example.com"
    },
    "urls": {
      "dashboard": "https://app.example.com/dashboard",
      "invoice":   "https://app.example.com/invoice/INV-2024-0042",
      "payment":   "https://app.example.com/pay/INV-2024-0042",
      "cancel":    "https://app.example.com/subscription/cancel"
    },
    "invoice": {
      "number":     "INV-2024-0042",
      "amount":     "249.00",
      "currency":   "USD",
      "due_date":   "2024-02-01"
    }
  }
}
```

The engine renders every `{{key}}` it finds in the template against this merged map. Keys the application does not provide remain unresolved in the rendered output — no error is raised.

**Runtime context namespaces — not exhaustive, extend freely:**

| Namespace | Owner | Examples |
|---|---|---|
| `user.*` | Application | `user.full_name`, `user.email`, `user.phone` |
| `app.*` | Application | `app.name`, `app.support_email`, `app.logo` |
| `organization.*` | Application | `organization.name`, `organization.website` |
| `urls.*` | Application | `urls.dashboard`, `urls.invoice`, `urls.payment` |
| `order.*` | Application | `order.number`, `order.total`, `order.status` |
| `invoice.*` | Application | `invoice.number`, `invoice.amount`, `invoice.due_date` |
| `payment.*` | Application | `payment.amount`, `payment.method`, `payment.date` |
| `booking.*` | Application | `booking.date`, `booking.time`, `booking.location` |
| `promo.*` | Application | `promo.code`, `promo.discount`, `promo.expires_at` |
| `digest.*` | Application | `digest.unread_count`, `digest.period` |
| `preferences.*` | Application | `preferences.language`, `preferences.timezone` |
| `device.*` | Application | `device.platform`, `device.model` |

> **Any namespace your application invents is automatically supported.** The engine renders whatever keys it receives against the template. No backend changes are needed to support a new namespace.

---

#### Engine Context — Internal

The engine context is generated automatically at execution time. Your application never sends these values and must never try to override them. The engine owns these namespaces completely.

Engine context is available in every scheduled notification automatically — zero SDK configuration required.

---

### Schedule Context Reference

The `schedule.*` namespace exposes the complete execution state of the schedule that triggered the notification.

| Key | Type | Description |
|---|---|---|
| `schedule.id` | uuid | Unique schedule identifier |
| `schedule.name` | string | Human-readable schedule name |
| `schedule.description` | string | Optional description |
| `schedule.type` | string | `once` or `recurring` |
| `schedule.status` | string | `active` · `paused` · `completed` · `cancelled` |
| `schedule.channel` | string | Delivery channel: `email` · `push` · `sms` · `inapp` |
| `schedule.template` | string | Template slug used for this execution |
| `schedule.timezone` | string | IANA timezone (e.g. `Africa/Nairobi`) |
| `schedule.cron` | string | Cron expression for recurring schedules |
| `schedule.run_count` | int | How many times this schedule has executed (including this run) |
| `schedule.max_runs` | int | Maximum allowed executions (`0` = unlimited) |
| `schedule.is_first_run` | bool | `true` if this is the first execution |
| `schedule.is_last_run` | bool | `true` if `run_count == max_runs` |
| `schedule.retry_count` | int | Current retry attempt for this execution (`0` = first attempt) |
| `schedule.max_retries` | int | Maximum retry attempts before marking failed |
| `schedule.recipient_type` | string | `user` · `segment` · `broadcast` |
| `schedule.recipient_ref` | string | User ID or segment reference |
| `schedule.created_at` | ISO 8601 | When the schedule was created |
| `schedule.updated_at` | ISO 8601 | When the schedule was last modified |
| `schedule.started_at` | ISO 8601 | When this execution started |
| `schedule.last_run_at` | ISO 8601 | When the previous execution completed |
| `schedule.next_run_at` | ISO 8601 | When the next execution is scheduled |
| `schedule.completed_at` | ISO 8601 | When the schedule completed all runs |
| `schedule.failed_at` | ISO 8601 | When the last execution failed |

**Template examples:**

```
Your subscription renews on {{schedule.next_run_at}}.
This is run {{schedule.run_count}} of {{schedule.max_runs}}.
```

```
{% if schedule.is_first_run %}Welcome to your weekly digest.{% endif %}
{% if schedule.is_last_run %}This is your final notification.{% endif %}
```

---

### Time Context Reference

The `time.*` namespace is generated from the current wall-clock time at the moment the schedule executes, in the schedule's configured timezone (defaults to UTC).

| Key | Type | Example | Description |
|---|---|---|---|
| `time.now` | datetime | `2024-01-15 09:00:00` | Full datetime at execution |
| `time.today` | date | `2024-01-15` | Current date (YYYY-MM-DD) |
| `time.tomorrow` | date | `2024-01-16` | Next day |
| `time.yesterday` | date | `2024-01-14` | Previous day |
| `time.weekday` | string | `Monday` | Full weekday name |
| `time.week` | int | `3` | ISO week number (1–53) |
| `time.month` | int | `1` | Month number (1–12) |
| `time.month_name` | string | `January` | Full month name |
| `time.year` | int | `2024` | Four-digit year |
| `time.day` | int | `15` | Day of month (1–31) |
| `time.hour` | int | `9` | Hour (0–23) |
| `time.minute` | int | `0` | Minute (0–59) |
| `time.second` | int | `0` | Second (0–59) |
| `time.quarter` | int | `1` | Calendar quarter (1–4) |
| `time.iso8601` | string | `2024-01-15T09:00:00Z` | Full ISO 8601 timestamp |
| `time.unix` | int | `1705312800` | Unix epoch (seconds) |
| `time.timezone` | string | `Africa/Nairobi` | IANA timezone of the schedule |

**Template examples:**

```
Your {{time.month_name}} statement is ready.
Generated on {{time.today}}.
```

```
Good morning! Here is your digest for {{time.weekday}}, {{time.today}}.
```

```
Q{{time.quarter}} {{time.year}} report is now available.
```

---

### Meta Context Reference

The `meta.*` namespace provides execution metadata — useful for debugging, correlation, and environment-aware templates.

| Key | Type | Description |
|---|---|---|
| `meta.environment` | string | `development` · `production` |
| `meta.locale` | string | IETF language tag (e.g. `en-US`, `ar-SA`) |
| `meta.version` | string | Notification Engine version |
| `meta.request_id` | uuid | Unique ID for this execution request |
| `meta.correlation_id` | string | Correlation ID for tracing across services |
| `meta.source` | string | What initiated this execution: `scheduler` · `manual` · `api` |

**Template examples:**

```
[{{meta.environment}}] Scheduled notification executed.
Request ID: {{meta.request_id}}
```

---

### System Context Reference

The `system.*` namespace exposes infrastructure details of the engine node that executed the schedule. Primarily useful for operational templates and infrastructure alerts.

| Key | Type | Description |
|---|---|---|
| `system.hostname` | string | Hostname of the engine node |
| `system.node` | string | Node identifier in the cluster |
| `system.cluster` | string | Cluster name |
| `system.region` | string | Deployment region (e.g. `us-east-1`) |
| `system.engine_version` | string | Schedule Engine version |
| `system.provider` | string | Active delivery provider for this send |

---

### Trigger Context Reference

The `trigger.*` namespace describes what triggered this schedule execution.

| Key | Type | Description |
|---|---|---|
| `trigger.id` | uuid | Unique identifier for this trigger invocation |
| `trigger.type` | string | `cron` · `manual` · `api` · `retry` |
| `trigger.source` | string | What component initiated the trigger |
| `trigger.created_at` | ISO 8601 | When this trigger was created |

**Template examples:**

```
This notification was triggered by: {{trigger.type}}.
```

---

### Event Context Reference

When a schedule is linked to a notification event, the `event.*` namespace is populated.

| Key | Type | Description |
|---|---|---|
| `event.id` | uuid | Event identifier |
| `event.key` | string | Event key (e.g. `subscription.renew`) |
| `event.name` | string | Human-readable event name |
| `event.category` | string | Event category |

---

### URL Philosophy

This is a critical architectural rule. **URLs never belong to the Schedule Engine.**

The Schedule Engine is a delivery infrastructure layer. It does not know:

- What your application's dashboard looks like
- What URL format your invoices use
- How your payment links are structured
- What your booking cancellation flow is

**Wrong — never do this:**

```
schedule.dashboard_url
schedule.invoice_url
schedule.payment_url
schedule_urls.report
urls.schedule_dashboard
```

**Correct — always do this:**

All URLs live in `urls.*` and are supplied by the external application at schedule creation time.

```json
{
  "context": {
    "urls": {
      "dashboard":   "https://app.com/dashboard",
      "invoice":     "https://app.com/invoice/123",
      "payment":     "https://app.com/pay/123",
      "report":      "https://app.com/report/weekly",
      "booking":     "https://app.com/booking/456",
      "cancel":      "https://app.com/subscription/cancel",
      "unsubscribe": "https://app.com/email/unsubscribe/TOKEN"
    }
  }
}
```

The template uses `{{urls.dashboard}}`, `{{urls.invoice}}`, etc. The engine renders them without knowing what they mean.

**Every URL type is supported immediately — no backend changes required:**

```
urls.verify          urls.reset           urls.login
urls.dashboard       urls.profile         urls.settings
urls.invoice         urls.payment         urls.receipt
urls.booking         urls.cancel          urls.track
urls.report          urls.download        urls.support
urls.unsubscribe     urls.feedback        urls.security
urls.help            urls.contact         urls.preferences
```

External applications may also define custom URL keys:

```
urls.onboarding_checklist
urls.referral_invite
urls.video_tutorial
```

No configuration change is required in the engine.

---

### SDK Examples

The following examples demonstrate the Runtime Context + Engine Context + Template pattern for common scheduling use cases.

---

#### Daily Activity Digest

**Schedule:** `0 8 * * *` (every day at 08:00)

**Runtime Context (from application):**

```json
{
  "context": {
    "user": {
      "first_name": "Ahmed",
      "email": "ahmed@example.com"
    },
    "digest": {
      "unread_count": "12",
      "new_messages": "3",
      "pending_tasks": "5"
    },
    "urls": {
      "dashboard": "https://app.example.com/dashboard"
    }
  }
}
```

**Template subject:** `Your {{time.weekday}} digest — {{digest.unread_count}} items waiting`

**Template body:**
```
Hi {{user.first_name}},

Here is your digest for {{time.weekday}}, {{time.today}}.

  Unread notifications:  {{digest.unread_count}}
  New messages:          {{digest.new_messages}}
  Pending tasks:         {{digest.pending_tasks}}

Open your dashboard:
{{urls.dashboard}}
```

---

#### Weekly Performance Report

**Schedule:** `0 9 * * 1` (every Monday at 09:00)

**Runtime Context (from application):**

```json
{
  "context": {
    "user": {
      "full_name": "Fatima Ali"
    },
    "urls": {
      "report": "https://app.example.com/reports/weekly"
    }
  }
}
```

**Template subject:** `Week {{time.week}} report is ready`

**Template body:**
```
Hi {{user.full_name}},

Your Week {{time.week}} performance report for {{time.month_name}} {{time.year}} is ready.

Download your report:
{{urls.report}}

Generated on {{time.today}} at {{time.hour}}:{{time.minute}}.
```

---

#### Monthly Invoice

**Schedule:** `0 10 1 * *` (1st of every month at 10:00)

**Runtime Context (from application):**

```json
{
  "context": {
    "user": {
      "full_name": "Omar Farouk"
    },
    "invoice": {
      "number":   "INV-2024-0042",
      "amount":   "249.00",
      "currency": "USD",
      "due_date": "2024-02-15"
    },
    "urls": {
      "invoice": "https://app.example.com/invoice/INV-2024-0042",
      "payment": "https://app.example.com/pay/INV-2024-0042"
    }
  }
}
```

**Template subject:** `Invoice {{invoice.number}} — ${{invoice.amount}} due {{invoice.due_date}}`

**Template body:**
```
Hi {{user.full_name}},

Your invoice for {{time.month_name}} {{time.year}} is ready.

  Invoice number:  {{invoice.number}}
  Amount due:      ${{invoice.amount}} {{invoice.currency}}
  Due date:        {{invoice.due_date}}

View invoice:
{{urls.invoice}}

Pay now:
{{urls.payment}}

This is billing run {{schedule.run_count}} of {{schedule.max_runs}}.
```

---

#### Subscription Renewal Reminder

**Schedule:** `0 10 * * *` (daily, N days before renewal)

**Runtime Context (from application):**

```json
{
  "context": {
    "user": {
      "first_name": "Leilah",
      "email": "leilah@example.com"
    },
    "urls": {
      "settings": "https://app.example.com/account/subscription",
      "cancel":   "https://app.example.com/subscription/cancel"
    }
  }
}
```

**Template subject:** `Your subscription renews on {{schedule.next_run_at}}`

**Template body:**
```
Hi {{user.first_name}},

Your subscription is set to renew automatically.

Next renewal:  {{schedule.next_run_at}}
Renewal run:   {{schedule.run_count}} of {{schedule.max_runs}}

Manage subscription:
{{urls.settings}}

To cancel before renewal:
{{urls.cancel}}
```

---

#### Monthly Billing Summary

**Schedule:** `0 9 1 * *` (1st of every month)

No runtime context required — the engine context is sufficient.

**Runtime Context:** *(none)*

**Template subject:** `Billing summary — {{time.month_name}} {{time.year}}`

**Template body:**
```
Your {{time.month_name}} {{time.year}} billing summary.

Billing run:   {{schedule.run_count}} of {{schedule.max_runs}}
Next billing:  {{schedule.next_run_at}}
Generated:     {{time.iso8601}}

This notification was sent by {{app.name}}.
Contact us at {{app.support_email}}.
```

---

#### Re-engagement Campaign

**Schedule:** `0 10 * * 1` (every Monday — paused when user re-engages)

**Runtime Context (from application):**

```json
{
  "context": {
    "user": {
      "first_name": "Khalid",
      "last_seen": "2024-01-01"
    },
    "promo": {
      "code":       "COMEBACK20",
      "discount":   "20%",
      "expires_at": "2024-02-01"
    },
    "urls": {
      "dashboard": "https://app.example.com/dashboard",
      "unsubscribe": "https://app.example.com/email/unsubscribe/TOKEN"
    }
  }
}
```

**Template subject:** `We miss you, {{user.first_name}} — here is 20% off`

**Template body:**
```
Hi {{user.first_name}},

We noticed you haven't visited since {{user.last_seen}}.

Use code {{promo.code}} for {{promo.discount}} off — valid until {{promo.expires_at}}.

Come back:
{{urls.dashboard}}

Unsubscribe from these emails:
{{urls.unsubscribe}}
```

---

#### First-Run Welcome vs. Ongoing Digest

A single schedule template that behaves differently on the first run:

**Template body:**
```
{% if schedule.is_first_run %}
Welcome! This is your first weekly digest from {{app.name}}.
You will receive this every {{time.weekday}}.
{% else %}
Your weekly digest — week {{time.week}} of {{time.year}}.
Run {{schedule.run_count}}{% if schedule.max_runs %} of {{schedule.max_runs}}{% endif %}.
{% endif %}

Open your dashboard: {{urls.dashboard}}
Generated: {{time.today}}
```

---

#### Quarterly Business Review

**Schedule:** `0 9 1 1,4,7,10 *` (1st of Jan, Apr, Jul, Oct)

**Template subject:** `Q{{time.quarter}} {{time.year}} business review`

**Template body:**
```
Hi {{user.full_name}},

Your Q{{time.quarter}} {{time.year}} business review is ready.

Quarter:    Q{{time.quarter}}
Year:       {{time.year}}
Period:     {{time.month_name}} {{time.year}}

Download report:
{{urls.report}}

This is review {{schedule.run_count}}.
Requested by: {{trigger.type}}.
Environment: {{meta.environment}}.
```

---

### Placeholder Reference — All Namespaces

The following table lists every placeholder available in scheduled notifications.

#### Built-in (Engine — no SDK input required)

| Placeholder | Source | Description |
|---|---|---|
| `{{schedule.id}}` | Engine | Schedule UUID |
| `{{schedule.name}}` | Engine | Schedule name |
| `{{schedule.type}}` | Engine | `once` or `recurring` |
| `{{schedule.status}}` | Engine | Current schedule status |
| `{{schedule.channel}}` | Engine | Delivery channel |
| `{{schedule.cron}}` | Engine | Cron expression |
| `{{schedule.timezone}}` | Engine | IANA timezone |
| `{{schedule.run_count}}` | Engine | Current run number |
| `{{schedule.max_runs}}` | Engine | Maximum run count |
| `{{schedule.is_first_run}}` | Engine | `true` on first execution |
| `{{schedule.is_last_run}}` | Engine | `true` on final execution |
| `{{schedule.retry_count}}` | Engine | Current retry attempt |
| `{{schedule.next_run_at}}` | Engine | Next scheduled execution |
| `{{schedule.last_run_at}}` | Engine | Previous execution time |
| `{{schedule.started_at}}` | Engine | This execution start time |
| `{{time.now}}` | Engine | Current datetime |
| `{{time.today}}` | Engine | Current date |
| `{{time.tomorrow}}` | Engine | Next date |
| `{{time.yesterday}}` | Engine | Previous date |
| `{{time.weekday}}` | Engine | Day name (Monday–Sunday) |
| `{{time.week}}` | Engine | ISO week number |
| `{{time.month}}` | Engine | Month number (1–12) |
| `{{time.month_name}}` | Engine | Month name (January–December) |
| `{{time.year}}` | Engine | Four-digit year |
| `{{time.day}}` | Engine | Day of month |
| `{{time.hour}}` | Engine | Hour (0–23) |
| `{{time.quarter}}` | Engine | Quarter (1–4) |
| `{{time.iso8601}}` | Engine | Full ISO 8601 timestamp |
| `{{time.unix}}` | Engine | Unix epoch seconds |
| `{{meta.environment}}` | Engine | `development` or `production` |
| `{{meta.request_id}}` | Engine | Execution request UUID |
| `{{meta.source}}` | Engine | `scheduler` · `manual` · `api` |
| `{{trigger.id}}` | Engine | Trigger invocation UUID |
| `{{trigger.type}}` | Engine | `cron` · `manual` · `retry` |
| `{{system.region}}` | Engine | Deployment region |
| `{{system.provider}}` | Engine | Active delivery provider |

#### Runtime (Application — provided via `context` field)

| Placeholder | Owner | Description |
|---|---|---|
| `{{user.full_name}}` | Application | Recipient full name |
| `{{user.first_name}}` | Application | Recipient first name |
| `{{user.email}}` | Application | Recipient email |
| `{{user.phone}}` | Application | Recipient phone |
| `{{app.name}}` | Application | Application name |
| `{{app.support_email}}` | Application | Support contact email |
| `{{app.logo}}` | Application | Application logo URL |
| `{{urls.dashboard}}` | Application | Dashboard URL |
| `{{urls.invoice}}` | Application | Invoice URL |
| `{{urls.payment}}` | Application | Payment URL |
| `{{urls.report}}` | Application | Report URL |
| `{{urls.cancel}}` | Application | Cancellation URL |
| `{{urls.unsubscribe}}` | Application | Email unsubscribe URL |
| `{{urls.*}}` | Application | Any URL your application generates |
| `{{invoice.*}}` | Application | Invoice fields |
| `{{order.*}}` | Application | Order fields |
| `{{payment.*}}` | Application | Payment fields |
| `{{booking.*}}` | Application | Booking fields |
| `{{promo.*}}` | Application | Promotion fields |
| `{{digest.*}}` | Application | Digest summary fields |
| `{{[any].*}}` | Application | Any custom namespace |

---

### Schedule API Reference

---

#### List Schedules

```http
GET /v1/notifications/schedules?status=active&limit=50&offset=0
X-API-Key: <key>
```

| Query param | Description |
|---|---|
| `status` | `active` · `paused` · `completed` · `cancelled` |
| `limit` | Max 200 (default 50) |
| `offset` | Pagination offset |

---

#### Create Schedule

```http
POST /v1/notifications/schedules
X-API-Key: <key>
Content-Type: application/json
```

**Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `name` | string | ✓ | Human-readable schedule name |
| `channel` | string | ✓ | `inapp` · `push` · `email` · `sms` |
| `template_id` | uuid | | Template to use |
| `recipient_type` | string | ✓ | `user` · `device_users` · `auth_users` (see below) |
| `recipient_ref` | string | | User ID — required only when `recipient_type=user` |
| `schedule_type` | string | ✓ | `once` · `recurring` |
| `cron_expression` | string | | Required for `recurring` (standard cron, e.g. `0 9 * * 1`) |
| `run_at` | ISO 8601 | | Required for `once` |
| `timezone` | string | | IANA timezone name (e.g. `Africa/Nairobi`). Defaults to UTC. |
| `max_runs` | int | | Stop after N runs (`recurring` only). Omit for unlimited. |
| `variables` | object | | Runtime context — see Context Architecture above |
| `context` | object | | Alias for `variables`; merged at service layer. Use for url context. |

**Recipient Types**

| Value | Description |
|---|---|
| `user` | Schedule for a single user identified by `recipient_ref` (user ID) |
| `device_users` | Broadcast to every user with a registered notification device. Resolved via `notification_devices`. |
| `auth_users` | Broadcast to every active, non-disabled user in the Auth module. Resolved via `auth_users`. |

For `device_users` and `auth_users`, `recipient_ref` is ignored. The delivery pipeline iterates every resolved user and injects per-user auth fields (`full_name`, `email`, `phone_number`, etc.) automatically through the existing recipient resolver — no logic duplication.

**Dynamic URL Context**

When the selected template contains `{{urls.*}}` placeholders, the dashboard detects them automatically and presents only the required URL fields for input. You may also pass them directly in the `context` field:

```json
{
  "context": {
    "urls.verify":   "https://app.example.com/verify?t=TOKEN",
    "urls.reset":    "https://app.example.com/reset?t=TOKEN",
    "urls.invoice":  "https://app.example.com/invoices/INV-1042"
  }
}
```

The rendering engine resolves `{{urls.verify}}` → the value you supply, with the full priority chain: template defaults → database context → auth context → request variables → url context → final render.

**Example — daily digest with runtime context**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Daily digest — ahmed@example.com",
    "channel": "email",
    "template_id": "tmpl_daily_digest",
    "recipient_type": "user",
    "recipient_ref": "user_abc123",
    "schedule_type": "recurring",
    "cron_expression": "0 8 * * *",
    "variables": {
      "user": {
        "first_name": "Ahmed",
        "email": "ahmed@example.com"
      },
      "urls": {
        "dashboard": "https://app.example.com/dashboard",
        "unsubscribe": "https://app.example.com/email/unsubscribe/TOKEN_abc"
      }
    }
  }'
```

**Example — monthly invoice with full runtime context**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monthly invoice — Omar Farouk",
    "channel": "email",
    "template_id": "tmpl_monthly_invoice",
    "recipient_type": "user",
    "recipient_ref": "user_xyz789",
    "schedule_type": "recurring",
    "cron_expression": "0 10 1 * *",
    "max_runs": 12,
    "variables": {
      "user": {
        "full_name": "Omar Farouk"
      },
      "urls": {
        "invoice": "https://app.example.com/invoice/monthly",
        "payment": "https://app.example.com/pay/monthly",
        "cancel":  "https://app.example.com/subscription/cancel"
      }
    }
  }'
```

**Example — one-time welcome message**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Welcome email — Fatima Ali",
    "channel": "email",
    "template_id": "tmpl_welcome",
    "recipient_type": "user",
    "recipient_ref": "user_fat001",
    "schedule_type": "once",
    "run_at": "2024-02-01T10:00:00Z",
    "context": {
      "urls.dashboard":  "https://app.example.com/dashboard",
      "urls.onboarding": "https://app.example.com/onboarding"
    }
  }'
```

**Example — broadcast to all auth users (recurring)**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Weekly platform digest",
    "channel": "email",
    "template_id": "tmpl_weekly_digest",
    "recipient_type": "auth_users",
    "schedule_type": "recurring",
    "cron_expression": "0 9 * * 1",
    "timezone": "Africa/Nairobi",
    "context": {
      "urls.dashboard": "https://app.example.com/dashboard"
    }
  }'
```

For `auth_users` and `device_users`, the backend resolves the recipient list at execution time. Each recipient receives a personalized copy with their own `{{full_name}}`, `{{email}}`, and other auth fields injected automatically.

---

#### Get Schedule

```http
GET /v1/notifications/schedules/:id
X-API-Key: <key>
```

---

#### Update Schedule

```http
PATCH /v1/notifications/schedules/:id
X-API-Key: <key>
Content-Type: application/json
```

Updatable fields: `name`, `cron_expression`, `status` (pause/resume), `max_runs`, `variables`.

---

#### Delete / Cancel Schedule

```http
DELETE /v1/notifications/schedules/:id
X-API-Key: <key>
```

---

## External Application Guide — Schedule Integration

This section explains how external applications integrate with the Schedule Engine. The core principle is simple: **your application owns business data and URLs; the engine owns rendering and delivery.**

---

### What Your Application Provides

Your application sends only the runtime context — the values the engine cannot know on its own. You never send schedule execution data, timestamps, or system metadata. Those are generated by the engine automatically.

**You send:**

```json
{
  "variables": {
    "user": {
      "first_name": "Ahmed",
      "email": "ahmed@example.com"
    },
    "urls": {
      "dashboard":   "https://app.example.com/dashboard",
      "invoice":     "https://app.example.com/invoice/123",
      "payment":     "https://app.example.com/pay/123",
      "unsubscribe": "https://app.example.com/email/unsubscribe/TOKEN"
    },
    "invoice": {
      "number":   "INV-2024-0042",
      "amount":   "249.00",
      "currency": "USD"
    }
  }
}
```

**The engine generates automatically (you never send these):**

```
schedule.id             schedule.run_count      schedule.is_first_run
schedule.next_run_at    schedule.is_last_run     schedule.max_runs
time.today              time.month_name          time.quarter
meta.environment        meta.request_id          trigger.type
system.hostname         system.region            system.provider
```

---

### REST API

**Create a daily digest schedule:**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Daily digest — Ahmed",
    "channel": "email",
    "template_id": "00000000-0000-0000-0000-000000000001",
    "recipient_type": "user",
    "recipient_ref": "ahmed@example.com",
    "schedule_type": "recurring",
    "cron_expression": "0 8 * * *",
    "variables": {
      "user": {
        "first_name": "Ahmed"
      },
      "urls": {
        "dashboard":   "https://app.example.com/dashboard",
        "unsubscribe": "https://app.example.com/email/unsubscribe/TOKEN_ahmed"
      }
    }
  }'
```

The engine computes the first `next_run_at` from the cron expression automatically. No manual date calculation required.

**Create a monthly invoice schedule:**

```bash
curl -X POST https://api.superso.live/v1/notifications/schedules \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Monthly invoice — Omar",
    "channel": "email",
    "template_id": "00000000-0000-0000-0000-000000000002",
    "recipient_type": "user",
    "recipient_ref": "omar@example.com",
    "schedule_type": "recurring",
    "cron_expression": "0 10 1 * *",
    "max_runs": 12,
    "variables": {
      "user": {
        "full_name": "Omar Farouk"
      },
      "urls": {
        "invoice": "https://app.example.com/invoice/monthly/omar",
        "payment": "https://app.example.com/pay/monthly/omar",
        "cancel":  "https://app.example.com/subscription/cancel"
      }
    }
  }'
```

---

### Node.js

```typescript
import axios from 'axios';

const client = axios.create({
  baseURL: 'https://api.superso.live/v1/notifications',
  headers: { 'X-API-Key': process.env.SUPERSO_API_KEY },
});

// Create a weekly report schedule
await client.post('/schedules', {
  name: `Weekly report — ${user.email}`,
  channel: 'email',
  template_id: 'tmpl-weekly-report',
  recipient_type: 'user',
  recipient_ref: user.email,
  schedule_type: 'recurring',
  cron_expression: '0 9 * * 1', // every Monday at 9am
  variables: {
    user: {
      first_name: user.firstName,
      email: user.email,
    },
    urls: {
      report:      `https://app.example.com/reports/weekly/${user.id}`,
      dashboard:   `https://app.example.com/dashboard`,
      unsubscribe: `https://app.example.com/email/unsubscribe/${user.unsubscribeToken}`,
    },
  },
});
```

```typescript
// Cancel a schedule when the user unsubscribes
async function cancelSchedule(scheduleId: string): Promise<void> {
  await client.delete(`/schedules/${scheduleId}`);
}

// Update runtime context when user changes email
async function updateScheduleContext(scheduleId: string, newEmail: string): Promise<void> {
  await client.patch(`/schedules/${scheduleId}`, {
    variables: {
      user: { email: newEmail },
      // urls remain the same — only update what changed
    },
  });
}
```

---

### React / Next.js

```typescript
// lib/notifications.ts
const SUPERSO_API = process.env.NEXT_PUBLIC_SUPERSO_API_URL;
const API_KEY = process.env.SUPERSO_API_KEY; // server-side only

export async function createDailyDigest(user: User): Promise<string> {
  const res = await fetch(`${SUPERSO_API}/v1/notifications/schedules`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': API_KEY!,
    },
    body: JSON.stringify({
      name: `Daily digest — ${user.email}`,
      channel: 'inapp',
      template_id: process.env.TMPL_DAILY_DIGEST,
      recipient_type: 'user',
      recipient_ref: user.id,
      schedule_type: 'recurring',
      cron_expression: '0 8 * * *',
      variables: {
        user: {
          first_name: user.firstName,
          avatar: user.avatarUrl,
        },
        // No urls needed for in-app notifications
      },
    }),
  });

  const schedule = await res.json();
  return schedule.id;
}
```

```typescript
// app/api/schedules/route.ts — Next.js API route
import { createDailyDigest } from '@/lib/notifications';

export async function POST(request: Request) {
  const { userId } = await request.json();
  const user = await db.users.findUnique({ where: { id: userId } });

  const scheduleId = await createDailyDigest(user);

  // Store schedule ID so you can cancel it later
  await db.users.update({
    where: { id: userId },
    data: { digestScheduleId: scheduleId },
  });

  return Response.json({ scheduleId });
}
```

---

### Flutter (Dart)

```dart
import 'package:http/http.dart' as http;
import 'dart:convert';

class NotificationScheduleService {
  final String _baseUrl;
  final String _apiKey;

  NotificationScheduleService({
    required String baseUrl,
    required String apiKey,
  })  : _baseUrl = baseUrl,
        _apiKey = apiKey;

  /// Creates a recurring schedule for a user.
  /// The application supplies only the runtime context (urls, user data).
  /// Engine context (schedule.*, time.*, meta.*) is generated automatically.
  Future<String> createSubscriptionReminder({
    required String userEmail,
    required String userName,
    required String dashboardUrl,
    required String cancelUrl,
    required String templateId,
  }) async {
    final response = await http.post(
      Uri.parse('$_baseUrl/v1/notifications/schedules'),
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': _apiKey,
      },
      body: jsonEncode({
        'name': 'Subscription reminder — $userEmail',
        'channel': 'email',
        'template_id': templateId,
        'recipient_type': 'user',
        'recipient_ref': userEmail,
        'schedule_type': 'recurring',
        'cron_expression': '0 10 * * *', // daily at 10am
        'variables': {
          'user': {
            'full_name': userName,
            'email': userEmail,
          },
          'urls': {
            'dashboard': dashboardUrl,
            'cancel': cancelUrl,
          },
        },
      }),
    );

    if (response.statusCode != 201) {
      throw Exception('Failed to create schedule: ${response.body}');
    }

    final data = jsonDecode(response.body) as Map<String, dynamic>;
    return data['id'] as String;
  }

  /// Cancels a schedule by ID.
  Future<void> cancelSchedule(String scheduleId) async {
    await http.delete(
      Uri.parse('$_baseUrl/v1/notifications/schedules/$scheduleId'),
      headers: {'X-API-Key': _apiKey},
    );
  }
}
```

---

### Go

```go
package notifications

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

type ScheduleClient struct {
    BaseURL string
    APIKey  string
}

type CreateSchedulePayload struct {
    Name           string                 `json:"name"`
    Channel        string                 `json:"channel"`
    TemplateID     string                 `json:"template_id"`
    RecipientType  string                 `json:"recipient_type"`
    RecipientRef   string                 `json:"recipient_ref"`
    ScheduleType   string                 `json:"schedule_type"`
    CronExpression string                 `json:"cron_expression,omitempty"`
    MaxRuns        *int                   `json:"max_runs,omitempty"`
    Variables      map[string]interface{} `json:"variables,omitempty"`
}

func (c *ScheduleClient) CreateMonthlyBilling(userEmail, userName, invoiceURL, paymentURL, templateID string, maxRuns int) (string, error) {
    payload := CreateSchedulePayload{
        Name:           "Monthly billing — " + userEmail,
        Channel:        "email",
        TemplateID:     templateID,
        RecipientType:  "user",
        RecipientRef:   userEmail,
        ScheduleType:   "recurring",
        CronExpression: "0 10 1 * *", // 1st of every month at 10am
        MaxRuns:        &maxRuns,
        Variables: map[string]interface{}{
            "user": map[string]interface{}{
                "full_name": userName,
                "email":     userEmail,
            },
            // The engine fills schedule.run_count, schedule.next_run_at,
            // time.month_name, time.year automatically.
            "urls": map[string]interface{}{
                "invoice": invoiceURL,
                "payment": paymentURL,
            },
        },
    }

    body, _ := json.Marshal(payload)
    req, _ := http.NewRequest(http.MethodPost, c.BaseURL+"/v1/notifications/schedules", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("X-API-Key", c.APIKey)

    resp, err := http.DefaultClient.Do(req)
    if err != nil || resp.StatusCode != 201 {
        return "", fmt.Errorf("create schedule failed: status %d", resp.StatusCode)
    }

    var result struct {
        ID string `json:"id"`
    }
    json.NewDecoder(resp.Body).Decode(&result)
    return result.ID, nil
}
```

---

### URL Construction Best Practices

The engine never constructs URLs. Your application always builds the complete URL before sending it.

**Correct pattern — application builds full URLs:**

```typescript
// Your backend builds the URL with all parameters
const scheduleVariables = {
  urls: {
    invoice:     `https://app.example.com/invoice/${invoiceId}`,
    payment:     `https://app.example.com/pay/${invoiceId}?token=${paymentToken}`,
    cancel:      `https://app.example.com/subscription/cancel?user=${userId}`,
    unsubscribe: `https://app.example.com/email/unsubscribe/${unsubToken}`,
  },
};
```

**Wrong — do not pass partial URLs expecting the engine to complete them:**

```typescript
// NEVER do this
const scheduleVariables = {
  invoice_id: '123',          // ❌ engine doesn't know your URL format
  user_id: 'user_abc',        // ❌ engine doesn't build URLs from IDs
};
```

**Wrong — do not use engine-owned keys as URL containers:**

```typescript
// NEVER do this
const scheduleVariables = {
  schedule: {                    // ❌ engine-owned namespace — will be overwritten
    dashboard_url: '...',
    invoice_url: '...',
  },
};
```

---

### Template Design for Schedules

Templates for scheduled notifications should use both engine context and runtime context. Design them so they degrade gracefully when optional runtime context is absent.

**Template combining engine + runtime context:**

```
Subject: Your {{time.month_name}} statement — Run {{schedule.run_count}} of {{schedule.max_runs}}

Hi {{user.first_name}},

Your {{time.month_name}} {{time.year}} statement is ready.

Generated:    {{time.today}}
Quarter:      Q{{time.quarter}} {{time.year}}
Billing run:  {{schedule.run_count}} of {{schedule.max_runs}}

View your statement:
{{urls.invoice}}

Pay now:
{{urls.payment}}

Next billing: {{schedule.next_run_at}}

—
{{app.name}} · {{app.support_email}}
Unsubscribe: {{urls.unsubscribe}}
```

**Template using only engine context (no runtime context needed):**

```
Subject: Your {{time.month_name}} summary

Hi,

Your automated {{time.month_name}} {{time.year}} summary has been generated.

Run {{schedule.run_count}} of {{schedule.max_runs}}.
Next run: {{schedule.next_run_at}}.

Generated: {{time.iso8601}}
Environment: {{meta.environment}}
```

---

### Lifecycle — What Happens When a Schedule Fires

```
1. Schedule Runner polls every 60 seconds
   └─ Finds schedules with status='active' AND next_run_at <= NOW()

2. For each due schedule, ExecuteSchedule runs:

   a. Engine Context generated automatically
      schedule.id, schedule.run_count, schedule.is_first_run, ...
      time.today, time.month_name, time.quarter, ...
      meta.environment, meta.request_id, trigger.type, ...

   b. Runtime Context loaded from schedule.variables
      (your application's urls.*, user.*, invoice.*, etc.)

   c. Deep Merge
      runtime (base) + engine (overlay) → merged context
      Engine-owned keys always win — cannot be spoofed

   d. Flatten
      {"user": {"first_name": "Ahmed"}} → {"user.first_name": "Ahmed"}

   e. Template rendered
      {{user.first_name}} → "Ahmed"
      {{schedule.run_count}} → "3"
      {{time.month_name}} → "January"
      {{urls.invoice}} → "https://app.example.com/invoice/123"

   f. Provider sends rendered subject + body
      Push · Email · SMS · In-App

   g. Delivery logged to notification_logs

   h. Schedule state updated
      run_count++, last_run_at=now, next_run_at=next cron tick
      status=completed if max_runs reached
```

---

## Queue

The Notification Queue is the **single source of truth** for every notification delivery in the system. Every notification — whether sent via `/send`, `/trigger`, a schedule, or a broadcast — passes through the queue before being dispatched to a provider. The queue worker picks up items, calls the provider, records the result, and writes the final log entry.

### Queue Architecture

```
External App / Event / Schedule / Broadcast
              │
              ▼
      Template Rendering
      (context → subject + body)
              │
              ▼
      Queue (status: PENDING)
      notification_queue row created
              │
              ▼
      Queue Worker polls every N seconds
              │
              ▼
      Processing (status: PROCESSING)
      started_at recorded, worker_id assigned
              │
              ▼
      Provider API Call
      FCM / Resend / Africa's Talking / Hormuud / In-App
              │
        ┌─────┴─────┐
        ▼           ▼
    Success       Failure
    COMPLETED     attempts < max_attempts?
    log written      │
    analytics       Yes → backoff delay → PENDING (retry)
    updated         No  → FAILED (no more retries)
                         log written with last_error
                         analytics updated
```

The queue decouples your application from provider latency. A call to `/trigger` returns in under 50ms regardless of whether the email provider takes 800ms to respond.

---

### Queue Item Fields

Every queue item has the following fields:

| Field | Type | Description |
|---|---|---|
| `id` | uuid | Unique queue item ID |
| `project_id` | uuid | The project this item belongs to |
| `log_id` | uuid \| null | The `notification_logs` entry created after delivery. Null until delivery completes |
| `channel` | string | Delivery channel: `push` · `email` · `sms` · `inapp` |
| `provider` | string | Provider that will handle delivery: `fcm` · `resend` · `africastalking` · `hormuud` · `inapp` |
| `recipient_id` | string | Your application's user ID |
| `recipient_ref` | string | Resolved delivery address (email, phone, FCM token) |
| `subject` | string | Rendered notification subject / push title |
| `body` | string | Rendered notification body |
| `template_id` | uuid \| null | Template used to render this item. Null if sent without a template |
| `template_name` | string | Human-readable template name |
| `template_slug` | string | Template slug identifier |
| `event_id` | uuid \| null | Source event ID if triggered via an event |
| `event_key` | string | Source event key (e.g. `user.registered`) |
| `schedule_id` | uuid \| null | Source schedule ID if triggered by a schedule |
| `broadcast_id` | uuid \| null | Source broadcast ID if part of a broadcast |
| `source` | string | What created this item. See [Queue Sources](#queue-sources) |
| `payload` | object | Raw context/payload passed at send time |
| `status` | string | Current item status. See [Queue Statuses](#queue-statuses) |
| `attempts` | integer | Number of delivery attempts made so far |
| `max_attempts` | integer | Maximum allowed attempts. Configurable in Notification Settings (default: 3) |
| `next_attempt_at` | ISO 8601 | When the worker will next attempt delivery. Set by backoff logic |
| `started_at` | ISO 8601 \| null | When the worker began processing this item |
| `completed_at` | ISO 8601 \| null | When the item reached a terminal status (completed/failed/cancelled) |
| `worker_id` | string | ID of the worker instance that last processed this item |
| `execution_time_ms` | integer | Time the provider call took in milliseconds |
| `provider_response` | string | Provider's response ID or message (e.g. Resend message ID) |
| `last_error` | string | Error message from the most recent failed attempt |
| `scheduled_for` | ISO 8601 \| null | If set, the item will not be processed until this time |
| `retry_delay_secs` | integer | Seconds to wait before the next retry attempt |
| `created_at` | ISO 8601 | When the queue item was created |
| `updated_at` | ISO 8601 | When the queue item was last modified |

---

### Queue Statuses

| Status | Description | Transitions |
|---|---|---|
| `pending` | Item is waiting to be picked up by the worker | → `processing` when the worker claims it |
| `processing` | Worker has claimed the item and is calling the provider | → `completed` on success · → `pending` on retry · → `failed` when max attempts reached |
| `completed` | Delivery succeeded. Provider accepted the notification | Terminal. `log_id` is populated |
| `failed` | All retry attempts exhausted. Delivery permanently failed | Terminal. `last_error` contains the reason |
| `cancelled` | Item was manually cancelled before delivery | Terminal. Worker will not process this item |

---

### Queue Sources

The `source` field identifies what created the queue item:

| Source | Description |
|---|---|
| `manual` | Created directly via `POST /v1/notifications/send` |
| `event` | Created by `POST /v1/notifications/trigger` when an event fired |
| `schedule` | Created by the schedule runner at the configured cron time |
| `broadcast` | Created as part of a `POST /v1/notifications/broadcast` batch |
| `sdk` | Created by an SDK client using the client-side send API |
| `api` | Created via the REST API with an explicit source override |
| `system` | Created by the engine itself (e.g., test sends, retries initiated internally) |

---

### Retry System

Failed deliveries are retried automatically with exponential backoff. The `max_attempts` limit is configurable per project in **Notification Settings**.

**Default backoff schedule:**

| Attempt | Delay before next retry |
|---|---|
| 1 (first failure) | 30 seconds |
| 2 | 5 minutes |
| 3+ | 30 minutes |

After `max_attempts` failures, the item is marked `failed` and no further retries occur. The `last_error` field contains the final error from the provider.

**Configuration** — in Notification Settings:
- `max_retries` — how many attempts are allowed (default: 3)
- `retry_delay_seconds` — base delay in seconds (backoff multiplied per attempt)

Items marked `failed` can only be re-queued by re-triggering the source (e.g., calling `/trigger` again) or by a system administrator.

---

## Queue — REST API Reference

> **Note:** The queue REST API is for monitoring and management. Notifications enter the queue automatically when you call `/send`, `/trigger`, `/broadcast`, or schedule a delivery. You do not enqueue items directly.

### 1. List Queue Items

```http
GET /v1/notifications/queue
X-API-Key: <key>
```

**Query parameters**

| Param | Type | Default | Description |
|---|---|---|---|
| `status` | string | all | Filter: `pending` · `processing` · `completed` · `failed` · `cancelled` |
| `channel` | string | all | Filter: `push` · `email` · `sms` · `inapp` |
| `source` | string | all | Filter: `manual` · `broadcast` · `event` · `schedule` · `sdk` · `api` · `system` |
| `provider` | string | all | Filter: `fcm` · `resend` · `africastalking` · `hormuud` · `inapp` |
| `template_id` | uuid | — | Filter by template |
| `search` | string | — | Full-text search across subject, body, and recipient fields |
| `date_from` | ISO 8601 | — | Return items created at or after this timestamp |
| `date_to` | ISO 8601 | — | Return items created at or before this timestamp |
| `sort_by` | string | `created_at` | Column to sort by: `created_at` · `started_at` · `completed_at` · `status` · `attempts` · `channel` |
| `sort_dir` | string | `desc` | Sort direction: `asc` · `desc` |
| `limit` | integer | `25` | Max 200 |
| `offset` | integer | `0` | Pagination offset |

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "id": "q_xxxxxxxxxxxxxxxx",
        "project_id": "proj_xxx",
        "log_id": null,
        "channel": "email",
        "provider": "resend",
        "recipient_id": "user_abc123",
        "recipient_ref": "ahmed@example.com",
        "subject": "Welcome to School App, Ahmed Hassan!",
        "body": "Hi Ahmed Hassan, your account is ready...",
        "template_id": "tmpl_xxxxxxxx",
        "template_name": "Registration Success",
        "template_slug": "register-success",
        "event_id": "ev_xxxxxxxx",
        "event_key": "user.registered",
        "schedule_id": null,
        "broadcast_id": null,
        "source": "event",
        "payload": { "user": { "full_name": "Ahmed Hassan" } },
        "status": "pending",
        "attempts": 0,
        "max_attempts": 3,
        "next_attempt_at": "2025-01-15T10:00:05Z",
        "started_at": null,
        "completed_at": null,
        "worker_id": "",
        "execution_time_ms": 0,
        "provider_response": "",
        "last_error": "",
        "scheduled_for": null,
        "retry_delay_secs": 30,
        "created_at": "2025-01-15T10:00:00Z",
        "updated_at": "2025-01-15T10:00:00Z"
      }
    ],
    "total": 342,
    "limit": 25,
    "offset": 0
  }
}
```

**Examples**

```bash
# List pending items
curl "https://api.superso.live/v1/notifications/queue?status=pending" \
  -H "X-API-Key: sk_live_xxx"

# List failed email items
curl "https://api.superso.live/v1/notifications/queue?status=failed&channel=email&limit=50" \
  -H "X-API-Key: sk_live_xxx"

# Search for a specific recipient
curl "https://api.superso.live/v1/notifications/queue?search=ahmed@example.com" \
  -H "X-API-Key: sk_live_xxx"
```

```ts
// TypeScript
const res = await fetch(
  `${BASE}/queue?status=pending&limit=25`,
  { headers: { "X-API-Key": KEY } }
);
const { data } = await res.json();
console.log(`${data.total} pending items`);
```

```go
// Go
resp, _ := http.Get(base + "/queue?status=pending&limit=25")
// parse JSON response
```

```dart
// Flutter/Dart
final res = await http.get(
  Uri.parse('$base/queue?status=pending&limit=25'),
  headers: {'X-API-Key': apiKey},
);
```

---

### 2. Get Queue Item

```http
GET /v1/notifications/queue/:id
X-API-Key: <key>
```

Returns a single queue item with all fields. Same shape as a list item.

**Errors**

| HTTP | Description |
|---|---|
| 404 | No queue item with this ID in the project |

**Example**

```bash
curl "https://api.superso.live/v1/notifications/queue/q_xxxxxxxx" \
  -H "X-API-Key: sk_live_xxx"
```

---

### 3. Get Queue Statistics

Aggregated counts across all queue items for this project.

```http
GET /v1/notifications/queue/statistics
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "data": {
    "pending": 5,
    "processing": 2,
    "completed": 1234,
    "failed": 12,
    "cancelled": 3,
    "total": 1256,
    "by_channel": {
      "push":  800,
      "email": 300,
      "sms":   100,
      "inapp": 56
    },
    "by_source": {
      "event":    700,
      "schedule": 400,
      "manual":   156
    },
    "by_provider": {
      "fcm":            800,
      "resend":         300,
      "africastalking": 100,
      "inapp":          56
    }
  }
}
```

**What each statistic means:**

| Field | Description |
|---|---|
| `pending` | Items waiting to be processed. High numbers suggest the worker is slow or stopped |
| `processing` | Items currently being processed. Should be low (< 10 normally) |
| `completed` | Successfully delivered items. Lifetime total |
| `failed` | Items that exhausted all retry attempts. Require investigation |
| `cancelled` | Items cancelled before delivery |
| `total` | Sum of all statuses |
| `by_channel` | Total items per delivery channel |
| `by_source` | Total items per originating source |
| `by_provider` | Total items per delivery provider |

**Monitoring recommendation** — poll this endpoint every 30 seconds in your monitoring system. Alert when:
- `failed` is increasing rapidly
- `pending` > 100 and not decreasing (worker may be stuck)
- `processing` is persistently > 20 (worker overloaded)

```ts
// TypeScript — polling example
async function monitorQueue(apiKey: string, baseUrl: string) {
  const res = await fetch(`${baseUrl}/queue/statistics`, {
    headers: { "X-API-Key": apiKey }
  });
  const { data } = await res.json();
  if (data.failed > 0) {
    console.warn(`${data.failed} failed queue items need attention`);
  }
  if (data.pending > 100) {
    console.warn(`Queue backlog: ${data.pending} pending items`);
  }
  return data;
}
```

---

### 4. Get Worker Status

Returns the current state of the queue worker process.

```http
GET /v1/notifications/queue/worker
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "data": {
    "running": true,
    "worker_id": "host-abc123-pid-9823",
    "started_at": "2025-01-15T08:00:00Z",
    "last_heartbeat": "2025-01-15T10:29:55Z",
    "processed_total": 5000,
    "processed_since_start": 120,
    "currently_processing": 3
  }
}
```

**Worker fields:**

| Field | Description |
|---|---|
| `running` | `true` if the worker is active and sending heartbeats |
| `worker_id` | Unique identifier for this worker process (host + PID). Changes on restart |
| `started_at` | When this worker process started |
| `last_heartbeat` | Last time the worker wrote a heartbeat record. Use this to detect stale workers |
| `processed_total` | Lifetime count of items processed by this worker instance |
| `processed_since_start` | Count since the current process started |
| `currently_processing` | Items the worker is actively processing right now |

**Heartbeat interval:** The worker writes a heartbeat every 10 seconds. If `last_heartbeat` is older than 30 seconds, the worker may be hanging or crashed.

**What to do if the worker is offline:**
1. Check your server logs for panic or OOM errors
2. Restart the Superso Core service
3. The worker will resume processing pending items from where it left off — no items are lost
4. Items whose `status` is `processing` from a crashed worker will be reclaimed and retried automatically after a timeout

---

### 5. Get Queue History

Returns completed, failed, and cancelled items. Useful for audit and debugging.

```http
GET /v1/notifications/queue/history
X-API-Key: <key>
```

Accepts the same query parameters as `GET /queue`. Response shape is identical.

Only returns items with status `completed`, `failed`, or `cancelled`. Active items (`pending`, `processing`) are excluded.

**Example**

```bash
# Last 50 failed items in the past day
curl "https://api.superso.live/v1/notifications/queue/history?status=failed&limit=50&date_from=2025-01-14" \
  -H "X-API-Key: sk_live_xxx"
```

---

### 6. Cancel Queue Item

Cancel a `pending` or `processing` queue item. The worker will not attempt delivery.

```http
DELETE /v1/notifications/queue/:id
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "message": "queue item cancelled"
}
```

**Errors**

| HTTP | Description |
|---|---|
| 404 | No queue item with this ID in the project |
| 422 | Item is already in a terminal status (`completed`, `failed`, `cancelled`) |

**Example**

```bash
curl -X DELETE "https://api.superso.live/v1/notifications/queue/q_xxxxxxxx" \
  -H "X-API-Key: sk_live_xxx"
```

```ts
// TypeScript
await fetch(`${BASE}/queue/${itemId}`, {
  method: "DELETE",
  headers: { "X-API-Key": KEY }
});
```

```dart
// Flutter/Dart
await http.delete(
  Uri.parse('$base/queue/$itemId'),
  headers: {'X-API-Key': apiKey},
);
```

---

## Queue — Filters and Pagination

### Filter Parameters Reference

All filter parameters are optional. Omitted parameters return all items.

```
GET /v1/notifications/queue
  ?status=failed           # pending | processing | completed | failed | cancelled
  &channel=email           # push | email | sms | inapp
  &source=event            # manual | broadcast | event | schedule | sdk | api | system
  &provider=resend         # fcm | resend | africastalking | hormuud | inapp
  &template_id=tmpl_xxx    # UUID of a specific template
  &search=ahmed            # searches subject, body, recipient_ref, recipient_id
  &date_from=2025-01-01    # ISO 8601 or YYYY-MM-DD
  &date_to=2025-01-31
  &sort_by=created_at      # created_at | started_at | completed_at | status | attempts | channel
  &sort_dir=desc           # asc | desc
  &limit=25                # 1–200
  &offset=0                # pagination offset
```

### Pagination

The response includes `total`, `limit`, and `offset`. To page through results:

```ts
async function fetchAllFailed(apiKey: string, baseUrl: string): Promise<QueueItem[]> {
  const all: QueueItem[] = [];
  let offset = 0;
  const limit = 100;

  while (true) {
    const res = await fetch(
      `${baseUrl}/queue?status=failed&limit=${limit}&offset=${offset}`,
      { headers: { "X-API-Key": apiKey } }
    );
    const { data } = await res.json();
    all.push(...(data.items ?? []));
    if (offset + limit >= data.total) break;
    offset += limit;
  }
  return all;
}
```

### Search Behavior

The `search` parameter performs a case-insensitive substring match across:
- `subject`
- `body`
- `recipient_ref` (email address, phone number, FCM token)
- `recipient_id` (your application's user ID)

Search does not match against `last_error`, `provider_response`, or payload fields.

---

## Queue — Integration Examples

### 1. Send a notification and monitor its queue status

```ts
// TypeScript — send then poll for completion
async function sendAndMonitor(
  apiKey: string,
  baseUrl: string,
  recipientId: string,
): Promise<{ status: string; log_id: string | null }> {

  // Trigger the event
  const triggerRes = await fetch(`${baseUrl}/trigger`, {
    method: "POST",
    headers: { "X-API-Key": apiKey, "Content-Type": "application/json" },
    body: JSON.stringify({
      event_key: "user.registered",
      recipient_id: recipientId,
      context: {
        user: { full_name: "Ahmed Hassan", email: "ahmed@example.com" },
        app:  { name: "School App" },
        urls: { verify: "https://school.app/verify?token=abc123" },
      },
    }),
  });
  const trigger = await triggerRes.json();
  const deliveries: Array<{ queue_id?: string }> = trigger.data?.deliveries ?? [];
  const queueId = deliveries[0]?.queue_id;
  if (!queueId) throw new Error("No queue ID in response");

  // Poll until terminal status
  for (let i = 0; i < 30; i++) {
    await new Promise(r => setTimeout(r, 2000));
    const pollRes = await fetch(`${baseUrl}/queue/${queueId}`, {
      headers: { "X-API-Key": apiKey }
    });
    const { data } = await pollRes.json();
    if (["completed", "failed", "cancelled"].includes(data.status)) {
      return { status: data.status, log_id: data.log_id };
    }
  }
  throw new Error("Timed out waiting for queue completion");
}
```

---

### 2. Building a queue dashboard (auto-refresh)

```ts
// TypeScript — queue dashboard with auto-refresh
import { useState, useEffect, useCallback } from "react";

interface QueueDashboardState {
  items: QueueItem[];
  stats: QueueStatistics;
  worker: WorkerStatus;
}

function useQueueDashboard(apiKey: string, baseUrl: string) {
  const [state, setState] = useState<QueueDashboardState | null>(null);
  const [statusFilter, setStatusFilter] = useState<string>("");
  const [autoRefresh, setAutoRefresh] = useState(true);

  const load = useCallback(async () => {
    const [itemsRes, statsRes, workerRes] = await Promise.all([
      fetch(`${baseUrl}/queue?status=${statusFilter}&limit=25`, {
        headers: { "X-API-Key": apiKey }
      }),
      fetch(`${baseUrl}/queue/statistics`, { headers: { "X-API-Key": apiKey } }),
      fetch(`${baseUrl}/queue/worker`,     { headers: { "X-API-Key": apiKey } }),
    ]);
    const [items, stats, worker] = await Promise.all([
      itemsRes.json(),
      statsRes.json(),
      workerRes.json(),
    ]);
    setState({
      items:  items.data?.items ?? [],
      stats:  stats.data,
      worker: worker.data,
    });
  }, [apiKey, baseUrl, statusFilter]);

  useEffect(() => { load(); }, [load]);

  useEffect(() => {
    if (!autoRefresh) return;
    const interval = setInterval(load, 5000);
    return () => clearInterval(interval);
  }, [autoRefresh, load]);

  return { state, statusFilter, setStatusFilter, autoRefresh, setAutoRefresh, refresh: load };
}
```

---

### 3. Handling failed notifications

```ts
// TypeScript — check for failures and alert
async function auditFailures(apiKey: string, baseUrl: string): Promise<void> {
  const res = await fetch(
    `${baseUrl}/queue?status=failed&sort_by=created_at&sort_dir=desc&limit=10`,
    { headers: { "X-API-Key": apiKey } }
  );
  const { data } = await res.json();

  for (const item of data.items ?? []) {
    console.error([
      `FAILED: ${item.channel} to ${item.recipient_ref}`,
      `  Source:   ${item.source} / ${item.event_key || item.broadcast_id || "direct"}`,
      `  Template: ${item.template_name || "none"}`,
      `  Attempts: ${item.attempts}/${item.max_attempts}`,
      `  Error:    ${item.last_error}`,
      `  Created:  ${item.created_at}`,
    ].join("\n"));
  }
}
```

---

### 4. Flutter — monitor queue status after send

```dart
// Flutter/Dart
class QueueMonitor {
  final String apiKey;
  final String baseUrl;

  QueueMonitor({required this.apiKey, required this.baseUrl});

  Future<Map<String, dynamic>> getStatistics() async {
    final res = await http.get(
      Uri.parse('$baseUrl/queue/statistics'),
      headers: {'X-API-Key': apiKey},
    );
    final body = jsonDecode(res.body);
    return body['data'] as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> getItem(String queueId) async {
    final res = await http.get(
      Uri.parse('$baseUrl/queue/$queueId'),
      headers: {'X-API-Key': apiKey},
    );
    final body = jsonDecode(res.body);
    return body['data'] as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> pollUntilDone(
    String queueId, {
    int maxAttempts = 15,
    Duration interval = const Duration(seconds: 2),
  }) async {
    for (int i = 0; i < maxAttempts; i++) {
      final item = await getItem(queueId);
      final status = item['status'] as String;
      if (['completed', 'failed', 'cancelled'].contains(status)) {
        return item;
      }
      await Future.delayed(interval);
    }
    throw TimeoutException('Queue item did not complete in time');
  }

  Future<void> cancelItem(String queueId) async {
    await http.delete(
      Uri.parse('$baseUrl/queue/$queueId'),
      headers: {'X-API-Key': apiKey},
    );
  }
}

// Usage
final monitor = QueueMonitor(apiKey: apiKey, baseUrl: baseUrl);
final stats = await monitor.getStatistics();
print('Pending: ${stats['pending']}, Failed: ${stats['failed']}');
```

---

## Devices

Manage push device tokens for FCM (Android/Web) and APNs (iOS).

### Register Device

Registers a device token or updates it if the token already exists (upsert).

```http
POST /v1/notifications/devices
X-API-Key: <key>
Content-Type: application/json
```

**Body**

| Field | Type | Required | Description |
|---|---|---|---|
| `user_id` | string | ✓ | Your application's user ID |
| `device_token` | string | ✓ | FCM registration token or APNs device token |
| `platform` | string | ✓ | `android` · `ios` · `web` |
| `provider` | string | | `fcm` · `apns` (auto-detected if omitted) |
| `app_version` | string | | App version string |
| `device_model` | string | | Device model identifier |

**Example**

```bash
curl -X POST https://api.superso.live/v1/notifications/devices \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_abc123",
    "device_token": "APA91bHPRg...",
    "platform": "android",
    "provider": "fcm",
    "app_version": "2.4.1"
  }'
```

---

### List Devices

```http
GET /v1/notifications/devices?user_id=<id>&limit=50&offset=0
X-API-Key: <key>
```

| Query param | Description |
|---|---|
| `user_id` | Filter by user |
| `limit` | Max 200 (default 50) |
| `offset` | Pagination offset |

---

### Update Device

Update a device token (e.g. after FCM token rotation) or metadata.

```http
PATCH /v1/notifications/devices/:deviceId
X-API-Key: <key>
Content-Type: application/json
```

**Body** — all fields optional; empty strings are ignored

| Field | Type | Description |
|---|---|---|
| `device_token` | string | New FCM/APNs token |
| `app_version` | string | Updated app version |
| `device_model` | string | Updated device model |

---

### Unregister Device

```http
DELETE /v1/notifications/devices/:deviceId
X-API-Key: <key>
```

Marks the device as inactive. Future push sends to this user will skip it.

---

## Preferences

Per-user notification preferences control which channels a user has opted in to, their quiet hours, delivery frequency, and sound and badge settings.

The preferences API supports two access modes:

| Mode | Endpoint | Use case |
|---|---|---|
| **Project-wide (explicit)** | `GET /v1/notifications/preferences/all` | Admin Dashboard — unambiguous project-wide listing, no `user_id` ever required |
| **Project-wide (flexible)** | `GET /v1/notifications/preferences` (no `user_id`) | Administrators listing all users' preferences |
| **User-specific** | `GET /v1/notifications/preferences?user_id=<id>` or `GET /v1/notifications/preferences/users/<id>` | Fetching or editing a single user's preferences |

The `/all` endpoint is the recommended path for the Admin Dashboard. It makes the intent explicit and can never accidentally return a single-user view.

---

### List Preferences — All Users (`/all`)

Returns preferences for **every user** in the project who has a saved record. No `user_id` is accepted or required.

**Intended for:** Admin Dashboard and project-wide administrative tooling.

```http
GET /v1/notifications/preferences/all
X-API-Key: <key>
```

| Query param | Type | Default | Description |
|---|---|---|---|
| `search` | string | — | Filter by user_id substring (case-insensitive) |
| `channel` | string | — | One of `inapp`, `email`, `sms`, `push` |
| `enabled` | bool string | — | `true` = channel enabled, `false` = channel disabled (requires `channel`) |
| `limit` | int | `50` | Max 200 |
| `offset` | int | `0` | Pagination offset |

**Examples**

```http
# All users with saved preferences
GET /v1/notifications/preferences/all
X-API-Key: sk_live_abc123

# Users with email disabled
GET /v1/notifications/preferences/all?channel=email&enabled=false
X-API-Key: sk_live_abc123

# Search by user ID prefix
GET /v1/notifications/preferences/all?search=user_abc
X-API-Key: sk_live_abc123

# Second page
GET /v1/notifications/preferences/all?limit=20&offset=40
X-API-Key: sk_live_abc123
```

**Response**

```json
{
  "success": true,
  "message": "preferences retrieved",
  "data": {
    "items": [
      {
        "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
        "user_id": "user_abc123",
        "project_id": "proj_xyz",
        "receive_notifications": true,
        "inapp_enabled": true,
        "email_enabled": false,
        "sms_enabled": true,
        "push_enabled": true,
        "timezone": "America/New_York",
        "delivery_frequency": "immediately",
        "quiet_hours_enabled": false,
        "quiet_hours_start": null,
        "quiet_hours_end": null,
        "updated_at": "2025-01-15T10:30:00Z",
        "created_at": "2024-11-01T08:00:00Z"
      }
    ],
    "total": 142,
    "limit": 50,
    "offset": 0
  }
}
```

**Response schema**

| Field | Type | Description |
|---|---|---|
| `data.items` | array | Page of preference records |
| `data.total` | int | Total records matching the filter (across all pages) |
| `data.limit` | int | Page size used |
| `data.offset` | int | Offset used |

**Preference item fields**

| Field | Type | Description |
|---|---|---|
| `id` | UUID | Unique preference record ID |
| `user_id` | string | User this preference record belongs to |
| `project_id` | UUID | Project the record belongs to |
| `receive_notifications` | bool | Master on/off switch for all notifications |
| `inapp_enabled` | bool | In-app inbox channel enabled |
| `email_enabled` | bool | Email channel enabled |
| `sms_enabled` | bool | SMS channel enabled |
| `push_enabled` | bool | Push notification channel enabled |
| `timezone` | string | IANA timezone (e.g. `America/New_York`) |
| `delivery_frequency` | string | `immediately`, `hourly_digest`, `daily_digest`, `weekly_digest` |
| `quiet_hours_enabled` | bool | Whether quiet hours are active |
| `quiet_hours_start` | string \| null | Quiet period start time (`HH:MM`, 24-hour) |
| `quiet_hours_end` | string \| null | Quiet period end time (`HH:MM`, 24-hour) |
| `updated_at` | ISO 8601 | Last time the record was modified |
| `created_at` | ISO 8601 | When the record was first saved |

> **Note:** Only users who have customised their preferences appear in this list. Users who have never changed their preferences are not returned here — use the user-specific endpoint (`GET /v1/notifications/preferences?user_id=<id>`) to retrieve factory defaults for any individual user.

---

### List Preferences — Project-wide (Admin)

Returns preferences for **all users** in the project who have a saved preferences record.

```http
GET /v1/notifications/preferences
X-API-Key: <key>
```

| Query param | Type | Default | Description |
|---|---|---|---|
| `search` | string | — | Filter by user_id substring (case-insensitive) |
| `channel` | string | — | One of `inapp`, `email`, `sms`, `push` |
| `enabled` | bool string | — | `true` = channel enabled, `false` = channel disabled (requires `channel`) |
| `limit` | int | `50` | Max 200 |
| `offset` | int | `0` | Pagination offset |

**Examples**

```http
# All users who have preferences saved
GET /v1/notifications/preferences

# Users with email disabled
GET /v1/notifications/preferences?channel=email&enabled=false

# Users with push enabled
GET /v1/notifications/preferences?channel=push&enabled=true

# Search by user ID prefix
GET /v1/notifications/preferences?search=user_abc

# Paginate
GET /v1/notifications/preferences?limit=20&offset=40
```

**Response**

```json
{
  "success": true,
  "data": {
    "items": [
      {
        "user_id": "user_abc123",
        "receive_notifications": true,
        "inapp_enabled": true,
        "push_enabled": true,
        "email_enabled": false,
        "sms_enabled": true,
        "delivery_frequency": "immediately",
        "updated_at": "2025-01-15T10:30:00Z"
      }
    ],
    "total": 142,
    "limit": 50,
    "offset": 0
  }
}
```

> **Note:** Users who have never customised their preferences will not appear in this list. Use the user-specific endpoint to get default values for any user.

---

### Get Preferences — User-specific

Two equivalent ways to fetch a single user's preferences. If the user has no saved record, factory defaults are returned.

**Option A — query parameter**

```http
GET /v1/notifications/preferences?user_id=user_abc123
X-API-Key: <key>
```

**Option B — URL parameter**

```http
GET /v1/notifications/preferences/users/user_abc123
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "data": {
    "user_id": "user_abc123",
    "receive_notifications": true,
    "inapp_enabled": true,
    "push_enabled": true,
    "email_enabled": false,
    "sms_enabled": true,
    "quiet_hours_enabled": false,
    "quiet_hours_start": "22:00",
    "quiet_hours_end": "07:00",
    "timezone": "UTC",
    "delivery_frequency": "immediately",
    "sound_settings": "default",
    "badge_enabled": true,
    "updated_at": "2025-01-15T10:30:00Z"
  }
}
```

---

### Update Preferences

```http
PATCH /v1/notifications/preferences
X-API-Key: <key>
Content-Type: application/json
```

All fields are optional — only supplied fields are updated (PATCH semantics).

| Field | Type | Description |
|---|---|---|
| `user_id` | string | **Required** |
| `receive_notifications` | bool | Master on/off switch for all delivery |
| `inapp_enabled` | bool | In-app channel toggle |
| `push_enabled` | bool | Push channel toggle |
| `email_enabled` | bool | Email channel toggle |
| `sms_enabled` | bool | SMS channel toggle |
| `quiet_hours_enabled` | bool | Enable quiet hours window |
| `quiet_hours_start` | string | Start time `HH:MM` (24h) |
| `quiet_hours_end` | string | End time `HH:MM` (24h) |
| `timezone` | string | IANA timezone (e.g. `America/New_York`) |
| `delivery_frequency` | string | `immediately` · `hourly_digest` · `daily_digest` · `weekly_digest` |
| `sound_settings` | string | `default` · `silent` · `custom` |
| `badge_enabled` | bool | App icon badge toggle |

---

## Providers

### Get Available Providers

Returns the active provider configuration for each channel.

```http
GET /v1/notifications/providers
X-API-Key: <key>
```

**Response**

```json
{
  "success": true,
  "data": {
    "email": { "provider": "resend", "configured": true },
    "sms": { "provider": "africastalking", "configured": true },
    "push": { "provider": "fcm", "configured": true },
    "inapp": { "provider": "inapp", "configured": true }
  }
}
```

---

## Analytics

### Overview

The Analytics endpoint is the single source of truth for all Notification Engine delivery data. Everything displayed in the Superso Dashboard — KPI cards, daily charts, channel breakdown, funnel, failure breakdown, top templates, top events, categories, and performance stats — is built from one request to this endpoint.

No additional analytics endpoints exist. External applications should build their dashboards entirely from this response.

---

### Get Analytics Report

```http
GET /v1/notifications/analytics
X-API-Key: <read-key>
```

This is the only analytics endpoint. One request returns the complete analytics payload. All filtering is controlled through query parameters — `days` drives the date window, `channel` drives the channel filter. Applications build their entire analytics dashboard from this single response.

#### Authentication

```http
X-API-Key: sk_live_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

A `read` key is sufficient. No `Authorization: Bearer` token is required. API keys are created in the Superso Dashboard under **Settings → API Keys**.

#### Query Parameters

| Parameter | Type   | Default | Accepted values | Description |
|---|---|---|---|---|
| `days`    | int    | `30`    | `1` · `7` · `30` · `90` · `365` (any integer 1–365) | Lookback window in calendar days. Controls the date range for all metrics. |
| `channel` | string | `all`   | `all` · `email` · `push` · `sms` · `inapp` | Filter all metrics to a specific delivery channel. Omit or pass `all` for cross-channel totals. |

Both parameters are optional and composable. When omitted, `days` defaults to `30` and `channel` defaults to `all`.

---

#### Complete URL Reference

**Date filter only**

```
GET /v1/notifications/analytics           → last 30 days, all channels (default)
GET /v1/notifications/analytics?days=1    → today
GET /v1/notifications/analytics?days=7    → last 7 days
GET /v1/notifications/analytics?days=30   → last 30 days
GET /v1/notifications/analytics?days=90   → last 90 days
GET /v1/notifications/analytics?days=365  → last year
```

**Channel filter only**

```
GET /v1/notifications/analytics?channel=all    → all channels (default)
GET /v1/notifications/analytics?channel=email  → email only
GET /v1/notifications/analytics?channel=push   → push only
GET /v1/notifications/analytics?channel=sms    → SMS only
GET /v1/notifications/analytics?channel=inapp  → in-app only
```

**Combined date + channel (15 combinations)**

```
GET /v1/notifications/analytics?channel=email&days=30
GET /v1/notifications/analytics?channel=push&days=7
GET /v1/notifications/analytics?channel=sms&days=90
GET /v1/notifications/analytics?channel=inapp&days=365
GET /v1/notifications/analytics?channel=all&days=30
```

---

#### Request Examples

**Default — all channels, last 30 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics" \
  -H "X-API-Key: sk_live_xxx"
```

**Today's analytics**

```bash
curl "https://api.superso.live/v1/notifications/analytics?days=1" \
  -H "X-API-Key: sk_live_xxx"
```

**Last 7 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?days=7" \
  -H "X-API-Key: sk_live_xxx"
```

**Last 30 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?days=30" \
  -H "X-API-Key: sk_live_xxx"
```

**Last 90 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?days=90" \
  -H "X-API-Key: sk_live_xxx"
```

**Last year**

```bash
curl "https://api.superso.live/v1/notifications/analytics?days=365" \
  -H "X-API-Key: sk_live_xxx"
```

**Email — last 30 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?channel=email&days=30" \
  -H "X-API-Key: sk_live_xxx"
```

**Push — last 7 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?channel=push&days=7" \
  -H "X-API-Key: sk_live_xxx"
```

**SMS — last 90 days**

```bash
curl "https://api.superso.live/v1/notifications/analytics?channel=sms&days=90" \
  -H "X-API-Key: sk_live_xxx"
```

**In-App — last year**

```bash
curl "https://api.superso.live/v1/notifications/analytics?channel=inapp&days=365" \
  -H "X-API-Key: sk_live_xxx"
```

**All channels — last 30 days (explicit)**

```bash
curl "https://api.superso.live/v1/notifications/analytics?channel=all&days=30" \
  -H "X-API-Key: sk_live_xxx"
```

---

### Response Schema

#### Overview

| Field | Type | Description |
|---|---|---|
| `total_sent` | int | Total notifications enqueued |
| `total_delivered` | int | Successfully delivered to provider |
| `total_failed` | int | Provider rejected or connection error |
| `total_skipped` | int | Blocked by preference gate |
| `total_opened` | int | User opened (in-app tracking) |
| `total_clicked` | int | User clicked through |
| `delivery_rate` | float | `total_delivered / total_sent` (0–100) |
| `success_rate` | float | `total_delivered / (total_sent - total_skipped)` (0–100) |
| `average_delivery_time_ms` | int | Mean milliseconds from enqueue to provider ACK |
| `queue_size` | int | Items currently in queue (any non-terminal status) |
| `active_channels` | int | Channels with at least one delivery in the period |

#### Daily Analytics

`daily[]` — one record per (date, channel) combination.

| Field | Type | Description |
|---|---|---|
| `date` | string | ISO 8601 date (`YYYY-MM-DD`) |
| `channel` | string | `email` · `push` · `sms` · `inapp` |
| `sent` | int | Sent that day |
| `delivered` | int | Delivered that day |
| `failed` | int | Failed that day |
| `skipped` | int | Skipped by preference gate |
| `delivery_rate` | float | Daily delivery percentage |
| `average_delivery_time` | int | Mean delivery time in ms (that day) |

#### Channel Analytics

`by_channel` — keyed by channel name.

| Field | Type | Description |
|---|---|---|
| `sent` | int | Total sent via this channel |
| `delivered` | int | Successfully delivered |
| `failed` | int | Failed deliveries |
| `skipped` | int | Skipped by preference gate |
| `delivery_rate` | float | Delivery percentage (0–100) |
| `average_delivery_time_ms` | int | Mean delivery time in milliseconds |

#### Queue Analytics

`queue` object.

| Field | Type | Description |
|---|---|---|
| `pending` | int | Waiting to be picked up by a worker |
| `processing` | int | Currently being processed |
| `completed` | int | Successfully completed |
| `failed` | int | Exhausted all retry attempts |
| `retried` | int | Items that were retried at least once |

#### Delivery Funnel

`funnel` object — cumulative counts through the pipeline.

| Field | Type | Description |
|---|---|---|
| `triggered` | int | Events or direct sends received |
| `queued` | int | Enqueued for processing |
| `processing` | int | Claimed by a worker |
| `delivered` | int | Reached end provider |
| `failed` | int | Could not deliver |
| `skipped` | int | Blocked by preference gate |

#### Failure Breakdown

`failure_breakdown` object — count of each distinct failure reason.

| Field | Description |
|---|---|
| `provider_error` | Provider returned an error (HTTP 4xx/5xx) |
| `channel_disabled` | Channel toggled off in project settings |
| `channel_not_configured` | No credentials configured for the channel |
| `template_not_found` | Referenced template ID does not exist |
| `invalid_token` | Push device token is stale or revoked |
| `no_device` | No registered device found for recipient |
| `quiet_hours` | Blocked by user's quiet hours preference |
| `render_error` | Template variable substitution failed |
| `user_preference_disabled` | Blocked by user notification preferences |

#### Top Templates

`top_templates[]` — most-used templates in the period, ordered by `total_sent` descending.

| Field | Type | Description |
|---|---|---|
| `template_id` | uuid | Template identifier |
| `template_name` | string | Human-readable name |
| `slug` | string | Template slug |
| `channel` | string | Template channel |
| `total_sent` | int | Times this template was sent |
| `delivery_rate` | float | Delivery rate for this template |

#### Top Events

`top_events[]` — most-triggered events in the period, ordered by `trigger_count` descending.

| Field | Type | Description |
|---|---|---|
| `event_key` | string | Event key (e.g. `user.registered`) |
| `event_name` | string | Human-readable name |
| `trigger_count` | int | Number of times triggered |
| `delivery_rate` | float | Delivery rate across all channels |

#### Categories

`by_category` — keyed by category name (`marketing`, `security`, `authentication`, `payments`, `orders`, `bookings`, `other`).

| Field | Type | Description |
|---|---|---|
| `sent` | int | Total sent for this category |
| `delivered` | int | Delivered for this category |
| `failed` | int | Failed for this category |
| `delivery_rate` | float | Delivery rate (0–100) |

#### Performance

`performance` object.

| Field | Type | Description |
|---|---|---|
| `average_delivery_time_ms` | int | Mean delivery time across all channels |
| `fastest_channel` | string | Channel with lowest average delivery time |
| `slowest_channel` | string | Channel with highest average delivery time |
| `peak_hour` | int | Hour of day (0–23) with highest volume |
| `highest_volume_day` | string | ISO date with most notifications sent |

---

### Complete Response Example

```json
{
  "success": true,
  "data": {
    "total_sent": 12480,
    "total_delivered": 11904,
    "total_failed": 384,
    "total_skipped": 192,
    "total_opened": 5440,
    "total_clicked": 1980,
    "delivery_rate": 95.39,
    "success_rate": 96.94,
    "average_delivery_time_ms": 342,
    "queue_size": 14,
    "active_channels": 4,

    "daily": [
      {
        "date": "2025-01-15",
        "channel": "email",
        "sent": 420,
        "delivered": 409,
        "failed": 8,
        "skipped": 3,
        "delivery_rate": 97.38,
        "average_delivery_time": 218
      },
      {
        "date": "2025-01-15",
        "channel": "push",
        "sent": 380,
        "delivered": 355,
        "failed": 22,
        "skipped": 3,
        "delivery_rate": 93.42,
        "average_delivery_time": 410
      }
    ],

    "by_channel": {
      "email": {
        "sent": 5200,
        "delivered": 5096,
        "failed": 78,
        "skipped": 26,
        "delivery_rate": 98.0,
        "average_delivery_time_ms": 215
      },
      "push": {
        "sent": 4400,
        "delivered": 4136,
        "failed": 220,
        "skipped": 44,
        "delivery_rate": 94.0,
        "average_delivery_time_ms": 412
      },
      "sms": {
        "sent": 1800,
        "delivered": 1638,
        "failed": 72,
        "skipped": 90,
        "delivery_rate": 91.0,
        "average_delivery_time_ms": 880
      },
      "inapp": {
        "sent": 1080,
        "delivered": 1034,
        "failed": 14,
        "skipped": 32,
        "delivery_rate": 95.7,
        "average_delivery_time_ms": 48
      }
    },

    "queue": {
      "pending": 8,
      "processing": 6,
      "completed": 12240,
      "failed": 384,
      "retried": 192
    },

    "funnel": {
      "triggered": 12800,
      "queued": 12672,
      "processing": 12480,
      "delivered": 11904,
      "failed": 384,
      "skipped": 192
    },

    "failure_breakdown": {
      "provider_error": 120,
      "channel_disabled": 48,
      "channel_not_configured": 12,
      "template_not_found": 24,
      "invalid_token": 96,
      "no_device": 36,
      "quiet_hours": 18,
      "render_error": 18,
      "user_preference_disabled": 12
    },

    "top_templates": [
      {
        "template_id": "tmpl_abc123",
        "template_name": "Welcome Email",
        "slug": "welcome-email",
        "channel": "email",
        "total_sent": 1840,
        "delivery_rate": 98.4
      },
      {
        "template_id": "tmpl_def456",
        "template_name": "OTP Push",
        "slug": "otp-push",
        "channel": "push",
        "total_sent": 1240,
        "delivery_rate": 96.2
      }
    ],

    "top_events": [
      {
        "event_key": "user.registered",
        "event_name": "User Registered",
        "trigger_count": 1840,
        "delivery_rate": 97.6
      },
      {
        "event_key": "order.confirmed",
        "event_name": "Order Confirmed",
        "trigger_count": 1420,
        "delivery_rate": 98.1
      }
    ],

    "by_category": {
      "transactional": { "sent": 4800, "delivered": 4704, "failed": 72, "delivery_rate": 98.0 },
      "marketing":     { "sent": 3200, "delivered": 2944, "failed": 192, "delivery_rate": 92.0 },
      "security":      { "sent": 2400, "delivered": 2352, "failed": 48, "delivery_rate": 98.0 },
      "authentication":{ "sent": 1280, "delivered": 1254, "failed": 26, "delivery_rate": 98.0 },
      "payments":      { "sent": 480,  "delivered": 470,  "failed": 10, "delivery_rate": 97.9 },
      "orders":        { "sent": 240,  "delivered": 235,  "failed": 5,  "delivery_rate": 97.9 },
      "bookings":      { "sent": 80,   "delivered": 79,   "failed": 1,  "delivery_rate": 98.8 }
    },

    "performance": {
      "average_delivery_time_ms": 342,
      "fastest_channel": "inapp",
      "slowest_channel": "sms",
      "peak_hour": 14,
      "highest_volume_day": "2025-01-12"
    }
  }
}
```

---

### TypeScript

```typescript
const BASE = "https://api.superso.live/v1/notifications";
const KEY  = process.env.SUPERSO_API_KEY!;

interface AnalyticsParams {
  days?: number;
  channel?: 'email' | 'push' | 'sms' | 'inapp';
}

async function getAnalytics(params: AnalyticsParams = {}) {
  const qs = new URLSearchParams();
  if (params.days)    qs.set('days',    String(params.days));
  if (params.channel) qs.set('channel', params.channel);

  const res = await fetch(`${BASE}/analytics?${qs}`, {
    headers: { 'X-API-Key': KEY },
  });
  if (!res.ok) throw new Error(`Analytics error: ${res.status}`);
  const { data } = await res.json();
  return data;
}

// Build a dashboard
const analytics = await getAnalytics({ days: 30 });
console.log('Delivery rate:', analytics.delivery_rate.toFixed(1) + '%');
console.log('Total sent:',    analytics.total_sent);

// Email-only last 7 days
const emailStats = await getAnalytics({ days: 7, channel: 'email' });
console.log('Email delivery rate:', emailStats.by_channel.email?.delivery_rate);

// Failure breakdown
const breakdown = analytics.failure_breakdown ?? {};
const topFailure = Object.entries(breakdown).sort(([,a],[,b]) => b - a)[0];
console.log('Top failure reason:', topFailure?.[0], topFailure?.[1]);
```

---

### Go

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
)

type ChannelStats struct {
    Sent                 int     `json:"sent"`
    Delivered            int     `json:"delivered"`
    Failed               int     `json:"failed"`
    Skipped              int     `json:"skipped"`
    DeliveryRate         float64 `json:"delivery_rate"`
    AvgDeliveryTimeMs    int     `json:"average_delivery_time_ms"`
}

type AnalyticsData struct {
    TotalSent              int                        `json:"total_sent"`
    TotalDelivered         int                        `json:"total_delivered"`
    TotalFailed            int                        `json:"total_failed"`
    TotalSkipped           int                        `json:"total_skipped"`
    DeliveryRate           float64                    `json:"delivery_rate"`
    SuccessRate            float64                    `json:"success_rate"`
    AvgDeliveryTimeMs      int                        `json:"average_delivery_time_ms"`
    QueueSize              int                        `json:"queue_size"`
    ByChannel              map[string]*ChannelStats   `json:"by_channel"`
}

func getAnalytics(days int, channel string) (*AnalyticsData, error) {
    url := fmt.Sprintf("https://api.superso.live/v1/notifications/analytics?days=%d", days)
    if channel != "" {
        url += "&channel=" + channel
    }
    req, _ := http.NewRequest("GET", url, nil)
    req.Header.Set("X-API-Key", os.Getenv("SUPERSO_API_KEY"))

    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var result struct {
        Data *AnalyticsData `json:"data"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    return result.Data, nil
}

// Usage
analytics, err := getAnalytics(30, "")
if err == nil {
    fmt.Printf("Delivery rate: %.1f%%\n", analytics.DeliveryRate)
    if email, ok := analytics.ByChannel["email"]; ok {
        fmt.Printf("Email sent: %d, delivered: %d\n", email.Sent, email.Delivered)
    }
}
```

---

### Notes

The backend aggregates all analytics data internally — the SDK performs exactly one HTTP request per report. Applications should cache responses locally when rendering high-frequency dashboards. Analytics data is computed from the queue and delivery logs; real-time accuracy depends on the queue worker flush interval (default: 30 seconds).

---

## Error Responses

All errors follow the same envelope:

```json
{
  "success": false,
  "message": "notification template not found"
}
```

| HTTP Status | Meaning |
|---|---|
| `400` | Bad request — missing or malformed parameter |
| `401` | Missing or invalid `X-API-Key` |
| `403` | API key permission too low (needs `write`, got `read`) |
| `404` | Resource not found |
| `422` | Validation error — channel not enabled, provider not configured, invalid cron, etc. |
| `500` | Internal server error |

---

## SDK Quickstart

**JavaScript / TypeScript**

```ts
const BASE = "https://api.superso.live/v1/notifications";
const KEY  = process.env.SUPERSO_API_KEY!;

const headers = {
  "X-API-Key": KEY,
  "Content-Type": "application/json",
};

// Trigger an event (recommended — decoupled from template IDs)
await fetch(`${BASE}/trigger`, {
  method: "POST",
  headers,
  body: JSON.stringify({
    event_key:    "user.registered",
    recipient_id: "user_abc123",
    context: {
      user: { full_name: "Ahmed", email: "ahmed@example.com" },
      app:  { name: "My App" },
      urls: { verify: "https://yourapp.com/verify?token=abc" },
    },
  }),
});

// Register a device token
await fetch(`${BASE}/devices`, {
  method: "POST",
  headers,
  body: JSON.stringify({
    user_id:      "user_abc123",
    device_token: "APA91bHPRg...",
    platform:     "android",
  }),
});

// Read inbox
const res = await fetch(`${BASE}/inbox?user_id=user_abc123`, { headers });
const { data } = await res.json();
console.log(data.items);
```

**Python**

```python
import os, requests

BASE = "https://api.superso.live/v1/notifications"
HEADERS = {
    "X-API-Key": os.environ["SUPERSO_API_KEY"],
    "Content-Type": "application/json",
}

# Trigger an event
requests.post(f"{BASE}/trigger", json={
    "event_key":    "user.registered",
    "recipient_id": "user_abc123",
    "context": {
        "user": {"full_name": "Ahmed", "email": "ahmed@example.com"},
        "app":  {"name": "My App"},
        "urls": {"verify": "https://yourapp.com/verify?token=abc"},
    },
}, headers=HEADERS)

# Send directly with template
requests.post(f"{BASE}/send", json={
    "channel":      "email",
    "recipient_id": "user_abc123",
    "recipient_ref": "ahmed@example.com",
    "template_id":  "tmpl_xxxxxxxx",
    "context": {
        "user": {"full_name": "Ahmed"},
        "app":  {"name": "My App"},
        "urls": {"verify": "https://yourapp.com/verify?token=abc"},
    },
}, headers=HEADERS)
```

**Go**

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "os"
)

func triggerEvent(eventKey, recipientID string, context map[string]interface{}) error {
    body, _ := json.Marshal(map[string]interface{}{
        "event_key":    eventKey,
        "recipient_id": recipientID,
        "context":      context,
    })
    req, _ := http.NewRequest("POST",
        "https://api.superso.live/v1/notifications/trigger",
        bytes.NewReader(body))
    req.Header.Set("X-API-Key", os.Getenv("SUPERSO_API_KEY"))
    req.Header.Set("Content-Type", "application/json")
    _, err := http.DefaultClient.Do(req)
    return err
}

// Usage
_ = triggerEvent("user.registered", userID, map[string]interface{}{
    "user": map[string]string{"full_name": "Ahmed", "email": "ahmed@example.com"},
    "app":  map[string]string{"name": "My App"},
    "urls": map[string]string{"verify": verifyURL},
})

```

---

## Notification Preferences (Enterprise)

User preferences gate every notification before it reaches a device or provider. This is not a UI setting — it is engine logic that runs inside `processQueueItem` on every queued item.

### Engine Pipeline

```
Send() → Queue → [Claim] → Preference Gate → Devices → Provider → Delivery → Analytics
```

If the gate blocks, the item is marked `completed` (not failed), no retry is scheduled, and `last_error` stores the skip reason.

### Gate Steps (in order)

| Step | Skip reason stored | Condition |
|---|---|---|
| 1. Global switch | `user_disabled_notifications` | `receive_notifications = false` |
| 2. Quiet hours | `quiet_hours` | Current time in IANA timezone falls inside the configured window |
| 3. Channel | `channel_disabled` | The target channel (email/sms/push/inapp) is toggled OFF |
| 4. Device | `device_disabled` | The specific device's override is set to OFF |

If `recipient_id` is empty (anonymous send), the gate is skipped and delivery proceeds.

### Quiet Hours — Midnight Crossing

Quiet hours correctly handle overnight windows. Example: start `22:00`, end `07:00`.

- `startMin >= endMin` → overnight window: skip if `nowMin >= start` **or** `nowMin < end`
- `startMin < endMin` → same-day window: skip if `nowMin >= start` **and** `nowMin < end`

All time comparisons use the user's `timezone` (IANA format, e.g. `Africa/Nairobi`). Falls back to UTC if the timezone is unrecognised.

---

### SDK Endpoints

All endpoints below are under `/v1/notifications`. Authentication: `X-API-Key`.

The preferences API supports two modes: **project-wide** (list all users) and **user-specific** (a single user). See the table below.

| Mode | Endpoint | `user_id` |
|---|---|---|
| Project-wide list | `GET /v1/notifications/preferences` | Omit — returns paginated list of all users |
| User-specific | `GET /v1/notifications/preferences?user_id=<id>` | Supply in query param |
| User-specific (URL) | `GET /v1/notifications/preferences/users/<id>` | In URL path |

---

#### Get Preferences — Project-wide

```http
GET /v1/notifications/preferences
X-API-Key: <read-key>
```

Returns saved preferences for all users in the project. Users with no saved record do not appear here — use the user-specific endpoint to get defaults for any user.

| Query param | Type | Description |
|---|---|---|
| `search` | string | Filter by user_id substring |
| `channel` | string | `inapp` \| `email` \| `sms` \| `push` |
| `enabled` | `true`\|`false` | Whether the specified channel is enabled (requires `channel`) |
| `limit` | int | Default 50, max 200 |
| `offset` | int | Default 0 |

**Response**

```json
{
  "success": true,
  "data": {
    "items": [ { "user_id": "usr_abc123", "inapp_enabled": true, ... } ],
    "total": 142,
    "limit": 50,
    "offset": 0
  }
}
```

---

#### Get Preferences — User-specific

```http
GET /v1/notifications/preferences?user_id=usr_abc123
X-API-Key: <read-key>

GET /v1/notifications/preferences/users/usr_abc123
X-API-Key: <read-key>
```

Returns the current enterprise preferences for the user. If no record exists, returns the platform defaults.

**Response**

```json
{
  "success": true,
  "data": {
    "user_id": "usr_abc123",
    "receive_notifications": true,
    "inapp_enabled": true,
    "push_enabled": true,
    "email_enabled": true,
    "sms_enabled": true,
    "quiet_hours_enabled": false,
    "quiet_hours_start": "22:00",
    "quiet_hours_end": "07:00",
    "timezone": "Africa/Nairobi",
    "delivery_frequency": "immediately",
    "sound_settings": "default",
    "badge_enabled": true,
    "updated_at": "2025-01-15T12:00:00Z"
  }
}
```

---

#### Update Preferences

```http
PATCH /v1/notifications/preferences
X-API-Key: <write-key>
Content-Type: application/json
```

Partial update (PATCH semantics — only provided fields are changed).

**Body fields** (all optional except `user_id`)

| Field | Type | Description |
|---|---|---|
| `user_id` | string | ✓ Required — identifies the user |
| `receive_notifications` | boolean | Master on/off switch |
| `inapp_enabled` | boolean | In-app channel |
| `push_enabled` | boolean | Push channel |
| `email_enabled` | boolean | Email channel |
| `sms_enabled` | boolean | SMS channel |
| `quiet_hours_enabled` | boolean | Enable quiet hours |
| `quiet_hours_start` | string | `HH:MM` 24h format |
| `quiet_hours_end` | string | `HH:MM` 24h format |
| `timezone` | string | IANA timezone name |
| `delivery_frequency` | string | `immediately` · `hourly_digest` · `daily_digest` · `weekly_digest` |
| `sound_settings` | string | `default` · `silent` · `custom` |
| `badge_enabled` | boolean | Badge counter |

```bash
curl -X PATCH https://api.superso.live/v1/notifications/preferences \
  -H "X-API-Key: sk_live_xxx" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "usr_abc123",
    "receive_notifications": false
  }'
```

```typescript
await notif.preferences.update('usr_abc123', {
  quiet_hours_enabled: true,
  quiet_hours_start: '22:00',
  quiet_hours_end: '07:00',
  timezone: 'Africa/Nairobi',
});
```

---

#### Reset Preferences

```http
POST /v1/notifications/preferences/reset
X-API-Key: <write-key>
Content-Type: application/json
```

Deletes the stored preference record and returns platform defaults.

```json
{ "user_id": "usr_abc123" }
```

---

#### Get Defaults

```http
GET /v1/notifications/preferences/defaults
X-API-Key: <read-key>
```

Returns the platform default values without touching the database. Useful for rendering a "reset" preview in your settings UI.

---

#### Get Timezones

```http
GET /v1/notifications/preferences/timezones
X-API-Key: <read-key>
```

Returns the supported IANA timezone list for use in your settings UI.

```json
{
  "success": true,
  "data": [
    { "value": "UTC",              "label": "UTC" },
    { "value": "Africa/Nairobi",   "label": "Africa/Nairobi (EAT, UTC+3)" },
    { "value": "Africa/Mogadishu", "label": "Africa/Mogadishu (EAT, UTC+3)" },
    { "value": "America/New_York", "label": "America/New_York (EST/EDT)" }
  ]
}
```

---

#### Get Delivery Frequencies

```http
GET /v1/notifications/preferences/frequencies
X-API-Key: <read-key>
```

```json
{
  "success": true,
  "data": [
    { "value": "immediately",   "label": "Immediately",   "description": "Send as they occur" },
    { "value": "hourly_digest", "label": "Hourly Digest", "description": "Batch once per hour" },
    { "value": "daily_digest",  "label": "Daily Digest",  "description": "Batch once per day" },
    { "value": "weekly_digest", "label": "Weekly Digest", "description": "Batch once per week" }
  ]
}
```

---

#### Get Channels

```http
GET /v1/notifications/channels
X-API-Key: <read-key>
```

Returns all four channels with their enabled state derived from project settings.

```json
{
  "success": true,
  "data": [
    { "channel": "inapp", "enabled": true,  "description": "In-app notification inbox" },
    { "channel": "push",  "enabled": true,  "description": "Mobile and web push (FCM/APNs)" },
    { "channel": "email", "enabled": true,  "description": "Email via Resend" },
    { "channel": "sms",   "enabled": false, "description": "SMS via Africa's Talking / Hormuud" }
  ]
}
```

---

#### Get Channel Detail

```http
GET /v1/notifications/channels/{channel}
X-API-Key: <read-key>
```

`{channel}` is one of `inapp`, `push`, `email`, `sms`.

---

#### Get Provider Status

```http
GET /v1/notifications/providers/status
X-API-Key: <read-key>
```

Returns whether each provider is configured. **Credentials are never exposed.**

```json
{
  "success": true,
  "data": {
    "push":  { "configured": true  },
    "email": { "configured": true  },
    "sms":   { "configured": false },
    "inapp": { "configured": true  }
  }
}
```

---

### TypeScript SDK

```typescript
import { createSupersoClient } from '@superso/js';

const notif = createSupersoClient({ apiKey: 'sk_live_xxx' }).notifications;

// Get preferences
const prefs = await notif.preferences.get('usr_abc123');

// Update — partial PATCH
await notif.preferences.update('usr_abc123', {
  receive_notifications: false,
});

// Enable quiet hours
await notif.preferences.update('usr_abc123', {
  quiet_hours_enabled: true,
  quiet_hours_start: '23:00',
  quiet_hours_end: '07:00',
  timezone: 'Africa/Nairobi',
});

// Reset
await notif.preferences.reset('usr_abc123');

// Get reference data
const timezones   = await notif.preferences.timezones();
const frequencies = await notif.preferences.frequencies();
```

---

### Go SDK

```go
import "superso.io/go-sdk/notification"

client := notification.NewClient("sk_live_xxx")

// Get preferences
prefs, err := client.Preferences.Get(ctx, "usr_abc123")

// Update
err = client.Preferences.Update(ctx, "usr_abc123", &notification.PreferencesUpdate{
    ReceiveNotifications: notification.BoolPtr(false),
})

// Enable quiet hours overnight
err = client.Preferences.Update(ctx, "usr_abc123", &notification.PreferencesUpdate{
    QuietHoursEnabled: notification.BoolPtr(true),
    QuietHoursStart:   notification.StrPtr("22:00"),
    QuietHoursEnd:     notification.StrPtr("07:00"),
    Timezone:          notification.StrPtr("Africa/Nairobi"),
})

// Reset
defaults, err := client.Preferences.Reset(ctx, "usr_abc123")
```

---

### Dashboard

Preferences are managed in **Dashboard → Notifications → Preferences**.

The page has two modes:

**All Users (project-wide)**

The default view shows all users who have a saved preferences record in a table with the following columns: User ID, Global, In-App, Email, SMS, Push, Last Updated. Filters available:

- Search by user ID
- Filter by channel (In-App / Email / SMS / Push)
- Filter by enabled/disabled status
- Pagination (20 per page)

Clicking any row or its "Edit" button switches to single-user mode for that user.

**Single User**

Loads the full preferences editor for one specific user. Provides controls for the core enterprise features:

- Global on/off master switch with warning banner when disabled
- Timezone selector (populated from the API)
- Quiet hours with start/end time pickers
- Per-channel toggles (In-App, Push, Email, SMS) with visual state
- Delivery frequency radio selector with descriptions
- Sound settings (Default / Silent / Custom) and Badge counter toggle
- Last-updated timestamp and actor
- Sticky action bar with Save and Reset to Defaults (with confirmation modal)
- "← All Users" button to return to project-wide list

---

## Channels Reference

| Channel | Provider | Credential source |
|---|---|---|
| `inapp` | Built-in | None |
| `push` | FCM / APNs | Dashboard → Notifications → Channels → Push |
| `email` | Resend | Dashboard → Authentication → Integrations → Resend |
| `sms` | Africa's Talking / Hormuud | Dashboard → Authentication → Integrations |

Push credentials are stored encrypted in the Notification Engine.  
Email and SMS credentials are shared with the Authentication Engine (one source of truth).

### Delivery and export scope

Email notifications use the configured Resend integration. Raw SMTP is unsupported. The queue CSV button exports the current filtered page only. It includes operational columns and omits recipient addresses, message bodies and provider responses.

### Resend delivery evidence in the Core candidate

Mark a send as accepted only after a successful response with a nonempty provider ID. An interrupted request, timeout, redirect, server error or malformed success can leave delivery unconfirmed. The worker records a failed item and stops automatic retries for this outcome. Reconcile with the provider before an operator decides on any manual resend. Fixed error categories keep provider body text out of the queue. Provider acceptance alone does not prove inbox delivery.
