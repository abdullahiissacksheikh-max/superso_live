# realtime callable examples

## ConnectionError.ConnectionError

Published `lib/src/realtime/realtime_errors.dart:31`; [ConnectionError.ConnectionError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ConnectionError(message, errorCode, details);
```

## DatabaseChannelHandle.DatabaseChannelHandle

Published `lib/src/realtime/realtime_module.dart:143`; [DatabaseChannelHandle.DatabaseChannelHandle declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseChannelHandle(_module, channel);
```

## DatabaseChannelHandle.subscribe

Published `lib/src/realtime/realtime_module.dart:151`; [DatabaseChannelHandle.subscribe declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.subscribe();
```

## DatabaseChannelHandle.unsubscribe

Published `lib/src/realtime/realtime_module.dart:154`; [DatabaseChannelHandle.unsubscribe declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.unsubscribe();
```

## DatabaseChannelHandle.onDocumentCreated

Published `lib/src/realtime/realtime_module.dart:167`; [DatabaseChannelHandle.onDocumentCreated declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDocumentCreated;
```

## DatabaseChannelHandle.onDocumentUpdated

Published `lib/src/realtime/realtime_module.dart:171`; [DatabaseChannelHandle.onDocumentUpdated declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDocumentUpdated;
```

## DatabaseChannelHandle.onDocumentPatched

Published `lib/src/realtime/realtime_module.dart:175`; [DatabaseChannelHandle.onDocumentPatched declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDocumentPatched;
```

## DatabaseChannelHandle.onDocumentDeleted

Published `lib/src/realtime/realtime_module.dart:179`; [DatabaseChannelHandle.onDocumentDeleted declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDocumentDeleted;
```

## DatabaseChannelHandle.onDocumentRestored

Published `lib/src/realtime/realtime_module.dart:183`; [DatabaseChannelHandle.onDocumentRestored declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDocumentRestored;
```

## DatabaseChannelHandle.onCollectionCreated

Published `lib/src/realtime/realtime_module.dart:192`; [DatabaseChannelHandle.onCollectionCreated declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onCollectionCreated;
```

## DatabaseChannelHandle.onCollectionDeleted

Published `lib/src/realtime/realtime_module.dart:196`; [DatabaseChannelHandle.onCollectionDeleted declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onCollectionDeleted;
```

## DatabaseCollectionEventPayload.DatabaseCollectionEventPayload

Published `lib/src/realtime/realtime_types.dart:335`; [DatabaseCollectionEventPayload.DatabaseCollectionEventPayload declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCollectionEventPayload(path: path, name: name, parentPath: parentPath, documentCount: documentCount);
```

## DatabaseCollectionEventPayload.DatabaseCollectionEventPayload.fromJson

Published `lib/src/realtime/realtime_types.dart:343`; [DatabaseCollectionEventPayload.DatabaseCollectionEventPayload.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseCollectionEventPayload.fromJson(json);
```

## DatabaseCollectionEventPayload.toString

Published `lib/src/realtime/realtime_types.dart:364`; [DatabaseCollectionEventPayload.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## DatabaseEventPayload.DatabaseEventPayload

Published `lib/src/realtime/realtime_types.dart:283`; [DatabaseEventPayload.DatabaseEventPayload declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseEventPayload(docId: docId, collection: collection, data: data, version: version, createdAt: createdAt, updatedAt: updatedAt);
```

## DatabaseEventPayload.DatabaseEventPayload.fromJson

Published `lib/src/realtime/realtime_types.dart:293`; [DatabaseEventPayload.DatabaseEventPayload.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DatabaseEventPayload.fromJson(json);
```

## DatabaseEventPayload.toString

Published `lib/src/realtime/realtime_types.dart:323`; [DatabaseEventPayload.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## PresenceStatus.PresenceStatus

Published `lib/src/realtime/realtime_types.dart:23`; [PresenceStatus.PresenceStatus declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PresenceStatus(wireValue);
```

## PresenceStatus.fromWire

Published `lib/src/realtime/realtime_types.dart:29`; [PresenceStatus.fromWire declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## ProtocolError.ProtocolError

Published `lib/src/realtime/realtime_errors.dart:62`; [ProtocolError.ProtocolError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ProtocolError(message, errorCode, details);
```

## RealtimeClientInfo.RealtimeClientInfo

Published `lib/src/realtime/realtime_types.dart:115`; [RealtimeClientInfo.RealtimeClientInfo declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeClientInfo(clientId: clientId, projectId: projectId, authenticated: authenticated, settings: settings, userId: userId);
```

## RealtimeClientInfo.RealtimeClientInfo.fromJson

Published `lib/src/realtime/realtime_types.dart:124`; [RealtimeClientInfo.RealtimeClientInfo.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeClientInfo.fromJson(json);
```

## RealtimeClientInfo.toString

Published `lib/src/realtime/realtime_types.dart:155`; [RealtimeClientInfo.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## RealtimeError.RealtimeError

Published `lib/src/realtime/realtime_errors.dart:16`; [RealtimeError.RealtimeError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeError(message, errorCode: errorCode, status: status, details: details);
```

## RealtimeFrame.RealtimeFrame

Published `lib/src/realtime/realtime_types.dart:374`; [RealtimeFrame.RealtimeFrame declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeFrame(type: type, raw: raw, channel: channel, event: event, data: data, id: id, code: code, message: message, timestamp: timestamp);
```

## RealtimeFrame.RealtimeFrame.fromJson

Published `lib/src/realtime/realtime_types.dart:387`; [RealtimeFrame.RealtimeFrame.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeFrame.fromJson(json);
```

## RealtimeFrame.dataAsMap

Published `lib/src/realtime/realtime_types.dart:432`; [RealtimeFrame.dataAsMap declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.dataAsMap;
```

## RealtimeFrame.toString

Published `lib/src/realtime/realtime_types.dart:440`; [RealtimeFrame.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## RealtimeModule.RealtimeModule

Published `lib/src/realtime/realtime_module.dart:228`; [RealtimeModule.RealtimeModule declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeModule(client);
```

## RealtimeModule.connect

Published `lib/src/realtime/realtime_module.dart:269`; [RealtimeModule.connect declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.connect();
```

## RealtimeModule.disconnect

Published `lib/src/realtime/realtime_module.dart:272`; [RealtimeModule.disconnect declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.disconnect();
```

## RealtimeModule.reconnect

Published `lib/src/realtime/realtime_module.dart:278`; [RealtimeModule.reconnect declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.reconnect();
```

## RealtimeModule.isConnected

Published `lib/src/realtime/realtime_module.dart:284`; [RealtimeModule.isConnected declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isConnected;
```

## RealtimeModule.connectionState

Published `lib/src/realtime/realtime_module.dart:287`; [RealtimeModule.connectionState declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.connectionState;
```

## RealtimeModule.onConnectionStateChanged

Published `lib/src/realtime/realtime_module.dart:290`; [RealtimeModule.onConnectionStateChanged declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onConnectionStateChanged;
```

## RealtimeModule.clientInfo

Published `lib/src/realtime/realtime_module.dart:299`; [RealtimeModule.clientInfo declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clientInfo;
```

## RealtimeModule.waitUntilConnected

Published `lib/src/realtime/realtime_module.dart:302`; [RealtimeModule.waitUntilConnected declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.waitUntilConnected(timeout: timeout);
```

## RealtimeModule.ping

Published `lib/src/realtime/realtime_module.dart:322`; [RealtimeModule.ping declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.ping(timeout: timeout);
```

## RealtimeModule.frames

Published `lib/src/realtime/realtime_module.dart:333`; [RealtimeModule.frames declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.frames;
```

## RealtimeModule.events

Published `lib/src/realtime/realtime_module.dart:336`; [RealtimeModule.events declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.events;
```

## RealtimeModule.presenceEvents

Published `lib/src/realtime/realtime_module.dart:340`; [RealtimeModule.presenceEvents declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.presenceEvents;
```

## RealtimeModule.errors

Published `lib/src/realtime/realtime_module.dart:347`; [RealtimeModule.errors declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.errors;
```

## RealtimeModule.channel

Published `lib/src/realtime/realtime_module.dart:352`; [RealtimeModule.channel declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.channel(channel);
```

## RealtimeModule.subscribe

Published `lib/src/realtime/realtime_module.dart:356`; [RealtimeModule.subscribe declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.subscribe(channel);
```

## RealtimeModule.unsubscribe

Published `lib/src/realtime/realtime_module.dart:365`; [RealtimeModule.unsubscribe declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.unsubscribe(channel);
```

## RealtimeModule.subscriptions

Published `lib/src/realtime/realtime_module.dart:374`; [RealtimeModule.subscriptions declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.subscriptions;
```

## RealtimeModule.isSubscribed

Published `lib/src/realtime/realtime_module.dart:377`; [RealtimeModule.isSubscribed declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isSubscribed(channel);
```

## RealtimeModule.channelType

Published `lib/src/realtime/realtime_module.dart:380`; [RealtimeModule.channelType declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.channelType(channel);
```

## RealtimeModule.publish

Published `lib/src/realtime/realtime_module.dart:385`; [RealtimeModule.publish declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.publish(channel: channel, event: event, data: data);
```

## RealtimeModule.broadcast

Published `lib/src/realtime/realtime_module.dart:404`; [RealtimeModule.broadcast declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.broadcast(channel: channel, event: event, data: data);
```

## RealtimeModule.setPresence

Published `lib/src/realtime/realtime_module.dart:414`; [RealtimeModule.setPresence declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setPresence(channel, status, metadata: metadata);
```

## RealtimeModule.online

Published `lib/src/realtime/realtime_module.dart:431`; [RealtimeModule.online declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.online(channel, metadata: metadata);
```

## RealtimeModule.away

Published `lib/src/realtime/realtime_module.dart:435`; [RealtimeModule.away declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.away(channel, metadata: metadata);
```

## RealtimeModule.busy

Published `lib/src/realtime/realtime_module.dart:439`; [RealtimeModule.busy declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.busy(channel, metadata: metadata);
```

## RealtimeModule.invisible

Published `lib/src/realtime/realtime_module.dart:443`; [RealtimeModule.invisible declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.invisible(channel, metadata: metadata);
```

## RealtimeModule.getPresence

Published `lib/src/realtime/realtime_module.dart:450`; [RealtimeModule.getPresence declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getPresence(channel);
```

## RealtimeModule.databaseCollection

Published `lib/src/realtime/realtime_module.dart:457`; [RealtimeModule.databaseCollection declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.databaseCollection(name);
```

## RealtimeModule.databaseDocument

Published `lib/src/realtime/realtime_module.dart:462`; [RealtimeModule.databaseDocument declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.databaseDocument(collection, docId);
```

## RealtimeModule.dispose

Published `lib/src/realtime/realtime_module.dart:489`; [RealtimeModule.dispose declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.dispose();
```

## RealtimePresence.RealtimePresence

Published `lib/src/realtime/realtime_types.dart:164`; [RealtimePresence.RealtimePresence declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePresence(userId: userId, status: status, channel: channel, metadata: metadata, updatedAt: updatedAt);
```

## RealtimePresence.RealtimePresence.fromJson

Published `lib/src/realtime/realtime_types.dart:173`; [RealtimePresence.RealtimePresence.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePresence.fromJson(json);
```

## RealtimePresence.toString

Published `lib/src/realtime/realtime_types.dart:198`; [RealtimePresence.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## RealtimePresenceListResult.RealtimePresenceListResult

Published `lib/src/realtime/realtime_types.dart:205`; [RealtimePresenceListResult.RealtimePresenceListResult declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePresenceListResult(channel: channel, presence: presence, total: total);
```

## RealtimePresenceListResult.RealtimePresenceListResult.fromJson

Published `lib/src/realtime/realtime_types.dart:212`; [RealtimePresenceListResult.RealtimePresenceListResult.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePresenceListResult.fromJson(json);
```

## RealtimePresenceListResult.toString

Published `lib/src/realtime/realtime_types.dart:232`; [RealtimePresenceListResult.toString declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## RealtimePublishResult.RealtimePublishResult

Published `lib/src/realtime/realtime_types.dart:239`; [RealtimePublishResult.RealtimePublishResult declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePublishResult(channel: channel, event: event);
```

## RealtimePublishResult.RealtimePublishResult.fromJson

Published `lib/src/realtime/realtime_types.dart:242`; [RealtimePublishResult.RealtimePublishResult.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimePublishResult.fromJson(json);
```

## RealtimeRestClient.RealtimeRestClient

Published `lib/src/realtime/realtime_module.dart:76`; [RealtimeRestClient.RealtimeRestClient declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeRestClient(_client);
```

## RealtimeRestClient.publish

Published `lib/src/realtime/realtime_module.dart:81`; [RealtimeRestClient.publish declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.publish(channel: channel, event: event, data: data);
```

## RealtimeRestClient.broadcast

Published `lib/src/realtime/realtime_module.dart:101`; [RealtimeRestClient.broadcast declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.broadcast(channel: channel, event: event, data: data);
```

## RealtimeRestClient.presence

Published `lib/src/realtime/realtime_module.dart:120`; [RealtimeRestClient.presence declaration](../api/realtime/realtime_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.presence(channel);
```

## RealtimeSettings.RealtimeSettings

Published `lib/src/realtime/realtime_types.dart:69`; [RealtimeSettings.RealtimeSettings declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeSettings(heartbeatIntervalSec: heartbeatIntervalSec, reconnectEnabled: reconnectEnabled, reconnectIntervalSec: reconnectIntervalSec, reconnectMaxAttempts: reconnectMaxAttempts, maxMessageSizeKb: maxMessageSizeKb, offlineQueueEnabled: offlineQueueEnabled);
```

## RealtimeSettings.RealtimeSettings.fromJson

Published `lib/src/realtime/realtime_types.dart:79`; [RealtimeSettings.RealtimeSettings.fromJson declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeSettings.fromJson(json);
```

## RealtimeSocket.RealtimeSocket

Published `lib/src/realtime/realtime_socket.dart:99`; [RealtimeSocket.RealtimeSocket declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeSocket(_client, channel: channel, path: path, reconnectPolicy: reconnectPolicy, heartbeatInterval: heartbeatInterval, queryParameters: queryParameters);
```

## RealtimeSocket.messages

Published `lib/src/realtime/realtime_socket.dart:149`; [RealtimeSocket.messages declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.messages;
```

## RealtimeSocket.rawMessages

Published `lib/src/realtime/realtime_socket.dart:160`; [RealtimeSocket.rawMessages declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.rawMessages;
```

## RealtimeSocket.connectionState

Published `lib/src/realtime/realtime_socket.dart:185`; [RealtimeSocket.connectionState declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.connectionState;
```

## RealtimeSocket.state

Published `lib/src/realtime/realtime_socket.dart:188`; [RealtimeSocket.state declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.state;
```

## RealtimeSocket.isConnected

Published `lib/src/realtime/realtime_socket.dart:191`; [RealtimeSocket.isConnected declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isConnected;
```

## RealtimeSocket.reconnectAttempts

Published `lib/src/realtime/realtime_socket.dart:195`; [RealtimeSocket.reconnectAttempts declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.reconnectAttempts;
```

## RealtimeSocket.connect

Published `lib/src/realtime/realtime_socket.dart:200`; [RealtimeSocket.connect declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.connect();
```

## RealtimeSocket.send

Published `lib/src/realtime/realtime_socket.dart:259`; [RealtimeSocket.send declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.send(frame);
```

## RealtimeSocket.disconnect

Published `lib/src/realtime/realtime_socket.dart:274`; [RealtimeSocket.disconnect declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.disconnect();
```

## RealtimeSocket.dispose

Published `lib/src/realtime/realtime_socket.dart:289`; [RealtimeSocket.dispose declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.dispose();
```

## RealtimeTimeoutError.RealtimeTimeoutError

Published `lib/src/realtime/realtime_errors.dart:52`; [RealtimeTimeoutError.RealtimeTimeoutError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RealtimeTimeoutError(message, details);
```

## ReconnectPolicy.ReconnectPolicy

Published `lib/src/realtime/realtime_socket.dart:46`; [ReconnectPolicy.ReconnectPolicy declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ReconnectPolicy(enabled: enabled, maxAttempts: maxAttempts, initialDelay: initialDelay, maxDelay: maxDelay, multiplier: multiplier);
```

## ReconnectPolicy.delayFor

Published `lib/src/realtime/realtime_socket.dart:73`; [ReconnectPolicy.delayFor declaration](../api/realtime/realtime_socket.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delayFor(attempt);
```

## SubscriptionError.SubscriptionError

Published `lib/src/realtime/realtime_errors.dart:42`; [SubscriptionError.SubscriptionError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
SubscriptionError(message, errorCode, details);
```

## inferChannelType

Published `lib/src/realtime/realtime_types.dart:57`; [inferChannelType declaration](../api/realtime/realtime_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
inferChannelType(channel);
```

## mapRealtimeErrorFrame

Published `lib/src/realtime/realtime_errors.dart:73`; [mapRealtimeErrorFrame declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
mapRealtimeErrorFrame(frame);
```

## mapRealtimeRestError

Published `lib/src/realtime/realtime_errors.dart:111`; [mapRealtimeRestError declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
mapRealtimeRestError(error);
```

## withRealtimeRestErrors

Published `lib/src/realtime/realtime_errors.dart:141`; [withRealtimeRestErrors declaration](../api/realtime/realtime_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
withRealtimeRestErrors(operation);
```
