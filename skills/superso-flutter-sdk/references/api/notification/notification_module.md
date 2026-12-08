# notification_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## DevicesModule

Class from `lib/src/notification/notification_module.dart:920`.

```dart
class DevicesModule {
  const DevicesModule(this._client)
  Future<ApiResponse<NotificationDevice>> register({ required String userId, required String deviceToken, required DevicePlatform platform, DeviceProviderName? provider, String? appVersion, String? deviceModel, })
  Future<ApiResponse<NotificationPage<NotificationDevice>>> list({ String? userId, int? limit, int? offset, })
  Future<ApiResponse<NotificationDevice>> update( String deviceId, { String? deviceToken, String? appVersion, String? deviceModel, })
  Future<ApiResponse<void>> unregister(String deviceId)
}
```

- `DevicesModule` constructor at line 922
- `register` method at line 930
- `list` method at line 960
- `update` method at line 984
- `unregister` method at line 1004

## EventError

Class from `lib/src/notification/notification_module.dart:49`.

```dart
class EventError extends NotificationError {
  const EventError( String message, [ int? status, Object? details, ])
}
```

- `EventError` constructor at line 51

## EventsModule

Class from `lib/src/notification/notification_module.dart:510`.

```dart
class EventsModule {
  const EventsModule(this._client)
  Future<ApiResponse<NotificationEventPage>> list({ bool? isActive, String? category, int? limit, int? offset, })
  Future<ApiResponse<NotificationEvent>> get(String id)
  Future<ApiResponse<NotificationEvent>> create({ required String eventKey, required String name, String? description, String? category, bool? isActive, List<EventTemplateMapping>? templates, })
  Future<ApiResponse<NotificationEvent>> update( String id, { String? name, String? description, String? category, bool? isActive, List<EventTemplateMapping>? templates, })
  Future<ApiResponse<void>> delete(String id)
  Future<ApiResponse<List<EventTemplateMapping>>> mapTemplates( String id, List<EventTemplateMapping> templates, )
  Future<ApiResponse<NotificationEvent>> updateStatus(String id, bool active)
  Future<ApiResponse<EventHistoryResult>> getHistory( String id, { int? limit, int? offset, })
}
```

- `EventsModule` constructor at line 512
- `list` method at line 517
- `get` method at line 543
- `create` method at line 556
- `update` method at line 587
- `delete` method at line 613
- `mapTemplates` method at line 625
- `updateStatus` method at line 652
- `getHistory` method at line 666

## InboxModule

Class from `lib/src/notification/notification_module.dart:107`.

```dart
class InboxModule {
  const InboxModule(this._client)
  Future<ApiResponse<InboxList>> list({ String? userId, int? limit, int? offset, bool? unread, bool? archived, bool? starred, String? category, String? search, InboxSort? sort, String? createdAfter, String? createdBefore, })
  Future<ApiResponse<InboxList>> listAll({ int? limit, int? offset, bool? unread, bool? archived, bool? starred, String? category, String? search, InboxSort? sort, })
  Future<ApiResponse<InboxItem>> get(String id)
  Future<ApiResponse<InboxItem>> read(String id)
  Future<ApiResponse<InboxItem>> unread(String id)
  Future<ApiResponse<InboxItem>> archive(String id)
  Future<ApiResponse<InboxItem>> restore(String id)
  Future<ApiResponse<InboxItem>> star(String id)
  Future<ApiResponse<InboxItem>> unstar(String id)
  Future<ApiResponse<InboxItem>> click(String id)
  Future<ApiResponse<void>> readAll([String? userId])
  Future<ApiResponse<void>> archiveAll([String? userId])
  Future<ApiResponse<void>> delete(String id)
  Future<ApiResponse<void>> deletePermanent(String id)
  Future<ApiResponse<void>> deleteAll([String? userId])
  Future<ApiResponse<InboxCounts>> count({String? userId})
  Future<ApiResponse<List<String>>> categories({String? userId})
  Future<ApiResponse<InboxList>> history({ String? userId, int? limit, int? offset, })
  Future<ApiResponse<InboxList>> search( String query, { String? userId, int? limit, int? offset, })
}
```

- `InboxModule` constructor at line 109
- `list` method at line 115
- `listAll` method at line 153
- `get` method at line 184
- `read` method at line 187
- `unread` method at line 190
- `archive` method at line 194
- `restore` method at line 198
- `star` method at line 202
- `unstar` method at line 205
- `click` method at line 209
- `readAll` method at line 215
- `archiveAll` method at line 228
- `delete` method at line 239
- `deletePermanent` method at line 249
- `deleteAll` method at line 261
- `count` method at line 272
- `categories` method at line 283
- `history` method at line 304
- `search` method at line 325

## NotificationError

Class from `lib/src/notification/notification_module.dart:15`.

```dart
class NotificationError extends SupersoError {
  const NotificationError( String message, { int? status, String? code, Object? details, })
}
```

- `NotificationError` constructor at line 17

## NotificationModule

Class from `lib/src/notification/notification_module.dart:1284`.

```dart
class NotificationModule implements SdkModule {
  NotificationModule(this.client)
  final SupersoHttpClient client
  final InboxModule inbox
  final TemplatesModule templates
  final SchedulesModule schedules
  final QueueModule queue
  final DevicesModule devices
  final PreferencesModule preferences
  final ProvidersModule providers
  Future<ApiResponse<NotificationSendResult>> send({ required NotificationChannel channel, required String recipientId, String? recipientRef, String? templateId, String? title, String? body, Map<String, dynamic>? variables, Map<String, dynamic>? context, String? actionUrl, String? imageUrl, String? icon, String? category, String? scheduledFor, Map<String, dynamic>? metadata, })
  Future<ApiResponse<NotificationSendResult>> broadcast({ required NotificationChannel channel, BroadcastTargetMode? targetMode, List<String>? recipientIds, String? templateId, String? title, String? body, Map<String, dynamic>? variables, Map<String, dynamic>? metadata, })
  Future<ApiResponse<NotificationSendResult>> trigger({ required String eventKey, required String recipientId, String? recipientRef, Map<String, dynamic>? context, bool? dryRun, List<NotificationChannel>? channels, })
  Future<ApiResponse<NotificationSendResult>> triggerEvent({ required String eventKey, required String recipientId, String? recipientRef, Map<String, dynamic>? context, bool? dryRun, List<NotificationChannel>? channels, })
  Future<ApiResponse<NotificationEventPage>> listEvents({ bool? isActive, String? category, int? limit, int? offset, })
  Future<ApiResponse<NotificationEvent>> getEvent(String id)
  Future<ApiResponse<NotificationEvent>> createEvent({ required String eventKey, required String name, String? description, String? category, bool? isActive, List<EventTemplateMapping>? templates, })
  Future<ApiResponse<NotificationEvent>> updateEvent( String id, { String? name, String? description, String? category, bool? isActive, List<EventTemplateMapping>? templates, })
  Future<ApiResponse<void>> deleteEvent(String id)
  Future<ApiResponse<List<EventTemplateMapping>>> mapTemplates( String id, List<EventTemplateMapping> templates, )
  Future<ApiResponse<NotificationEvent>> updateStatus(String id, bool active)
  Future<ApiResponse<EventHistoryResult>> getEventHistory( String id, { int? limit, int? offset, })
  Future<ApiResponse<NotificationAnalytics>> analytics({ int? days, NotificationChannel? channel, })
}
```

- `NotificationModule` constructor at line 1286
- `client` field at line 1297
- `inbox` field at line 1300
- `templates` field at line 1303
- `schedules` field at line 1313
- `queue` field at line 1316
- `devices` field at line 1319
- `preferences` field at line 1322
- `providers` field at line 1325
- `send` method at line 1333
- `broadcast` method at line 1382
- `trigger` method at line 1426
- `triggerEvent` method at line 1454
- `listEvents` method at line 1472
- `getEvent` method at line 1486
- `createEvent` method at line 1494
- `updateEvent` method at line 1513
- `deleteEvent` method at line 1531
- `mapTemplates` method at line 1536
- `updateStatus` method at line 1545
- `getEventHistory` method at line 1550
- `analytics` method at line 1560

## PreferencesModule

Class from `lib/src/notification/notification_module.dart:1021`.

```dart
class PreferencesModule {
  const PreferencesModule(this._client)
  Future<ApiResponse<NotificationPage<NotificationPreference>>> listAll({ String? search, NotificationChannel? channel, bool? enabled, int? limit, int? offset, })
  Future<ApiResponse<NotificationPage<NotificationPreference>>> list({ String? search, NotificationChannel? channel, bool? enabled, int? limit, int? offset, })
  Future<ApiResponse<NotificationPreference>> get(String userId)
  Future<ApiResponse<NotificationPreference>> update({ required String userId, bool? receiveNotifications, bool? inappEnabled, bool? pushEnabled, bool? emailEnabled, bool? smsEnabled, bool? quietHoursEnabled, String? quietHoursStart, String? quietHoursEnd, String? timezone, DeliveryFrequency? deliveryFrequency, SoundSetting? soundSettings, bool? badgeEnabled, })
  Future<ApiResponse<NotificationPreference>> reset(String userId)
  Future<ApiResponse<Map<String, dynamic>>> defaults()
  Future<ApiResponse<List<String>>> timezones()
  Future<ApiResponse<List<String>>> frequencies()
}
```

- `PreferencesModule` constructor at line 1023
- `listAll` method at line 1028
- `list` method at line 1043
- `get` method at line 1058
- `update` method at line 1069
- `reset` method at line 1111
- `defaults` method at line 1122
- `timezones` method at line 1132
- `frequencies` method at line 1142

## ProviderError

Class from `lib/src/notification/notification_module.dart:26`.

```dart
class ProviderError extends NotificationError {
  const ProviderError( String message, [ int? status, Object? details, ])
}
```

- `ProviderError` constructor at line 28

## ProvidersModule

Class from `lib/src/notification/notification_module.dart:1218`.

```dart
class ProvidersModule {
  const ProvidersModule(this._client)
  Future<ApiResponse<List<NotificationProvider>>> list()
  Future<ApiResponse<Map<String, dynamic>>> status()
}
```

- `ProvidersModule` constructor at line 1220
- `list` method at line 1225
- `status` method at line 1245

## QueueModule

Class from `lib/src/notification/notification_module.dart:829`.

```dart
class QueueModule {
  const QueueModule(this._client)
  Future<ApiResponse<NotificationPage<QueueItem>>> list({ QueueStatus? status, NotificationChannel? channel, NotificationSource? source, NotificationProviderName? provider, String? templateId, String? search, String? dateFrom, String? dateTo, QueueSortBy? sortBy, SortDirection? sortDir, int? limit, int? offset, })
  Future<ApiResponse<void>> cancel(String id)
}
```

- `QueueModule` constructor at line 831
- `list` method at line 836
- `cancel` method at line 865

## SchedulesModule

Class from `lib/src/notification/notification_module.dart:691`.

```dart
class SchedulesModule {
  const SchedulesModule(this._client)
  Future<ApiResponse<NotificationPage<NotificationSchedule>>> list({ ScheduleStatus? status, int? limit, int? offset, })
  Future<ApiResponse<NotificationSchedule>> get(String id)
  Future<ApiResponse<NotificationSchedule>> create({ required String name, required NotificationChannel channel, required ScheduleRecipientType recipientType, required ScheduleType scheduleType, String? templateId, String? recipientRef, String? cronExpression, String? runAt, String? timezone, int? maxRuns, Map<String, dynamic>? variables, Map<String, dynamic>? context, })
  Future<ApiResponse<NotificationSchedule>> update( String id, { String? name, String? cronExpression, ScheduleStatus? status, int? maxRuns, Map<String, dynamic>? variables, })
  Future<ApiResponse<NotificationSchedule>> pause(String id)
  Future<ApiResponse<NotificationSchedule>> resume(String id)
  Future<ApiResponse<void>> delete(String id)
}
```

- `SchedulesModule` constructor at line 693
- `list` method at line 698
- `get` method at line 722
- `create` method at line 732
- `update` method at line 773
- `pause` method at line 804
- `resume` method at line 808
- `delete` method at line 812

## TemplateError

Class from `lib/src/notification/notification_module.dart:36`.

```dart
class TemplateError extends NotificationError {
  const TemplateError( String message, [ int? status, Object? details, ])
}
```

- `TemplateError` constructor at line 38

## TemplatesModule

Class from `lib/src/notification/notification_module.dart:377`.

```dart
class TemplatesModule {
  const TemplatesModule(this._client)
  Future<ApiResponse<NotificationPage<NotificationTemplate>>> list({ NotificationChannel? channel, int? limit, int? offset, })
  Future<ApiResponse<NotificationTemplate>> get(String id)
  Future<ApiResponse<NotificationTemplate>> create({ required String name, required String slug, required NotificationChannel channel, required String body, String? subject, List<TemplateVariable>? variables, bool? isActive, })
  Future<ApiResponse<NotificationTemplate>> update( String id, { String? name, String? slug, NotificationChannel? channel, String? subject, String? body, List<TemplateVariable>? variables, bool? isActive, })
  Future<ApiResponse<void>> delete(String id)
}
```

- `TemplatesModule` constructor at line 379
- `list` method at line 384
- `get` method at line 408
- `create` method at line 418
- `update` method at line 447
- `delete` method at line 477

## withNotificationErrors

Function from `lib/src/notification/notification_module.dart:61`.

```dart
Future<T> withNotificationErrors<T>(Future<T> Function() operation)
```
