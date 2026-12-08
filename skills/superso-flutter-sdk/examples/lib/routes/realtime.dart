// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// POST /realtime/broadcast
Future<ApiResponse<RealtimePublishResult>> realtimeRestClientBroadcast(
  RealtimeRestClient receiver, {
  required String channel,
  required String event,
  Object? data,
}) =>
    receiver.broadcast(channel: channel, event: event, data: data);

/// GET /realtime/presence/:channel
Future<ApiResponse<RealtimePresenceListResult>> realtimeRestClientPresence(
        RealtimeRestClient receiver, String channel) =>
    receiver.presence(channel);

/// POST /realtime/publish
Future<ApiResponse<RealtimePublishResult>> realtimeRestClientPublish(
  RealtimeRestClient receiver, {
  required String channel,
  required String event,
  Object? data,
}) =>
    receiver.publish(channel: channel, event: event, data: data);
