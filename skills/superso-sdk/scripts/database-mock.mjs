import assert from "node:assert/strict";
import { ValidationError } from "supersosdk";
import {
  createDatabaseSdk, provisionCollection, removeCollection, taskLifecycle,
  queryTasks, diagnoseTasks, writeTaskBatch, importTasks, findTask,
} from "../examples/database.ts";

const sdk = createDatabaseSdk({
  baseUrl: "https://superso.example.invalid/v1/",
  apiKey: "fixture-project-key",
  accessToken: "fixture-access-token",
  defaultHeaders: { "x-fixture": "database" },
});
const collection = "users/alice/tasks";
// Since 0.5.3, supersosdk percent-encodes the whole collection path as one segment (users%2Falice%2Ftasks).
const collectionPath = "/database/collections/" + encodeURIComponent(collection);
const documentPath = collectionPath + "/documents";
const id = "assigned-1";
const doc = { id: "internal-1", doc_id: id, collection, path: collection + "/" + id };
const col = { path: collection };
const rawPage = { documents: [doc], has_more: true, total: 2, next_cursor: id, execution_ms: 8 };
const rawCount = { count: 2, total: 2, collection, execution_ms: 8 };
const rawExists = { exists: true, collection };
const batch = { succeeded: 3, failed: 1, errors: ["fixture failure"] };
const where = [{ field: "status", op: "==", value: "open" }];
const query = { collection, where, order_by: [{ field: "created_at", direction: "desc" }], select: ["title", "created_at"], limit: 20, start_after: id };
const expectations = [
  ["POST", "/database/collections", { path: collection, name: "Tasks", parent_path: "users/alice" }, col],
  ["GET", collectionPath, undefined, col],
  ["PATCH", collectionPath, { new_name: "Team tasks" }, { ...col, name: "Team tasks" }],
  ["GET", "/database/collections?parent_path=users%2Falice", undefined, [col]],
  ["POST", documentPath, { data: { title: "Review draft", status: "open", created_at: "__server_timestamp__", attempts: 0 } }, doc],
  ["PUT", documentPath + "/" + id, { data: { title: "Review draft", status: "open", attempts: 0 } }, doc],
  ["PATCH", documentPath + "/" + id, { data: { attempts: { __increment__: 1 } } }, doc],
  ["PATCH", documentPath + "/" + id, { data: { status: "done" } }, doc],
  ["GET", documentPath + "/" + id, undefined, doc],
  ["POST", "/database/exists", { collection, doc_id: id }, rawExists],
  ["DELETE", documentPath + "/" + id, undefined, null],
  ["POST", documentPath + "/" + id + "/restore", undefined, doc],
  ["GET", documentPath + "?limit=20&offset=0", undefined, rawPage],
  ["POST", "/database/query", query, rawPage],
  ["POST", "/database/count", { collection, where }, rawCount],
  ["POST", "/database/exists", { collection, where, limit: 1 }, rawExists],
  ["POST", "/database/query", query, rawPage],
  ["POST", "/database/count", { collection, where }, rawCount],
  ["POST", "/database/exists", { collection, where, limit: 1 }, rawExists],
  ["POST", "/database/query", { collection, start_at: id, distinct: "status", explain: true }, { ...rawPage, explain: { scan_type: "Index Scan" } }],
  ["POST", "/database/count", { collection }, rawCount],
  ["POST", "/database/exists", { collection, limit: 1 }, rawExists],
  ["POST", "/database/batch", { operations: [
    { operation: "create", collection, data: { title: "New task", status: "open" } },
    { operation: "update", collection, doc_id: "replace", data: { title: "New title", status: "open" } },
    { operation: "patch", collection, doc_id: "merge", data: { attempts: { __increment__: 1 } } },
    { operation: "delete", collection, doc_id: "remove" },
  ] }, batch],
  ["POST", "/database/bulk", { collection, documents: [
    { doc_id: id, data: { title: "Replace existing", status: "open" } },
    { data: { title: "Server-generated ID", status: "open" } },
  ] }, batch],
  ["GET", documentPath + "/missing", undefined, { error: { code: "DOCUMENT_NOT_FOUND", message: "Missing" } }, 404],
  ["GET", documentPath + "/denied", undefined, { error: { code: "FORBIDDEN", message: "Denied" } }, 403],
  ["DELETE", collectionPath, undefined, null],
];
const expectedCount = expectations.length;
const originalFetch = globalThis.fetch;
globalThis.fetch = async (url, init) => {
  const [method, path, body, data, status = 200] = expectations.shift() ?? [];
  assert.equal(url, "https://superso.example.invalid/v1" + path);
  assert.equal(init.method, method);
  const headers = new Headers(init.headers);
  assert.equal(headers.get("x-api-key"), "fixture-project-key");
  assert.equal(headers.get("authorization"), "Bearer fixture-access-token");
  assert.equal(headers.get("x-fixture"), "database");
  assert.equal(headers.get("content-type"), "application/json");
  assert.deepEqual(init.body === undefined ? undefined : JSON.parse(init.body), body);
  return Response.json(status < 400 ? { success: true, message: "", data } : data, { status });
};

try {
  assert.equal((await provisionCollection(sdk, collection, "users/alice")).renamed.name, "Team tasks");
  const lifecycle = await taskLifecycle(sdk, collection);
  assert.equal(lifecycle.existsBeforeDelete, true);
  assert.deepEqual(lifecycle.page, { items: [doc], hasMore: true, total: 2, nextCursor: id });
  assert.equal((await queryTasks(sdk, collection, id)).fluentCount.count, 2);
  assert.equal((await diagnoseTasks(sdk, collection, id)).planPage.explain.scan_type, "Index Scan");
  assert.deepEqual(await writeTaskBatch(sdk, collection, { replace: "replace", merge: "merge", remove: "remove" }), { queued: 4, ...batch });
  assert.deepEqual(await importTasks(sdk, collection, id), batch);
  assert.deepEqual(await findTask(sdk, collection, "missing"), { kind: "missing" });
  assert.deepEqual(await findTask(sdk, collection, "denied"), { kind: "denied" });
  assert.equal((await removeCollection(sdk, collection)).data, null);
  assert.throws(() => sdk.database.batch().commit(), ValidationError);
  assert.throws(() => sdk.database.bulkUpsert(collection, []), ValidationError);
  const tooLarge = sdk.database.batch();
  const items = Array.from({ length: 501 }, () => ({ data: {} }));
  for (const item of items) tooLarge.create(collection, item.data);
  assert.throws(() => tooLarge.commit(), ValidationError);
  assert.throws(() => sdk.database.bulkUpsert(collection, items), ValidationError);
  assert.equal(expectations.length, 0);
  console.log("PASS database mock: " + expectedCount + " requests and batch size limits");
} finally {
  globalThis.fetch = originalFetch;
}
