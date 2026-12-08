# HTTP routes: storage

Read the [domain guide](../storage.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/storage/buckets` | `BucketModule.create` | `dist/src/storage/bucket.js:16` |
| GET | `/storage/buckets` | `BucketModule.list` | `dist/src/storage/bucket.js:20` |
| GET | `/storage/buckets/:bucketId` | `BucketModule.get` | `dist/src/storage/bucket.js:24` |
| PATCH | `/storage/buckets/:bucketId` | `BucketModule.update` | `dist/src/storage/bucket.js:32` |
| DELETE | `/storage/buckets/:bucketId` | `BucketModule.delete` | `dist/src/storage/bucket.js:36` |
| POST | `/storage/uploads` | `ChunkedUploadModule.create` | `dist/src/storage/chunked.js:25` |
| GET | `/storage/uploads/:uploadId` | `ChunkedUploadModule.status` | `dist/src/storage/chunked.js:29` |
| GET | `/storage/buckets/:bucketId/files` | `FileModule.list` | `dist/src/storage/file.js:36` |
| GET | `/storage/files/:fileId` | `FileModule.get` | `dist/src/storage/file.js:42` |
| DELETE | `/storage/files/:fileId` | `FileModule.delete` | `dist/src/storage/file.js:46` |
| POST | `/storage/files/upload` | `UploadService.upload` | `dist/src/storage/upload.js:20` |
