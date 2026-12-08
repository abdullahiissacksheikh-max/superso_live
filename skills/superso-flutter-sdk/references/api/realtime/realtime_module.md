# realtime_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## DatabaseChannelHandle

Class from `lib/src/realtime/realtime_module.dart:141`.

```dart
class DatabaseChannelHandle {
  DatabaseChannelHandle(this._module, this.channel)
  final String channel
  Future<void> subscribe()
  Future<void> unsubscribe()
  Stream<DatabaseEventPayload> get onDocumentCreated
  Stream<DatabaseEventPayload> get onDocumentUpdated
  Stream<DatabaseEventPayload> get onDocumentPatched
  Stream<DatabaseEventPayload> get onDocumentDeleted
  Stream<DatabaseEventPayload> get onDocumentRestored
  Stream<DatabaseCollectionEventPayload> get onCollectionCreated
  Stream<DatabaseCollectionEventPayload> get onCollectionDeleted
}
```

- `DatabaseChannelHandle` constructor at line 143
- `channel` field at line 148
- `subscribe` method at line 151
- `unsubscribe` method at line 154
- `onDocumentCreated` getter at line 167
- `onDocumentUpdated` getter at line 171
- `onDocumentPatched` getter at line 175
- `onDocumentDeleted` getter at line 179
- `onDocumentRestored` getter at line 183
- `onCollectionCreated` getter at line 192
- `onCollectionDeleted` getter at line 196

## RealtimeModule

Class from `lib/src/realtime/realtime_module.dart:226`.

```dart
class RealtimeModule implements SdkModule, Disposable {
  RealtimeModule(this.client)
  final SupersoHttpClient client
  final RealtimeRestClient rest
  static const Duration requestTimeout = Duration(seconds: 10)
  Future<void> connect()
  Future<void> disconnect()
  Future<void> reconnect()
  bool get isConnected
  RealtimeConnectionState get connectionState
  Stream<RealtimeConnectionState> get onConnectionStateChanged
  RealtimeClientInfo? get clientInfo
  Future<void> waitUntilConnected({ Duration timeout = const Duration(seconds: 10), })
  Future<void> ping({Duration timeout = requestTimeout})
  Stream<RealtimeFrame> get frames
  Stream<RealtimeFrame> get events
  Stream<RealtimeFrame> get presenceEvents
  Stream<SupersoError> get errors
  Stream<RealtimeFrame> channel(String channel)
  Future<void> subscribe(String channel)
  Future<void> unsubscribe(String channel)
  Set<String> get subscriptions
  bool isSubscribed(String channel)
  RealtimeChannelType channelType(String channel)
  Future<void> publish({ required String channel, required String event, Object? data, })
  Future<void> broadcast({ required String channel, required String event, Object? data, })
  Future<void> setPresence( String channel, PresenceStatus status, { Map<String, dynamic>? metadata, })
  Future<void> online(String channel, {Map<String, dynamic>? metadata})
  Future<void> away(String channel, {Map<String, dynamic>? metadata})
  Future<void> busy(String channel, {Map<String, dynamic>? metadata})
  Future<void> invisible(String channel, {Map<String, dynamic>? metadata})
  Future<ApiResponse<RealtimePresenceListResult>> getPresence(String channel)
  DatabaseChannelHandle databaseCollection(String name)
  DatabaseChannelHandle databaseDocument(String collection, String docId)
  Future<void> dispose()
}
```

- `RealtimeModule` constructor at line 228
- `client` field at line 248
- `rest` field at line 251
- `requestTimeout` field at line 264
- `connect` method at line 269
- `disconnect` method at line 272
- `reconnect` method at line 278
- `isConnected` getter at line 284
- `connectionState` getter at line 287
- `onConnectionStateChanged` getter at line 290
- `clientInfo` getter at line 299
- `waitUntilConnected` method at line 302
- `ping` method at line 322
- `frames` getter at line 333
- `events` getter at line 336
- `presenceEvents` getter at line 340
- `errors` getter at line 347
- `channel` method at line 352
- `subscribe` method at line 356
- `unsubscribe` method at line 365
- `subscriptions` getter at line 374
- `isSubscribed` method at line 377
- `channelType` method at line 380
- `publish` method at line 385
- `broadcast` method at line 404
- `setPresence` method at line 414
- `online` method at line 431
- `away` method at line 435
- `busy` method at line 439
- `invisible` method at line 443
- `getPresence` method at line 450
- `databaseCollection` method at line 457
- `databaseDocument` method at line 462
- `dispose` method at line 489

## RealtimeRestClient

Class from `lib/src/realtime/realtime_module.dart:74`.

```dart
class RealtimeRestClient {
  const RealtimeRestClient(this._client)
  Future<ApiResponse<RealtimePublishResult>> publish({ required String channel, required String event, Object? data, })
  Future<ApiResponse<RealtimePublishResult>> broadcast({ required String channel, required String event, Object? data, })
  Future<ApiResponse<RealtimePresenceListResult>> presence(String channel)
}
```

- `RealtimeRestClient` constructor at line 76
- `publish` method at line 81
- `broadcast` method at line 101
- `presence` method at line 120
