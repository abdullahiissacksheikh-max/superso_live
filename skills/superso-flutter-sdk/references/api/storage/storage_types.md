# storage_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## CloudinaryConfig

Class from `lib/src/storage/storage_types.dart:615`.

```dart
class CloudinaryConfig {
  const CloudinaryConfig({required this.cloudName, required this.uploadPreset})
  factory CloudinaryConfig.fromJson(Map<String, dynamic> json)
  final String cloudName
  final String uploadPreset
  Map<String, dynamic> toJson()
}
```

- `CloudinaryConfig` constructor at line 617
- `CloudinaryConfig.fromJson` constructor at line 620
- `cloudName` field at line 627
- `uploadPreset` field at line 630
- `toJson` method at line 633

## ListFilesResult

Class from `lib/src/storage/storage_types.dart:548`.

```dart
class ListFilesResult {
  const ListFilesResult({ required this.files, required this.total, required this.limit, required this.offset, })
  factory ListFilesResult.fromJson(Map<String, dynamic> json)
  final List<StorageFile> files
  final int total
  final int limit
  final int offset
  String toString()
}
```

- `ListFilesResult` constructor at line 550
- `ListFilesResult.fromJson` constructor at line 558
- `files` field at line 570
- `total` field at line 573
- `limit` field at line 576
- `offset` field at line 579
- `toString` method at line 582

## StorageActionResult

Class from `lib/src/storage/storage_types.dart:588`.

```dart
class StorageActionResult {
  const StorageActionResult({required this.success, this.message})
  factory StorageActionResult.fromJson(Map<String, dynamic>? json)
  final bool success
  final String? message
  String toString()
}
```

- `StorageActionResult` constructor at line 590
- `StorageActionResult.fromJson` constructor at line 593
- `success` field at line 600
- `message` field at line 603
- `toString` method at line 606

## StorageActivityLog

Class from `lib/src/storage/storage_types.dart:887`.

```dart
class StorageActivityLog {
  const StorageActivityLog({ required this.id, required this.projectId, required this.actorType, required this.action, required this.resourceType, required this.resourceId, required this.status, required this.createdAt, this.bucketId, this.fileId, this.actorId, this.ipAddress, this.errorMessage, })
  factory StorageActivityLog.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String? bucketId
  final String? fileId
  final StorageActorType actorType
  final String? actorId
  final StorageLogAction action
  final String resourceType
  final String resourceId
  final String? ipAddress
  final String status
  final String? errorMessage
  final String createdAt
}
```

- `StorageActivityLog` constructor at line 889
- `StorageActivityLog.fromJson` constructor at line 906
- `id` field at line 924
- `projectId` field at line 927
- `bucketId` field at line 930
- `fileId` field at line 933
- `actorType` field at line 936
- `actorId` field at line 939
- `action` field at line 942
- `resourceType` field at line 945
- `resourceId` field at line 948
- `ipAddress` field at line 951
- `status` field at line 954
- `errorMessage` field at line 957
- `createdAt` field at line 960

## StorageActorType

Enum from `lib/src/storage/storage_types.dart:95`.

```dart
enum StorageActorType {
  admin('admin')
  sdkUser('sdk_user')
  system('system')
  const StorageActorType(this.wireValue)
  final String wireValue
  static StorageActorType fromWire(String? value)
}
```

- `admin` enumValue at line 97
- `sdkUser` enumValue at line 100
- `system` enumValue at line 103
- `StorageActorType` constructor at line 105
- `wireValue` field at line 108
- `fromWire` method at line 111

## StorageBucket

Class from `lib/src/storage/storage_types.dart:207`.

```dart
class StorageBucket {
  const StorageBucket({ required this.id, required this.projectId, required this.name, required this.visibility, required this.maxFileSize, required this.allowedTypes, required this.isUnlimited, required this.usedBytes, required this.usedPercent, required this.fileCount, required this.provider, required this.isActive, required this.createdAt, required this.updatedAt, this.description, this.quotaBytes, this.retentionDays, })
  factory StorageBucket.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String name
  final String? description
  final StorageVisibility visibility
  final int maxFileSize
  final List<String> allowedTypes
  final int? quotaBytes
  final bool isUnlimited
  final int usedBytes
  final double usedPercent
  final int fileCount
  final int? retentionDays
  final StorageProviderName provider
  final bool isActive
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `StorageBucket` constructor at line 209
- `StorageBucket.fromJson` constructor at line 230
- `id` field at line 254
- `projectId` field at line 257
- `name` field at line 260
- `description` field at line 263
- `visibility` field at line 266
- `maxFileSize` field at line 269
- `allowedTypes` field at line 272
- `quotaBytes` field at line 275
- `isUnlimited` field at line 278
- `usedBytes` field at line 281
- `usedPercent` field at line 284
- `fileCount` field at line 287
- `retentionDays` field at line 290
- `provider` field at line 293
- `isActive` field at line 296
- `createdAt` field at line 299
- `updatedAt` field at line 302
- `toString` method at line 305

## StorageDailyUsage

Class from `lib/src/storage/storage_types.dart:768`.

```dart
class StorageDailyUsage {
  const StorageDailyUsage({ required this.date, required this.uploadsCount, required this.deletesCount, required this.bytesUploaded, required this.bytesDeleted, required this.bandwidthBytes, required this.transformations, })
  factory StorageDailyUsage.fromJson(Map<String, dynamic> json)
  final String date
  final int uploadsCount
  final int deletesCount
  final int bytesUploaded
  final int bytesDeleted
  final int bandwidthBytes
  final int transformations
}
```

- `StorageDailyUsage` constructor at line 770
- `StorageDailyUsage.fromJson` constructor at line 781
- `date` field at line 793
- `uploadsCount` field at line 796
- `deletesCount` field at line 799
- `bytesUploaded` field at line 802
- `bytesDeleted` field at line 805
- `bandwidthBytes` field at line 808
- `transformations` field at line 811

## StorageFile

Class from `lib/src/storage/storage_types.dart:311`.

```dart
class StorageFile {
  const StorageFile({ required this.id, required this.projectId, required this.bucketId, required this.name, required this.path, required this.mimeType, required this.sizeBytes, required this.provider, required this.cdnUrl, required this.tags, required this.metadata, required this.isPublic, required this.createdAt, required this.updatedAt, this.sizeHuman, this.checksum, this.providerId, this.providerUrl, this.thumbnailUrl, this.width, this.height, this.durationSecs, this.format, this.uploadedBy, })
  factory StorageFile.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String bucketId
  final String name
  final String path
  final String mimeType
  final int sizeBytes
  final String? sizeHuman
  final String? checksum
  final StorageProviderName provider
  final String? providerId
  final String? providerUrl
  final String cdnUrl
  final String? thumbnailUrl
  final int? width
  final int? height
  final double? durationSecs
  final String? format
  final List<String> tags
  final Map<String, dynamic> metadata
  final bool isPublic
  final String? uploadedBy
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `StorageFile` constructor at line 313
- `StorageFile.fromJson` constructor at line 341
- `id` field at line 372
- `projectId` field at line 375
- `bucketId` field at line 378
- `name` field at line 381
- `path` field at line 384
- `mimeType` field at line 387
- `sizeBytes` field at line 390
- `sizeHuman` field at line 393
- `checksum` field at line 396
- `provider` field at line 399
- `providerId` field at line 402
- `providerUrl` field at line 405
- `cdnUrl` field at line 408
- `thumbnailUrl` field at line 411
- `width` field at line 414
- `height` field at line 417
- `durationSecs` field at line 420
- `format` field at line 423
- `tags` field at line 426
- `metadata` field at line 429
- `isPublic` field at line 432
- `uploadedBy` field at line 435
- `createdAt` field at line 438
- `updatedAt` field at line 441
- `toString` method at line 444

## StorageLogAction

Enum from `lib/src/storage/storage_types.dart:118`.

```dart
enum StorageLogAction {
  upload('upload')
  delete('delete')
  download('download')
  update('update')
  access('access')
  const StorageLogAction(this.wireValue)
  final String wireValue
  static StorageLogAction fromWire(String? value)
}
```

- `upload` enumValue at line 120
- `delete` enumValue at line 123
- `download` enumValue at line 126
- `update` enumValue at line 129
- `access` enumValue at line 132
- `StorageLogAction` constructor at line 134
- `wireValue` field at line 137
- `fromWire` method at line 140

## StorageProviderConfig

Class from `lib/src/storage/storage_types.dart:713`.

```dart
class StorageProviderConfig {
  const StorageProviderConfig({ required this.id, required this.projectId, required this.provider, required this.isEnabled, required this.isDefault, required this.config, required this.createdAt, required this.updatedAt, })
  factory StorageProviderConfig.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final StorageProviderName provider
  final bool isEnabled
  final bool isDefault
  final Map<String, dynamic> config
  final String createdAt
  final String updatedAt
}
```

- `StorageProviderConfig` constructor at line 715
- `StorageProviderConfig.fromJson` constructor at line 727
- `id` field at line 741
- `projectId` field at line 744
- `provider` field at line 747
- `isEnabled` field at line 750
- `isDefault` field at line 753
- `config` field at line 757
- `createdAt` field at line 760
- `updatedAt` field at line 763

## StorageProviderName

Enum from `lib/src/storage/storage_types.dart:43`.

```dart
enum StorageProviderName {
  cloudinary('cloudinary')
  s3('s3')
  local('local')
  const StorageProviderName(this.wireValue)
  final String wireValue
  static StorageProviderName fromWire(String? value)
}
```

- `cloudinary` enumValue at line 45
- `s3` enumValue at line 48
- `local` enumValue at line 51
- `StorageProviderName` constructor at line 53
- `wireValue` field at line 56
- `fromWire` method at line 59

## StorageRealtimeEvent

Enum from `lib/src/storage/storage_types.dart:147`.

```dart
enum StorageRealtimeEvent {
  fileUploaded('file.uploaded')
  fileDeleted('file.deleted')
  const StorageRealtimeEvent(this.wireValue)
  final String wireValue
  static StorageRealtimeEvent? fromWire(String? value)
}
```

- `fileUploaded` enumValue at line 149
- `fileDeleted` enumValue at line 152
- `StorageRealtimeEvent` constructor at line 154
- `wireValue` field at line 157
- `fromWire` method at line 160

## StorageSignedToken

Class from `lib/src/storage/storage_types.dart:645`.

```dart
class StorageSignedToken {
  const StorageSignedToken({ required this.id, required this.fileId, required this.token, required this.signedUrl, required this.downloadCount, required this.ipWhitelist, required this.expiresAt, required this.isRevoked, required this.createdAt, this.maxDownloads, })
  factory StorageSignedToken.fromJson(Map<String, dynamic> json)
  final String id
  final String fileId
  final String token
  final String signedUrl
  final int? maxDownloads
  final int downloadCount
  final List<String> ipWhitelist
  final String expiresAt
  final bool isRevoked
  final String createdAt
}
```

- `StorageSignedToken` constructor at line 647
- `StorageSignedToken.fromJson` constructor at line 661
- `id` field at line 679
- `fileId` field at line 682
- `token` field at line 685
- `signedUrl` field at line 688
- `maxDownloads` field at line 691
- `downloadCount` field at line 694
- `ipWhitelist` field at line 697
- `expiresAt` field at line 700
- `isRevoked` field at line 703
- `createdAt` field at line 706

## StorageUsage

Class from `lib/src/storage/storage_types.dart:818`.

```dart
class StorageUsage {
  const StorageUsage({ required this.totalFiles, required this.totalBytes, required this.totalBuckets, required this.totalBandwidth, required this.uploadsToday, required this.bytesUploadedToday, required this.quotaUsedPercent, required this.hasUnlimitedBucket, required this.daily, this.totalBytesHuman, })
  factory StorageUsage.fromJson(Map<String, dynamic> json)
  final int totalFiles
  final int totalBytes
  final String? totalBytesHuman
  final int totalBuckets
  final int totalBandwidth
  final int uploadsToday
  final int bytesUploadedToday
  final double quotaUsedPercent
  final bool hasUnlimitedBucket
  final List<StorageDailyUsage> daily
}
```

- `StorageUsage` constructor at line 820
- `StorageUsage.fromJson` constructor at line 834
- `totalFiles` field at line 852
- `totalBytes` field at line 855
- `totalBytesHuman` field at line 858
- `totalBuckets` field at line 861
- `totalBandwidth` field at line 864
- `uploadsToday` field at line 867
- `bytesUploadedToday` field at line 870
- `quotaUsedPercent` field at line 873
- `hasUnlimitedBucket` field at line 877
- `daily` field at line 880

## StorageVisibility

Enum from `lib/src/storage/storage_types.dart:23`.

```dart
enum StorageVisibility {
  public('public')
  private('private')
  const StorageVisibility(this.wireValue)
  final String wireValue
  static StorageVisibility fromWire(String? value)
}
```

- `public` enumValue at line 25
- `private` enumValue at line 28
- `StorageVisibility` constructor at line 30
- `wireValue` field at line 33
- `fromWire` method at line 36

## StorageWebhook

Class from `lib/src/storage/storage_types.dart:968`.

```dart
class StorageWebhook {
  const StorageWebhook({ required this.id, required this.projectId, required this.name, required this.url, required this.events, required this.isActive, required this.failureCount, required this.createdAt, required this.updatedAt, this.lastFiredAt, this.lastStatus, })
  factory StorageWebhook.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String name
  final String url
  final List<StorageWebhookEvent> events
  final bool isActive
  final int failureCount
  final String? lastFiredAt
  final String? lastStatus
  final String createdAt
  final String updatedAt
}
```

- `StorageWebhook` constructor at line 970
- `StorageWebhook.fromJson` constructor at line 985
- `id` field at line 1004
- `projectId` field at line 1007
- `name` field at line 1010
- `url` field at line 1013
- `events` field at line 1016
- `isActive` field at line 1019
- `failureCount` field at line 1022
- `lastFiredAt` field at line 1025
- `lastStatus` field at line 1028
- `createdAt` field at line 1031
- `updatedAt` field at line 1034

## StorageWebhookEvent

Enum from `lib/src/storage/storage_types.dart:170`.

```dart
enum StorageWebhookEvent {
  fileUploaded('file.uploaded')
  fileDeleted('file.deleted')
  fileUpdated('file.updated')
  bucketCreated('bucket.created')
  bucketDeleted('bucket.deleted')
  const StorageWebhookEvent(this.wireValue)
  final String wireValue
  static StorageWebhookEvent? fromWire(String? value)
}
```

- `fileUploaded` enumValue at line 172
- `fileDeleted` enumValue at line 175
- `fileUpdated` enumValue at line 178
- `bucketCreated` enumValue at line 181
- `bucketDeleted` enumValue at line 184
- `StorageWebhookEvent` constructor at line 186
- `wireValue` field at line 189
- `fromWire` method at line 192

## UploadSession

Class from `lib/src/storage/storage_types.dart:450`.

```dart
class UploadSession {
  const UploadSession({ required this.id, required this.projectId, required this.bucketId, required this.fileName, required this.mimeType, required this.totalSize, required this.chunkSize, required this.totalChunks, required this.uploadedChunks, required this.receivedBytes, required this.progress, required this.status, required this.expiresAt, required this.createdAt, required this.updatedAt, this.fileId, })
  factory UploadSession.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String bucketId
  final String fileName
  final String mimeType
  final int totalSize
  final int chunkSize
  final int totalChunks
  final int uploadedChunks
  final int receivedBytes
  final double progress
  final UploadSessionStatus status
  final String? fileId
  final String expiresAt
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `UploadSession` constructor at line 452
- `UploadSession.fromJson` constructor at line 472
- `id` field at line 492
- `projectId` field at line 495
- `bucketId` field at line 498
- `fileName` field at line 501
- `mimeType` field at line 504
- `totalSize` field at line 507
- `chunkSize` field at line 510
- `totalChunks` field at line 513
- `uploadedChunks` field at line 516
- `receivedBytes` field at line 519
- `progress` field at line 522
- `status` field at line 525
- `fileId` field at line 529
- `expiresAt` field at line 532
- `createdAt` field at line 535
- `updatedAt` field at line 538
- `toString` method at line 541

## UploadSessionStatus

Enum from `lib/src/storage/storage_types.dart:66`.

```dart
enum UploadSessionStatus {
  pending('pending')
  inProgress('in_progress')
  complete('complete')
  failed('failed')
  expired('expired')
  const UploadSessionStatus(this.wireValue)
  final String wireValue
  static UploadSessionStatus fromWire(String? value)
}
```

- `pending` enumValue at line 68
- `inProgress` enumValue at line 71
- `complete` enumValue at line 74
- `failed` enumValue at line 77
- `expired` enumValue at line 80
- `UploadSessionStatus` constructor at line 82
- `wireValue` field at line 85
- `fromWire` method at line 88
