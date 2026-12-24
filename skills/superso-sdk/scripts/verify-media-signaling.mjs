import assert from "node:assert/strict";
import {
  MEDIA_EVENT_NAMES,
  MediaConnection,
  Superso,
  WebSocketModule,
  mediaReconnectDecision,
} from "supersosdk";

const sockets = [];
class MockSocket {
  readyState = 0;
  sent = [];
  onopen = null;
  onmessage = null;
  onclose = null;
  onerror = null;
  constructor(url) {
    this.url = new URL(url);
    sockets.push(this);
  }
  open() {
    this.readyState = 1;
    this.onopen?.({});
  }
  close(code = 1000, reason = "") {
    this.readyState = 3;
    this.onclose?.({ code, reason });
  }
  send(text) {
    assert.equal(this.readyState, 1);
    this.sent.push(JSON.parse(text));
  }
  receive(value) {
    this.onmessage?.({ data: typeof value === "string" ? value : JSON.stringify(value) });
  }
}

const previous = globalThis.WebSocket;
globalThis.WebSocket = MockSocket;
const sdk = new Superso({
  baseUrl: "https://media.example.invalid/v1",
  apiKey: "fixture-project",
  accessToken: "fixture-user",
});
const media = sdk.media;
const sessionId = "session A";
const participantId = "participant A";
const token = "fixture-participant";
const connection = new WebSocketModule(media.client, media.participantTokens, {
  baseReconnectDelayMs: 1,
  maxReconnectAttempts: 2,
});
const subscriber = new MediaConnection(media.client, media.participantTokens, {
  baseReconnectDelayMs: 1,
  maxReconnectAttempts: 1,
});
const signalEvents = [];
const observe = (name) => (value) => signalEvents.push([name, value]);
const callbacks = [
  connection.onOpen(observe("open")),
  connection.onReady(observe("ready")),
  connection.onAnswer(observe("answer")),
  connection.onOffer(observe("offer")),
  connection.onIceCandidate(observe("ice_candidate")),
  connection.onError(observe("error")),
  connection.onDisconnect(observe("disconnect")),
  connection.onClose(observe("close")),
  connection.onReconnecting(observe("reconnecting")),
  connection.onReconnected(observe("reconnected")),
  connection.onTerminated(observe("terminated")),
];
try {
  media.participantTokens.set({ sessionId, participantId, token });
  assert.throws(() => connection.sendOffer("before open"), /not open/);
  const opened = connection.connect(sessionId, {
    role: "publisher",
    displayName: "Guest A",
    platform: "browser",
  });
  assert.equal(connection.info().state, "connecting");
  const initial = sockets.at(-1);
  assert.equal(initial.url.origin, "wss://media.example.invalid");
  assert.equal(initial.url.pathname, "/v1/media/signal");
  assert.deepEqual(Object.fromEntries(initial.url.searchParams), {
    session_id: sessionId,
    role: "publisher",
    participant_token: token,
    token: "fixture-user",
    display_name: "Guest A",
    platform: "browser",
    api_key: "fixture-project",
  });
  initial.open();
  await opened;
  assert.equal(connection.isConnected(), true);
  assert.deepEqual(signalEvents, [["open", undefined]]);
  initial.receive({
    type: "ready",
    role: "publisher",
    session_id: sessionId,
    participant_id: participantId,
    participant_token: "rotated-fixture-participant",
    ice_servers: [{ urls: ["stun:example.invalid"] }],
  });
  assert.equal(media.participantTokens.validToken(sessionId), "rotated-fixture-participant");
  assert.equal(signalEvents.at(-1)[1].participantId, participantId);
  assert.deepEqual(signalEvents.at(-1)[1].iceServers, [{ urls: ["stun:example.invalid"] }]);

  connection.sendTrackInfo("track-screen", "screen");
  connection.sendOffer("fixture SDP");
  connection.sendAnswer("fixture answer");
  connection.sendIceCandidate({ candidate: "fixture ICE", sdpMid: "0" });
  assert.deepEqual(initial.sent, [
    { type: "track_info", track_id: "track-screen", source: "screen" },
    { type: "offer", data: { type: "offer", sdp: "fixture SDP" } },
    { type: "answer", data: { type: "answer", sdp: "fixture answer" } },
    { type: "ice_candidate", data: { candidate: "fixture ICE", sdpMid: "0" } },
  ]);
  initial.receive({ type: "offer", sdp: "remote offer" });
  assert.deepEqual(signalEvents.at(-1), ["offer", { type: "offer", sdp: "remote offer" }]);
  initial.receive({ type: "answer", data: { sdp: "remote answer" } });
  assert.deepEqual(signalEvents.at(-1), ["answer", { type: "answer", sdp: "remote answer" }]);
  initial.receive({ type: "ice_candidate", data: { candidate: "remote ICE" } });
  assert.deepEqual(signalEvents.at(-1), ["ice_candidate", {
    candidate: "remote ICE", sdpMid: null, sdpMLineIndex: null,
  }]);
  initial.receive({ type: "error", code: "UNKNOWN_TYPE", error: "fixture error" });
  assert.equal(signalEvents.at(-1)[1].code, "UNKNOWN_TYPE");
  initial.receive("{broken");
  assert.equal(signalEvents.at(-1)[0], "error");
  const beforePong = signalEvents.length;
  initial.receive({ type: "pong" });
  assert.equal(signalEvents.length, beforePong);

  const nextAttempt = new Promise((resolve) => {
    const off = connection.onReconnecting((info) => { off(); resolve(info); });
  });
  initial.receive({ type: "disconnect", code: "MEDIA_BREAKOUT_MOVED", reason: "breakout A" });
  initial.close(4000, "MEDIA_BREAKOUT_MOVED");
  assert.equal(connection.info().state, "reconnecting");
  assert.equal(media.participantTokens.get(sessionId).breakoutRoomId, "breakout A");
  assert.deepEqual(await nextAttempt, { attempt: 1, delayMs: 0, breakoutRoomId: "breakout A" });
  const reconnected = sockets.at(-1);
  assert.notEqual(reconnected, initial);
  assert.equal(reconnected.url.searchParams.get("breakout_room_id"), "breakout A");
  assert.equal(reconnected.url.searchParams.get("participant_token"), "rotated-fixture-participant");
  reconnected.open();
  assert.equal(signalEvents.at(-1)[0], "reconnected");
  reconnected.receive({ type: "disconnect", code: "MEDIA_SUPERSEDED", reason: "fixture" });
  reconnected.close(4000, "MEDIA_SUPERSEDED");
  assert.equal(connection.info().state, "closed");
  assert.deepEqual(signalEvents.at(-1), ["terminated", { code: "MEDIA_SUPERSEDED", reason: "fixture" }]);
  assert.equal(mediaReconnectDecision("MEDIA_PUBLISH_REVOKED", "publisher").reconnect, false);
  assert.equal(mediaReconnectDecision("MEDIA_PUBLISH_REVOKED", "subscriber").reconnect, true);

  const roomPayloads = new Map();
  const roomChannel = "media." + sessionId;
  const offRaw = media.subscribe(sessionId, (message) => roomPayloads.set(message.event, message.data));
  const roomSocket = sockets.at(-1);
  assert.equal(roomSocket.url.pathname, "/v1/realtime");
  assert.equal(roomSocket.url.searchParams.get("api_key"), "fixture-project");
  assert.equal(roomSocket.url.searchParams.get("token"), "fixture-user");
  const typed = new Set();
  for (const name of MEDIA_EVENT_NAMES) {
    media.events.on(sessionId, name, (payload) => {
      assert.equal(payload.fixtureEvent, name);
      typed.add(name);
    });
  }
  roomSocket.open();
  await Promise.resolve();
  assert.deepEqual(roomSocket.sent, [{ type: "subscribe", channel: roomChannel }]);
  for (const event of MEDIA_EVENT_NAMES) {
    roomSocket.receive({ type: "event", channel: roomChannel, event, data: { fixtureEvent: event } });
  }
  assert.equal(roomPayloads.size, MEDIA_EVENT_NAMES.length);
  assert.equal(typed.size, MEDIA_EVENT_NAMES.length);
  offRaw();
  roomSocket.receive({ type: "event", channel: roomChannel, event: "future.event", data: null });
  assert.equal(roomPayloads.size, MEDIA_EVENT_NAMES.length);

  // An initial success followed by a refused retry exhausts a one-attempt budget.
  sdk.clearAccessToken();
  const authMissing = [];
  subscriber.on("auth_missing", (payload) => authMissing.push(payload));
  const firstSubscriberOpen = subscriber.connect("no-proof", "subscriber");
  sockets.at(-1).open();
  await firstSubscriberOpen;
  assert.equal(authMissing[0].reason, "no_participant_proof");
  const retrying = new Promise((resolve) => subscriber.on("reconnecting", resolve));
  const exhausted = new Promise((resolve) => subscriber.on("reconnect_failed", resolve));
  sockets.at(-1).close(1006);
  await retrying;
  sockets.at(-1).onerror({});
  assert.deepEqual(await exhausted, { attempts: 1 });
  assert.equal(subscriber.connectionState(), "closed");

  console.log(`PASS media signaling frames, credentials, token capture, reconnect policy and all ${MEDIA_EVENT_NAMES.length} typed room events (mock WebSocket)`);
} finally {
  callbacks.forEach((off) => off());
  connection.disconnect();
  subscriber.disconnect();
  media.disconnectRealtime();
  globalThis.WebSocket = previous;
}
