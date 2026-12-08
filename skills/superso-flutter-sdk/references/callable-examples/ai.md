# ai callable examples

## AIError.AIError

Published `lib/src/ai/ai_module.dart:291`; [AIError.AIError declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIError(message, status: status, code: code, details: details);
```

## AIModelError.AIModelError

Published `lib/src/ai/ai_module.dart:316`; [AIModelError.AIModelError declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIModelError(message, status, details);
```

## AIModelsModule.AIModelsModule

Published `lib/src/ai/ai_module.dart:448`; [AIModelsModule.AIModelsModule declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIModelsModule(_providers);
```

## AIModelsModule.list

Published `lib/src/ai/ai_module.dart:453`; [AIModelsModule.list declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list();
```

## AIModelsModule.byProvider

Published `lib/src/ai/ai_module.dart:461`; [AIModelsModule.byProvider declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.byProvider(provider);
```

## AIModule.AIModule

Published `lib/src/ai/ai_module.dart:557`; [AIModule.AIModule declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIModule(client);
```

## AIModule.chat

Published `lib/src/ai/ai_module.dart:578`; [AIModule.chat declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.chat(messages: messages, provider: provider, model: model, temperature: temperature, maxTokens: maxTokens, stream: stream, userId: userId);
```

## AIModule.complete

Published `lib/src/ai/ai_module.dart:613`; [AIModule.complete declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.complete(prompt, provider: provider, model: model, temperature: temperature, maxTokens: maxTokens, userId: userId);
```

## AIModule.session

Published `lib/src/ai/ai_module.dart:633`; [AIModule.session declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.session(systemPrompt: systemPrompt, provider: provider, model: model);
```

## AIProvider.AIProvider

Published `lib/src/ai/ai_module.dart:269`; [AIProvider.AIProvider declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIProvider(name: name, value: value, notes: notes);
```

## AIProvider.toString

Published `lib/src/ai/ai_module.dart:285`; [AIProvider.toString declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## AIProviderError.AIProviderError

Published `lib/src/ai/ai_module.dart:305`; [AIProviderError.AIProviderError declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIProviderError(message, status, details);
```

## AIProviderName.AIProviderName

Published `lib/src/ai/ai_module.dart:82`; [AIProviderName.AIProviderName declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIProviderName(wireValue);
```

## AIProviderName.fromWire

Published `lib/src/ai/ai_module.dart:88`; [AIProviderName.fromWire declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## AIProvidersModule.AIProvidersModule

Published `lib/src/ai/ai_module.dart:370`; [AIProvidersModule.AIProvidersModule declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AIProvidersModule();
```

## AIProvidersModule.list

Published `lib/src/ai/ai_module.dart:416`; [AIProvidersModule.list declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list();
```

## AIProvidersModule.get

Published `lib/src/ai/ai_module.dart:421`; [AIProvidersModule.get declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(provider);
```

## AIProvidersModule.supports

Published `lib/src/ai/ai_module.dart:433`; [AIProvidersModule.supports declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.supports(provider);
```

## AIProvidersModule.exists

Published `lib/src/ai/ai_module.dart:437`; [AIProvidersModule.exists declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.exists(provider);
```

## ChatMessage.ChatMessage

Published `lib/src/ai/ai_module.dart:100`; [ChatMessage.ChatMessage declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatMessage(role: role, content: content);
```

## ChatMessage.ChatMessage.system

Published `lib/src/ai/ai_module.dart:103`; [ChatMessage.ChatMessage.system declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatMessage.system(content);
```

## ChatMessage.ChatMessage.user

Published `lib/src/ai/ai_module.dart:106`; [ChatMessage.ChatMessage.user declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatMessage.user(content);
```

## ChatMessage.ChatMessage.assistant

Published `lib/src/ai/ai_module.dart:109`; [ChatMessage.ChatMessage.assistant declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatMessage.assistant(content);
```

## ChatMessage.ChatMessage.fromJson

Published `lib/src/ai/ai_module.dart:112`; [ChatMessage.ChatMessage.fromJson declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatMessage.fromJson(json);
```

## ChatMessage.toJson

Published `lib/src/ai/ai_module.dart:124`; [ChatMessage.toJson declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## ChatMessage.toString

Published `lib/src/ai/ai_module.dart:130`; [ChatMessage.toString declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## ChatResponse.ChatResponse

Published `lib/src/ai/ai_module.dart:193`; [ChatResponse.ChatResponse declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatResponse(provider: provider, model: model, message: message, tokensIn: tokensIn, tokensOut: tokensOut, totalTokens: totalTokens, latencyMs: latencyMs, choices: choices, usage: usage);
```

## ChatResponse.ChatResponse.fromJson

Published `lib/src/ai/ai_module.dart:206`; [ChatResponse.ChatResponse.fromJson declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChatResponse.fromJson(json);
```

## ChatResponse.text

Published `lib/src/ai/ai_module.dart:258`; [ChatResponse.text declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.text;
```

## ChatResponse.toString

Published `lib/src/ai/ai_module.dart:261`; [ChatResponse.toString declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## Choice.Choice

Published `lib/src/ai/ai_module.dart:173`; [Choice.Choice declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
Choice(index: index, message: message, finishReason: finishReason);
```

## ConversationSession.ConversationSession

Published `lib/src/ai/ai_module.dart:479`; [ConversationSession.ConversationSession declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ConversationSession(_send, systemPrompt: systemPrompt, provider: provider, model: model);
```

## ConversationSession.send

Published `lib/src/ai/ai_module.dart:508`; [ConversationSession.send declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.send(content, provider: provider, model: model, temperature: temperature, maxTokens: maxTokens);
```

## ConversationSession.history

Published `lib/src/ai/ai_module.dart:530`; [ConversationSession.history declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.history();
```

## ConversationSession.clear

Published `lib/src/ai/ai_module.dart:533`; [ConversationSession.clear declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clear();
```

## ConversationSession.reset

Published `lib/src/ai/ai_module.dart:537`; [ConversationSession.reset declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.reset();
```

## MessageRole.MessageRole

Published `lib/src/ai/ai_module.dart:39`; [MessageRole.MessageRole declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
MessageRole(wireValue);
```

## MessageRole.fromWire

Published `lib/src/ai/ai_module.dart:45`; [MessageRole.fromWire declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## TokenUsage.TokenUsage

Published `lib/src/ai/ai_module.dart:141`; [TokenUsage.TokenUsage declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
TokenUsage(promptTokens: promptTokens, completionTokens: completionTokens, totalTokens: totalTokens);
```

## TokenUsage.toString

Published `lib/src/ai/ai_module.dart:157`; [TokenUsage.toString declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## withAIErrors

Published `lib/src/ai/ai_module.dart:327`; [withAIErrors declaration](../api/ai/ai_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
withAIErrors(operation);
```
