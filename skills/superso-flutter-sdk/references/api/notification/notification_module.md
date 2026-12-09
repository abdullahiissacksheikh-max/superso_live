# notification_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## DevicesModule

Class from `lib/src/notification/notification_module.dart:988`.

```dart
class DevicesModule {
  const DevicesModule(this._client)
  Future<ApiResponse<NotificationDevice>> register({ String? userId, required String deviceToken, required DevicePlatform platform, DeviceProviderName? provider, String? appVersion, String? deviceModel, })
  Future<ApiResponse<NotificationPage<NotificationDevice>>> list({ String? userId, int? limit, int? offset, })
  Future<ApiResponse<NotificationDevice>> update( String deviceId, { String? deviceToken, String? appVersion, String? deviceModel, })
  Future<ApiResponse<void>> unregister(String deviceId)
}
```

- `DevicesModule` constructor at line 990
- `register` method at line 999
- `list` method at line 1030
- `update` method at line 1054
- `unregister` method at line 1075

## EventError

Class from `lib/src/notification/notification_module.dart:50`.

```dart
class EventError extends NotificationError {
  const EventError( String message, [ int? status, Object? details, ])
}
```

- `EventError` constructor at line 52

## EventsModule

Class from `lib/src/notification/notification_module.dart:511`.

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
  Future<ApiResponse<EventTemplateMappingList>> templates(String id)
  Future<ApiResponse<NotificationSendResult>> test( String id, { required String recipientId, String? recipientRef, Map<String, dynamic>? context, List<NotificationChannel>? channels, bool? dryRun, })
}
```

- `EventsModule` constructor at line 513
- `list` method at line 518
- `get` method at line 544
- `create` method at line 557
- `update` method at line 588
- `delete` method at line 614
- `mapTemplates` method at line 626
- `updateStatus` method at line 653
- `getHistory` method at line 667
- `templates` method at line 687
- `test` method at line 703

## InboxModule

Class from `lib/src/notification/notification_module.dart:108`.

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

- `InboxModule` constructor at line 110
- `list` method at line 116
- `listAll` method at line 154
- `get` method at line 185
- `read` method at line 188
- `unread` method at line 191
- `archive` method at line 195
- `restore` method at line 199
- `star` method at line 203
- `unstar` method at line 206
- `click` method at line 210
- `readAll` method at line 216
- `archiveAll` method at line 229
- `delete` method at line 240
- `deletePermanent` method at line 250
- `deleteAll` method at line 262
- `count` method at line 273
- `categories` method at line 284
- `history` method at line 305
- `search` method at line 326

## NotificationChannelsModule

Class from `lib/src/notification/notification_module.dart:1369`.

```dart
class NotificationChannelsModule {
  const NotificationChannelsModule(this._client)
  Future<ApiResponse<List<NotificationChannelDetail>>> list()
  Future<ApiResponse<NotificationChannelDetail>> get( NotificationChannel channel)
}
```

- `NotificationChannelsModule` constructor at line 1371
- `list` method at line 1376
- `get` method at line 1389

## NotificationError

Class from `lib/src/notification/notification_module.dart:16`.

```dart
class NotificationError extends SupersoError {
  const NotificationError( String message, { int? status, String? code, Object? details, })
}
```

- `NotificationError` constructor at line 18

## NotificationModule

Class from `lib/src/notification/notification_module.dart:1471`.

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
  final NotificationChannelsModule channels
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
  Future<ApiResponse<EventTemplateMappingList>> getEventTemplates(String id)
  Future<ApiResponse<NotificationSendResult>> testEvent( String id, { required String recipientId, String? recipientRef, Map<String, dynamic>? context, List<NotificationChannel>? channels, bool? dryRun, })
  Future<ApiResponse<NotificationAnalytics>> analytics({ int? days, NotificationChannel? channel, })
}
```

- `NotificationModule` constructor at line 1473
- `client` field at line 1485
- `inbox` field at line 1488
- `templates` field at line 1491
- `schedules` field at line 1501
- `queue` field at line 1504
- `devices` field at line 1507
- `preferences` field at line 1510
- `channels` field at line 1513
- `providers` field at line 1516
- `send` method at line 1524
- `broadcast` method at line 1573
- `trigger` method at line 1617
- `triggerEvent` method at line 1645
- `listEvents` method at line 1663
- `getEvent` method at line 1677
- `createEvent` method at line 1685
- `updateEvent` method at line 1704
- `deleteEvent` method at line 1722
- `mapTemplates` method at line 1727
- `updateStatus` method at line 1736
- `getEventHistory` method at line 1741
- `getEventTemplates` method at line 1750
- `testEvent` method at line 1756
- `analytics` method at line 1776

## PreferencesModule

Class from `lib/src/notification/notification_module.dart:1101`.

```dart
class PreferencesModule {
  const PreferencesModule(this._client)
  Future<ApiResponse<NotificationPage<NotificationPreference>>> listAll({ String? search, NotificationChannel? channel, bool? enabled, int? limit, int? offset, })
  Future<ApiResponse<NotificationPage<NotificationPreference>>> list({ String? search, NotificationChannel? channel, bool? enabled, int? limit, int? offset, })
  Future<ApiResponse<NotificationPreference>> get([String? userId])
  Future<ApiResponse<NotificationPreference>> update({ String? userId, bool? receiveNotifications, bool? inappEnabled, bool? pushEnabled, bool? emailEnabled, bool? smsEnabled, bool? quietHoursEnabled, String? quietHoursStart, String? quietHoursEnd, String? timezone, DeliveryFrequency? deliveryFrequency, SoundSetting? soundSettings, bool? badgeEnabled, })
  Future<ApiResponse<NotificationPreference>> reset([String? userId])
  Future<ApiResponse<Map<String, dynamic>>> defaults()
  Future<ApiResponse<List<String>>> timezones()
  Future<ApiResponse<List<String>>> frequencies()
  Future<ApiResponse<List<NotificationPreferenceCategory>>> categories({ String? userId, })
  Future<ApiResponse<List<NotificationLanguageOption>>> languages()
  Future<ApiResponse<NotificationPreferencePreview>> preview({ String? userId, NotificationChannel? channel, String? category, })
}
```

- `PreferencesModule` constructor at line 1103
- `listAll` method at line 1110
- `list` method at line 1127
- `get` method at line 1144
- `update` method at line 1159
- `reset` method at line 1202
- `defaults` method at line 1215
- `timezones` method at line 1225
- `frequencies` method at line 1235
- `categories` method at line 1248
- `languages` method at line 1264
- `preview` method at line 1278

## ProviderError

Class from `lib/src/notification/notification_module.dart:27`.

```dart
class ProviderError extends NotificationError {
  const ProviderError( String message, [ int? status, Object? details, ])
}
```

- `ProviderError` constructor at line 29

## ProvidersModule

Class from `lib/src/notification/notification_module.dart:1406`.

```dart
class ProvidersModule {
  const ProvidersModule(this._client)
  Future<ApiResponse<List<NotificationProvider>>> list()
  Future<ApiResponse<Map<String, dynamic>>> status()
}
```

- `ProvidersModule` constructor at line 1408
- `list` method at line 1413
- `status` method at line 1433

## QueueModule

Class from `lib/src/notification/notification_module.dart:880`.

```dart
class QueueModule {
  const QueueModule(this._client)
  Future<ApiResponse<NotificationPage<QueueItem>>> list({ QueueStatus? status, NotificationChannel? channel, NotificationSource? source, NotificationProviderName? provider, String? templateId, String? search, String? dateFrom, String? dateTo, QueueSortBy? sortBy, SortDirection? sortDir, int? limit, int? offset, })
  Future<ApiResponse<void>> retry(String id)
  Future<ApiResponse<void>> cancel(String id)
}
```

- `QueueModule` constructor at line 882
- `list` method at line 887
- `retry` method at line 918
- `cancel` method at line 926

## SchedulesModule

Class from `lib/src/notification/notification_module.dart:742`.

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

- `SchedulesModule` constructor at line 744
- `list` method at line 749
- `get` method at line 773
- `create` method at line 783
- `update` method at line 824
- `pause` method at line 855
- `resume` method at line 859
- `delete` method at line 863

## TemplateError

Class from `lib/src/notification/notification_module.dart:37`.

```dart
class TemplateError extends NotificationError {
  const TemplateError( String message, [ int? status, Object? details, ])
}
```

- `TemplateError` constructor at line 39

## TemplatesModule

Class from `lib/src/notification/notification_module.dart:378`.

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

- `TemplatesModule` constructor at line 380
- `list` method at line 385
- `get` method at line 409
- `create` method at line 419
- `update` method at line 448
- `delete` method at line 478

## withNotificationErrors

Function from `lib/src/notification/notification_module.dart:62`.

```dart
Future<T> withNotificationErrors<T>(Future<T> Function() operation)
```
