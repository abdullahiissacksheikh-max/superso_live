# HTTP routes for storage

[Domain behavior and usage](../storage.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/storage.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `BucketModule.create` | `POST /storage/buckets` | `StorageBucket` | `lib/src/storage/storage_module.dart:203` |
| `BucketModule.list` | `GET /storage/buckets` | `List<StorageBucket>` | `lib/src/storage/storage_module.dart:215` |
| `BucketModule.get` | `GET /storage/buckets/:bucketId` | `StorageBucket` | `lib/src/storage/storage_module.dart:229` |
| `BucketModule.update` | `PATCH /storage/buckets/:bucketId` | `StorageBucket` | `lib/src/storage/storage_module.dart:243` |
| `BucketModule.delete` | `DELETE /storage/buckets/:bucketId` | `StorageActionResult` | `lib/src/storage/storage_module.dart:255` |
| `FileModule.upload` | `POST /storage/files/upload` | `StorageFile` | `lib/src/storage/storage_module.dart:331` |
| `FileModule.list` | `GET /storage/buckets/:bucketId/files` | `ListFilesResult` | `lib/src/storage/storage_module.dart:349` |
| `FileModule.get` | `GET /storage/files/:fileId` | `StorageFile` | `lib/src/storage/storage_module.dart:365` |
| `FileModule.delete` | `DELETE /storage/files/:fileId` | `StorageActionResult` | `lib/src/storage/storage_module.dart:379` |
| `FileModule.download` | `GET Uri.parse(file.cdnUrl)` | `Uint8List` | `lib/src/storage/storage_module.dart:398` |
| `ChunkedUploadModule.create` | `POST /storage/uploads` | `UploadSession` | `lib/src/storage/storage_module.dart:450` |
| `ChunkedUploadModule.status` | `GET /storage/uploads/:uploadId` | `UploadSession` | `lib/src/storage/storage_module.dart:469` |
