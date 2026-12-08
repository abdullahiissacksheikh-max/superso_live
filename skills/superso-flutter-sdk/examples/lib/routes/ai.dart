// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// POST /ai/chat
Future<ApiResponse<ChatResponse>> aIModuleChat(
  AIModule receiver, {
  required List<ChatMessage> messages,
  String? provider,
  String? model,
  double? temperature,
  int? maxTokens,
  bool? stream,
  String? userId,
}) =>
    receiver.chat(
        messages: messages,
        provider: provider,
        model: model,
        temperature: temperature,
        maxTokens: maxTokens,
        stream: stream,
        userId: userId);
