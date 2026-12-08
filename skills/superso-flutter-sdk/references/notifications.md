# Notifications

Use the singular `superso.notification` property in `superso_flutter_sdk@0.5.1`. The HTTP path prefix is plural, `/notifications`. See the [Dart workflows](../examples/lib/notifications.dart), [mock tests](../examples/test/notifications_test.dart), [public signatures](../inventories/public-api.json) and [wire inventory](../inventories/http-routes.json). Evidence paths refer to the verified pub.dev archive.

## Send, broadcast and verify rendering

- `send({required NotificationChannel channel, required String recipientId, ...})` sends one notification. Supply `templateId` with variables/context, or direct content in `body`. The Dart `title` argument serializes as `subject`, even for `NotificationChannel.inapp`. The API also accepts optional `recipientRef`, `actionUrl`, `imageUrl`, `icon`, `category`, `scheduledFor` and `metadata`. The four channels are `inapp`, `push`, `email`, and `sms`.
- `broadcast({required NotificationChannel channel, ...})` sends to a resolved set of recipients. `BroadcastTargetMode.deviceUsers`, `.authUsers`, and `.selectedUsers` serialize as `device_users`, `auth_users`, and `selected_users`. The selected-users variant needs a nonempty `recipientIds` list. Omitted target mode is omitted on the wire. The broadcast also accepts optional `templateId`, `title` (wire `subject`), `body`, `variables` and `metadata`.
- `trigger({required String eventKey, required String recipientId, ...})` and its `triggerEvent` alias POST the event key, not the event resource ID. Optional fields are `recipientRef`, `context`, `dryRun`, and a `List<NotificationChannel>` channel filter. With `dryRun: true`, the SDK sends `dry_run: true` for an event render check. It is still an HTTP request. There is no `TemplatesModule.preview` in this package. To test-send a specific template, use `templates.get(templateId)` to read its channel, then `send(channel: template.data.channel, recipientId: testRecipient, templateId: templateId, ...)`. That sequence requests delivery. Use a controlled recipient.
- All three operations return `Future<ApiResponse<NotificationSendResult>>`. Read `data.raw` for fields such as `batch_id`, `is_dry_run`, `deliveries`, or fields unique to a response shape. The typed `data.id` reads `id` then `log_id`; `data.queued` reads `queued` then `count`. For example, a response with only `batch_id` and `total_count` leaves both convenience fields null.

Evidence: `lib/src/notification/notification_module.dart:349–460,1363–1504`, `notification_types.dart:14–37,162–176,1423–1448`.

## Manage notification event definitions

`NotificationEvent` is a stored definition associating a key with channel/template mappings. The Notification module exposes HTTP methods and no listener, socket, stream, or push delivery callback. Registering an external device token is separate from receiving platform pushes. See the [event capability inventory](../inventories/notification-events.json).

Create with `createEvent(eventKey: ..., name: ...)`, optionally supplying description, category, active state and templates. Map later using `mapTemplates(eventId, mappings)` or supply mappings when creating. An `EventTemplateMapping` constructor requires `channel`, `templateSlug`, and `isTemplateActive`; only `channel` and `template_slug` are written. `mapTemplates` sends the whole replacement list. An empty list clears it. Its response decoder expects `data: {items: [...]}`; a bare `data: [...]` is outside this decoder's accepted shape. Use the event **ID** for updates, delete, mapping and history. Use the **key** when triggering. `updateStatus(id, false)` writes `active: false`, while `updateEvent(id, isActive: false)` writes `is_active: false`. The history decoder yields an `EventHistoryResult` with event and queue items.

`listEvents`, `getEvent`, `createEvent`, `updateEvent`, `deleteEvent`, `mapTemplates`, `updateStatus` and `getEventHistory` are flat methods. `EventsModule` is an exported helper that takes a shared `SupersoHttpClient`; the façade's instance is private. The published HTTP transport uses PATCH for event updates and mappings.

Evidence: `lib/src/notification/notification_module.dart:482–657,1319–1360,1506–1592`, `notification_types.dart:755–958`.

## Inbox and delivery administration

| Surface | Use and wire behavior |
| --- | --- |
| `inbox.list`, `inbox.listAll` | Offset-paginated `InboxList`, including `unreadCount`. `list` supports optional `userId`, `createdAfter` and `createdBefore`. `listAll` is project-wide and omits those parameters. Both expose unread/archived/starred, category, search, sort, limit and offset filters. |
| `inbox.get`, `read`, `unread`, `archive`, `restore`, `star`, `unstar`, `click` | Single item operations return `ApiResponse<InboxItem>`. Get is GET. `read`, `unread`, `archive`, `restore`, `star` and `unstar` use PATCH; `click` uses **POST** (0.5.3; 0.5.2 sent PATCH, which the backend rejects). None sends a request body. |
| `inbox.readAll`, `archiveAll`, `deleteAll` | Bulk operations take an optional positional `[String? userId]` (0.6.0) and return `ApiResponse<void>`. A signed-in user omits it: the backend takes the inbox owner from the token. Only a trusted server passes a user id. |
| `inbox.count`, `categories`, `history`, `search` | Counts are typed, categories decode a list or `data.categories`, history/search return `InboxList`. `search(String query, ...)` uses the query key `q` and rejects whitespace-only input. |
| `inbox.delete`, `deletePermanent` | Separate DELETE paths, both return `ApiResponse<void>`. The latter uses the `/permanent` suffix. |
| `templates.list`, `get`, `create`, `update`, `delete` | Create requires name, slug, channel and body. Optional subject, `List<TemplateVariable>` and active status. Update sends PUT with supplied fields. `TemplateVariable.defaultValue` writes `default`. |
| `schedules.list`, `get`, `create`, `update`, `pause`, `resume`, `delete` | Create requires name, channel, recipient type and schedule type. Pass `runAt` for one-time, `cronExpression` for recurring, and `recipientRef` for a single user. The SDK forwards those optional fields and does not validate schedule cadence consistency locally. Update writes PATCH. Pause/resume are status aliases. |
| `queue.list`, `cancel` | Typed queue page and DELETE cancellation. List accepts channel, status, source, provider, template ID, search, date range, sort column/direction, limit and offset. No direct enqueue method. |
| `queue.get`, `statistics`, `worker`, `history` | **Removed in 0.6.0** (dashboard-only; never had an SDK route). Use the dashboard. |
| `analytics` | `logs` was **removed in 0.6.0** (dashboard-only). Analytics sends optional days and a channel literal. Omitting channel sends `channel=all`. `NotificationAnalytics.raw` preserves the payload; `metric(key)` reads numeric top-level values as integers. |
| `devices.register`, `list`, `update`, `unregister` | Register needs `userId`, an existing `deviceToken`, and `DevicePlatform.android`, `.ios` or `.web`. Optional provider is `DeviceProviderName.fcm` or `.apns`. Unregister uses the device ID from registration, not the token. The SDK does not obtain platform permissions or tokens. |
| `preferences.listAll`, `list`, `get`, `update`, `reset`, `defaults`, `timezones`, `frequencies` | Get and reset take positional `String userId`. `list` and `get` share the route, with user query on get. Update takes named `userId` and optional flags/digest/quiet-hours/timezone settings. Reset returns typed preferences. Defaults returns a raw map. Timezones and frequencies return string lists, filtering out non-string entries. |
| `providers.list`, `status` | List decodes `data` as a bare list or `data.providers` list of provider maps. A channel-keyed object without `providers` yields an empty list. Status returns a raw map. Neither writes provider settings. |

Evidence: `lib/src/notification/notification_module.dart:89–460,663–1290,1593–1634`, `notification_types.dart:404–754,962–1494`.

## Shared transport, validation and errors

The shared client appends route paths to the configured base URL, which controls the version segment. It attaches the configured nonempty `x-api-key`, Bearer token, and default headers and runs configured HTTP interceptors. Use the caller's own role and project scope for sends and administrative operations. REST builders use wire enum values, snake_case keys, percent-encoded path segments, and omit null optional fields. Query serialization preserves `false` and `0`. The client parses the JSON envelope and applies the operation decoder. `ApiResponse<void>` indicates that the operation discards response data. The shared timeout defaults to 30 seconds around the HTTP send until response headers, with retries governed by `RetryPolicy` (GET, PUT and DELETE are among the default eligible verbs; POST and PATCH are excluded by default).

The following checks throw a shared `ValidationError` synchronously, before dispatch:

- Send and broadcast require either a non-null template ID or a nonempty body. The check does not trim body text or test template ID content. A title is not required by this guard.
- Broadcast with `BroadcastTargetMode.selectedUsers` requires nonempty `recipientIds`.
- Inbox search rejects a trimmed-empty query. Registration rejects a trimmed-empty device token. Both forward the original string if validation succeeds.
- Schedule update rejects `ScheduleStatus.completed`, which is a decoded server state. Active, paused and cancelled are accepted update values.

Use `try { await operation(); } on SupersoError catch (...) { ... }` to cover synchronous validation and asynchronous HTTP failures. The exported `withNotificationErrors` preserves shared `AuthenticationError`, `PermissionError`, `RateLimitError`, `NetworkError` and `CancelledError`. It converts other shared SDK errors to the base `NotificationError`, retaining status, code and details. A non-SDK exception becomes `NotificationError` with its text. `ProviderError`, `TemplateError`, and `EventError` are exported classes, but the shipped operation wrapper does not instantiate them. A trigger HTTP 422, for example, becomes `NotificationError` with status 422 and shared code `VALIDATION_ERROR`. For more specific server feedback, inspect `message` and `details`.

The wire inventory has 61 resolved dispatch rows and 60 distinct method/path templates. It includes inbox, queue and preference helper dispatches. Public aliases can reach an already-counted transport operation.

Evidence: `lib/src/notification/notification_module.dart:15–83,299–323,745–774,965–992,1368–1456`, `lib/src/client/superso_http_client.dart:185–224,239–320,337–368,438–465`, `lib/src/errors/superso_error.dart:62–70,184–197`, `lib/src/config/superso_config.dart:111–124`.

## Inbox ownership and policies (0.6.0 backend)

With a signed-in user the backend takes the inbox owner from the access token: in apps omit `userId` everywhere (`inbox.list()`, `count()`, `readAll()`, …). A different `userId` → `PermissionError` with `backendCode` `FORBIDDEN_USER`; no user at all → `USER_ID_REQUIRED` (400); `inbox.listAll()` (project-wide) → `TrustedKeyRequiredError` unless called with a trusted server key; an enforced project without a token → `UserTokenRequiredError`. Send, broadcast, trigger and schedules need the project's `notifications.send` policy (for a signed-in admin role) or a trusted server key; existing projects stay report-only until the owner enforces notifications. See the [authorization model](authorization.md).
