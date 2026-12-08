# AI gateway — supersosdk@0.6.0

Use `new Superso(options).ai`. It exposes a callable chat interface, an in-memory conversation helper and synchronous provider/model reference data. All chat operations share one HTTP endpoint. See the [typed recipes](../examples/ai-gateways.ts) and [mock verification](../scripts/mock-ai.mjs).

## Chat operations

| Signature | Behavior |
| --- | --- |
| `ai.chat(request: ChatRequest): Promise<ChatResponse>` | Send an ordered message list. |
| `ai.chat.create(request: ChatRequest): Promise<ChatResponse>` | Same function path and output as calling `ai.chat`. |
| `ai.chat.complete(messages: ChatMessage[] \| string, options?: CompleteOptions): Promise<ChatResponse>` | Accept the same ordered list or convert a string into one `user` message. Options are optional `provider`, `model`, `temperature`, `maxTokens` and `userId`. |
| `ai.chat.session(options?: ConversationOptions): IConversationSession` | Construct local conversation state. Network activity starts with its `send` method. |

`ChatRequest` requires `messages: ChatMessage[]` and accepts optional `provider?: string`, `model?: string`, `temperature?: number`, `maxTokens?: number`, `stream?: boolean`, and `userId?: string`. Each `ChatMessage` has `role: MessageRole` and `content: string`; the roles are `system`, `user`, and `assistant`. The validator rejects empty/non-array messages, unknown roles and empty/non-string content as `ValidationError` before HTTP. Chat entry points reject asynchronously. The standalone `validateChatMessages(messages)` helper throws synchronously. The SDK does not trim content or validate provider/model strings or generation parameters against the static catalogue.

Provider and model are optional. To use gateway selection defaults, omit them from the request. The package declaration describes omission of provider as selecting the project's first enabled provider and omission of model as using the selected provider's configured default. The SDK itself performs neither selection. `userId` is caller-supplied attribution metadata, while access authentication is configured separately.

Evidence: `dist/src/ai/chat.js:17–49`, `interfaces.d.ts:3–14`, `requests.d.ts:10–41`, `enums.d.ts:7–15`, `validators.js:1–22` in the npm artifact.

## HTTP, response and streaming

- **POST `/ai/chat`** relative to the configured base URL. A base ending in `/v1` yields `/v1/ai/chat`. There are no path parameters or query parameters. Shared HTTP headers are JSON content type, configured default headers, configured `x-api-key`, and a Bearer access token when present. The SDK uses its project API key. It has no per-provider credentials option.
- The JSON wire body is `{messages, provider?, model?, temperature?, max_tokens?, stream?, user_id?}`. The SDK converts `maxTokens` to `max_tokens` and `userId` to `user_id`. Undefined properties are omitted by JSON serialization. Other request properties are selected explicitly by the chat client.
- The shared client parses the response text and returns its envelope. AI chat reads `data` as `ChatResponseBody`, with `provider: string`, `model: string`, `message: ChatMessage`, `tokens_in: number`, `tokens_out: number`, `total_tokens: number`, and `latency_ms: number`. The public `ChatResponse` (alias `Completion`) copies these fields and adds a one-element `choices` array containing `{index: 0, message, finish_reason: undefined}` and `usage: {prompt_tokens: tokens_in, completion_tokens: tokens_out, total_tokens}`. The usage counts are for this response. Read `response.message.content` for text. Chat reads the envelope's data directly and does not schema-validate it.
- `stream: true` on `chat` or `chat.create` is sent as a wire flag. The SDK still calls the same buffered JSON path and returns the same promise of a final `ChatResponse`. It supplies no chunk iterator, event stream parsing, stream callbacks or streaming return type. A non-JSON SSE response does not normalize as a chat response. Omit `stream` for normal chat. `complete` and session options do not accept the flag.
- The public request offers text messages and no tool call or structured-output schema option. There are no AI usage, analytics, logs, limits or settings methods. The corresponding shipped files export no symbols. The per-response `usage` view and limit errors are the available SDK signals.
- The shared HTTP `timeoutMs` defaults to 30 seconds and limits the wait for `fetch` to return a response. The timer is cleared before reading the body. There is no AI-specific timeout setting, request signal option or automatic retry.

Evidence: `dist/src/ai/chat.js:17–46`, `client.js:8–41`, `requests.d.ts:10–41`, `responses.d.ts:12–20`, `types.d.ts:13–65`, `usage.d.ts`, `analytics.d.ts`, `logs.d.ts`, `limits.d.ts`, `settings.d.ts`, and `dist/src/client/HttpClient.js:94–146`.

## Conversation state

`ai.chat.session({systemPrompt?, provider?, model?})` constructs an `IConversationSession`. A truthy system prompt seeds a first system message. The implementation class is file-local, while the session interface is a root type export.

| Signature on the session | Behavior |
| --- | --- |
| `send(content: string, options?: ConversationSendOptions): Promise<string>` | Append a user turn, send the full current history through the chat endpoint, append the returned message and return its content. Optional per-call `provider`, `model`, `temperature`, `maxTokens` are supported. Provider and model overrides use nullish fallback to the session defaults. |
| `history(): ChatMessage[]` | Return a shallow array copy. Its message objects are shared with the session. Copy objects too if callers may mutate them. |
| `clear(): void` | Empty all messages, including the system prompt. |
| `reset(): void` | Restore the initial seeded system message, or an empty list if no prompt was supplied. |

The session stores state only in memory and exposes no server conversation ID. Await turns sequentially so each request sees the previous assistant reply. The user turn is appended before validation or HTTP, so a failed send leaves the attempted message in the history. Blind retry appends a second user message. For selective rollback, bounded history, concurrent turns or per-turn usage, keep an application-owned list and call `ai.chat` directly. The session returns only reply text.

Evidence: `dist/src/ai/chat.js:47,59–95`, `interfaces.d.ts:10–16`, `types.d.ts:92–106`.

## Static providers and model notes

The reference catalogue contains eight provider values. Its entries are fixed by the package version and give no indication of availability or configuration in a specific project.

| Value | Name and model notes summarized from the package |
| --- | --- |
| `openai` | OpenAI. GPT-4o, GPT-4, GPT-3.5, o1, o3. |
| `anthropic` | Anthropic Claude. Sonnet, Opus and Haiku. |
| `gemini` | Google Gemini. Gemini 2.0 Flash, 1.5 Pro and 1.5 Flash. |
| `xai` | xAI Grok. Grok-2 and Grok-beta. |
| `deepseek` | DeepSeek. deepseek-chat and deepseek-reasoner. |
| `openrouter` | OpenRouter. A broad model catalogue through one endpoint. |
| `ollama` | Ollama (Local). Self-hosted. |
| `custom` | Custom Endpoint. OpenAI-compatible endpoints. |

- `ai.providers.list(): AIProvider[]` returns a shallow copy of the array. Each row has `{name: string, value: AIProviderName, notes: string}`. Rows are shared across calls and SDK instances. Treat them as read-only.
- `ai.providers.get(provider: string): AIProvider` finds an exact case-sensitive value or throws `AIProviderError`. `supports(provider: string): boolean` and its alias `exists(provider: string): boolean` check table membership. These calls perform no I/O.
- `ai.models.list(): AIModelNotes[]` maps the provider rows into `{provider: AIProviderName, notes: string}` objects. `ai.models.byProvider(provider: string): AIModelNotes` returns one such object or throws `ModelError`. Notes are prose. Supply a model ID from the target project's configuration when overriding selection.

The root also exports `AIModule`, `AIProvidersModule`, `ModelsModule`, `createChatModule`, `buildChatRequestBody`, `normalizeChatResponse`, `validateChatMessages` and the supporting interfaces and types. The façade composes all three surfaces with the SDK's shared client.

Evidence: `dist/src/ai/ai.js:57–64`, `providers.js:22–54`, `models.js:22–38`, `enums.d.ts:7–15`, `interfaces.d.ts:17–30`, `index.d.ts:12–28`.

## Errors and handling

| Condition | Error surfaced |
| --- | --- |
| Invalid local message list, role or content | Shared `ValidationError`. |
| HTTP 429 | `LimitExceededError` with status 429 and code `LIMIT_EXCEEDED`. |
| HTTP 404 or 503 | `AIProviderError` preserving status, with code `AI_PROVIDER_ERROR`. Static `providers.get` also throws this class for unknown values, without HTTP status. |
| HTTP 502 with a message matching `/timed out\|timeout/i` | `AITimeoutError`, a `GatewayError` subclass, with status 502 and code `GATEWAY_ERROR`. |
| Other HTTP 502 | `GatewayError` with status 502 and code `GATEWAY_ERROR`. |
| Other HTTP errors, transport abort/failure or normalization exception | Pass through. Examples include shared `AuthenticationError` (401), `ValidationError` (400 or 422), `PermissionError` (403), `ServerError` (other 5xx) and `NetworkError` (fetch abort/failure). |
| Unknown provider in `models.byProvider` | Local `ModelError` with code `MODEL_ERROR`. |

`AIError` is the common base for AI-specific errors. `ChatError` is also a root export but the shipped request path never constructs it. `withAIErrors<T>(fn: () => Promise<T>): Promise<T>` is the exported wrapper that implements the table's HTTP mapping. Distinguish a local HTTP timeout (`NetworkError`) from a gateway 502 with a timeout message (`AITimeoutError`).

Evidence: `dist/src/ai/errors.js:10–103`, `chat.js:17–32`, `validators.js:10–22`, `providers.js:37–44`, `models.js:30–37`, `dist/src/client/HttpClient.js:119–144`, `dist/src/errors/SupersoError.js`. Runtime checks use mocked fetch and do not contact a gateway.
