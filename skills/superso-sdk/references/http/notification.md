# HTTP routes: notification

Read the [domain guide](../notifications.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| GET | `/notifications/analytics` | `AnalyticsModule.get` | `dist/src/notification/analytics.js:16` |
| POST | `/notifications/broadcast` | `NotificationBroadcastModule.broadcast` | `dist/src/notification/broadcast.js:22` |
| POST | `/notifications/devices` | `DevicesModule.register` | `dist/src/notification/devices.js:25` |
| GET | `/notifications/devices` | `DevicesModule.list` | `dist/src/notification/devices.js:29` |
| PATCH | `/notifications/devices/:deviceId` | `DevicesModule.update` | `dist/src/notification/devices.js:33` |
| DELETE | `/notifications/devices/:deviceId` | `DevicesModule.unregister` | `dist/src/notification/devices.js:37` |
| GET | `/notifications/events` | `NotificationEventsModule.list` | `dist/src/notification/events.js:33` |
| GET | `/notifications/events/:id` | `NotificationEventsModule.get` | `dist/src/notification/events.js:37` |
| POST | `/notifications/events` | `NotificationEventsModule.create` | `dist/src/notification/events.js:46` |
| PATCH | `/notifications/events/:id` | `NotificationEventsModule.update` | `dist/src/notification/events.js:56` |
| DELETE | `/notifications/events/:id` | `NotificationEventsModule.delete` | `dist/src/notification/events.js:60` |
| PATCH | `/notifications/events/:id/templates` | `NotificationEventsModule.mapTemplates` | `dist/src/notification/events.js:69` |
| PATCH | `/notifications/events/:id/status` | `NotificationEventsModule.updateStatus` | `dist/src/notification/events.js:78` |
| GET | `/notifications/events/:id/history` | `NotificationEventsModule.getHistory` | `dist/src/notification/events.js:88` |
| GET | `/notifications/inbox` | `InboxModule.list` | `dist/src/notification/inbox.js:32` |
| GET | `/notifications/inbox/all` | `InboxModule.listAll` | `dist/src/notification/inbox.js:36` |
| GET | `/notifications/inbox/:id` | `InboxModule.get` | `dist/src/notification/inbox.js:40` |
| PATCH | `/notifications/inbox/:id/read` | `InboxModule.read` | `dist/src/notification/inbox.js:44` |
| PATCH | `/notifications/inbox/:id/unread` | `InboxModule.unread` | `dist/src/notification/inbox.js:48` |
| PATCH | `/notifications/inbox/read-all` | `InboxModule.readAll` | `dist/src/notification/inbox.js:53` |
| PATCH | `/notifications/inbox/:id/archive` | `InboxModule.archive` | `dist/src/notification/inbox.js:57` |
| PATCH | `/notifications/inbox/:id/restore` | `InboxModule.restore` | `dist/src/notification/inbox.js:61` |
| PATCH | `/notifications/inbox/archive-all` | `InboxModule.archiveAll` | `dist/src/notification/inbox.js:66` |
| PATCH | `/notifications/inbox/:id/star` | `InboxModule.star` | `dist/src/notification/inbox.js:70` |
| PATCH | `/notifications/inbox/:id/unstar` | `InboxModule.unstar` | `dist/src/notification/inbox.js:74` |
| POST | `/notifications/inbox/:id/click` | `InboxModule.click` | `dist/src/notification/inbox.js:78` |
| GET | `/notifications/inbox/count` | `InboxModule.count` | `dist/src/notification/inbox.js:82` |
| GET | `/notifications/inbox/categories` | `InboxModule.categories` | `dist/src/notification/inbox.js:86` |
| GET | `/notifications/inbox/history` | `InboxModule.history` | `dist/src/notification/inbox.js:90` |
| GET | `/notifications/inbox/search` | `InboxModule.search` | `dist/src/notification/inbox.js:94` |
| DELETE | `/notifications/inbox/:id` | `InboxModule.delete` | `dist/src/notification/inbox.js:98` |
| DELETE | `/notifications/inbox/:id/permanent` | `InboxModule.deletePermanent` | `dist/src/notification/inbox.js:102` |
| DELETE | `/notifications/inbox/delete-all` | `InboxModule.deleteAll` | `dist/src/notification/inbox.js:107` |
| GET | `/notifications/preferences/all` | `PreferencesModule.listAll` | `dist/src/notification/preferences.js:16` |
| GET | `/notifications/preferences` | `PreferencesModule.list` | `dist/src/notification/preferences.js:22` |
| GET | `/notifications/preferences` | `PreferencesModule.get` | `dist/src/notification/preferences.js:31` |
| PATCH | `/notifications/preferences` | `PreferencesModule.update` | `dist/src/notification/preferences.js:38` |
| POST | `/notifications/preferences/reset` | `PreferencesModule.reset` | `dist/src/notification/preferences.js:45` |
| GET | `/notifications/preferences/defaults` | `PreferencesModule.defaults` | `dist/src/notification/preferences.js:49` |
| GET | `/notifications/preferences/timezones` | `PreferencesModule.timezones` | `dist/src/notification/preferences.js:53` |
| GET | `/notifications/preferences/frequencies` | `PreferencesModule.frequencies` | `dist/src/notification/preferences.js:57` |
| GET | `/notifications/providers` | `ProvidersModule.list` | `dist/src/notification/providers.js:14` |
| GET | `/notifications/providers/status` | `ProvidersModule.status` | `dist/src/notification/providers.js:18` |
| GET | `/notifications/queue` | `QueueModule.list` | `dist/src/notification/queue.js:20` |
| DELETE | `/notifications/queue/:id` | `QueueModule.cancel` | `dist/src/notification/queue.js:24` |
| GET | `/notifications/schedules` | `SchedulesModule.list` | `dist/src/notification/schedules.js:16` |
| GET | `/notifications/schedules/:id` | `SchedulesModule.get` | `dist/src/notification/schedules.js:20` |
| POST | `/notifications/schedules` | `SchedulesModule.create` | `dist/src/notification/schedules.js:29` |
| PATCH | `/notifications/schedules/:id` | `SchedulesModule.update` | `dist/src/notification/schedules.js:33` |
| DELETE | `/notifications/schedules/:id` | `SchedulesModule.delete` | `dist/src/notification/schedules.js:37` |
| POST | `/notifications/send` | `SendModule.send` | `dist/src/notification/send.js:16` |
| GET | `/notifications/templates` | `TemplatesModule.list` | `dist/src/notification/templates.js:23` |
| GET | `/notifications/templates/:id` | `TemplatesModule.get` | `dist/src/notification/templates.js:27` |
| POST | `/notifications/templates` | `TemplatesModule.create` | `dist/src/notification/templates.js:32` |
| PUT | `/notifications/templates/:id` | `TemplatesModule.update` | `dist/src/notification/templates.js:37` |
| DELETE | `/notifications/templates/:id` | `TemplatesModule.delete` | `dist/src/notification/templates.js:41` |
| GET | `/notifications/templates/:templateId` | `TemplatesModule.preview` | `dist/src/notification/templates.js:55` |
| POST | `/notifications/send` | `TemplatesModule.preview` | `dist/src/notification/templates.js:56` |
| POST | `/notifications/trigger` | `TriggerModule.trigger` | `dist/src/notification/trigger.js:18` |
