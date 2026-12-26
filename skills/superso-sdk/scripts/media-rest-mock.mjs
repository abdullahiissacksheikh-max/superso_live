import { Superso } from "supersosdk";
import assert from "node:assert/strict";
import test from "node:test";
import { mediaHttpCases } from "./media-http-fixtures.ts";

test("every media REST facade dispatches its recorded verb and encoded path", async () => {
  const sdk = new Superso({ baseUrl: "https://media.invalid/v1", apiKey: "mock-media-key",
    accessToken: "mock-user-token" });
  const calls = [];
  const original = globalThis.fetch;
  globalThis.fetch = async (url, init) => {
    calls.push({ url: new URL(url), method: init.method, headers: new Headers(init.headers) });
    return new Response(JSON.stringify({ success: true,
      data: { participant: { id: "participantId/fixture" }, participant_token: "mock-participant" }
    }), {status: 200});
  };
  try {
    const cases = mediaHttpCases(sdk);
    for (const [verb, path, invoke] of cases) {
      const before = calls.length;
      await invoke();
      assert.equal(calls.length, before + 1, verb + " " + path);
      const req = calls.at(-1);
      assert.equal(req.method, verb);
      assert.equal(req.url.origin, "https://media.invalid");
      assert.equal(req.url.pathname, "/v1" + path);
      assert.equal(req.headers.get("x-api-key"), "mock-media-key");
      assert.equal(req.headers.get("authorization"), "Bearer mock-user-token");
    }
    assert.equal(cases.length, 142); // 0.8.0: 105 → 142 media REST dispatches
  } finally {
    globalThis.fetch = original;
  }
});
