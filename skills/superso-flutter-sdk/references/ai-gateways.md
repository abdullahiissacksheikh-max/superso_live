# AI gateway

Use `superso.ai` from the root import of `superso_flutter_sdk@0.5.1`. The SDK exposes one chat endpoint, a local conversation helper, and static provider and model notes. See [Dart workflows](../examples/lib/ai_gateways.dart), [mock tests](../examples/test/ai_gateways_test.dart), and the [HTTP inventory](../inventories/http-routes.json). Evidence paths refer to the verified pub.dev archive.

## Chat API and wire behavior

| Public signature | Behavior |
| --- | --- |
| `Future<ApiResponse<ChatResponse>> chat({required List<ChatMessage> messages, String? provider, String? model, double? temperature, int? maxTokens, bool? stream, String? userId})` | Send ordered messages and return the decoded API envelope. Use this method for response status, token usage and model identity. |
| `Future<String> complete(String prompt, {String? provider, String? model, double? temperature, int? maxTokens, String? userId})` | Wrap a string as one user message and return `response.data.text`. |
| `ConversationSession session({String? systemPrompt, String? provider, String? model})` | Start a local multi-turn session. Its `send` method delegates to `chat`. |

`ChatMessage` has required `MessageRole role` and `String content`. Constructors include `ChatMessage.system(text)`, `ChatMessage.user(text)`, and `ChatMessage.assistant(text)`. Their wire roles are `system`, `user`, and `assistant`. The local guard throws `ValidationError` synchronously for an empty message list. It does not check empty content, catalogue membership, or generation parameter ranges. The role decoder falls back to `MessageRole.user` for a missing or unknown response role.

The sole direct dispatch is **POST `/ai/chat`**, appended to the configured base URL. A base with `/v1` yields `/v1/ai/chat`. It has no query parameters. The body is `{messages: [{role, content}], provider?, model?, temperature?, max_tokens?, stream?, user_id?}`. Optional nulls are omitted. Use the provider enum's `wireValue` when selecting a documented provider, and use an actual project model ID when overriding selection. Omitting provider/model passes default selection through to the gateway. `userId` becomes `user_id`; authentication is configured independently.

The shared HTTP client supplies JSON content type, the configured nonempty project `x-api-key`, optional Bearer token, default headers, and configured request/response interceptors. POST is outside the default retryable methods. The shared timeout defaults to 30 seconds and bounds the wait for response headers. Body buffering happens separately. There is no AI-specific request timeout, cancel token, or retry parameter.

Evidence: `lib/src/ai/ai_module.dart:28–127,550–655`, `lib/src/client/superso_http_client.dart:178–224,239–320,337–361`, `lib/src/config/superso_config.dart:111–124,174–195`.

## Read the result

`ApiResponse<ChatResponse>` exposes `success`, `message`, `data`, and optional `meta`. The decoder reads flat keys inside `data`:

| Wire field | Dart property |
| --- | --- |
| `provider`, `model` | `String provider`, `String model`, default empty strings when omitted |
| `message: {role, content}` | `ChatMessage message`, with `text` shorthand for `message.content` |
| `tokens_in`, `tokens_out`, `total_tokens`, `latency_ms` | `int tokensIn`, `tokensOut`, `totalTokens`, `latencyMs` |

The decoder synthesizes a single `Choice` at index 0 with null `finishReason`, and `TokenUsage(promptTokens, completionTokens, totalTokens)` from the same flat token counts. The token values are for this response. Missing numeric fields decode to zero, and absent message data decodes to empty user text. The decoder does not use an incoming OpenAI-style `choices` or `usage` shape. Prefer checking `response.success` when the caller needs to distinguish a completed chat from an unsuccessful response envelope. The `complete` and session text helpers do not inspect that flag.

`stream: true` is a forwarded wire field on `chat`. The transport buffers the entire body before parsing JSON. The API has no chunk iterator, SSE parser, streaming callbacks or alternate streaming return type. A successful-status SSE body that is invalid JSON becomes an envelope with `success: false` and a default empty chat payload. Omit the flag for ordinary completions. Chat messages are plain text and the Dart API exposes no tool calls or structured-output schema parameters. There is no usage summary, analytics, logs, limits or settings method on the AI module.

Evidence: `lib/src/ai/ai_module.dart:98–130,139–263,565–625`, `lib/src/types/common.dart:20–55`, `lib/src/client/superso_http_client.dart:259–320,424–430`.

## Conversation sessions

`ai.session(systemPrompt: ..., provider: ..., model: ...)` returns a `ConversationSession`. It seeds a system message whenever the prompt is non-null, including an empty prompt. The public constructor also accepts a callback returning `Future<ChatResponse>` with required named messages and optional provider, model, temperature and maxTokens.

- `Future<String> send(String content, {String? provider, String? model, double? temperature, int? maxTokens})` appends a user message, sends the full history, appends the response message and returns its text. Per-call provider/model values override session defaults when non-null.
- `List<ChatMessage> history()` returns an unmodifiable snapshot. `clear()` removes all messages, including the system message. `reset()` restores only the initial system message if supplied. These methods perform no network I/O. Await an active send before clearing or resetting if the app must prevent its eventual reply from entering the reset history.
- Await each turn before starting the next. The user message is stored before the HTTP call, so a thrown failure leaves it in local history and another send appends another user message. For selective rollback, pruning, attribution through `userId`, or retaining per-turn usage, own the message list and call `chat` directly. There is no server conversation ID.
- `ChatMessage.toString()` includes message content. Avoid forwarding it to logs where prompts or responses should stay private.

Evidence: `lib/src/ai/ai_module.dart:129–130,472–537,627–654`.

## Provider and model reference

The package statically enumerates `openai`, `anthropic`, `gemini`, `xai`, `deepseek`, `openrouter`, `ollama`, and `custom`. The enum exposes `wireValue` and `AIProviderName.fromWire(String?)`, which returns null for unrecognized values.

- `ai.providers.list(): List<AIProvider>` returns an unmodifiable list of rows with `name`, enum `value`, and model `notes`. `get(String provider): AIProvider` is exact and case-sensitive and throws `AIProviderError` on an unknown value. `supports(String provider): bool` and `exists(String provider): bool` check membership.
- `ai.models.list(): Map<AIProviderName, String>` returns a map of provider enum to free-form model notes. `byProvider(String provider): String` returns the same notes for a single value or throws `AIProviderError` via the provider lookup.
- These calls perform no HTTP I/O and supply no per-project availability, configured defaults, or authoritative model IDs. Their values are packaged reference data.

Evidence: `lib/src/ai/ai_module.dart:57–94,265–286,363–457`.

## Errors

| Condition | Error |
| --- | --- |
| Empty local message list | Shared `ValidationError`, synchronous. |
| HTTP 401 / 403 / 429 | Shared `AuthenticationError` / `PermissionError` / `RateLimitError`. |
| Transport failure or timeout | Shared `NetworkError`. |
| HTTP 400 or 422 | `AIError`, shared code `VALIDATION_ERROR` and original status/details. |
| HTTP 404 | `AIError` with code `NOT_FOUND_ERROR`. |
| HTTP 502 / 503 or other server errors | `AIError` with code `SERVER_ERROR` and original status/details. |
| Unknown static provider lookup | `AIProviderError` with code `AI_PROVIDER_ERROR`. |

The exported `withAIErrors` helper also preserves `CancelledError`, wraps other `SupersoError` instances as `AIError` while retaining their metadata, and wraps non-SDK exceptions as `AIError` with their text. `AIModelError` is exported but the shipped chat and lookup paths do not construct it. Catch `SupersoError` around the call to handle both local validation and asynchronous failures. Check the response's success field for unsuccessful 2xx envelopes.

Evidence: `lib/src/ai/ai_module.dart:288–350,413–425,453–456,573–604`, `lib/src/errors/superso_error.dart:184–195`.
