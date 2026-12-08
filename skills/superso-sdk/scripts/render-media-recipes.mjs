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
  const resolved = route.path.replace(/:(\w+)/g,(_,name)=>encodeURIComponent(name + "/fixture"));
  cases.push(`  [${JSON.stringify(route.method)}, ${JSON.stringify(resolved)}, () => sdk.media.${property}.${method}(${args.join(", ")})],`);
}
cases.push("] as const;", "");
fs.writeFileSync(relative("scripts/media-http-fixtures.ts"), cases.join("\n"));
