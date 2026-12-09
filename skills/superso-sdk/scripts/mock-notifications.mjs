// Run with Node 24 and supersosdk@0.7.0 installed in an isolated directory.
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import {
  AuthenticationError,
  AuthorizationErrorCodes,
  InboxError,
  PermissionError,
  PolicyDeniedError,
  UserTokenRequiredError,
  isAuthorizationPolicyError,
  NetworkError,
  RateLimitError,
  Superso,
  TemplateError,
  TriggerError,
  UnsupportedOperationError,
  ValidationError,
} from "supersosdk";
import { notificationRecipes } from "../examples/notifications.ts";

const config = {
  baseUrl: "https://project.example/v1/",
  apiKey: "mock notification key",
  accessToken: "mock notification token",
  defaultHeaders: { "x-test-fixture": "notifications" },
};
const inputs = {
  userId: "user/1",
  inboxId: "inbox/1",
  templateId: "template/1",
  templateSlug: "order-ready",
  eventId: "event/1",
  eventKey: "orders.ready",
  queueId: "queue/1",
  scheduleId: "schedule/1",
  runAt: "2030-01-02T10:00:00Z",
  deviceId: "device/1",
  deviceToken: "mock device token",
};
const inventory = JSON.parse(
  readFileSync(new URL("../inventories/http-endpoints.json", import.meta.url), "utf8"),
).filter(({ module }) => module === "notification");
const deliveryFiles = new Set(["analytics", "broadcast", "logs", "send", "trigger"]);
const idByGroup = {
  channels: "push",
  devices: inputs.deviceId,
  events: inputs.eventId,
  inbox: inputs.inboxId,
  queue: inputs.queueId,
  schedules: inputs.scheduleId,
  templates: inputs.templateId,
};

function routeKey(row) {
  const file = row.file.split("/").at(-1).replace(".js", "");
  if (deliveryFiles.has(file)) return `delivery.${file}`;
  return `${file}.${row.operation}`;
}

function expectedPath(row, group) {
  const path = row.path.replace(/:[A-Za-z]+/g, () => {
    assert.ok(idByGroup[group], row.path);
    return encodeURIComponent(idByGroup[group]);
  });
  return `/v1${path}`;
}

test("notification recipes reach every published notification HTTP call site", async (t) => {
  const fixture = { success: true, message: "mock fixture", data: { channel: "inapp" } };
  const requestLog = [];
  t.mock.method(globalThis, "fetch", async (url, init) => {
    requestLog.push({
      url: new URL(url),
      method: init.method,
      headers: init.headers,
      body: init.body ? JSON.parse(init.body) : undefined,
    });
    return Response.json(fixture);
  });

  const recipes = notificationRecipes(config, inputs);
  const seen = new Set();
  for (const [group, methods] of Object.entries(recipes)) {
    for (const [name, invoke] of Object.entries(methods)) {
      const key = `${group}.${name === "triggerEvent" ? "trigger" : name}`;
      const expected = inventory.filter((row) => routeKey(row) === key);
      assert.ok(expected.length, key);
      const countBefore = requestLog.length;
      assert.deepEqual(await invoke(), fixture, key);
      const requests = requestLog.slice(countBefore);
      assert.deepEqual(
        requests.map(({ method, url }) => [method, url.pathname]),
        expected.map((row) => [row.method, expectedPath(row, group)]),
        key,
      );
      expected.forEach(({ file, line }) => seen.add(`${file}:${line}`));
      for (const request of requests) {
        assert.equal(request.url.origin, "https://project.example");
        assert.equal(request.headers["x-api-key"], config.apiKey);
        assert.equal(request.headers.Authorization, `Bearer ${config.accessToken}`);
        assert.equal(request.headers["x-test-fixture"], "notifications");
        assert.equal(request.headers["Content-Type"], "application/json");
        if (request.method === "GET") assert.equal(request.body, undefined);
      }
    }
  }
  // 0.5.3: five dashboard-only call sites (queue get/statistics/worker/history, logs) were removed.
  // 0.7.0 adds eight call sites (channels list/get, event templates/test, queue retry, preferences categories/languages/preview).
  assert.equal(seen.size, 67);
  // triggerEvent is an extra invocation of the existing trigger call site.
  assert.equal(requestLog.length, 68);

  const getRequest = (method, suffix) => requestLog.find(({ method: verb, url }) =>
    verb === method && url.pathname.endsWith(suffix)
  );
  assert.equal(getRequest("GET", "/inbox").url.searchParams.get("unread"), "false");
  assert.equal(getRequest("GET", "/inbox").url.searchParams.get("offset"), "0");
  assert.equal(getRequest("GET", "/inbox/search").url.searchParams.get("q"), "order ready");
  assert.deepEqual(getRequest("PATCH", "/inbox/read-all").body, {});
  assert.deepEqual(getRequest("DELETE", "/inbox/delete-all").body, {});
  assert.deepEqual(getRequest("PATCH", "/events/event%2F1/templates").body, {
    templates: [{ channel: "inapp", template_slug: inputs.templateSlug }],
  });
  assert.deepEqual(getRequest("PATCH", "/events/event%2F1/status").body, { active: false });
  assert.deepEqual(getRequest("POST", "/trigger").body, {
    event_key: inputs.eventKey,
    recipient_id: inputs.userId,
    channels: ["inapp"],
    context: { order_number: "123" },
    dry_run: true,
  });
  const [previewSend] = requestLog.filter(({ method, url, body }) =>
    method === "POST" && url.pathname.endsWith("/send") && body?.template_id
  );
  assert.deepEqual(previewSend.body, {
    channel: "inapp",
    recipient_id: inputs.userId,
    template_id: inputs.templateId,
    context: { order_number: "123" },
  });
});

test("notification validation is synchronous and skips HTTP", (t) => {
  const fetch = t.mock.method(globalThis, "fetch", async () => {
    throw new Error("Unexpected HTTP call");
  });
  const n = new Superso(config).notification;
  const invalidCalls = [
    () => n.send({ channel: "in_app", recipient_id: "user" }),
    () => n.broadcast({ channel: "inapp", target_mode: "selected_users" }),
    () => n.trigger({ event_key: "test", recipient_id: "" }),
    () => n.createEvent({ event_key: "test", name: "Test", templates: [{ channel: "inapp" }] }),
    () => n.templates.create({ name: "Test", slug: "Uppercase", channel: "inapp", body: "Example" }),
    () => n.templates.update("template", { channel: "email", subject: "" }),
    () => n.schedules.create({
      name: "Test", channel: "inapp", recipient_type: "user", recipient_ref: "user", schedule_type: "once",
    }),
    () => n.devices.register({ user_id: "user", device_token: "", platform: "android" }),
    () => n.devices.update("", {}),
    () => n.devices.unregister(""),
    () => n.getEventTemplates(""),
    () => n.testEvent("event", { recipient_id: "" }),
    () => n.queue.retry(""),
    () => n.channels.get(""),
  ];
  for (const invoke of invalidCalls) assert.throws(invoke, ValidationError);
  assert.equal(fetch.mock.callCount(), 0);
});

test("0.6.0: queue/logs methods are removed; inbox is token-bound; typed policy errors pass through", async (t) => {
  const n = new Superso(config).notification;
  for (const name of ["get", "statistics", "worker", "history"]) assert.equal(n.queue[name], undefined, "queue." + name);
  assert.equal(n.logs, undefined);
  const seen = [];
  let reply = () => Response.json({ success: true, message: "", data: { updated: 1 } });
  t.mock.method(globalThis, "fetch", async (url, init) => {
    seen.push({ url, method: init.method, body: init.body === undefined ? undefined : JSON.parse(init.body) });
    return reply();
  });
  await n.inbox.readAll();
  await n.inbox.archiveAll();
  await n.inbox.deleteAll();
  await n.inbox.readAll(inputs.userId);
  assert.deepEqual(seen.map(({ method, body }) => [method, body]), [
    ["PATCH", {}], ["PATCH", {}], ["DELETE", {}], ["PATCH", { user_id: inputs.userId }],
  ]);
  reply = () => Response.json({ success: false, error: { code: "POLICY_DENIED", message: "denied", details: { policy: "notifications.send" } } }, { status: 403 });
  await assert.rejects(n.send({ channel: "inapp", recipient_id: inputs.userId, subject: "t", body: "b" }), (error) => {
    assert.ok(error instanceof PolicyDeniedError && error instanceof PermissionError);
    assert.equal(error.policy, "notifications.send");
    assert.equal(isAuthorizationPolicyError(error), true);
    return true;
  });
  reply = () => Response.json({ success: false, error: { code: "MISSING_ACCESS_TOKEN", message: "sign in" } }, { status: 401 });
  await assert.rejects(n.inbox.list(), (error) => error instanceof UserTokenRequiredError && error instanceof AuthenticationError);
  reply = () => Response.json({ success: false, error: { code: "FORBIDDEN_USER", message: "other user" } }, { status: 403 });
  await assert.rejects(n.inbox.readAll("someone-else"), (error) => {
    // Plain 403s stay wrapped in the module error in JS; compare backendCode.
    assert.ok(error instanceof InboxError);
    assert.equal(error.backendCode, AuthorizationErrorCodes.FORBIDDEN_USER);
    assert.equal(isAuthorizationPolicyError(error), false);
    return true;
  });
});

test("0.7.0: user_id is optional and sent only when given; new routes and errors", async (t) => {
  const n = new Superso(config).notification;
  const seen = [];
  let reply = () => Response.json({ success: true, message: "", data: {} });
  t.mock.method(globalThis, "fetch", async (url, init) => {
    const u = new URL(url);
    seen.push({ method: init.method, path: u.pathname, query: u.search, body: init.body === undefined ? undefined : JSON.parse(init.body) });
    return reply();
  });
  await n.preferences.get();
  await n.preferences.update({ push_enabled: false });
  await n.preferences.reset();
  await n.preferences.categories();
  await n.preferences.preview();
  await n.devices.register({ device_token: "tok", platform: "android" });
  await n.devices.list();
  await n.preferences.get({ user_id: "u1" });
  await n.preferences.categories("u1");
  await n.testEvent("e1", { recipient_id: "u1", dry_run: true });
  assert.deepEqual(seen.map(({ method, path, query, body }) => [method, path.replace("/v1", ""), query, body]), [
    ["GET", "/notifications/preferences", "", undefined],
    ["PATCH", "/notifications/preferences", "", { push_enabled: false }],
    ["POST", "/notifications/preferences/reset", "", {}],
    ["GET", "/notifications/preferences/categories", "", undefined],
    ["POST", "/notifications/preferences/preview", "", {}],
    ["POST", "/notifications/devices", "", { device_token: "tok", platform: "android" }],
    ["GET", "/notifications/devices", "", undefined],
    ["GET", "/notifications/preferences", "?user_id=u1", undefined],
    ["GET", "/notifications/preferences/categories", "?user_id=u1", undefined],
    ["POST", "/notifications/events/e1/test", "", { recipient_id: "u1", dry_run: true }],
  ]);
  for (const [status, code, check] of [
    [403, "FORBIDDEN_USER", (e) => e instanceof Error && e.backendCode === "FORBIDDEN_USER"],
    [415, "UNSUPPORTED_MEDIA_TYPE", (e) => e.status === 415 && e.backendCode === "UNSUPPORTED_MEDIA_TYPE"],
    [403, "TRUSTED_KEY_REQUIRED", (e) => e.name === "TrustedKeyRequiredError"],
    [401, "MISSING_ACCESS_TOKEN", (e) => e instanceof UserTokenRequiredError],
  ]) {
    reply = () => Response.json({ success: false, error: { code, message: code } }, { status });
    await assert.rejects(n.preferences.list(), check, code);
  }
});

test("notification HTTP errors are mapped and failed preview does not send", async (t) => {
  const n = new Superso(config).notification;
  const failedPreview = t.mock.method(globalThis, "fetch", async () =>
    Response.json({ success: false, message: "Template missing" }, { status: 404 })
  );
  await assert.rejects(n.templates.preview(inputs.templateId, inputs.userId), {
    name: "TemplateError",
    status: 404,
    code: "TEMPLATE_ERROR",
  });
  assert.equal(failedPreview.mock.callCount(), 1);
  assert.ok(TemplateError.prototype instanceof Error);
  failedPreview.mock.restore();

  const triggerFixture = { success: false, message: "Event has no templates" };
  let status = 422;
  const responseMock = t.mock.method(globalThis, "fetch", async () =>
    Response.json(triggerFixture, { status })
  );
  await assert.rejects(n.trigger({ event_key: inputs.eventKey, recipient_id: inputs.userId }), (error) => {
    assert.ok(error instanceof TriggerError);
    assert.equal(error.status, 422);
    assert.equal(error.code, "TRIGGER_ERROR");
    assert.deepEqual(error.details, triggerFixture);
    return true;
  });
  status = 401;
  await assert.rejects(n.inbox.count(), AuthenticationError);
  status = 429;
  await assert.rejects(n.queue.list(), RateLimitError);
  responseMock.mock.restore();

  t.mock.method(globalThis, "fetch", async () => { throw new Error("Mock network interruption"); });
  await assert.rejects(n.providers.status(), NetworkError);
});
