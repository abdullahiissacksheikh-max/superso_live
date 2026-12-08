import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// Gateway workflows for an application-owned SDK instance.
class AiGatewayWorkflows {
  /// Uses the project's existing Superso configuration.
  const AiGatewayWorkflows(this.sdk);

  /// The application-owned SDK instance.
  final Superso sdk;

  /// Request one reply and preserve token accounting and envelope status.
  Future<ApiResponse<ChatResponse>> explain(
    String question, {
    AIProviderName? provider,
    String? model,
    String? userId,
  }) =>
      sdk.ai.chat(
        messages: <ChatMessage>[
          const ChatMessage.system('Explain in plain English.'),
          ChatMessage.user(question),
        ],
        provider: provider?.wireValue,
        model: model,
        maxTokens: 128,
        userId: userId,
      );

  /// Use the text-only completion when response metadata is unnecessary.
  Future<String> quickReply(String question) =>
      sdk.ai.complete(question, maxTokens: 128);

  /// Start a conversation with an application-specific system prompt.
  ConversationSession startSession({AIProviderName? provider}) =>
      sdk.ai.session(
        systemPrompt: 'Answer in plain English.',
        provider: provider?.wireValue,
      );

  /// Look up packaged model notes for a provider value.
  String modelNotes(AIProviderName provider) =>
      sdk.ai.models.byProvider(provider.wireValue);
}
