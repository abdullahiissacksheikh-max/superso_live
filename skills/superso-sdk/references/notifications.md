# Notifications — supersosdk@0.7.0

Start with `new Superso(options).notification` (singular SDK property, plural HTTP path). Send, broadcast, trigger, event management, delivery logs and analytics are flat methods. Inbox, templates, schedules, queue, devices, preferences and providers are properties. See [typed call recipes](../examples/notifications.ts) for every operation below and [mocked HTTP checks](../scripts/mock-notifications.mjs) for transport behavior.

## Pick the operation

- Send one message with `send`. Required keys are `channel` and `recipient_id`. Provide either direct content or a template as appropriate for your project. Supported channel literals are `inapp`, `push`, `email`, `sms`. Broadcast targets are `device_users`, `auth_users`, and `selected_users`. The SDK forwards the optional `target_mode`; it does not populate a default. With `selected_users`, provide a nonempty `recipient_ids` array.
- For template-based orchestration, `createEvent({event_key, name})` can omit `templates` and add mappings later with `mapTemplates(eventId, [{channel, template_slug}])`. The mapping write sends a full replacement, including an empty list to clear it. `updateStatus(eventId, {active: false})` uses `active`. `updateEvent(eventId, {is_active: false})` uses `is_active`. Trigger by **event key**, not resource ID, with `trigger({event_key, recipient_id, ...})` or its `triggerEvent` alias. The caller supplies a configured event and mappings. The SDK does not prefetch or validate mappings before trigger. The response uses `is_dry_run`, and `channels_skipped` contains `{channel, reason}` entries.
- For a trigger dry run, use `trigger({event_key, recipient_id, dry_run: true})`. This still makes a POST. For `templates.preview(templateId, recipientId, context?)`, the SDK first GETs the template's channel and then sends a **real test notification** via `POST /notifications/send`, passing that channel, the recipient ID, template ID and optional context. Preview does not invoke the local send validator. Use a controlled recipient.
- In-app inbox reads support `limit` and `offset`. Since 0.6.0 the backend takes the inbox owner from the signed-in user's token: in apps sign the user in and omit `user_id`/`userId` everywhere (`inbox.list()`, `readAll()`, `archiveAll()`, `deleteAll()`); the batch mutations send `{}` without it and `{user_id}` only when given. A different `user_id` → 403 `FORBIDDEN_USER` (an `InboxError`; check `backendCode`), no user at all → 400 `USER_ID_REQUIRED`, `listAll()` (project-wide) → `TrustedKeyRequiredError` unless called with a trusted server key, and an enforced project without a token → `UserTokenRequiredError`. Only a trusted server passes explicit user ids. `deletePermanent(id)` calls a distinct permanent-delete route. `search({q, user_id?, limit?, offset?})` uses `q`, while the general list DTO has optional `search`.
- Notification events are saved channel-to-template definitions. The SDK implements their management, triggering and history as HTTP requests. The notification module has no socket, subscription, push permission, browser service worker or device token acquisition interface. `devices.register` takes an existing token and platform (`android`, `ios`, or `web`), with optional `fcm` or `apns` provider. Use inbox reads and `queue.list` for the corresponding SDK state.
- Schedule one-time work with `schedule_type: "once"` and `run_at`, recurring work with `schedule_type: "recurring"` and `cron_expression`. `recipient_type: "user"` requires `recipient_ref`. The SDK forwards date, timezone and cron strings. Check the caller's time zone and date formats before submitting.
- `queue.list` reads queue state, `queue.cancel` sends DELETE and `queue.retry` (0.7.0) POSTs a retry. **Removed in 0.6.0:** `queue.get`, `queue.statistics`, `queue.worker`, `queue.history`, `logs()` and `LogsModule` (dashboard-only; they never had an SDK route). Use the dashboard. `NotificationLog` aliases `QueueItem`. The module provides no direct enqueue call. `providers.list` returns per-channel provider name and configured flag. `providers.status` returns per-channel configured flags. These are status reads.
- **User-scoped preferences and devices (0.7.0).** `userId`/`user_id` is optional for `preferences.get(params?)`, `update(request?)`, `reset(request?)`, `categories(userId?)`, `preview(request?)`, `devices.register(request)` (`device_token` and `platform` still required) and `devices.list()`; the SDK sends it only when given. With a signed-in user the backend takes the user from the access token: omit it. Another `user_id` → 403 `FORBIDDEN_USER`; another user's device → 404; without a user token only a trusted server key may name a user (report-only projects log `X-Superso-Policy: would-deny notifications.user_data` and continue; enforced projects answer 401 `MISSING_ACCESS_TOKEN`). `preferences.listAll()` (`GET /preferences/all`) is the only project-wide listing and needs a trusted server key (403 `TRUSTED_KEY_REQUIRED` → `TrustedKeyRequiredError`); `preferences.list()` (`GET /preferences`) is scoped to the signed-in user and returns that user's single record (a key-only call without a user token gets 401 `MISSING_ACCESS_TOKEN` in an enforced project, continues with a logged `would-deny` in report-only, and a trusted key with no user token may list project-wide); `preferences.get()` is the clearer call for the signed-in user. Note: the published 0.7.0 package README, CHANGELOG and JSDoc still describe `list()` as project-wide for a trusted key; this skill is the corrected statement. Bodies on these routes must be JSON objects (415 `UNSUPPORTED_MEDIA_TYPE`; the SDK always sends JSON). New reads: `preferences.categories(userId?)` (`PreferenceCategory[]`: `key`, `name`, `enabled`), `preferences.languages()` (`LanguageOption[]`) and `preferences.preview({user_id?, channel?, category?})` (`PreferencePreviewResult`: `will_receive`, `blocked_by?`, `channels`, `notes`). Preference defaults, supported timezones and supported frequencies have dedicated reads.
- **Event templates, test and channels (0.7.0).** `getEventTemplates(id)` (alias `events.templates(id)`) reads an event's template mappings (`EventTemplatesResult`: `{items, total}`). `testEvent(id, {recipient_id, recipient_ref?, context?, channels?, dry_run?})` (alias `events.test`) **really delivers** to the recipient unless `dry_run: true`: the backend does not default `dry_run`, so pass it explicitly and use a controlled recipient; it needs the project's `notifications.send` policy for the signed-in user or a trusted server key. `notification.channels.list()` / `.get(channel)` (`NotificationChannelsModule`, not the Realtime `ChannelsModule`) read each delivery channel (`ChannelDetail`: `channel`, `name`, `description`, `enabled`). `queue.retry(id)` re-queues a failed item and needs the same policy or a trusted server key. Required arguments (`id`, `channel`, `recipient_id`) are validated before any request. The backend compatibility aliases `PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:id` and `GET /preferences/users/:id` are deliberately **not** SDK methods: use `updateEvent`, `mapTemplates`, `inbox.list({user_id})` and `preferences.get({user_id})`.

Evidence: `dist/src/notification/notification.js:45–131`, `requests.d.ts`, `responses.d.ts`, `types.d.ts` and the operation callsites below.

## Shared wire behavior and authentication

The shared client concatenates the configured base URL and path. Set the version prefix, if needed, in `baseUrl`. All listed requests use the project's configured `x-api-key` and `Authorization: Bearer <accessToken>` when configured. The client also supplies the configured default headers and defaults to JSON content type. The module does not infer project roles or user scope from a recipient ID. JSON keys and query parameter names retain the declared snake_case. The query helper skips undefined values. The shared URL helper also skips null and encodes values with `URLSearchParams`, preserving `false` and `0`. All dynamic path IDs are passed through `encodeURIComponent`.

Methods return `Promise<ApiResponse<T>>`, with `T` shown in the tables. The shared client parses the envelope and returns it directly. It does not transform field names, unwrap `data`, validate response DTOs, or retry these requests. The configured HTTP timeout (30 seconds by default) applies while awaiting `fetch`; there is no notification-specific timeout or request options parameter. Every endpoint has a typed recipe. Method body/query DTOs, including all optional fields, are defined in `dist/src/notification/requests.d.ts`; payload definitions are in `types.d.ts` and `responses.d.ts`. `NotificationPage<T>` is `{items: T[], total: number, limit: number, offset: number}`; `InboxList` adds `unread_count`.

Evidence: `dist/src/notification/client.js:14–25`, `dist/src/client/HttpClient.js:94–146`, `dist/src/config/SupersoConfig.js:7–17,56–64`, `dist/src/utils/url.js:6–15`.

## Local validation and error mapping

Local validation throws shared `ValidationError` synchronously, before a request is made. Use `try { await operation(); } catch (error) { ... }` to catch both synchronous validation and asynchronous HTTP failures.

| Operation | Checks before HTTP |
| --- | --- |
| `send` | Supported channel and truthy `recipient_id`. |
| `broadcast` | Supported channel. `selected_users` requires nonempty `recipient_ids`. |
| `trigger` / `triggerEvent` | Truthy `event_key` and `recipient_id`. |
| `createEvent` | Truthy `event_key` and `name`. Each supplied template mapping needs truthy `channel` and `template_slug`. |
| `templates.create` | Required name (max 255), slug (matches `^[a-z0-9][a-z0-9-]*$`, max 128), channel, email subject (max 998 if present), and body (max 65,535). |
| `templates.update` | Applies max length checks to supplied name, subject and body. Validates a supplied slug or channel. Explicit email channel with empty subject fails. Omitting subject is allowed on an update, and empty name/body are not rejected locally. |
| `schedules.create` | Truthy name, channel, recipient type and schedule type. User requires recipient ref. Once requires run time. Recurring requires a cron expression. |
| `devices.register` | Truthy device token and platform (`user_id` optional since 0.7.0). |
| `devices.update` / `devices.unregister` | Non-empty `deviceId` (`ValidationError` before any request since 0.7.0). |
| `preferences.get` / `.update` / `.reset` / `.categories` / `.preview` | No required `user_id` since 0.7.0 (sent only when given). |
| `getEventTemplates` / `testEvent` / `queue.retry` | Non-empty `id`; `testEvent` also requires `recipient_id`. |
| `channels.get` | Non-empty `channel`. |

The remaining operations do not add local validation beyond wire construction. HTTP errors preserve `AuthenticationError`, `RateLimitError` and `NetworkError`. For other thrown SDK errors, the wrapper retains message, status and details under the mapped subclass and gives it the domain error code. A thrown non-SDK error maps to the same subclass with its message. Mapped subclasses are `DeliveryError` for send, broadcast, queue, logs and analytics, `TriggerError` for trigger, `EventError` for event definitions and history, `InboxError` for inbox, `TemplateError` for templates including preview, `ScheduleError` for schedules, and `ProviderError` for devices, preferences and provider status. For example, an HTTP 422 from trigger becomes `TriggerError` with `status: 422` and `code: "TRIGGER_ERROR"`. Use status and response details for a more specific diagnosis.

Root exports include these error classes, `withNotificationErrors`, `toNotificationQuery`, `validateSendRequest`, `validateBroadcastRequest`, `validateTriggerRequest`, `validateTemplateCreateRequest`, `validateTemplateUpdateRequest` and `validateTemplateSlug`. Event-create and schedule-create validators are file-local. The barrel also exposes `NotificationModule`, `SendModule`, `NotificationBroadcastModule`, `TriggerModule`, `AnalyticsModule`, `NotificationEventsModule` and the seven named submodule classes. Use the façade for application integration. The declaration inventory records advanced constructors and interfaces.

Evidence: `dist/src/notification/validators.js:10–107`, `events.js:90–103`, `schedules.js:39–59`, `devices.js:14–25`, `preferences.js:26–45`, `errors.js:15–109`, `index.d.ts:8–27`.

## Endpoint catalog

Every path below is relative to the configured base URL. Source references in the tables are relative to `dist/src/notification/`. The catalog lists 72 shipped HTTP call sites. Normalizing parameter names and merging equivalent routes leaves 68 distinct method/path templates. The `triggerEvent` alias has no additional callsite. Preview is one SDK operation with two call sites. Query and body objects use the exact parameter types shown by the declaration signatures. A dash in the wire data column denotes no body or query.

### Delivery and observability

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `send(request: NotificationSendRequest)` | `POST /notifications/send` | JSON `request` | `NotificationSendResult` | `send.js:16` |
| `broadcast(request: BroadcastRequest)` | `POST /notifications/broadcast` | JSON `request` | `BroadcastResult` | `broadcast.js:22` |
| `trigger(request: TriggerRequest)` | `POST /notifications/trigger` | JSON `request` | `TriggerResult` | `trigger.js:18` |
| `analytics(params?: AnalyticsParams)` | `GET /notifications/analytics` | Query from `params` | `Analytics` | `analytics.js:16` |

### Event definitions

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `listEvents(params?: EventListParams)` | `GET /notifications/events` | Query from `params` | `NotificationPage<NotificationEvent>` | `events.js:32` |
| `getEvent(id: string)` | `GET /notifications/events/:id` | — | `NotificationEvent` | `events.js:36` |
| `createEvent(request: EventCreateRequest)` | `POST /notifications/events` | JSON `request` | `NotificationEvent` | `events.js:45` |
| `updateEvent(id: string, request: EventUpdateRequest)` | `PATCH /notifications/events/:id` | JSON `request` | `NotificationEvent` | `events.js:55` |
| `deleteEvent(id: string)` | `DELETE /notifications/events/:id` | — | `NotificationActionResult` | `events.js:59` |
| `mapTemplates(id: string, templates: EventTemplateMappingInput[])` | `PATCH /notifications/events/:id/templates` | JSON `{templates}` | `EventTemplateMapping[]` | `events.js:68` |
| `updateStatus(id: string, request: EventStatusUpdateRequest)` | `PATCH /notifications/events/:id/status` | JSON `request` | `NotificationEvent` | `events.js:77` |
| `getEventHistory(id: string, params?: EventHistoryParams)` | `GET /notifications/events/:id/history` | Query from `params` | `EventHistoryResult` | `events.js:87` |
| `getEventTemplates(id: string)` (0.7.0) | `GET /notifications/events/:id/templates` | — | `EventTemplatesResult` | `events.js:98` |
| `testEvent(id: string, request: EventTestRequest)` (0.7.0, real delivery unless `dry_run`) | `POST /notifications/events/:id/test` | JSON `request` | `TriggerResult` | `events.js:114` |

### In-app inbox

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `inbox.list(params?: InboxListParams)` | `GET /notifications/inbox` | Query from `params` | `InboxList` | `inbox.js:20` |
| `inbox.listAll(params?: Omit<InboxListParams, 'user_id'>)` | `GET /notifications/inbox/all` | Query from `params` | `InboxList` | `inbox.js:24` |
| `inbox.get(id: string)` | `GET /notifications/inbox/:id` | — | `InboxItem` | `inbox.js:28` |
| `inbox.read(id: string)` | `PATCH /notifications/inbox/:id/read` | — | `InboxActionResult` | `inbox.js:32` |
| `inbox.unread(id: string)` | `PATCH /notifications/inbox/:id/unread` | — | `InboxActionResult` | `inbox.js:36` |
| `inbox.readAll(userId?: string)` | `PATCH /notifications/inbox/read-all` | JSON `{}`, or `{user_id}` when given (0.6.0) | `InboxActionResult` | `inbox.js:41` |
| `inbox.archive(id: string)` | `PATCH /notifications/inbox/:id/archive` | — | `InboxActionResult` | `inbox.js:45` |
| `inbox.restore(id: string)` | `PATCH /notifications/inbox/:id/restore` | — | `InboxActionResult` | `inbox.js:49` |
| `inbox.archiveAll(userId?: string)` | `PATCH /notifications/inbox/archive-all` | JSON `{}`, or `{user_id}` when given (0.6.0) | `InboxActionResult` | `inbox.js:54` |
| `inbox.star(id: string)` | `PATCH /notifications/inbox/:id/star` | — | `InboxActionResult` | `inbox.js:58` |
| `inbox.unstar(id: string)` | `PATCH /notifications/inbox/:id/unstar` | — | `InboxActionResult` | `inbox.js:62` |
| `inbox.click(id: string)` | `POST /notifications/inbox/:id/click` | — | `InboxActionResult` | `inbox.js:66` |
| `inbox.count(params?: InboxCountParams)` | `GET /notifications/inbox/count` | Query from `params` | `InboxCountResult` | `inbox.js:70` |
| `inbox.categories(params?: InboxCategoriesParams)` | `GET /notifications/inbox/categories` | Query from `params` | `string[]` | `inbox.js:74` |
| `inbox.history(params?: InboxHistoryParams)` | `GET /notifications/inbox/history` | Query from `params` | `InboxList` | `inbox.js:78` |
| `inbox.search(params: InboxSearchParams)` | `GET /notifications/inbox/search` | Query from `params` | `InboxList` | `inbox.js:82` |
| `inbox.delete(id: string)` | `DELETE /notifications/inbox/:id` | — | `InboxActionResult` | `inbox.js:86` |
| `inbox.deletePermanent(id: string)` | `DELETE /notifications/inbox/:id/permanent` | — | `InboxActionResult` | `inbox.js:90` |
| `inbox.deleteAll(userId?: string)` | `DELETE /notifications/inbox/delete-all` | JSON `{}`, or `{user_id}` when given (0.6.0) | `InboxActionResult` | `inbox.js:95` |

### Templates

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `templates.list(params?: TemplateListParams)` | `GET /notifications/templates` | Query from `params` | `NotificationPage<Template>` | `templates.js:22` |
| `templates.get(id: string)` | `GET /notifications/templates/:id` | — | `Template` | `templates.js:26` |
| `templates.create(request: TemplateCreateRequest)` | `POST /notifications/templates` | JSON `request` | `Template` | `templates.js:31` |
| `templates.update(id: string, request: TemplateUpdateRequest)` | `PUT /notifications/templates/:id` | JSON `request` | `Template` | `templates.js:36` |
| `templates.delete(id: string)` | `DELETE /notifications/templates/:id` | — | `NotificationActionResult` | `templates.js:40` |
| `templates.preview(templateId: string, recipientId: string, context?: Record<string, unknown>)` | `GET /notifications/templates/:templateId` | — | `Template` (intermediate lookup) | `templates.js:54` |
| `templates.preview(templateId: string, recipientId: string, context?: Record<string, unknown>)` | `POST /notifications/send` | JSON `{channel: template.data.channel, recipient_id: recipientId, template_id: templateId, context?}` | `NotificationSendResult` | `templates.js:55` |

### Schedules

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `schedules.list(params?: ScheduleListParams)` | `GET /notifications/schedules` | Query from `params` | `NotificationPage<Schedule>` | `schedules.js:15` |
| `schedules.get(id: string)` | `GET /notifications/schedules/:id` | — | `Schedule` | `schedules.js:19` |
| `schedules.create(request: ScheduleCreateRequest)` | `POST /notifications/schedules` | JSON `request` | `Schedule` | `schedules.js:28` |
| `schedules.update(id: string, request: ScheduleUpdateRequest)` | `PATCH /notifications/schedules/:id` | JSON `request` | `Schedule` | `schedules.js:32` |
| `schedules.delete(id: string)` | `DELETE /notifications/schedules/:id` | — | `NotificationActionResult` | `schedules.js:36` |

### Queue

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `queue.list(params?: QueueListParams)` | `GET /notifications/queue` | Query from `params` | `NotificationPage<QueueItem>` | `queue.js:16` |
| `queue.cancel(id: string)` | `DELETE /notifications/queue/:id` | — | `NotificationActionResult` | `queue.js:36` |
| `queue.retry(id: string)` (0.7.0) | `POST /notifications/queue/:id/retry` | — | `null` data | `queue.js:32` |

### Devices

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `devices.register(request: DeviceRegisterRequest)` (`user_id` optional) | `POST /notifications/devices` | JSON `request` | `Device` | `devices.js:24` |
| `devices.list(params?: DeviceListParams)` | `GET /notifications/devices` | Query from `params` | `NotificationPage<Device>` | `devices.js:28` |
| `devices.update(deviceId: string, request: DeviceUpdateRequest)` | `PATCH /notifications/devices/:deviceId` | JSON `request` | `Device` | `devices.js:32` |
| `devices.unregister(deviceId: string)` | `DELETE /notifications/devices/:deviceId` | — | `NotificationActionResult` | `devices.js:36` |

### Preferences

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `preferences.listAll(params?: PreferenceListParams)` (project-wide; trusted server key) | `GET /notifications/preferences/all` | Query from `params` | `NotificationPage<NotificationPreference>` | `preferences.js:16` |
| `preferences.list(params?: PreferenceListParams)` (scoped to the signed-in user; one record) | `GET /notifications/preferences` | Query from `params` | `NotificationPage<NotificationPreference>` | `preferences.js:22` |
| `preferences.get(params?: PreferenceGetParams)` | `GET /notifications/preferences` | Query from `params` | `NotificationPreference` | `preferences.js:31` |
| `preferences.update(request?: PreferenceUpdateRequest)` | `PATCH /notifications/preferences` | JSON `request` | `NotificationPreference` | `preferences.js:38` |
| `preferences.reset(request?: PreferenceResetRequest)` | `POST /notifications/preferences/reset` | JSON `request` | `PreferenceResetResult` | `preferences.js:45` |
| `preferences.defaults()` | `GET /notifications/preferences/defaults` | — | `NotificationPreference` | `preferences.js:49` |
| `preferences.timezones()` | `GET /notifications/preferences/timezones` | — | `TimezoneOption[]` | `preferences.js:53` |
| `preferences.frequencies()` | `GET /notifications/preferences/frequencies` | — | `DeliveryFrequencyOption[]` | `preferences.js:57` |
| `preferences.categories(userId?: string)` (0.7.0) | `GET /notifications/preferences/categories` | Query `user_id` only when given | `PreferenceCategory[]` | `preferences.js:80` |
| `preferences.languages()` (0.7.0) | `GET /notifications/preferences/languages` | — | `LanguageOption[]` | `preferences.js:86` |
| `preferences.preview(request?: PreferencePreviewRequest)` (0.7.0) | `POST /notifications/preferences/preview` | JSON `request` (`user_id` only when given) | `PreferencePreviewResult` | `preferences.js:102` |

### Channels (0.7.0)

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `channels.list()` | `GET /notifications/channels` | — | `ChannelDetail[]` | `channels.js:17` |
| `channels.get(channel: NotificationChannel)` | `GET /notifications/channels/:channel` | — | `ChannelDetail` | `channels.js:24` |

### Providers

| SDK signature | Method and path | Wire data | Response data type | Evidence |
| --- | --- | --- | --- | --- |
| `providers.list()` | `GET /notifications/providers` | — | `ProviderConfigMap` | `providers.js:14` |
| `providers.status()` | `GET /notifications/providers/status` | — | `ProviderStatusMap` | `providers.js:18` |
