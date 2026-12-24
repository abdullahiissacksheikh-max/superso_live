# HTTP routes for storage

[Domain behavior and usage](../storage.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/storage.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `BucketModule.create` | `POST /storage/buckets` | `StorageBucket` | `lib/src/storage/storage_module.dart:204` |
| `BucketModule.list` | `GET /storage/buckets` | `List<StorageBucket>` | `lib/src/storage/storage_module.dart:216` |
| `BucketModule.get` | `GET /storage/buckets/:bucketId` | `StorageBucket` | `lib/src/storage/storage_module.dart:230` |
| `BucketModule.update` | `PATCH /storage/buckets/:bucketId` | `StorageBucket` | `lib/src/storage/storage_module.dart:244` |
| `BucketModule.delete` | `DELETE /storage/buckets/:bucketId` | `StorageActionResult` | `lib/src/storage/storage_module.dart:256` |
| `FileModule.upload` | `POST /storage/files/upload` | `StorageFile` | `lib/src/storage/storage_module.dart:332` |
| `FileModule.list` | `GET /storage/buckets/:bucketId/files` | `ListFilesResult` | `lib/src/storage/storage_module.dart:350` |
| `FileModule.get` | `GET /storage/files/:fileId` | `StorageFile` | `lib/src/storage/storage_module.dart:366` |
| `FileModule.delete` | `DELETE /storage/files/:fileId` | `StorageActionResult` | `lib/src/storage/storage_module.dart:380` |
| `FileModule.download` | `GET Uri.parse(file.cdnUrl)` | `Uint8List` | `lib/src/storage/storage_module.dart:399` |
| `FileModule.createToken` | `POST /storage/files/:fileId/tokens` | `StorageSignedToken` | `lib/src/storage/storage_module.dart:434` |
| `ChunkedUploadModule.create` | `POST /storage/uploads` | `UploadSession` | `lib/src/storage/storage_module.dart:474` |
| `ChunkedUploadModule.status` | `GET /storage/uploads/:uploadId` | `UploadSession` | `lib/src/storage/storage_module.dart:496` |
| `ChunkedUploadModule.putPart` | `PUT /storage/uploads/:uploadId/parts/:index` | `UploadSession` | `lib/src/storage/storage_module.dart:511` |
| `ChunkedUploadModule.complete` | `POST /storage/uploads/:uploadId/complete` | `UploadSession` | `lib/src/storage/storage_module.dart:523` |
| `ChunkedUploadModule.abort` | `DELETE /storage/uploads/:uploadId` | `UploadSession` | `lib/src/storage/storage_module.dart:533` |
