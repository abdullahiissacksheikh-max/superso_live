# realtime_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## DatabaseCollectionEventPayload

Class from `lib/src/realtime/realtime_types.dart:333`.

```dart
class DatabaseCollectionEventPayload {
  const DatabaseCollectionEventPayload({ required this.path, this.name, this.parentPath, this.documentCount, })
  factory DatabaseCollectionEventPayload.fromJson(Map<String, dynamic> json)
  final String path
  final String? name
  final String? parentPath
  final int? documentCount
  String toString()
}
```

- `DatabaseCollectionEventPayload` constructor at line 335
- `DatabaseCollectionEventPayload.fromJson` constructor at line 343
- `path` field at line 352
- `name` field at line 355
- `parentPath` field at line 358
- `documentCount` field at line 361
- `toString` method at line 364

## DatabaseEventName

Class from `lib/src/realtime/realtime_types.dart:256`.

```dart
abstract final class DatabaseEventName {
  static const String documentCreated = 'database.document.created'
  static const String documentUpdated = 'database.document.updated'
  static const String documentPatched = 'database.document.patched'
  static const String documentDeleted = 'database.document.deleted'
  static const String documentRestored = 'database.document.restored'
  static const String collectionCreated = 'database.collection.created'
  static const String collectionDeleted = 'database.collection.deleted'
}
```

- `documentCreated` field at line 258
- `documentUpdated` field at line 261
- `documentPatched` field at line 264
- `documentDeleted` field at line 267
- `documentRestored` field at line 270
- `collectionCreated` field at line 273
- `collectionDeleted` field at line 276

## DatabaseEventPayload

Class from `lib/src/realtime/realtime_types.dart:281`.

```dart
class DatabaseEventPayload {
  const DatabaseEventPayload({ required this.docId, required this.collection, required this.data, required this.version, this.createdAt, this.updatedAt, })
  factory DatabaseEventPayload.fromJson(Map<String, dynamic> json)
  final String docId
  final String collection
  final Map<String, dynamic> data
  final int version
  final String? createdAt
  final String? updatedAt
  String toString()
}
```

- `DatabaseEventPayload` constructor at line 283
- `DatabaseEventPayload.fromJson` constructor at line 293
- `docId` field at line 305
- `collection` field at line 308
- `data` field at line 311
- `version` field at line 314
- `createdAt` field at line 317
- `updatedAt` field at line 320
- `toString` method at line 323

## PresenceStatus

Enum from `lib/src/realtime/realtime_types.dart:10`.

```dart
enum PresenceStatus {
  online('online')
  away('away')
  busy('busy')
  invisible('invisible')
  const PresenceStatus(this.wireValue)
  final String wireValue
  static PresenceStatus fromWire(String? value)
}
```

- `online` enumValue at line 12
- `away` enumValue at line 15
- `busy` enumValue at line 18
- `invisible` enumValue at line 21
- `PresenceStatus` constructor at line 23
- `wireValue` field at line 26
- `fromWire` method at line 29

## RealtimeChannelType

Enum from `lib/src/realtime/realtime_types.dart:36`.

```dart
enum RealtimeChannelType {
  database
  broadcast
  presence
  custom
}
```

- `database` enumValue at line 38
- `broadcast` enumValue at line 41
- `presence` enumValue at line 44
- `custom` enumValue at line 47

## RealtimeClientInfo

Class from `lib/src/realtime/realtime_types.dart:113`.

```dart
class RealtimeClientInfo {
  const RealtimeClientInfo({ required this.clientId, required this.projectId, required this.authenticated, required this.settings, this.userId, })
  factory RealtimeClientInfo.fromJson(Map<String, dynamic> json)
  final String clientId
  final String projectId
  final bool authenticated
  final String? userId
  final RealtimeSettings settings
  String toString()
}
```

- `RealtimeClientInfo` constructor at line 115
- `RealtimeClientInfo.fromJson` constructor at line 124
- `clientId` field at line 137
- `projectId` field at line 140
- `authenticated` field at line 146
- `userId` field at line 149
- `settings` field at line 152
- `toString` method at line 155

## RealtimeFrame

Class from `lib/src/realtime/realtime_types.dart:372`.

```dart
class RealtimeFrame {
  const RealtimeFrame({ required this.type, required this.raw, this.channel, this.event, this.data, this.id, this.code, this.message, this.timestamp, })
  factory RealtimeFrame.fromJson(Map<String, dynamic> json)
  final String type
  final Map<String, dynamic> raw
  final String? channel
  final String? event
  final Object? data
  final String? id
  final String? code
  final String? message
  final int? timestamp
  Map<String, dynamic> get dataAsMap
  String toString()
}
```

- `RealtimeFrame` constructor at line 374
- `RealtimeFrame.fromJson` constructor at line 387
- `type` field at line 401
- `raw` field at line 404
- `channel` field at line 407
- `event` field at line 410
- `data` field at line 413
- `id` field at line 416
- `code` field at line 419
- `message` field at line 422
- `timestamp` field at line 425
- `dataAsMap` getter at line 432
- `toString` method at line 440

## RealtimePresence

Class from `lib/src/realtime/realtime_types.dart:162`.

```dart
class RealtimePresence {
  const RealtimePresence({ required this.userId, required this.status, this.channel, this.metadata, this.updatedAt, })
  factory RealtimePresence.fromJson(Map<String, dynamic> json)
  final String userId
  final String? channel
  final PresenceStatus status
  final Map<String, dynamic>? metadata
  final String? updatedAt
  String toString()
}
```

- `RealtimePresence` constructor at line 164
- `RealtimePresence.fromJson` constructor at line 173
- `userId` field at line 183
- `channel` field at line 186
- `status` field at line 189
- `metadata` field at line 192
- `updatedAt` field at line 195
- `toString` method at line 198

## RealtimePresenceListResult

Class from `lib/src/realtime/realtime_types.dart:203`.

```dart
class RealtimePresenceListResult {
  const RealtimePresenceListResult({ required this.channel, required this.presence, required this.total, })
  factory RealtimePresenceListResult.fromJson(Map<String, dynamic> json)
  final String channel
  final List<RealtimePresence> presence
  final int total
  String toString()
}
```

- `RealtimePresenceListResult` constructor at line 205
- `RealtimePresenceListResult.fromJson` constructor at line 212
- `channel` field at line 223
- `presence` field at line 226
- `total` field at line 229
- `toString` method at line 232

## RealtimePublishResult

Class from `lib/src/realtime/realtime_types.dart:237`.

```dart
class RealtimePublishResult {
  const RealtimePublishResult({required this.channel, required this.event})
  factory RealtimePublishResult.fromJson(Map<String, dynamic> json)
  final String channel
  final String event
}
```

- `RealtimePublishResult` constructor at line 239
- `RealtimePublishResult.fromJson` constructor at line 242
- `channel` field at line 249
- `event` field at line 252

## RealtimeSettings

Class from `lib/src/realtime/realtime_types.dart:67`.

```dart
class RealtimeSettings {
  const RealtimeSettings({ required this.heartbeatIntervalSec, required this.reconnectEnabled, required this.reconnectIntervalSec, required this.reconnectMaxAttempts, required this.maxMessageSizeKb, required this.offlineQueueEnabled, })
  factory RealtimeSettings.fromJson(Map<String, dynamic> json)
  final int heartbeatIntervalSec
  final bool reconnectEnabled
  final int reconnectIntervalSec
  final int reconnectMaxAttempts
  final int maxMessageSizeKb
  final bool offlineQueueEnabled
}
```

- `RealtimeSettings` constructor at line 69
- `RealtimeSettings.fromJson` constructor at line 79
- `heartbeatIntervalSec` field at line 93
- `reconnectEnabled` field at line 96
- `reconnectIntervalSec` field at line 99
- `reconnectMaxAttempts` field at line 102
- `maxMessageSizeKb` field at line 105
- `offlineQueueEnabled` field at line 108

## inferChannelType

Function from `lib/src/realtime/realtime_types.dart:57`.

```dart
RealtimeChannelType inferChannelType(String channel)
```
