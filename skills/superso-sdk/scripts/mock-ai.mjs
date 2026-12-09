// Run with Node 24 and supersosdk@0.7.0 installed in an isolated directory.
import assert from "node:assert/strict";
import { test } from "node:test";
import {
  AIProviderError,
  AITimeoutError,
  AuthenticationError,
  GatewayError,
  LimitExceededError,
  ModelError,
  NetworkError,
  ServerError,
  Superso,
  ValidationError,
} from "supersosdk";
import { aiRecipes, classifyAIError, completeWithUsage, twoTurnChat } from "../examples/ai-gateways.ts";

const config = {
  baseUrl: "https://project.example/v1/",
  apiKey: "mock ai key",
  accessToken: "mock ai token",
};
const wire = {
  provider: "openai",
  model: "fixture-model",
  message: { role: "assistant", content: "Fixture reply." },
  tokens_in: 11,
  tokens_out: 3,
  total_tokens: 14,
  latency_ms: 25,
};
const envelope = { success: true, message: "mock chat", data: wire };

test("chat variants share the endpoint, translate fields and normalize usage", async (t) => {
  const requests = [];
  t.mock.method(globalThis, "fetch", async (url, options) => {
    requests.push({ url, options, body: JSON.parse(options.body) });
    return Response.json(envelope);
  });
  const ai = aiRecipes(config);
  const messages = [{ role: "user", content: "Hello" }];
  const result = await ai.chat({
    messages,
    provider: "openai",
    model: "fixture-model",
    temperature: 0,
    maxTokens: 32,
    userId: "fixture-user",
    stream: true,
  });
  assert.deepEqual(result, {
    ...wire,
    choices: [{ index: 0, message: wire.message, finish_reason: undefined }],
    usage: { prompt_tokens: 11, completion_tokens: 3, total_tokens: 14 },
  });
  assert.deepEqual(requests[0].body, {
    messages,
    provider: "openai",
    model: "fixture-model",
    temperature: 0,
    max_tokens: 32,
    stream: true,
    user_id: "fixture-user",
  });
  await ai.create(messages);
  assert.deepEqual(requests[1].body, { messages });
  await ai.complete(messages, { model: "override", maxTokens: 5 });
  assert.deepEqual(requests[2].body, { messages, model: "override", max_tokens: 5 });
  assert.deepEqual(await completeWithUsage(config, "Quick reply?"), {
    text: "Fixture reply.",
    provider: "openai",
    model: "fixture-model",
    latencyMs: 25,
    usage: { prompt_tokens: 11, completion_tokens: 3, total_tokens: 14 },
  });
  assert.deepEqual(requests[3].body, {
    messages: [{ role: "user", content: "Quick reply?" }],
    max_tokens: 128,
  });
  for (const { url, options } of requests) {
    assert.equal(url, "https://project.example/v1/ai/chat");
    assert.equal(options.method, "POST");
    assert.equal(options.headers["x-api-key"], config.apiKey);
    assert.equal(options.headers.Authorization, `Bearer ${config.accessToken}`);
    assert.equal(options.headers["Content-Type"], "application/json");
  }
});

test("stream flag still follows buffered JSON parsing", async (t) => {
  t.mock.method(globalThis, "fetch", async (_url, options) => {
    assert.equal(JSON.parse(options.body).stream, true);
    return new Response('data: {"delta":"hello"}\n\n', {
      headers: { "Content-Type": "text/event-stream" },
    });
  });
  const { chat } = new Superso(config).ai;
  await assert.rejects(chat({ messages: [{ role: "user", content: "Hello" }], stream: true }), TypeError);
});

test("conversation state, request overrides and failed turns", async (t) => {
  const bodies = [];
  t.mock.method(globalThis, "fetch", async (_url, options) => {
    bodies.push(JSON.parse(options.body));
    return Response.json(envelope);
  });
  const { firstReply, secondReply, history } = await twoTurnChat(config, "First?", "Second?");
  const system = { role: "system", content: "Reply in plain English." };
  const first = { role: "user", content: "First?" };
  const second = { role: "user", content: "Second?" };
  assert.equal(firstReply, wire.message.content);
  assert.equal(secondReply, wire.message.content);
  assert.deepEqual(bodies[0], { messages: [system, first] });
  assert.deepEqual(bodies[1], { messages: [system, first, wire.message, second], max_tokens: 128 });
  assert.deepEqual(history, [system, first, wire.message, second, wire.message]);

  const { chat } = new Superso(config).ai;
  const session = chat.session({ systemPrompt: "Seed", provider: "openai", model: "default" });
  await session.send("Hello", { provider: "custom", model: "override" });
  assert.equal(bodies[2].provider, "custom");
  assert.equal(bodies[2].model, "override");
  await session.send("Next");
  assert.equal(bodies[3].provider, "openai");
  assert.equal(bodies[3].model, "default");
  const snapshot = session.history();
  snapshot.pop();
  assert.equal(session.history().length, 5);
  assert.equal(snapshot[0], session.history()[0], "message entries are shared");
  await assert.rejects(session.send(""), ValidationError);
  assert.deepEqual(session.history().at(-1), { role: "user", content: "" });
  assert.equal(bodies.length, 4);
  session.clear();
  assert.deepEqual(session.history(), []);
  session.reset();
  assert.deepEqual(session.history(), [{ role: "system", content: "Seed" }]);
});

test("static catalog and invalid messages make no HTTP requests", async (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => {
    throw new Error("Unexpected HTTP request");
  });
  const reference = aiRecipes(config).providerReference("gemini");
  assert.deepEqual(reference.all.map(({ value }) => value), [
    "openai", "anthropic", "gemini", "xai", "deepseek", "openrouter", "ollama", "custom",
  ]);
  assert.equal(reference.supported, true);
  assert.equal(reference.exists, true);
  assert.equal(reference.provider.value, "gemini");
  assert.equal(reference.models.length, 8);
  assert.deepEqual(reference.notes, { provider: "gemini", notes: reference.provider.notes });
  const { chat, models, providers } = new Superso(config).ai;
  assert.equal(providers.supports("Gemini"), false);
  assert.throws(() => providers.get("unknown"), AIProviderError);
  assert.throws(() => models.byProvider("unknown"), ModelError);
  await assert.rejects(chat({ messages: [] }), ValidationError);
  await assert.rejects(chat.create({ messages: [{ role: "tool", content: "Invalid" }] }), ValidationError);
  await assert.rejects(chat.complete(""), ValidationError);
  assert.equal(fetch.mock.callCount(), 0);
});

test("status mapping and local fetch timeout stay distinct", async (t) => {
  let status;
  let message;
  const fetch = t.mock.method(globalThis, "fetch", async () =>
    Response.json({ success: false, message }, { status })
  );
  const { chat } = new Superso(config).ai;
  for (const [http, description, ErrorClass, classification] of [
    [400, "invalid", ValidationError, "other"],
    [401, "unauthorized", AuthenticationError, "other"],
    [404, "provider missing", AIProviderError, "provider"],
    [503, "provider unavailable", AIProviderError, "provider"],
    [429, "limit reached", LimitExceededError, "limit"],
    [502, "provider timed out", AITimeoutError, "provider_timeout"],
    [502, "upstream rejected request", GatewayError, "gateway"],
    [500, "internal error", ServerError, "other"],
  ]) {
    status = http;
    message = description;
    await assert.rejects(chat.complete("Hello"), (error) => {
      assert.ok(error instanceof ErrorClass, description);
      assert.equal(error.status, status);
      assert.equal(error.message, description);
      assert.equal(classifyAIError(error), classification);
      return true;
    });
  }
  assert.equal(fetch.mock.callCount(), 8);
  fetch.mock.restore();

  t.mock.method(globalThis, "fetch", (_url, { signal }) => new Promise((_resolve, reject) => {
    signal.addEventListener("abort", () => reject(signal.reason), { once: true });
  }));
  const timed = new Superso({ ...config, timeoutMs: 5 }).ai;
  await assert.rejects(timed.chat.complete("Hello"), NetworkError);
});
