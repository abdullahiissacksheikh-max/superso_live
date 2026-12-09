import assert from "node:assert/strict";
import fs from "node:fs";
import { fileURLToPath } from "node:url";
import * as sdk from "supersosdk";
const f = name => fileURLToPath(new URL("../inventories/" + name + ".json", import.meta.url));
const read = name => JSON.parse(fs.readFileSync(f(name), "utf8"));
const [realtime, media, storage] = ["realtime-events","media-events","storage-events"].map(read);
const declared = read("public-exports");
function members(name) {
  return declared.find(x => x.name === name).declarations[0].members;
}
function typeNames(names) {
  return names.map(n => n.name.replace(/^['"]|['"]$/g, "")).sort();
}
assert.deepEqual(typeNames(media.realtime.events), typeNames(members("MediaEventPayloadMap")));
assert.deepEqual(typeNames(media.realtime.events), [...sdk.MEDIA_EVENT_NAMES].sort());
assert.deepEqual(typeNames(media.signaling.events), typeNames(members("MediaConnectionEventMap")));
assert.equal(new Set(typeNames(media.realtime.events)).size, media.realtime.events.length);
assert.equal(new Set(typeNames(media.signaling.events)).size, media.signaling.events.length);
const aggregation = {
  package: "supersosdk@0.7.0",
  eventClasses: {
    realtimeNamed: realtime.events.filter(x=>x.classification==="public-listener").length,
    realtimeDatabaseCallbacks: realtime.events.filter(x=>x.classification==="filtered-database-callback").length,
    mediaRoom: media.realtime.events.length,
    mediaSignaling: media.signaling.events.length,
    storage: storage.events.length
  },
  realtime, media, storage
};
if (process.argv.includes("--write")) fs.writeFileSync(f("websocket-events"), JSON.stringify(aggregation,null,2) + "\n");
else assert.deepEqual(read("websocket-events"), aggregation);
console.log("PASS: WebSocket aggregate and media names match shipped runtime and declarations");
