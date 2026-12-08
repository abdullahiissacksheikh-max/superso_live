import assert from "node:assert/strict";
import { Superso, ValidationError, buildUploadFormData } from "supersosdk";
import {
  prepareBucket, deleteBucket, uploadAttachment, deleteAttachment,
  startUploadSession, readUploadSession, watchStorage, closeStorageConnection,
  classifyCloudinaryFile,
} from "../examples/storage.ts";

const sdk = new Superso({
  baseUrl: "https://superso.example.invalid/v1/",
  apiKey: "fixture & key",
  accessToken: "fixture-bearer",
});
const bucket = { id: "bucket/one", name: "Documents" };
const file = { id: "file+one", cdn_url: "https://cdn.example.invalid/report.txt" };
const files = { files: [file], total: 1, limit: 25, offset: 0 };
const sessionRequest = { bucket_id: bucket.id, file_name: "report.txt", mime_type: "text/plain", total_size: 123, chunk_size: 100 };
const session = { id: "upload/one", status: "pending", progress: 0 };
const bucketPath = "/storage/buckets/bucket%2Fone";
const filePath = "/storage/files/file%2Bone";
const originalFetch = globalThis.fetch;
const originalSocket = globalThis.WebSocket;
const formMarker = Symbol("multipart form");
const expected = [
  ["POST", "/storage/buckets", { name: "Documents", provider: "local", visibility: "private" }, bucket],
  ["GET", "/storage/buckets", undefined, [bucket]],
  ["GET", bucketPath, undefined, bucket],
  ["PATCH", bucketPath, { description: "Project attachments", allowed_types: ["text/plain"] }, bucket],
  ["POST", "/storage/files/upload", formMarker, file],
  ["GET", filePath, undefined, file],
  ["GET", bucketPath + "/files?limit=25&offset=0", undefined, files],
  ["POST", "/storage/uploads", sessionRequest, session],
  ["GET", "/storage/uploads/upload%2Fone", undefined, { ...session, status: "in_progress", progress: 50 }],
  ["DELETE", filePath, undefined, { success: true }],
  ["DELETE", bucketPath, undefined, { success: true }],
  ["POST", "/storage/files/upload", formMarker, { success: false, message: "Full", error: "QUOTA_EXCEEDED" }, 413],
  ["POST", "/storage/files/upload", formMarker, { success: false, message: "Malformed", error: "MULTIPART_ERROR" }, 415],
];
const requestCount = expected.length;
globalThis.fetch = async (url, init) => {
  const [method, path, body, data, status = 200] = expected.shift() ?? [];
  const headers = new Headers(init.headers);
  assert.equal(url, "https://superso.example.invalid/v1" + path);
  assert.equal(init.method, method);
  assert.equal(headers.get("x-api-key"), "fixture & key");
  assert.equal(headers.get("authorization"), "Bearer fixture-bearer");
  if (body === formMarker) {
    assert.equal(headers.get("content-type"), null);
    assert(init.body instanceof FormData);
    assert.deepEqual([...init.body.keys()], ["file", "bucket_id", "path", "visibility", "metadata", "tags"]);
    assert.equal(init.body.get("bucket_id"), bucket.id);
    assert.equal(init.body.get("path"), "attachments");
    assert.equal(init.body.get("visibility"), "private");
    assert.equal(init.body.get("metadata"), JSON.stringify({ category: "document" }));
    assert.equal(init.body.get("tags"), "project,attachment");
    const sent = init.body.get("file");
    assert.equal(sent.name, "report.txt");
    assert.equal(sent.type, "text/plain");
    assert.equal(await sent.text(), "fixture");
  } else {
    assert.equal(headers.get("content-type"), "application/json");
    assert.deepEqual(init.body === undefined ? undefined : JSON.parse(init.body), body);
  }
  return Response.json(status < 400 ? { success: true, message: "", data } : data, { status });
};

class MockSocket {
  static instances = [];
  constructor(url) {
    this.url = url;
    this.sent = [];
    this.closed = false;
    MockSocket.instances.push(this);
  }
  send(frame) {
    this.sent.push(JSON.parse(frame));
  }
  emit(data) {
    this.onmessage({ data });
  }
  close() {
    this.closed = true;
    this.onclose?.();
  }
}
globalThis.WebSocket = MockSocket;
try {
  const fixture = new Blob(["fixture"], { type: "text/plain" });
  assert.equal((await prepareBucket(sdk, "Documents", "local")).updated.id, bucket.id);
  assert.deepEqual(await uploadAttachment(sdk, bucket.id, fixture, "report.txt"), { kind: "uploaded", metadata: file, page: files });
  assert.equal((await startUploadSession(sdk, sessionRequest)).id, session.id);
  assert.equal((await readUploadSession(sdk, session.id)).progress, 50);
  assert.equal((await deleteAttachment(sdk, file.id)).success, true);
  assert.equal((await deleteBucket(sdk, bucket.id)).success, true);
  assert.deepEqual(await uploadAttachment(sdk, bucket.id, fixture, "report.txt"), { kind: "quota" });
  assert.deepEqual(await uploadAttachment(sdk, bucket.id, fixture, "report.txt"), { kind: "upload-error", status: 415 });
  assert.throws(() => sdk.storage.file.upload(new Uint8Array([1]), { bucketId: bucket.id }), ValidationError);
  assert.throws(() => sdk.storage.uploads.create({ ...sessionRequest, chunk_size: 0 }), ValidationError);
  assert.equal(buildUploadFormData(new Uint8Array([1]), { bucketId: bucket.id, filename: "bytes.txt" }).get("file").name, "bytes.txt");
  assert.equal(buildUploadFormData(new File(["x"], "original.txt"), { bucketId: bucket.id }).get("file").name, "original.txt");
  assert.equal(classifyCloudinaryFile(new Blob([], { type: "audio/mpeg" })), "video");
  assert.equal(expected.length, 0);

  const uploaded = [];
  const deleted = [];
  const events = [];
  const stop = watchStorage(sdk, {
    uploaded: item => uploaded.push(item.id),
    deleted: item => deleted.push(item.id),
    event: message => events.push(message.event),
  });
  assert.equal(MockSocket.instances.length, 1);
  const socket = MockSocket.instances[0];
  assert.equal(socket.url, "wss://superso.example.invalid/v1/realtime?api_key=fixture%20%26%20key");
  socket.onopen();
  assert.deepEqual(socket.sent, [{ type: "subscribe", channel: "storage" }]);
  socket.emit('{"event":"file.updated","data":{}}');
  socket.emit("malformed");
  socket.emit(new Uint8Array([1]));
  socket.emit(JSON.stringify({ event: "file.uploaded", data: file }));
  socket.emit(JSON.stringify({ event: "file.deleted", data: file }));
  assert.deepEqual(uploaded, [file.id]);
  assert.deepEqual(deleted, [file.id]);
  assert.deepEqual(events, ["file.uploaded", "file.deleted"]);
  stop();
  socket.emit(JSON.stringify({ event: "file.deleted", data: file }));
  assert.equal(events.length, 2);
  assert.equal(socket.closed, false);
  closeStorageConnection(sdk);
  assert.equal(socket.closed, true);
  const neverCalled = sdk.storage.subscribe(() => assert.fail("disconnect should clear handlers"));
  assert.equal(MockSocket.instances.length, 2);
  const next = MockSocket.instances[1];
  next.onopen();
  closeStorageConnection(sdk);
  next.emit(JSON.stringify({ event: "file.uploaded", data: file }));
  neverCalled();

  console.log("PASS storage mock: " + requestCount + " HTTP calls, multipart validation, and socket dispatch/cleanup");
} finally {
  globalThis.fetch = originalFetch;
  globalThis.WebSocket = originalSocket;
}
