import 'dart:async';

import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// Connect, listen and subscribe to one broadcast channel.
///
/// The caller owns the Superso client and calls the returned cleanup function
/// before disposing the client. Re-subscribe after an automatic reconnect.
Future<Future<void> Function()> listenForChat(
  Superso sdk, {
  required String channel,
  required void Function(RealtimeFrame frame) onMessage,
}) async {
  final realtime = sdk.realtime;
  final listener = realtime.channel(channel).listen(onMessage);
  try {
    await realtime.connect();
    await realtime.subscribe(channel);
  } on Object {
    await listener.cancel();
    rethrow;
  }

  return () async {
    await listener.cancel();
    if (realtime.isConnected) {
      await realtime.unsubscribe(channel);
    }
  };
}

/// Send a chat message and await its correlated acknowledgment.
Future<void> publishChat(
  Superso sdk, {
  required String channel,
  required String text,
}) =>
    sdk.realtime.publish(
      channel: channel,
      event: 'message.sent',
      data: <String, String>{'text': text},
    );

/// Start consuming typed database events and subscribe to the channel.
///
/// Cancel the Dart subscription and unsubscribe from the channel when done.
Future<Future<void> Function()> listenForDocumentUpdates(
  Superso sdk, {
  required String collection,
  required String docId,
  required void Function(DatabaseEventPayload payload) onUpdate,
}) async {
  final realtime = sdk.realtime;
  final handle = realtime.databaseDocument(collection, docId);
  final listener = handle.onDocumentUpdated.listen(onUpdate);
  try {
    await handle.subscribe();
  } on Object {
    await listener.cancel();
    rethrow;
  }

  return () async {
    await listener.cancel();
    if (realtime.isConnected) {
      await handle.unsubscribe();
    }
  };
}

/// Read presence and publish over the shared HTTP client without a socket.
class RealtimeRestRecipes {
  /// Uses the SDK's configured client and authentication.
  const RealtimeRestRecipes(this.sdk);

  /// The application-owned SDK instance.
  final Superso sdk;

  /// Publish a chat message through the publish route.
  Future<ApiResponse<RealtimePublishResult>> publish(String text) =>
      sdk.realtime.rest.publish(
        channel: 'broadcast/chat',
        event: 'message.sent',
        data: <String, String>{'text': text},
      );

  /// Publish an announcement through the broadcast route.
  Future<ApiResponse<RealtimePublishResult>> broadcast(String text) =>
      sdk.realtime.rest.broadcast(
        channel: 'broadcast/chat',
        event: 'announcement.sent',
        data: <String, String>{'text': text},
      );

  /// Read a presence channel through the encoded REST path.
  Future<ApiResponse<RealtimePresenceListResult>> presence() =>
      sdk.realtime.getPresence('presence/lobby');
}
