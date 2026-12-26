# storage_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## BucketModule

Class from `lib/src/storage/storage_module.dart:188`.

```dart
class BucketModule {
  const BucketModule(this._client)
  Future<ApiResponse<StorageBucket>> create(CreateBucketRequest request)
  Future<ApiResponse<List<StorageBucket>>> list()
  Future<ApiResponse<StorageBucket>> get(String bucketId)
  Future<ApiResponse<StorageBucket>> update( String bucketId, UpdateBucketRequest request, )
  Future<ApiResponse<StorageActionResult>> delete(String bucketId)
}
```

- `BucketModule` constructor at line 190
- `create` method at line 197
- `list` method at line 214
- `get` method at line 228
- `update` method at line 239
- `delete` method at line 254

## ChunkedUploadModule

Class from `lib/src/storage/storage_module.dart:448`.

```dart
class ChunkedUploadModule {
  const ChunkedUploadModule(this._client)
  Future<ApiResponse<UploadSession>> create({ required String bucketId, required String fileName, required String mimeType, required int totalSize, required int chunkSize, String? path, List<String>? tags, Map<String, dynamic>? metadata, })
  Future<ApiResponse<UploadSession>> status(String uploadId)
  Future<ApiResponse<UploadSession>> putPart( String uploadId, int index, Uint8List bytes)
  Future<ApiResponse<UploadSession>> complete(String uploadId)
  Future<ApiResponse<UploadSession>> abort(String uploadId)
  Stream<UploadSession> watch( String uploadId, { Duration interval = const Duration(seconds: 2), })
}
```

- `ChunkedUploadModule` constructor at line 450
- `create` method at line 457
- `status` method at line 494
- `putPart` method at line 505
- `complete` method at line 521
- `abort` method at line 531
- `watch` method at line 546

## CreateBucketRequest

Class from `lib/src/storage/storage_module.dart:29`.

```dart
class CreateBucketRequest {
  const CreateBucketRequest({ required this.name, required this.provider, this.description, this.visibility, this.maxFileSize, this.allowedTypes, this.quotaBytes, this.retentionDays, })
  final String name
  final StorageProviderName provider
  final String? description
  final StorageVisibility? visibility
  final int? maxFileSize
  final List<String>? allowedTypes
  final int? quotaBytes
  final int? retentionDays
  Map<String, dynamic> toJson()
}
```

- `CreateBucketRequest` constructor at line 31
- `name` field at line 43
- `provider` field at line 46
- `description` field at line 49
- `visibility` field at line 52
- `maxFileSize` field at line 55
- `allowedTypes` field at line 58
- `quotaBytes` field at line 61
- `retentionDays` field at line 64
- `toJson` method at line 67

## FileModule

Class from `lib/src/storage/storage_module.dart:276`.

```dart
class FileModule {
  const FileModule(this._client)
  Future<ApiResponse<StorageFile>> upload({ required Uint8List bytes, required String filename, required UploadFileOptions options, String? contentType, })
  Future<ApiResponse<ListFilesResult>> list( String bucketId, { int? limit, int? offset, })
  Future<ApiResponse<StorageFile>> get(String fileId)
  Future<ApiResponse<StorageActionResult>> delete(String fileId)
  Future<Uint8List> download(StorageFile file)
  Future<ApiResponse<StorageSignedToken>> createToken( String fileId, { int expiresIn = 3600, int? maxDownloads, List<String>? ipWhitelist, })
}
```

- `FileModule` constructor at line 278
- `upload` method at line 309
- `list` method at line 344
- `get` method at line 364
- `delete` method at line 378
- `download` method at line 397
- `createToken` method at line 422

## StorageModule

Class from `lib/src/storage/storage_module.dart:607`.

```dart
class StorageModule implements SdkModule, Disposable {
  StorageModule(this.client)
  final SupersoHttpClient client
  final BucketModule bucket
  final FileModule file
  final ChunkedUploadModule uploads
  Stream<StorageRealtimeMessage> get events
  Stream<StorageFile> get onUploaded
  Stream<StorageFile> get onDeleted
  Future<void> disconnectRealtime()
  Future<void> dispose()
}
```

- `StorageModule` constructor at line 609
- `client` field at line 616
- `bucket` field at line 619
- `file` field at line 622
- `uploads` field at line 625
- `events` getter at line 638
- `onUploaded` getter at line 642
- `onDeleted` getter at line 647
- `disconnectRealtime` method at line 652
- `dispose` method at line 655

## StorageRealtimeMessage

Class from `lib/src/storage/storage_module.dart:569`.

```dart
class StorageRealtimeMessage {
  const StorageRealtimeMessage({required this.event, required this.file})
  final StorageRealtimeEvent event
  final StorageFile file
  String toString()
}
```

- `StorageRealtimeMessage` constructor at line 571
- `event` field at line 574
- `file` field at line 577
- `toString` method at line 580

## UpdateBucketRequest

Class from `lib/src/storage/storage_module.dart:85`.

```dart
class UpdateBucketRequest {
  const UpdateBucketRequest({ this.name, this.description, this.visibility, this.maxFileSize, this.allowedTypes, this.quotaBytes, this.makeUnlimited = false, this.retentionDays, this.provider, this.isActive, })
  final String? name
  final String? description
  final StorageVisibility? visibility
  final int? maxFileSize
  final List<String>? allowedTypes
  final int? quotaBytes
  final bool makeUnlimited
  final int? retentionDays
  final StorageProviderName? provider
  final bool? isActive
  Map<String, dynamic> toJson()
}
```

- `UpdateBucketRequest` constructor at line 87
- `name` field at line 101
- `description` field at line 104
- `visibility` field at line 107
- `maxFileSize` field at line 110
- `allowedTypes` field at line 113
- `quotaBytes` field at line 116
- `makeUnlimited` field at line 119
- `retentionDays` field at line 122
- `provider` field at line 125
- `isActive` field at line 128
- `toJson` method at line 131

## UploadFileOptions

Class from `lib/src/storage/storage_module.dart:149`.

```dart
class UploadFileOptions {
  const UploadFileOptions({ required this.bucketId, this.path, this.visibility, this.metadata, this.tags, })
  final String bucketId
  final String? path
  final StorageVisibility? visibility
  final Map<String, dynamic>? metadata
  final List<String>? tags
  Map<String, String> toFields()
}
```

- `UploadFileOptions` constructor at line 151
- `bucketId` field at line 160
- `path` field at line 163
- `visibility` field at line 166
- `metadata` field at line 169
- `tags` field at line 172
- `toFields` method at line 175
