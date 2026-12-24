import fs from "node:fs";
import { fileURLToPath } from "node:url";
const relative = p => fileURLToPath(new URL("../" + p, import.meta.url));
const read = p => JSON.parse(fs.readFileSync(relative("inventories/" + p + ".json"), "utf8"));
const exports = read("public-exports");
const media = exports.find(x => x.name === "MediaModule").declarations[0].members;
const classMethods = read("public-methods");
const routes = read("http-endpoints").filter(x => x.module === "media" && x.path);
const typedFixture = {
  AssignRoleRequest: '{ role: "moderator" }',
  BreakoutRoomRequest: '{ title: "Breakout fixture" }',
  CancelPermissionRequestRequest: '{ request_type: "camera" }',
  CreateSessionRequest: '{ title: "SDK fixture" }',
  CreateVoiceRoomRequest: '{ title: "Voice fixture" }',
  MediaStateRequest: '{ microphone_enabled: true }',
  TelemetryPayload: '{ rtt_ms: 20 }',
  UpdateMediaSettingsRequest: '{ enabled: true }',
  UpdateSessionRequest: '{ title: "Renamed fixture" }',
  UpdateVoiceRoomRequest: '{ topic: "Fixture topic" }',
  // 0.8.0 media request bodies (Media is not available on superso.live; mocks verify dispatch only).
  RequestAIJobBody: '{ purpose: "summary" }',
  AnnounceKeyBody: '{ epoch: 1, public_key: "fixture-public-key" }',
  CreateRtmpSourceBody: '{ name: "RTMP fixture" }',
  SetConsentRequest: '{ consent_state: "granted" }',
  CreateJobRequest: '{ job_type: "record_composite" }',
  IssueViewerLeaseRequest: '{ delivery_type: "hls" }',
  DialOutBody: '{ phone_number: "+15550100" }',
};
const cases = ["// Generated mock inputs: these cases verify dispatch and URL shape, not full responses.",
  'import type { Superso } from "supersosdk";',
  '',
  'export const mediaHttpCases = (sdk: Superso) => ['];
for (const route of routes) {
  const [owner, method] = route.sdkOperation.split(".");
  const property = media.find(m => new RegExp(": " + owner + ";$").test(m.signature))?.name;
  const decl = classMethods.find(m => m.owner === owner && m.name === method);
  if (!decl || !property) throw Error("Unmapped public route: " + route.sdkOperation);
  const args = decl.parameters.filter(x => !x.optional).map(({name,type}) => {
    if (type === "string") return JSON.stringify(name + "/fixture");
    if (type === "number") return "1";
    if (!typedFixture[type]) throw Error("No typed fixture for " + type);
    return typedFixture[type];
  });
  // Published 0.8.0 defect, recorded rather than hidden: some new media routes interpolate an id with a raw
  // `${id}` instead of the SDK's segment encoder (MediaAIModule, E2EEModule, RtmpModule, SipModule and some
  // SessionsModule job/lease routes). Expect exactly what the shipped path expression does; pass only
  // server-issued ids (see references/media.md).
  const raw = name => (route.pathExpression ?? "").includes("${" + name + "}");
  // `${params}` in MediaAIModule.list is an optional query suffix (`?state=`), not a path segment.
  const resolved = route.path.replace(/:params$/, "").replace(/:(\w+)/g,(_,name)=>raw(name) ? name + "/fixture" : encodeURIComponent(name + "/fixture"));
  cases.push(`  [${JSON.stringify(route.method)}, ${JSON.stringify(resolved)}, () => sdk.media.${property}.${method}(${args.join(", ")})],`);
}
cases.push("] as const;", "");
fs.writeFileSync(relative("scripts/media-http-fixtures.ts"), cases.join("\n"));
