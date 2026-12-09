// Run in an isolated environment with supersosdk@0.7.0 installed.
// Socket and fetch are replaced before any SDK calls.
import assert from "node:assert/strict";
import { test } from "node:test";
import {
  ProtocolError,
  RealtimeConnectionState,
  SubscriptionError,
  Superso,
  TimeoutError,
} from "supersosdk";

const config = {
  baseUrl: "https://project.example/v1/",
  apiKey: "mock key",
  accessToken: "mock/token",
};

test("realtime WebSocket handshake, frames, dispatch and cleanup", async (t) => {
  const sockets = [];
  class MockSocket {
    readyState = 0;
    frames = [];
    constructor(url) {
      this.url = url;
      sockets.push(this);
    }
    receive(frame) {
      this.onmessage({ data: JSON.stringify({ timestamp: 1, ...frame }) });
    }
    send(raw) {
      this.frames.push(JSON.parse(raw));
    }
    close(code, reason) {
      this.readyState = 3;
      this.closeArgs = [code, reason];
      queueMicrotask(() => this.onclose({ code, reason }));
    }
  }

  const originalSocket = Object.getOwnPropertyDescriptor(globalThis, "WebSocket");
  Object.defineProperty(globalThis, "WebSocket", { configurable: true, value: MockSocket });
  t.after(() => {
    if (originalSocket) Object.defineProperty(globalThis, "WebSocket", originalSocket);
    else delete globalThis.WebSocket;
  });
  const { realtime } = new Superso(config);
  t.after(() => {
    if (realtime.isConnected()) realtime.disconnect();
  });
  assert.equal(realtime.connectionState(), RealtimeConnectionState.Idle);
  const connected = realtime.connect();
  assert.equal(realtime.connect(), connected);
  assert.equal(sockets.length, 1);
  const [socket] = sockets;
  assert.equal(socket.url, "wss://project.example/v1/realtime?api_key=mock+key&token=mock%2Ftoken");
  socket.readyState = 1;
  assert.equal(realtime.connectionState(), RealtimeConnectionState.Connecting);
  socket.receive({ type: "connected", data: { authenticated: true } });
  await connected;
  assert.equal(realtime.connectionState(), RealtimeConnectionState.Open);

  const database = realtime.database.collection("notes");
  let created;
  database.document.created((data) => { created = data; });
  const subscribed = database.subscribe();
  const { id, ...subscribeFrame } = socket.frames.at(-1);
  assert.equal(typeof id, "string");
  assert.deepEqual(subscribeFrame, { type: "subscribe", channel: "database:notes" });
  assert.equal(realtime.isSubscribed(database.channel), false);
  socket.receive({ type: "subscribed", channel: database.channel, id });
  await subscribed;
  assert.deepEqual(realtime.subscriptions(), [database.channel]);

  const data = { doc_id: "note-1", collection: "notes", data: { title: "Hello" }, version: 1 };
  socket.receive({ type: "event", event: "database.document.created", channel: "database:other", data });
  assert.equal(created, undefined);
  socket.receive({ type: "event", event: "database.document.created", channel: database.channel, data });
  assert.deepEqual(created, data);

  let broadcasts = 0;
  let namedBroadcasts = 0;
  const onEvent = (frame) => {
    if (frame.event === "message.sent") broadcasts += 1;
  };
  realtime.on("event", onEvent);
  realtime.on("broadcast", () => { namedBroadcasts += 1; });
  const message = { channel: "broadcast/chat", event: "message.sent", data: { text: "Hello" } };
  const published = realtime.broadcast(message.channel, message.event, message.data);
  const { id: publishId, ...publishFrame } = socket.frames.at(-1);
  assert.deepEqual(publishFrame, { type: "publish", ...message });
  socket.receive({ type: "published", id: publishId, channel: message.channel, event: message.event });
  await published;
  socket.receive({ type: "event", ...message });
  realtime.off("event", onEvent);
  socket.receive({ type: "event", ...message });
  assert.equal(broadcasts, 1);
  assert.equal(namedBroadcasts, 0);

  const presence = realtime.away("presence/lobby", { tab: "hidden" });
  const { id: presenceId, ...presenceFrame } = socket.frames.at(-1);
  assert.deepEqual(presenceFrame, {
    type: "presence",
    channel: "presence/lobby",
    status: "away",
    data: { tab: "hidden" },
  });
  socket.receive({ type: "presence_set", id: presenceId, channel: "presence/lobby" });
  await presence;

  const ping = realtime.ping();
  const { id: pingId, ...pingFrame } = socket.frames.at(-1);
  assert.deepEqual(pingFrame, { type: "ping" });
  socket.receive({ type: "pong", id: pingId });
  await ping;
  await assert.rejects(realtime.ping(5), TimeoutError);

  const errors = [];
  realtime.on("error", (error) => errors.push(error));
  const denied = realtime.subscribe("database:restricted");
  const deniedCheck = assert.rejects(denied, SubscriptionError);
  socket.receive({
    type: "error",
    id: socket.frames.at(-1).id,
    code: "CHANNEL_LIMIT_EXCEEDED",
    message: "fixture limit",
  });
  await deniedCheck;
  assert.ok(errors.at(-1) instanceof SubscriptionError);
  socket.onmessage({ data: "not JSON" });
  assert.ok(errors.at(-1) instanceof ProtocolError);

  const unsubscribed = database.unsubscribe();
  const { id: unsubscribeId, ...unsubscribeFrame } = socket.frames.at(-1);
  assert.deepEqual(unsubscribeFrame, { type: "unsubscribe", channel: database.channel });
  socket.receive({ type: "unsubscribed", channel: database.channel, id: unsubscribeId });
  await unsubscribed;
  assert.deepEqual(realtime.subscriptions(), []);

  const disconnected = new Promise((resolve) => realtime.once("disconnected", resolve));
  realtime.disconnect();
  await disconnected;
  assert.deepEqual(socket.closeArgs, [1000, "client disconnect"]);
  assert.equal(realtime.connectionState(), RealtimeConnectionState.Closed);
  assert.equal(sockets.length, 1);
});

test("realtime REST uses separate paths, shared headers and encoded channel", async (t) => {
  const requests = [];
  t.mock.method(globalThis, "fetch", async (url, options) => {
    requests.push({ url, options });
    const data = options.body
      ? { channel: "broadcast/chat", event: "message.sent" }
      : { channel: "presence/lobby", presence: [], total: 0 };
    return Response.json({ success: true, data });
  });
  const { realtime } = new Superso(config);
  const request = { channel: "broadcast/chat", event: "message.sent", data: { text: "Hello" } };
  assert.equal((await realtime.rest.publish(request)).data.event, "message.sent");
  assert.equal((await realtime.rest.broadcast(request)).data.channel, request.channel);
  assert.deepEqual((await realtime.rest.presence("presence/lobby")).data.presence, []);
  assert.equal((await realtime.getPresence("presence/lobby")).data.total, 0);
  assert.deepEqual(requests.map(({ url, options }) => [options.method, url]), [
    ["POST", "https://project.example/v1/realtime/publish"],
    ["POST", "https://project.example/v1/realtime/broadcast"],
    ["GET", "https://project.example/v1/realtime/presence/presence%2Flobby"],
    ["GET", "https://project.example/v1/realtime/presence/presence%2Flobby"],
  ]);
  for (const { options } of requests) {
    assert.equal(options.headers["x-api-key"], config.apiKey);
    assert.equal(options.headers.Authorization, "Bearer mock/token");
    assert.equal(options.headers["Content-Type"], "application/json");
    if (options.method === "POST") {
      assert.deepEqual(JSON.parse(options.body), request);
    } else {
      assert.equal(options.body, undefined);
    }
  }
});
