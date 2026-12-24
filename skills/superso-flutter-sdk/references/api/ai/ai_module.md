# ai_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AIError

Class from `lib/src/ai/ai_module.dart:289`.

```dart
class AIError extends SupersoError {
  const AIError( String message, { super.status, super.code, super.details, })
}
```

- `AIError` constructor at line 291

## AIModelError

Class from `lib/src/ai/ai_module.dart:313`.

```dart
class AIModelError extends AIError {
  const AIModelError( super.message, [ int? status, Object? details, ])
}
```

- `AIModelError` constructor at line 315

## AIModelsModule

Class from `lib/src/ai/ai_module.dart:445`.

```dart
class AIModelsModule {
  const AIModelsModule(this._providers)
  Map<AIProviderName, String> list()
  String byProvider(String provider)
}
```

- `AIModelsModule` constructor at line 447
- `list` method at line 452
- `byProvider` method at line 460

## AIModule

Class from `lib/src/ai/ai_module.dart:554`.

```dart
class AIModule implements SdkModule {
  AIModule(this.client)
  final SupersoHttpClient client
  final AIProvidersModule providers
  final AIModelsModule models
  Future<ApiResponse<ChatResponse>> chat({ required List<ChatMessage> messages, String? provider, String? model, double? temperature, int? maxTokens, bool? stream, String? userId, })
  Future<String> complete( String prompt, { String? provider, String? model, double? temperature, int? maxTokens, String? userId, })
  ConversationSession session({ String? systemPrompt, String? provider, String? model, })
}
```

- `AIModule` constructor at line 556
- `client` field at line 561
- `providers` field at line 564
- `models` field at line 567
- `chat` method at line 577
- `complete` method at line 612
- `session` method at line 632

## AIProvider

Class from `lib/src/ai/ai_module.dart:267`.

```dart
class AIProvider {
  const AIProvider({ required this.name, required this.value, required this.notes, })
  final String name
  final AIProviderName value
  final String notes
  String toString()
}
```

- `AIProvider` constructor at line 269
- `name` field at line 276
- `value` field at line 279
- `notes` field at line 282
- `toString` method at line 285

## AIProviderError

Class from `lib/src/ai/ai_module.dart:303`.

```dart
class AIProviderError extends AIError {
  const AIProviderError( super.message, [ int? status, Object? details, ])
}
```

- `AIProviderError` constructor at line 305

## AIProviderName

Enum from `lib/src/ai/ai_module.dart:57`.

```dart
enum AIProviderName {
  openai('openai')
  anthropic('anthropic')
  gemini('gemini')
  xai('xai')
  deepseek('deepseek')
  openrouter('openrouter')
  ollama('ollama')
  custom('custom')
  const AIProviderName(this.wireValue)
  final String wireValue
  static AIProviderName? fromWire(String? value)
}
```

- `openai` enumValue at line 59
- `anthropic` enumValue at line 62
- `gemini` enumValue at line 65
- `xai` enumValue at line 68
- `deepseek` enumValue at line 71
- `openrouter` enumValue at line 74
- `ollama` enumValue at line 77
- `custom` enumValue at line 80
- `AIProviderName` constructor at line 82
- `wireValue` field at line 85
- `fromWire` method at line 88

## AIProvidersModule

Class from `lib/src/ai/ai_module.dart:367`.

```dart
class AIProvidersModule {
  const AIProvidersModule()
  List<AIProvider> list()
  AIProvider get(String provider)
  bool supports(String provider)
  bool exists(String provider)
}
```

- `AIProvidersModule` constructor at line 369
- `list` method at line 415
- `get` method at line 420
- `supports` method at line 432
- `exists` method at line 436

## ChatMessage

Class from `lib/src/ai/ai_module.dart:98`.

```dart
class ChatMessage {
  const ChatMessage({required this.role, required this.content})
  const ChatMessage.system(this.content)
  const ChatMessage.user(this.content)
  const ChatMessage.assistant(this.content)
  factory ChatMessage.fromJson(Map<String, dynamic> json)
  final MessageRole role
  final String content
  Map<String, dynamic> toJson()
  String toString()
}
```

- `ChatMessage` constructor at line 100
- `ChatMessage.system` constructor at line 103
- `ChatMessage.user` constructor at line 106
- `ChatMessage.assistant` constructor at line 109
- `ChatMessage.fromJson` constructor at line 112
- `role` field at line 118
- `content` field at line 121
- `toJson` method at line 124
- `toString` method at line 130

## ChatResponse

Class from `lib/src/ai/ai_module.dart:191`.

```dart
class ChatResponse {
  const ChatResponse({ required this.provider, required this.model, required this.message, required this.tokensIn, required this.tokensOut, required this.totalTokens, required this.latencyMs, required this.choices, required this.usage, })
  factory ChatResponse.fromJson(Map<String, dynamic> json)
  final String provider
  final String model
  final ChatMessage message
  final int tokensIn
  final int tokensOut
  final int totalTokens
  final int latencyMs
  final List<Choice> choices
  final TokenUsage usage
  String get text
  String toString()
}
```

- `ChatResponse` constructor at line 193
- `ChatResponse.fromJson` constructor at line 206
- `provider` field at line 231
- `model` field at line 234
- `message` field at line 237
- `tokensIn` field at line 240
- `tokensOut` field at line 243
- `totalTokens` field at line 246
- `latencyMs` field at line 249
- `choices` field at line 252
- `usage` field at line 255
- `text` getter at line 258
- `toString` method at line 261

## Choice

Class from `lib/src/ai/ai_module.dart:171`.

```dart
class Choice {
  const Choice({required this.index, required this.message, this.finishReason})
  final int index
  final ChatMessage message
  final String? finishReason
}
```

- `Choice` constructor at line 173
- `index` field at line 176
- `message` field at line 179
- `finishReason` field at line 182

## ConversationSession

Class from `lib/src/ai/ai_module.dart:476`.

```dart
class ConversationSession {
  ConversationSession( this._send, { this.systemPrompt, this.provider, this.model, })
  final String? systemPrompt
  final String? provider
  final String? model
  Future<String> send( String content, { String? provider, String? model, double? temperature, int? maxTokens, })
  List<ChatMessage> history()
  void clear()
  void reset()
}
```

- `ConversationSession` constructor at line 478
- `systemPrompt` field at line 496
- `provider` field at line 499
- `model` field at line 502
- `send` method at line 507
- `history` method at line 529
- `clear` method at line 532
- `reset` method at line 536

## MessageRole

Enum from `lib/src/ai/ai_module.dart:29`.

```dart
enum MessageRole {
  system('system')
  user('user')
  assistant('assistant')
  const MessageRole(this.wireValue)
  final String wireValue
  static MessageRole fromWire(String? value)
}
```

- `system` enumValue at line 31
- `user` enumValue at line 34
- `assistant` enumValue at line 37
- `MessageRole` constructor at line 39
- `wireValue` field at line 42
- `fromWire` method at line 45

## TokenUsage

Class from `lib/src/ai/ai_module.dart:139`.

```dart
class TokenUsage {
  const TokenUsage({ required this.promptTokens, required this.completionTokens, required this.totalTokens, })
  final int promptTokens
  final int completionTokens
  final int totalTokens
  String toString()
}
```

- `TokenUsage` constructor at line 141
- `promptTokens` field at line 148
- `completionTokens` field at line 151
- `totalTokens` field at line 154
- `toString` method at line 157

## withAIErrors

Function from `lib/src/ai/ai_module.dart:326`.

```dart
Future<T> withAIErrors<T>(Future<T> Function() operation)
```
