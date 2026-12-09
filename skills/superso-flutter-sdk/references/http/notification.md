# HTTP routes for notification

[Domain behavior and usage](../notifications.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/notification.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `InboxModule.list` | `GET /notifications/inbox` | `InboxList` | `lib/src/notification/notification_module.dart:130` |
| `InboxModule.listAll` | `GET /notifications/inbox/all` | `InboxList` | `lib/src/notification/notification_module.dart:165` |
| `InboxModule.readAll` | `PATCH /notifications/inbox/read-all` | `void` | `lib/src/notification/notification_module.dart:218` |
| `InboxModule.archiveAll` | `PATCH /notifications/inbox/archive-all` | `void` | `lib/src/notification/notification_module.dart:231` |
| `InboxModule.delete` | `DELETE /notifications/inbox/:id` | `void` | `lib/src/notification/notification_module.dart:242` |
| `InboxModule.deletePermanent` | `DELETE /notifications/inbox/:id/permanent` | `void` | `lib/src/notification/notification_module.dart:252` |
| `InboxModule.deleteAll` | `DELETE /notifications/inbox/delete-all` | `void` | `lib/src/notification/notification_module.dart:264` |
| `InboxModule.count` | `GET /notifications/inbox/count` | `InboxCounts` | `lib/src/notification/notification_module.dart:275` |
| `InboxModule.categories` | `GET /notifications/inbox/categories` | `List<String>` | `lib/src/notification/notification_module.dart:286` |
| `InboxModule.history` | `GET /notifications/inbox/history` | `InboxList` | `lib/src/notification/notification_module.dart:311` |
| `InboxModule.search` | `GET /notifications/inbox/search` | `InboxList` | `lib/src/notification/notification_module.dart:338` |
| `InboxModule.get` | `GET /notifications/inbox/:id` | `InboxItem` | `lib/src/notification/notification_module.dart:361` / `lib/src/notification/notification_module.dart:185` |
| `InboxModule.click` | `POST /notifications/inbox/:id/click` | `InboxItem` | `lib/src/notification/notification_module.dart:362` / `lib/src/notification/notification_module.dart:211` |
| `InboxModule.read` | `PATCH /notifications/inbox/:id/read` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:188` |
| `InboxModule.unread` | `PATCH /notifications/inbox/:id/unread` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:192` |
| `InboxModule.archive` | `PATCH /notifications/inbox/:id/archive` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:196` |
| `InboxModule.restore` | `PATCH /notifications/inbox/:id/restore` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:200` |
| `InboxModule.star` | `PATCH /notifications/inbox/:id/star` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:203` |
| `InboxModule.unstar` | `PATCH /notifications/inbox/:id/unstar` | `InboxItem` | `lib/src/notification/notification_module.dart:363` / `lib/src/notification/notification_module.dart:207` |
| `TemplatesModule.list` | `GET /notifications/templates` | `NotificationPage<NotificationTemplate>` | `lib/src/notification/notification_module.dart:391` |
| `TemplatesModule.get` | `GET /notifications/templates/:id` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:411` |
| `TemplatesModule.create` | `POST /notifications/templates` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:429` |
| `TemplatesModule.update` | `PUT /notifications/templates/:id` | `NotificationTemplate` | `lib/src/notification/notification_module.dart:459` |
| `TemplatesModule.delete` | `DELETE /notifications/templates/:id` | `void` | `lib/src/notification/notification_module.dart:480` |
| `EventsModule.list` | `GET /notifications/events` | `NotificationEventPage` | `lib/src/notification/notification_module.dart:525` |
| `EventsModule.get` | `GET /notifications/events/:id` | `NotificationEvent` | `lib/src/notification/notification_module.dart:546` |
| `EventsModule.create` | `POST /notifications/events` | `NotificationEvent` | `lib/src/notification/notification_module.dart:566` |
| `EventsModule.update` | `PATCH /notifications/events/:id` | `NotificationEvent` | `lib/src/notification/notification_module.dart:597` |
| `EventsModule.delete` | `DELETE /notifications/events/:id` | `void` | `lib/src/notification/notification_module.dart:616` |
| `EventsModule.mapTemplates` | `PATCH /notifications/events/:id/templates` | `List<EventTemplateMapping>` | `lib/src/notification/notification_module.dart:631` |
| `EventsModule.updateStatus` | `PATCH /notifications/events/:id/status` | `NotificationEvent` | `lib/src/notification/notification_module.dart:655` |
| `EventsModule.getHistory` | `GET /notifications/events/:id/history` | `EventHistoryResult` | `lib/src/notification/notification_module.dart:673` |
| `EventsModule.templates` | `GET /notifications/events/:id/templates` | `EventTemplateMappingList` | `lib/src/notification/notification_module.dart:691` |
| `EventsModule.test` | `POST /notifications/events/:id/test` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:718` |
| `SchedulesModule.list` | `GET /notifications/schedules` | `NotificationPage<NotificationSchedule>` | `lib/src/notification/notification_module.dart:755` |
| `SchedulesModule.get` | `GET /notifications/schedules/:id` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:775` |
| `SchedulesModule.create` | `POST /notifications/schedules` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:798` |
| `SchedulesModule.update` | `PATCH /notifications/schedules/:id` | `NotificationSchedule` | `lib/src/notification/notification_module.dart:840` |
| `SchedulesModule.delete` | `DELETE /notifications/schedules/:id` | `void` | `lib/src/notification/notification_module.dart:865` |
| `QueueModule.retry` | `POST /notifications/queue/:id/retry` | `void` | `lib/src/notification/notification_module.dart:921` |
| `QueueModule.cancel` | `DELETE /notifications/queue/:id` | `void` | `lib/src/notification/notification_module.dart:928` |
| `QueueModule.list` | `GET /notifications/queue` | `NotificationPage<QueueItem>` | `lib/src/notification/notification_module.dart:951` / `lib/src/notification/notification_module.dart:901` |
| `DevicesModule.register` | `POST /notifications/devices` | `NotificationDevice` | `lib/src/notification/notification_module.dart:1013` |
| `DevicesModule.list` | `GET /notifications/devices` | `NotificationPage<NotificationDevice>` | `lib/src/notification/notification_module.dart:1036` |
| `DevicesModule.update` | `PATCH /notifications/devices/:deviceId` | `NotificationDevice` | `lib/src/notification/notification_module.dart:1062` |
| `DevicesModule.unregister` | `DELETE /notifications/devices/:deviceId` | `void` | `lib/src/notification/notification_module.dart:1078` |
| `PreferencesModule.get` | `GET /notifications/preferences` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1146` |
| `PreferencesModule.update` | `PATCH /notifications/preferences` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1175` |
| `PreferencesModule.reset` | `POST /notifications/preferences/reset` | `NotificationPreference` | `lib/src/notification/notification_module.dart:1204` |
| `PreferencesModule.defaults` | `GET /notifications/preferences/defaults` | `Map<String, dynamic>` | `lib/src/notification/notification_module.dart:1217` |
| `PreferencesModule.timezones` | `GET /notifications/preferences/timezones` | `List<String>` | `lib/src/notification/notification_module.dart:1227` |
| `PreferencesModule.frequencies` | `GET /notifications/preferences/frequencies` | `List<String>` | `lib/src/notification/notification_module.dart:1237` |
| `PreferencesModule.categories` | `GET /notifications/preferences/categories` | `List<NotificationPreferenceCategory>` | `lib/src/notification/notification_module.dart:1252` |
| `PreferencesModule.languages` | `GET /notifications/preferences/languages` | `List<NotificationLanguageOption>` | `lib/src/notification/notification_module.dart:1266` |
| `PreferencesModule.preview` | `POST /notifications/preferences/preview` | `NotificationPreferencePreview` | `lib/src/notification/notification_module.dart:1284` |
| `PreferencesModule.listAll` | `GET /notifications/preferences/all` | `NotificationPage<NotificationPreference>` | `lib/src/notification/notification_module.dart:1310` / `lib/src/notification/notification_module.dart:1117` |
| `PreferencesModule.list` | `GET /notifications/preferences` | `NotificationPage<NotificationPreference>` | `lib/src/notification/notification_module.dart:1310` / `lib/src/notification/notification_module.dart:1134` |
| `NotificationChannelsModule.list` | `GET /notifications/channels` | `List<NotificationChannelDetail>` | `lib/src/notification/notification_module.dart:1378` |
| `NotificationChannelsModule.get` | `GET /notifications/channels/:channel` | `NotificationChannelDetail` | `lib/src/notification/notification_module.dart:1394` |
| `ProvidersModule.list` | `GET /notifications/providers` | `List<NotificationProvider>` | `lib/src/notification/notification_module.dart:1415` |
| `ProvidersModule.status` | `GET /notifications/providers/status` | `Map<String, dynamic>` | `lib/src/notification/notification_module.dart:1435` |
| `NotificationModule.send` | `POST /notifications/send` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1546` |
| `NotificationModule.broadcast` | `POST /notifications/broadcast` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1596` |
| `NotificationModule.trigger` | `POST /notifications/trigger` | `NotificationSendResult` | `lib/src/notification/notification_module.dart:1626` |
| `NotificationModule.analytics` | `GET /notifications/analytics` | `NotificationAnalytics` | `lib/src/notification/notification_module.dart:1781` |
