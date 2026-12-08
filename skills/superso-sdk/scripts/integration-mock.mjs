import assert from "node:assert/strict";
import test from "node:test";
import { openWorkspace } from "../examples/integration.ts";

test("login updates shared credentials used by the database query and logout", async () => {
  const original = globalThis.fetch;
  const calls = [];
  globalThis.fetch = async (url, init) => {
    const request = new URL(url);
    calls.push([request.pathname, new Headers(init.headers).get("authorization")]);
    assert.equal(request.origin, "https://example.invalid");
    const data = request.pathname.endsWith("/login")
      ? { access_token: "mock-access", refresh_token: "mock-refresh" }
      : request.pathname.endsWith("/query") ? { documents: [], total: 0 } : undefined;
    return new Response(JSON.stringify({ success: true, message: "", data }), {status: 200});
  };
  try {
    const app = openWorkspace({ baseUrl: "https://example.invalid/v1", apiKey: "mock-project" });
    const result = await app.readAsUser({email:"reader@example.invalid", password:"mock-password"}, "tasks");
    assert.equal(result.kind, "ok");
    await app.endSession();
    assert.deepEqual(calls, [
      ["/v1/auth/login", null],
      ["/v1/database/query", "Bearer mock-access"],
      ["/v1/auth/logout", "Bearer mock-access"],
    ]);
  } finally {
    globalThis.fetch = original;
  }
});


test("integration rejects an unsuccessful database envelope instead of using data", async () => {
 const original = globalThis.fetch;
 globalThis.fetch = async (url) => Response.json(String(url).endsWith('/auth/login')
  ? {success:true,message:'',data:{access_token:'fixture',refresh_token:'fixture'}}
  : {success:false,message:'Query rejected',data:{documents:[{private:'must not be returned'}]}});
 try {
  const app=openWorkspace({baseUrl:'https://example.invalid/v1',apiKey:'fixture'});
  await assert.rejects(()=>app.readAsUser({email:'reader@example.invalid',password:'fixture'},'notes'), /Query rejected/);
 } finally {globalThis.fetch=original;}
});

test("mock denied cross-user query propagates denial; this does not prove server ownership policy", async () => {
 const original = globalThis.fetch;
 globalThis.fetch = async (url) => String(url).endsWith('/auth/login')
  ? Response.json({success:true,message:'',data:{access_token:'user-b',refresh_token:'fixture'}})
  : Response.json({success:false,message:'Owner required',data:null},{status:403});
 try {
  const app=openWorkspace({baseUrl:'https://example.invalid/v1',apiKey:'fixture'});
  await assert.rejects(()=>app.readAsUser({email:'b@example.invalid',password:'fixture'},'a-notes'), /Owner required/);
 } finally {globalThis.fetch=original;}
});
