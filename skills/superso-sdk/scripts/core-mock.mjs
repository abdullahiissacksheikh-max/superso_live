import test from "node:test";
import assert from "node:assert/strict";
import { ConfigurationError, Superso, SupersoConfig, SupersoError, ValidationError, NetworkError } from "supersosdk";

test("constructor and HTTP options apply exactly; one versioned client serves payment routes", async () => {
  assert.throws(() => new Superso({ baseUrl: "" }), /baseUrl/);
  for (const bad of ["ftp://fixture.invalid/v1", "https://fixture.invalid/v1?x=1", "https://" + ["user", "pw"].join(":") + "@fixture.invalid/v1", "https://fixture.invalid/v1/v1", "https://fixture.invalid/a/../v1"]) {
    assert.throws(() => new Superso({ baseUrl: bad }), e => e instanceof ConfigurationError && e instanceof SupersoError, bad);
  }
  assert.equal(new SupersoConfig({ baseUrl: " https://fixture.invalid/v1/ " }).isVersioned, true);
  assert.equal(new SupersoConfig({ baseUrl: "https://fixture.invalid/v1/", }).timeoutMs, 30_000);
  const opts = { baseUrl: "https://fixture.invalid/v1/", apiKey: "test-api", accessToken: "test-user",
    defaultHeaders: { "x-demo": "initial" } };
  const sdk = new Superso(opts);
  opts.defaultHeaders["x-demo"] = "changed-after-construction";
  const fetch = globalThis.fetch;
  const calls = [];
  globalThis.fetch = async (url, init) => {
    calls.push({ url, headers: new Headers(init.headers), method: init.method });
    switch (calls.length) {
      case 1: return new Response(null, { status: 204 });
      case 2: return new Response(JSON.stringify({ error: { message: "fixture field" } }), { status: 422 });
      case 3: throw new Error("fixture transport failure");
      case 4: return new Response(JSON.stringify({ data: { gateway: "stripe" } }), { status: 200 });
      default: throw Error("Unexpected HTTP request");
    }
  };
  try {
    assert.deepEqual(await sdk.auth.me(), { success: true, message: "", data: undefined });
    assert.equal(calls[0].url, "https://fixture.invalid/v1/auth/me");
    assert.equal(calls[0].headers.get("x-demo"), "initial");
    assert.equal(calls[0].headers.get("x-api-key"), "test-api");
    assert.equal(calls[0].headers.get("authorization"), "Bearer test-user");
    await assert.rejects(sdk.auth.me(), e => e instanceof ValidationError && e.status === 422 && e.message === "fixture field");
    sdk.clearAccessToken();
    await assert.rejects(sdk.auth.me(), e => e instanceof NetworkError && /GET \/auth\/me/.test(e.message));
    assert.equal(calls[2].headers.get("authorization"), null);
    await sdk.payment.gateway.get({ gateway: "stripe" });
    assert.equal(calls[3].url, "https://fixture.invalid/v1/payment/gateway?gateway=stripe");
  } finally {
    globalThis.fetch = fetch;
  }
});
