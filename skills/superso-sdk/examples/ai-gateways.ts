import {
  AITimeoutError,
  AIProviderError,
  GatewayError,
  LimitExceededError,
  NetworkError,
  Superso,
  type ChatMessage,
  type ChatRequest,
  type CompleteOptions,
  type ConversationOptions,
  type SupersoConfigOptions,
} from "supersosdk";

// Recipes start HTTP work only when invoked with the target project's configuration.
export function aiRecipes(config: SupersoConfigOptions) {
  const { ai } = new Superso(config);
  return {
    chat: (request: ChatRequest) => ai.chat(request),
    create: (messages: ChatMessage[], overrides?: Omit<ChatRequest, "messages">) =>
      ai.chat.create({ ...overrides, messages }),
    complete: (messages: ChatMessage[] | string, options?: CompleteOptions) =>
      ai.chat.complete(messages, options),
    session: (options?: ConversationOptions) => ai.chat.session(options),
    providerReference: (provider: string) => ({
      all: ai.providers.list(),
      supported: ai.providers.supports(provider),
      exists: ai.providers.exists(provider),
      provider: ai.providers.get(provider),
      models: ai.models.list(),
      notes: ai.models.byProvider(provider),
    }),
  };
}

export async function completeWithUsage(config: SupersoConfigOptions, prompt: string) {
  const result = await aiRecipes(config).complete(prompt, { maxTokens: 128 });
  return {
    text: result.message.content,
    provider: result.provider,
    model: result.model,
    latencyMs: result.latency_ms,
    usage: result.usage,
  };
}

export async function twoTurnChat(config: SupersoConfigOptions, first: string, second: string) {
  const session = aiRecipes(config).session({ systemPrompt: "Reply in plain English." });
  const firstReply = await session.send(first);
  const secondReply = await session.send(second, { maxTokens: 128 });
  const history = session.history().map((message) => ({ ...message }));
  session.clear();
  session.reset();
  return { firstReply, secondReply, history };
}

export function classifyAIError(error: unknown) {
  if (error instanceof LimitExceededError) return "limit";
  if (error instanceof AIProviderError) return "provider";
  if (error instanceof AITimeoutError) return "provider_timeout";
  if (error instanceof GatewayError) return "gateway";
  if (error instanceof NetworkError) return "network";
  return "other";
}
