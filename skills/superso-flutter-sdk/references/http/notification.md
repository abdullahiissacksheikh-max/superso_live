# HTTP routes for notification

[Domain behavior and usage](../notifications.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/notification.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `InboxModule.list` | `GET /notifications/inbox` | `InboxList` | `lib/src/notification/notification_module.dart:129` |
| `InboxModule.listAll` | `GET /notifications/inbox/all` | `InboxList` | `lib/src/notification/notification_module.dart:164` |
| `InboxModule.readAll` | `PATCH /notifications/inbox/read-all` | `void` | `lib/src/notification/notification_module.dart:217` |
| `InboxModule.archiveAll` | `PATCH /notifications/inbox/archive-all` | `void` | `lib/src/notification/notification_module.dart:230` |
| `InboxModule.delete` | `DELETE /notifications/inbox/:id` | `void` | `lib/src/notification/notification_module.dart:241` |
| `InboxModule.deletePermanent` | `DELETE /notifications/inbox/:id/permanent` | `void` | `lib/src/notification/notification_module.dart:251` |
| `InboxModule.deleteAll` | `DELETE /notifications/inbox/delete-all` | `void` | `lib/src/notification/notification_module.dart:263` |
| `InboxModule.count` | `GET /notifications/inbox/count` | `InboxCounts` | `lib/src/notification/notification_module.dart:274` |
| `InboxModule.categories` | `GET /notifications/inbox/categories` | `List<String>` | `lib/src/notification/notification_module.dart:285` |
| `InboxModule.history` | `GET /notifications/inbox/history` | `InboxList` | `lib/src/notification/notification_module.dart:310` |
| `InboxModule.search` | `GET /notifications/inbox/search` | `InboxList` | `lib/src/notification/notification_module.dart:337` |
| `InboxModule.get` | `GET /notifications/inbox/:id` | `InboxItem` | `lib/src/notification/notification_module.dart:360` / `lib/src/notification/notification_module.dart:184` |
| `InboxModule.click` | `POST /notifications/inbox/:id/click` | `InboxItem` | `lib/src/notification/notification_module.dart:361` / `lib/src/notification/notification_module.dart:210` |
| `InboxModule.read` | `PATCH /notifications/inbox/:id/read` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:187` |
| `InboxModule.unread` | `PATCH /notifications/inbox/:id/unread` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:191` |
| `InboxModule.archive` | `PATCH /notifications/inbox/:id/archive` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:195` |
| `InboxModule.restore` | `PATCH /notifications/inbox/:id/restore` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:199` |
| `InboxModule.star` | `PATCH /notifications/inbox/:id/star` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:202` |
| `InboxModule.unstar` | `PATCH /notifications/inbox/:id/unstar` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:206` |
| `TemplatesModule.list` | `GET /notifications/templates` | `NotificationPage<NotificationTemplate>` | `lib/src/notification/notification_module.dart:390` |
| `TemplatesModule.get` | `GET /notifications/templates/:id` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:410` |
| `TemplatesModule.create` | `POST /notifications/templates` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:428` |
| `TemplatesModule.update` | `PUT /notifications/templates/:id` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:458` |
| `TemplatesModule.delete` | `DELETE /notifications/templates/:id` | `void` | `lib/src/notification/notification_module.dart:479` |
| `EventsModule.list` | `GET /notifications/events` | `NotificationEventPage` | `lib/src/notification/notification_module.dart:524` |
| `EventsModule.get` | `GET /notifications/events/:id` | `NotificationEvent` | `lib/src/notification/notification_module.dart:545` |
| `EventsModule.create` | `POST /notifications/events` | `NotificationEvent` | `lib/src/notification/notification_module.dart:565` |
| `EventsModule.update` | `PATCH /notifications/events/:id` | `NotificationEvent` | `lib/src/notification/notification_module.dart:596` |
| `EventsModule.delete` | `DELETE /notifications/events/:id` | `void` | `lib/src/notification/notification_module.dart:615` |
| `EventsModule.mapTemplates` | `PATCH /notifications/events/:id/templates` | `List<EventTemplateMapping>` | `lib/src/notification/notification_module.dart:630` |
| `EventsModule.updateStatus` | `PATCH /notifications/events/:id/status` | `NotificationEvent` | `lib/src/notification/notification_module.dart:654` |
| `EventsModule.getHistory` | `GET /notifications/events/:id/history` | `EventHistoryResult` | `lib/src/notification/notification_module.dart:672` |
| `SchedulesModule.list` | `GET /notifications/schedules` | `NotificationPage<NotificationSchedule>` | `lib/src/notification/notification_module.dart:704` |
| `SchedulesModule.get` | `GET /notifications/schedules/:id` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:724` |
| `SchedulesModule.create` | `POST /notifications/schedules` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:747` |
| `SchedulesModule.update` | `PATCH /notifications/schedules/:id` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:789` |
| `SchedulesModule.delete` | `DELETE /notifications/schedules/:id` | `void` | `lib/src/notification/notification_module.dart:814` |
| `QueueModule.cancel` | `DELETE /notifications/queue/:id` | `void` | `lib/src/notification/notification_module.dart:867` |
| `QueueModule.list` | `GET /notifications/queue` | `NotificationPage<QueueItem>` | `lib/src/notification/notification_module.dart:890` / `lib/src/notification/notification_module.dart:850` |
| `DevicesModule.register` | `POST /notifications/devices` | `NotificationDevice` | `lib/src/notification/notification_module.dart:944` |
| `DevicesModule.list` | `GET /notifications/devices` | `NotificationPage<NotificationDevice>` | `lib/src/notification/notification_module.dart:966` |
| `DevicesModule.update` | `PATCH /notifications/devices/:deviceId` | `NotificationDevice` | `lib/src/notification/notification_module.dart:991` |
| `DevicesModule.unregister` | `DELETE /notifications/devices/:deviceId` | `void` | `lib/src/notification/notification_module.dart:1006` |
| `PreferencesModule.get` | `GET /notifications/preferences` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1060` |
| `PreferencesModule.update` | `PATCH /notifications/preferences` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1085` |
| `PreferencesModule.reset` | `POST /notifications/preferences/reset` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1113` |
| `PreferencesModule.defaults` | `GET /notifications/preferences/defaults` | `Map<String, dynamic>` | `lib/src/notification/notification_module.dart:1124` |
| `PreferencesModule.timezones` | `GET /notifications/preferences/timezones` | `List<String>` | `lib/src/notification/notification_module.dart:1134` |
| `PreferencesModule.frequencies` | `GET /notifications/preferences/frequencies` | `List<String>` | `lib/src/notification/notification_module.dart:1144` |
| `PreferencesModule.listAll` | `GET /notifications/preferences/all` | `NotificationPage<NotificationPreference>` | `lib/src/notification/notification_module.dart:1160` / `lib/src/notification/notification_module.dart:1035` |
| `PreferencesModule.list` | `GET /notifications/preferences` | `NotificationPage<NotificationPreference>` | `lib/src/notification/notification_module.dart:1160` / `lib/src/notification/notification_module.dart:1050` |
| `ProvidersModule.list` | `GET /notifications/providers` | `List<NotificationProvider>` | `lib/src/notification/notification_module.dart:1227` |
| `ProvidersModule.status` | `GET /notifications/providers/status` | `Map<String, dynamic>` | `lib/src/notification/notification_module.dart:1247` |
| `NotificationModule.send` | `POST /notifications/send` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1355` |
| `NotificationModule.broadcast` | `POST /notifications/broadcast` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1405` |
| `NotificationModule.trigger` | `POST /notifications/trigger` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1435` |
| `NotificationModule.analytics` | `GET /notifications/analytics` | `NotificationAnalytics` | `lib/src/notification/notification_module.dart:1565` |
