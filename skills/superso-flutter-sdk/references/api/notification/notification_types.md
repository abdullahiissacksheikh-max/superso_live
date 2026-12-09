# notification_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## BroadcastTargetMode

Enum from `lib/src/notification/notification_types.dart:162`.

```dart
enum BroadcastTargetMode {
  deviceUsers('device_users')
  authUsers('auth_users')
  selectedUsers('selected_users')
  const BroadcastTargetMode(this.wireValue)
  final String wireValue
}
```

- `deviceUsers` enumValue at line 164
- `authUsers` enumValue at line 167
- `selectedUsers` enumValue at line 170
- `BroadcastTargetMode` constructor at line 172
- `wireValue` field at line 175

## DeliveryFrequency

Enum from `lib/src/notification/notification_types.dart:248`.

```dart
enum DeliveryFrequency {
  immediately('immediately')
  hourlyDigest('hourly_digest')
  dailyDigest('daily_digest')
  weeklyDigest('weekly_digest')
  const DeliveryFrequency(this.wireValue)
  final String wireValue
  static DeliveryFrequency fromWire(String? value)
}
```

- `immediately` enumValue at line 250
- `hourlyDigest` enumValue at line 253
- `dailyDigest` enumValue at line 256
- `weeklyDigest` enumValue at line 259
- `DeliveryFrequency` constructor at line 261
- `wireValue` field at line 264
- `fromWire` method at line 268

## DevicePlatform

Enum from `lib/src/notification/notification_types.dart:299`.

```dart
enum DevicePlatform {
  android('android')
  ios('ios')
  web('web')
  const DevicePlatform(this.wireValue)
  final String wireValue
  static DevicePlatform fromWire(String? value)
}
```

- `android` enumValue at line 301
- `ios` enumValue at line 304
- `web` enumValue at line 307
- `DevicePlatform` constructor at line 309
- `wireValue` field at line 312
- `fromWire` method at line 315

## DeviceProviderName

Enum from `lib/src/notification/notification_types.dart:322`.

```dart
enum DeviceProviderName {
  fcm('fcm')
  apns('apns')
  const DeviceProviderName(this.wireValue)
  final String wireValue
  static DeviceProviderName fromWire(String? value)
}
```

- `fcm` enumValue at line 324
- `apns` enumValue at line 327
- `DeviceProviderName` constructor at line 329
- `wireValue` field at line 332
- `fromWire` method at line 335

## EventHistoryResult

Class from `lib/src/notification/notification_types.dart:915`.

```dart
class EventHistoryResult {
  const EventHistoryResult({ required this.event, required this.items, required this.total, required this.limit, required this.offset, })
  factory EventHistoryResult.fromJson(Map<String, dynamic> json)
  final NotificationEvent event
  final List<QueueItem> items
  final int total
  final int limit
  final int offset
  String toString()
}
```

- `EventHistoryResult` constructor at line 917
- `EventHistoryResult.fromJson` constructor at line 926
- `event` field at line 941
- `items` field at line 944
- `total` field at line 947
- `limit` field at line 950
- `offset` field at line 953
- `toString` method at line 956

## EventTemplateMapping

Class from `lib/src/notification/notification_types.dart:755`.

```dart
class EventTemplateMapping {
  const EventTemplateMapping({ required this.channel, required this.templateSlug, required this.isTemplateActive, this.templateId, this.templateName, })
  factory EventTemplateMapping.fromJson(Map<String, dynamic> json)
  final NotificationChannel channel
  final String templateSlug
  final String? templateId
  final String? templateName
  final bool isTemplateActive
  Map<String, dynamic> toJson()
  String toString()
}
```

- `EventTemplateMapping` constructor at line 757
- `EventTemplateMapping.fromJson` constructor at line 766
- `channel` field at line 776
- `templateSlug` field at line 779
- `templateId` field at line 782
- `templateName` field at line 785
- `isTemplateActive` field at line 788
- `toJson` method at line 792
- `toString` method at line 798

## EventTemplateMappingList

Class from `lib/src/notification/notification_types.dart:1494`.

```dart
class EventTemplateMappingList {
  const EventTemplateMappingList({required this.items, required this.total})
  factory EventTemplateMappingList.fromJson(Map<String, dynamic>? json)
  final List<EventTemplateMapping> items
  final int total
  String toString()
}
```

- `EventTemplateMappingList` constructor at line 1496
- `EventTemplateMappingList.fromJson` constructor at line 1499
- `items` field at line 1511
- `total` field at line 1514
- `toString` method at line 1517

## InboxCounts

Class from `lib/src/notification/notification_types.dart:1451`.

```dart
class InboxCounts {
  const InboxCounts({ required this.total, required this.unread, required this.raw, this.archived, this.starred, })
  factory InboxCounts.fromJson(Map<String, dynamic>? json)
  final int total
  final int unread
  final int? archived
  final int? starred
  final Map<String, dynamic> raw
  String toString()
}
```

- `InboxCounts` constructor at line 1453
- `InboxCounts.fromJson` constructor at line 1462
- `total` field at line 1473
- `unread` field at line 1476
- `archived` field at line 1479
- `starred` field at line 1482
- `raw` field at line 1485
- `toString` method at line 1488

## InboxItem

Class from `lib/src/notification/notification_types.dart:453`.

```dart
class InboxItem {
  const InboxItem({ required this.id, required this.projectId, required this.userId, required this.title, required this.body, required this.priority, required this.isRead, required this.isArchived, required this.isStarred, required this.createdAt, required this.updatedAt, this.logId, this.batchId, this.source, this.category, this.icon, this.iconUrl, this.imageUrl, this.actionUrl, this.metadata, this.isDeleted, this.clickCount, this.clicked, this.clickedAt, this.readAt, this.archivedAt, this.starredAt, this.deletedAt, this.expiresAt, })
  factory InboxItem.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String userId
  final String? logId
  final String? batchId
  final NotificationSource? source
  final String title
  final String body
  final String? category
  final NotificationPriority priority
  final String? actionUrl
  final String? icon
  final String? iconUrl
  final String? imageUrl
  final Map<String, dynamic>? metadata
  final bool isRead
  final bool isArchived
  final bool isStarred
  final bool? isDeleted
  final int? clickCount
  final bool? clicked
  final String? clickedAt
  final String? readAt
  final String? archivedAt
  final String? starredAt
  final String? deletedAt
  final String? expiresAt
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `InboxItem` constructor at line 455
- `InboxItem.fromJson` constructor at line 488
- `id` field at line 523
- `projectId` field at line 526
- `userId` field at line 529
- `logId` field at line 532
- `batchId` field at line 535
- `source` field at line 538
- `title` field at line 541
- `body` field at line 544
- `category` field at line 547
- `priority` field at line 550
- `actionUrl` field at line 553
- `icon` field at line 556
- `iconUrl` field at line 559
- `imageUrl` field at line 562
- `metadata` field at line 565
- `isRead` field at line 568
- `isArchived` field at line 571
- `isStarred` field at line 574
- `isDeleted` field at line 577
- `clickCount` field at line 580
- `clicked` field at line 583
- `clickedAt` field at line 586
- `readAt` field at line 589
- `archivedAt` field at line 592
- `starredAt` field at line 595
- `deletedAt` field at line 598
- `expiresAt` field at line 601
- `createdAt` field at line 604
- `updatedAt` field at line 607
- `toString` method at line 610

## InboxList

Class from `lib/src/notification/notification_types.dart:615`.

```dart
class InboxList {
  const InboxList({required this.page, required this.unreadCount})
  factory InboxList.fromJson(Map<String, dynamic> json)
  final NotificationPage<InboxItem> page
  final int unreadCount
  List<InboxItem> get items
  String toString()
}
```

- `InboxList` constructor at line 617
- `InboxList.fromJson` constructor at line 620
- `page` field at line 626
- `unreadCount` field at line 629
- `items` getter at line 632
- `toString` method at line 635

## InboxSort

Enum from `lib/src/notification/notification_types.dart:342`.

```dart
enum InboxSort {
  createdAtDesc('created_at_desc')
  createdAtAsc('created_at_asc')
  priorityDesc('priority_desc')
  priorityAsc('priority_asc')
  const InboxSort(this.wireValue)
  final String wireValue
}
```

- `createdAtDesc` enumValue at line 344
- `createdAtAsc` enumValue at line 347
- `priorityDesc` enumValue at line 350
- `priorityAsc` enumValue at line 353
- `InboxSort` constructor at line 355
- `wireValue` field at line 358

## NotificationAnalytics

Class from `lib/src/notification/notification_types.dart:1399`.

```dart
class NotificationAnalytics {
  const NotificationAnalytics({required this.raw})
  factory NotificationAnalytics.fromJson(Map<String, dynamic> json)
  final Map<String, dynamic> raw
  int? metric(String key)
  String toString()
}
```

- `NotificationAnalytics` constructor at line 1401
- `NotificationAnalytics.fromJson` constructor at line 1408
- `raw` field at line 1412
- `metric` method at line 1415
- `toString` method at line 1418

## NotificationChannel

Enum from `lib/src/notification/notification_types.dart:14`.

```dart
enum NotificationChannel {
  inapp('inapp')
  push('push')
  email('email')
  sms('sms')
  const NotificationChannel(this.wireValue)
  final String wireValue
  static NotificationChannel fromWire(String? value)
}
```

- `inapp` enumValue at line 16
- `push` enumValue at line 19
- `email` enumValue at line 22
- `sms` enumValue at line 25
- `NotificationChannel` constructor at line 27
- `wireValue` field at line 30
- `fromWire` method at line 33

## NotificationChannelDetail

Class from `lib/src/notification/notification_types.dart:1628`.

```dart
class NotificationChannelDetail {
  const NotificationChannelDetail({ required this.channel, required this.name, required this.description, required this.enabled, })
  factory NotificationChannelDetail.fromJson(Map<String, dynamic>? json)
  final NotificationChannel channel
  final String name
  final String description
  final bool enabled
  String toString()
}
```

- `NotificationChannelDetail` constructor at line 1630
- `NotificationChannelDetail.fromJson` constructor at line 1638
- `channel` field at line 1647
- `name` field at line 1650
- `description` field at line 1653
- `enabled` field at line 1656
- `toString` method at line 1659

## NotificationDevice

Class from `lib/src/notification/notification_types.dart:1192`.

```dart
class NotificationDevice {
  const NotificationDevice({ required this.id, required this.userId, required this.deviceToken, required this.platform, required this.raw, this.provider, this.appVersion, this.deviceModel, this.isActive, this.createdAt, this.updatedAt, })
  factory NotificationDevice.fromJson(Map<String, dynamic> json)
  final String id
  final String userId
  final String deviceToken
  final DevicePlatform platform
  final DeviceProviderName? provider
  final String? appVersion
  final String? deviceModel
  final bool? isActive
  final String? createdAt
  final String? updatedAt
  final Map<String, dynamic> raw
  String toString()
}
```

- `NotificationDevice` constructor at line 1194
- `NotificationDevice.fromJson` constructor at line 1209
- `id` field at line 1227
- `userId` field at line 1230
- `deviceToken` field at line 1233
- `platform` field at line 1236
- `provider` field at line 1239
- `appVersion` field at line 1242
- `deviceModel` field at line 1245
- `isActive` field at line 1248
- `createdAt` field at line 1251
- `updatedAt` field at line 1254
- `raw` field at line 1257
- `toString` method at line 1260

## NotificationEvent

Class from `lib/src/notification/notification_types.dart:813`.

```dart
class NotificationEvent {
  const NotificationEvent({ required this.id, required this.projectId, required this.name, required this.eventKey, required this.isActive, required this.active, required this.mappedChannels, required this.templates, required this.createdAt, required this.updatedAt, this.description, this.category, this.metadata, })
  factory NotificationEvent.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String name
  final String eventKey
  final String? description
  final String? category
  final bool isActive
  final bool active
  final List<NotificationChannel> mappedChannels
  final List<EventTemplateMapping> templates
  final Map<String, dynamic>? metadata
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `NotificationEvent` constructor at line 815
- `NotificationEvent.fromJson` constructor at line 832
- `id` field at line 860
- `projectId` field at line 863
- `name` field at line 866
- `eventKey` field at line 870
- `description` field at line 873
- `category` field at line 876
- `isActive` field at line 879
- `active` field at line 882
- `mappedChannels` field at line 886
- `templates` field at line 889
- `metadata` field at line 892
- `createdAt` field at line 895
- `updatedAt` field at line 898
- `toString` method at line 901

## NotificationEventPage

Typedef from `lib/src/notification/notification_types.dart:907`.

```dart
typedef NotificationEventPage = NotificationPage<NotificationEvent>;
```

## NotificationLanguageOption

Class from `lib/src/notification/notification_types.dart:1556`.

```dart
class NotificationLanguageOption {
  const NotificationLanguageOption({required this.value, required this.label})
  factory NotificationLanguageOption.fromJson(Map<String, dynamic> json)
  final String value
  final String label
  String toString()
}
```

- `NotificationLanguageOption` constructor at line 1558
- `NotificationLanguageOption.fromJson` constructor at line 1561
- `value` field at line 1568
- `label` field at line 1571
- `toString` method at line 1574

## NotificationPage

Class from `lib/src/notification/notification_types.dart:404`.

```dart
class NotificationPage<T> {
  const NotificationPage({ required this.items, required this.total, required this.limit, required this.offset, })
  factory NotificationPage.fromJson( Map<String, dynamic> json, T Function(Map<String, dynamic> item) fromItem, )
  final List<T> items
  final int total
  final int limit
  final int offset
  String toString()
}
```

- `NotificationPage` constructor at line 406
- `NotificationPage.fromJson` constructor at line 414
- `items` field at line 429
- `total` field at line 432
- `limit` field at line 435
- `offset` field at line 438
- `toString` method at line 441

## NotificationPreference

Class from `lib/src/notification/notification_types.dart:1265`.

```dart
class NotificationPreference {
  const NotificationPreference({ required this.userId, required this.raw, this.receiveNotifications, this.inappEnabled, this.pushEnabled, this.emailEnabled, this.smsEnabled, this.quietHoursEnabled, this.quietHoursStart, this.quietHoursEnd, this.timezone, this.deliveryFrequency, this.soundSettings, this.badgeEnabled, })
  factory NotificationPreference.fromJson(Map<String, dynamic> json)
  final String userId
  final bool? receiveNotifications
  final bool? inappEnabled
  final bool? pushEnabled
  final bool? emailEnabled
  final bool? smsEnabled
  final bool? quietHoursEnabled
  final String? quietHoursStart
  final String? quietHoursEnd
  final String? timezone
  final DeliveryFrequency? deliveryFrequency
  final SoundSetting? soundSettings
  final bool? badgeEnabled
  final Map<String, dynamic> raw
  String toString()
}
```

- `NotificationPreference` constructor at line 1267
- `NotificationPreference.fromJson` constructor at line 1285
- `userId` field at line 1308
- `receiveNotifications` field at line 1311
- `inappEnabled` field at line 1314
- `pushEnabled` field at line 1317
- `emailEnabled` field at line 1320
- `smsEnabled` field at line 1323
- `quietHoursEnabled` field at line 1326
- `quietHoursStart` field at line 1329
- `quietHoursEnd` field at line 1332
- `timezone` field at line 1335
- `deliveryFrequency` field at line 1338
- `soundSettings` field at line 1341
- `badgeEnabled` field at line 1344
- `raw` field at line 1347
- `toString` method at line 1350

## NotificationPreferenceCategory

Class from `lib/src/notification/notification_types.dart:1523`.

```dart
class NotificationPreferenceCategory {
  const NotificationPreferenceCategory({ required this.key, required this.name, required this.enabled, })
  factory NotificationPreferenceCategory.fromJson(Map<String, dynamic> json)
  final String key
  final String name
  final bool enabled
  String toString()
}
```

- `NotificationPreferenceCategory` constructor at line 1525
- `NotificationPreferenceCategory.fromJson` constructor at line 1532
- `key` field at line 1540
- `name` field at line 1543
- `enabled` field at line 1546
- `toString` method at line 1549

## NotificationPreferencePreview

Class from `lib/src/notification/notification_types.dart:1580`.

```dart
class NotificationPreferencePreview {
  const NotificationPreferencePreview({ required this.willReceive, required this.channels, required this.notes, this.blockedBy, })
  factory NotificationPreferencePreview.fromJson(Map<String, dynamic>? json)
  final bool willReceive
  final String? blockedBy
  final Map<String, bool> channels
  final List<String> notes
  String toString()
}
```

- `NotificationPreferencePreview` constructor at line 1582
- `NotificationPreferencePreview.fromJson` constructor at line 1590
- `willReceive` field at line 1609
- `blockedBy` field at line 1612
- `channels` field at line 1615
- `notes` field at line 1618
- `toString` method at line 1621

## NotificationPriority

Enum from `lib/src/notification/notification_types.dart:40`.

```dart
enum NotificationPriority {
  low('low')
  normal('normal')
  high('high')
  urgent('urgent')
  const NotificationPriority(this.wireValue)
  final String wireValue
  static NotificationPriority fromWire(String? value)
}
```

- `low` enumValue at line 42
- `normal` enumValue at line 45
- `high` enumValue at line 48
- `urgent` enumValue at line 51
- `NotificationPriority` constructor at line 53
- `wireValue` field at line 56
- `fromWire` method at line 59

## NotificationProvider

Class from `lib/src/notification/notification_types.dart:1355`.

```dart
class NotificationProvider {
  const NotificationProvider({ required this.name, required this.raw, this.channel, this.isEnabled, this.isConfigured, })
  factory NotificationProvider.fromJson(Map<String, dynamic> json)
  final String name
  final NotificationChannel? channel
  final bool? isEnabled
  final bool? isConfigured
  final Map<String, dynamic> raw
  String toString()
}
```

- `NotificationProvider` constructor at line 1357
- `NotificationProvider.fromJson` constructor at line 1366
- `name` field at line 1379
- `channel` field at line 1382
- `isEnabled` field at line 1385
- `isConfigured` field at line 1388
- `raw` field at line 1391
- `toString` method at line 1394

## NotificationProviderName

Enum from `lib/src/notification/notification_types.dart:130`.

```dart
enum NotificationProviderName {
  fcm('fcm')
  apns('apns')
  resend('resend')
  africastalking('africastalking')
  hormuud('hormuud')
  inapp('inapp')
  const NotificationProviderName(this.wireValue)
  final String wireValue
  static NotificationProviderName fromWire(String? value)
}
```

- `fcm` enumValue at line 132
- `apns` enumValue at line 135
- `resend` enumValue at line 138
- `africastalking` enumValue at line 141
- `hormuud` enumValue at line 144
- `inapp` enumValue at line 147
- `NotificationProviderName` constructor at line 149
- `wireValue` field at line 152
- `fromWire` method at line 155

## NotificationSchedule

Class from `lib/src/notification/notification_types.dart:962`.

```dart
class NotificationSchedule {
  const NotificationSchedule({ required this.id, required this.name, required this.channel, required this.recipientType, required this.scheduleType, required this.status, required this.runCount, required this.createdAt, required this.updatedAt, this.templateId, this.recipientRef, this.cronExpression, this.runAt, this.timezone, this.maxRuns, this.nextRunAt, this.lastRunAt, this.completedAt, this.failedAt, this.variables, this.context, })
  factory NotificationSchedule.fromJson(Map<String, dynamic> json)
  final String id
  final String name
  final NotificationChannel channel
  final String? templateId
  final ScheduleRecipientType recipientType
  final String? recipientRef
  final ScheduleType scheduleType
  final String? cronExpression
  final String? runAt
  final String? timezone
  final int? maxRuns
  final ScheduleStatus status
  final int runCount
  final String? nextRunAt
  final String? lastRunAt
  final String? completedAt
  final String? failedAt
  final String createdAt
  final String updatedAt
  final Map<String, dynamic>? variables
  final Map<String, dynamic>? context
  String toString()
}
```

- `NotificationSchedule` constructor at line 964
- `NotificationSchedule.fromJson` constructor at line 989
- `id` field at line 1016
- `name` field at line 1019
- `channel` field at line 1022
- `templateId` field at line 1025
- `recipientType` field at line 1028
- `recipientRef` field at line 1032
- `scheduleType` field at line 1035
- `cronExpression` field at line 1038
- `runAt` field at line 1041
- `timezone` field at line 1044
- `maxRuns` field at line 1047
- `status` field at line 1050
- `runCount` field at line 1053
- `nextRunAt` field at line 1056
- `lastRunAt` field at line 1059
- `completedAt` field at line 1062
- `failedAt` field at line 1065
- `createdAt` field at line 1068
- `updatedAt` field at line 1071
- `variables` field at line 1074
- `context` field at line 1077
- `toString` method at line 1080

## NotificationSendResult

Class from `lib/src/notification/notification_types.dart:1423`.

```dart
class NotificationSendResult {
  const NotificationSendResult({required this.raw, this.id, this.queued})
  factory NotificationSendResult.fromJson(Map<String, dynamic>? json)
  final String? id
  final int? queued
  final Map<String, dynamic> raw
  String toString()
}
```

- `NotificationSendResult` constructor at line 1425
- `NotificationSendResult.fromJson` constructor at line 1428
- `id` field at line 1437
- `queued` field at line 1440
- `raw` field at line 1443
- `toString` method at line 1446

## NotificationSource

Enum from `lib/src/notification/notification_types.dart:66`.

```dart
enum NotificationSource {
  manual('manual')
  event('event')
  schedule('schedule')
  broadcast('broadcast')
  sdk('sdk')
  api('api')
  system('system')
  const NotificationSource(this.wireValue)
  final String wireValue
  static NotificationSource fromWire(String? value)
}
```

- `manual` enumValue at line 68
- `event` enumValue at line 71
- `schedule` enumValue at line 74
- `broadcast` enumValue at line 77
- `sdk` enumValue at line 80
- `api` enumValue at line 83
- `system` enumValue at line 86
- `NotificationSource` constructor at line 88
- `wireValue` field at line 91
- `fromWire` method at line 94

## NotificationTemplate

Class from `lib/src/notification/notification_types.dart:685`.

```dart
class NotificationTemplate {
  const NotificationTemplate({ required this.id, required this.name, required this.slug, required this.channel, required this.body, required this.isActive, required this.createdAt, required this.updatedAt, this.subject, this.variables = const <TemplateVariable>[], })
  factory NotificationTemplate.fromJson(Map<String, dynamic> json)
  final String id
  final String name
  final String slug
  final NotificationChannel channel
  final String? subject
  final String body
  final List<TemplateVariable> variables
  final bool isActive
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `NotificationTemplate` constructor at line 687
- `NotificationTemplate.fromJson` constructor at line 701
- `id` field at line 719
- `name` field at line 722
- `slug` field at line 725
- `channel` field at line 728
- `subject` field at line 731
- `body` field at line 734
- `variables` field at line 737
- `isActive` field at line 740
- `createdAt` field at line 743
- `updatedAt` field at line 746
- `toString` method at line 749

## QueueItem

Class from `lib/src/notification/notification_types.dart:1086`.

```dart
class QueueItem {
  const QueueItem({ required this.id, required this.projectId, required this.channel, required this.provider, required this.recipientId, required this.recipientRef, required this.subject, required this.body, required this.status, required this.raw, this.logId, this.templateId, this.eventId, this.scheduleId, this.broadcastId, this.attempts, this.createdAt, })
  factory QueueItem.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String? logId
  final NotificationChannel channel
  final NotificationProviderName provider
  final String recipientId
  final String recipientRef
  final String subject
  final String body
  final String? templateId
  final String? eventId
  final String? scheduleId
  final String? broadcastId
  final int? attempts
  final QueueStatus status
  final String? createdAt
  final Map<String, dynamic> raw
  String toString()
}
```

- `QueueItem` constructor at line 1088
- `QueueItem.fromJson` constructor at line 1113
- `id` field at line 1135
- `projectId` field at line 1138
- `logId` field at line 1141
- `channel` field at line 1144
- `provider` field at line 1147
- `recipientId` field at line 1150
- `recipientRef` field at line 1153
- `subject` field at line 1156
- `body` field at line 1159
- `templateId` field at line 1162
- `eventId` field at line 1165
- `scheduleId` field at line 1168
- `broadcastId` field at line 1171
- `attempts` field at line 1174
- `status` field at line 1177
- `createdAt` field at line 1180
- `raw` field at line 1183
- `toString` method at line 1186

## QueueSortBy

Enum from `lib/src/notification/notification_types.dart:362`.

```dart
enum QueueSortBy {
  createdAt('created_at')
  startedAt('started_at')
  completedAt('completed_at')
  status('status')
  attempts('attempts')
  channel('channel')
  const QueueSortBy(this.wireValue)
  final String wireValue
}
```

- `createdAt` enumValue at line 364
- `startedAt` enumValue at line 367
- `completedAt` enumValue at line 370
- `status` enumValue at line 373
- `attempts` enumValue at line 376
- `channel` enumValue at line 379
- `QueueSortBy` constructor at line 381
- `wireValue` field at line 384

## QueueStatus

Enum from `lib/src/notification/notification_types.dart:101`.

```dart
enum QueueStatus {
  pending('pending')
  processing('processing')
  completed('completed')
  failed('failed')
  cancelled('cancelled')
  const QueueStatus(this.wireValue)
  final String wireValue
  static QueueStatus fromWire(String? value)
}
```

- `pending` enumValue at line 103
- `processing` enumValue at line 106
- `completed` enumValue at line 109
- `failed` enumValue at line 112
- `cancelled` enumValue at line 115
- `QueueStatus` constructor at line 117
- `wireValue` field at line 120
- `fromWire` method at line 123

## ScheduleRecipientType

Enum from `lib/src/notification/notification_types.dart:179`.

```dart
enum ScheduleRecipientType {
  user('user')
  deviceUsers('device_users')
  authUsers('auth_users')
  const ScheduleRecipientType(this.wireValue)
  final String wireValue
  static ScheduleRecipientType fromWire(String? value)
}
```

- `user` enumValue at line 181
- `deviceUsers` enumValue at line 184
- `authUsers` enumValue at line 187
- `ScheduleRecipientType` constructor at line 189
- `wireValue` field at line 192
- `fromWire` method at line 195

## ScheduleStatus

Enum from `lib/src/notification/notification_types.dart:222`.

```dart
enum ScheduleStatus {
  active('active')
  paused('paused')
  completed('completed')
  cancelled('cancelled')
  const ScheduleStatus(this.wireValue)
  final String wireValue
  static ScheduleStatus fromWire(String? value)
}
```

- `active` enumValue at line 224
- `paused` enumValue at line 227
- `completed` enumValue at line 230
- `cancelled` enumValue at line 233
- `ScheduleStatus` constructor at line 235
- `wireValue` field at line 238
- `fromWire` method at line 241

## ScheduleType

Enum from `lib/src/notification/notification_types.dart:202`.

```dart
enum ScheduleType {
  once('once')
  recurring('recurring')
  const ScheduleType(this.wireValue)
  final String wireValue
  static ScheduleType fromWire(String? value)
}
```

- `once` enumValue at line 204
- `recurring` enumValue at line 207
- `ScheduleType` constructor at line 209
- `wireValue` field at line 212
- `fromWire` method at line 215

## SortDirection

Enum from `lib/src/notification/notification_types.dart:388`.

```dart
enum SortDirection {
  asc('asc')
  desc('desc')
  const SortDirection(this.wireValue)
  final String wireValue
}
```

- `asc` enumValue at line 390
- `desc` enumValue at line 393
- `SortDirection` constructor at line 395
- `wireValue` field at line 398

## SoundSetting

Enum from `lib/src/notification/notification_types.dart:275`.

```dart
enum SoundSetting {
  defaultSound('default')
  silent('silent')
  custom('custom')
  const SoundSetting(this.wireValue)
  final String wireValue
  static SoundSetting fromWire(String? value)
}
```

- `defaultSound` enumValue at line 277
- `silent` enumValue at line 280
- `custom` enumValue at line 283
- `SoundSetting` constructor at line 285
- `wireValue` field at line 288
- `fromWire` method at line 292

## TemplateVariable

Class from `lib/src/notification/notification_types.dart:644`.

```dart
class TemplateVariable {
  const TemplateVariable({ required this.key, this.description, this.required, this.defaultValue, })
  factory TemplateVariable.fromJson(Map<String, dynamic> json)
  final String key
  final String? description
  final bool? required
  final String? defaultValue
  Map<String, dynamic> toJson()
}
```

- `TemplateVariable` constructor at line 646
- `TemplateVariable.fromJson` constructor at line 654
- `key` field at line 663
- `description` field at line 666
- `required` field at line 669
- `defaultValue` field at line 672
- `toJson` method at line 675
