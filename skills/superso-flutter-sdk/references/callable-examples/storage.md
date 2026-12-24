# storage callable examples

## BucketError.BucketError

Published `lib/src/storage/storage_errors.dart:32`; [BucketError.BucketError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
BucketError(message, status, details);
```

## BucketModule.BucketModule

Published `lib/src/storage/storage_module.dart:190`; [BucketModule.BucketModule declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
BucketModule(_client);
```

## BucketModule.create

Published `lib/src/storage/storage_module.dart:197`; [BucketModule.create declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.create(request);
```

## BucketModule.list

Published `lib/src/storage/storage_module.dart:214`; [BucketModule.list declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list();
```

## BucketModule.get

Published `lib/src/storage/storage_module.dart:228`; [BucketModule.get declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(bucketId);
```

## BucketModule.update

Published `lib/src/storage/storage_module.dart:239`; [BucketModule.update declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.update(bucketId, request);
```

## BucketModule.delete

Published `lib/src/storage/storage_module.dart:254`; [BucketModule.delete declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delete(bucketId);
```

## ChunkedUploadModule.ChunkedUploadModule

Published `lib/src/storage/storage_module.dart:450`; [ChunkedUploadModule.ChunkedUploadModule declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ChunkedUploadModule(_client);
```

## ChunkedUploadModule.create

Published `lib/src/storage/storage_module.dart:457`; [ChunkedUploadModule.create declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.create(bucketId: bucketId, fileName: fileName, mimeType: mimeType, totalSize: totalSize, chunkSize: chunkSize, path: path, tags: tags, metadata: metadata);
```

## ChunkedUploadModule.status

Published `lib/src/storage/storage_module.dart:494`; [ChunkedUploadModule.status declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.status(uploadId);
```

## ChunkedUploadModule.putPart

Published `lib/src/storage/storage_module.dart:505`; [ChunkedUploadModule.putPart declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.putPart(uploadId, index, bytes);
```

## ChunkedUploadModule.complete

Published `lib/src/storage/storage_module.dart:521`; [ChunkedUploadModule.complete declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.complete(uploadId);
```

## ChunkedUploadModule.abort

Published `lib/src/storage/storage_module.dart:531`; [ChunkedUploadModule.abort declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.abort(uploadId);
```

## ChunkedUploadModule.watch

Published `lib/src/storage/storage_module.dart:546`; [ChunkedUploadModule.watch declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.watch(uploadId, interval: interval);
```

## CloudinaryConfig.CloudinaryConfig

Published `lib/src/storage/storage_types.dart:617`; [CloudinaryConfig.CloudinaryConfig declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CloudinaryConfig(cloudName: cloudName, uploadPreset: uploadPreset);
```

## CloudinaryConfig.CloudinaryConfig.fromJson

Published `lib/src/storage/storage_types.dart:620`; [CloudinaryConfig.CloudinaryConfig.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CloudinaryConfig.fromJson(json);
```

## CloudinaryConfig.toJson

Published `lib/src/storage/storage_types.dart:633`; [CloudinaryConfig.toJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## CreateBucketRequest.CreateBucketRequest

Published `lib/src/storage/storage_module.dart:31`; [CreateBucketRequest.CreateBucketRequest declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CreateBucketRequest(name: name, provider: provider, description: description, visibility: visibility, maxFileSize: maxFileSize, allowedTypes: allowedTypes, quotaBytes: quotaBytes, retentionDays: retentionDays);
```

## CreateBucketRequest.toJson

Published `lib/src/storage/storage_module.dart:67`; [CreateBucketRequest.toJson declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## FileModule.FileModule

Published `lib/src/storage/storage_module.dart:278`; [FileModule.FileModule declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FileModule(_client);
```

## FileModule.upload

Published `lib/src/storage/storage_module.dart:309`; [FileModule.upload declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.upload(bytes: bytes, filename: filename, options: options, contentType: contentType);
```

## FileModule.list

Published `lib/src/storage/storage_module.dart:344`; [FileModule.list declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list(bucketId, limit: limit, offset: offset);
```

## FileModule.get

Published `lib/src/storage/storage_module.dart:364`; [FileModule.get declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(fileId);
```

## FileModule.delete

Published `lib/src/storage/storage_module.dart:378`; [FileModule.delete declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delete(fileId);
```

## FileModule.download

Published `lib/src/storage/storage_module.dart:397`; [FileModule.download declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.download(file);
```

## FileModule.createToken

Published `lib/src/storage/storage_module.dart:422`; [FileModule.createToken declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createToken(fileId, expiresIn: expiresIn, maxDownloads: maxDownloads, ipWhitelist: ipWhitelist);
```

## ListFilesResult.ListFilesResult

Published `lib/src/storage/storage_types.dart:550`; [ListFilesResult.ListFilesResult declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ListFilesResult(files: files, total: total, limit: limit, offset: offset);
```

## ListFilesResult.ListFilesResult.fromJson

Published `lib/src/storage/storage_types.dart:558`; [ListFilesResult.ListFilesResult.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ListFilesResult.fromJson(json);
```

## ListFilesResult.toString

Published `lib/src/storage/storage_types.dart:582`; [ListFilesResult.toString declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## MultipartError.MultipartError

Published `lib/src/storage/storage_errors.dart:82`; [MultipartError.MultipartError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
MultipartError(message, status, details);
```

## QuotaExceededError.QuotaExceededError

Published `lib/src/storage/storage_errors.dart:68`; [QuotaExceededError.QuotaExceededError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
QuotaExceededError(message, details);
```

## StorageActionResult.StorageActionResult

Published `lib/src/storage/storage_types.dart:590`; [StorageActionResult.StorageActionResult declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageActionResult(success: success, message: message);
```

## StorageActionResult.StorageActionResult.fromJson

Published `lib/src/storage/storage_types.dart:593`; [StorageActionResult.StorageActionResult.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageActionResult.fromJson(json);
```

## StorageActionResult.toString

Published `lib/src/storage/storage_types.dart:606`; [StorageActionResult.toString declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StorageActivityLog.StorageActivityLog

Published `lib/src/storage/storage_types.dart:889`; [StorageActivityLog.StorageActivityLog declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageActivityLog(id: id, projectId: projectId, actorType: actorType, action: action, resourceType: resourceType, resourceId: resourceId, status: status, createdAt: createdAt, bucketId: bucketId, fileId: fileId, actorId: actorId, ipAddress: ipAddress, errorMessage: errorMessage);
```

## StorageActivityLog.StorageActivityLog.fromJson

Published `lib/src/storage/storage_types.dart:906`; [StorageActivityLog.StorageActivityLog.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageActivityLog.fromJson(json);
```

## StorageActorType.StorageActorType

Published `lib/src/storage/storage_types.dart:105`; [StorageActorType.StorageActorType declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageActorType(wireValue);
```

## StorageActorType.fromWire

Published `lib/src/storage/storage_types.dart:111`; [StorageActorType.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StorageBucket.StorageBucket

Published `lib/src/storage/storage_types.dart:209`; [StorageBucket.StorageBucket declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageBucket(id: id, projectId: projectId, name: name, visibility: visibility, maxFileSize: maxFileSize, allowedTypes: allowedTypes, isUnlimited: isUnlimited, usedBytes: usedBytes, usedPercent: usedPercent, fileCount: fileCount, provider: provider, isActive: isActive, createdAt: createdAt, updatedAt: updatedAt, description: description, quotaBytes: quotaBytes, retentionDays: retentionDays);
```

## StorageBucket.StorageBucket.fromJson

Published `lib/src/storage/storage_types.dart:230`; [StorageBucket.StorageBucket.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageBucket.fromJson(json);
```

## StorageBucket.toString

Published `lib/src/storage/storage_types.dart:305`; [StorageBucket.toString declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StorageDailyUsage.StorageDailyUsage

Published `lib/src/storage/storage_types.dart:770`; [StorageDailyUsage.StorageDailyUsage declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageDailyUsage(date: date, uploadsCount: uploadsCount, deletesCount: deletesCount, bytesUploaded: bytesUploaded, bytesDeleted: bytesDeleted, bandwidthBytes: bandwidthBytes, transformations: transformations);
```

## StorageDailyUsage.StorageDailyUsage.fromJson

Published `lib/src/storage/storage_types.dart:781`; [StorageDailyUsage.StorageDailyUsage.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageDailyUsage.fromJson(json);
```

## StorageError.StorageError

Published `lib/src/storage/storage_errors.dart:20`; [StorageError.StorageError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageError(message, status: status, code: code, details: details);
```

## StorageFile.StorageFile

Published `lib/src/storage/storage_types.dart:313`; [StorageFile.StorageFile declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageFile(id: id, projectId: projectId, bucketId: bucketId, name: name, path: path, mimeType: mimeType, sizeBytes: sizeBytes, provider: provider, cdnUrl: cdnUrl, tags: tags, metadata: metadata, isPublic: isPublic, createdAt: createdAt, updatedAt: updatedAt, sizeHuman: sizeHuman, checksum: checksum, providerId: providerId, providerUrl: providerUrl, thumbnailUrl: thumbnailUrl, width: width, height: height, durationSecs: durationSecs, format: format, uploadedBy: uploadedBy);
```

## StorageFile.StorageFile.fromJson

Published `lib/src/storage/storage_types.dart:341`; [StorageFile.StorageFile.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageFile.fromJson(json);
```

## StorageFile.toString

Published `lib/src/storage/storage_types.dart:444`; [StorageFile.toString declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StorageLogAction.StorageLogAction

Published `lib/src/storage/storage_types.dart:134`; [StorageLogAction.StorageLogAction declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageLogAction(wireValue);
```

## StorageLogAction.fromWire

Published `lib/src/storage/storage_types.dart:140`; [StorageLogAction.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StorageModule.StorageModule

Published `lib/src/storage/storage_module.dart:609`; [StorageModule.StorageModule declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageModule(client);
```

## StorageModule.events

Published `lib/src/storage/storage_module.dart:638`; [StorageModule.events declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.events;
```

## StorageModule.onUploaded

Published `lib/src/storage/storage_module.dart:642`; [StorageModule.onUploaded declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onUploaded;
```

## StorageModule.onDeleted

Published `lib/src/storage/storage_module.dart:647`; [StorageModule.onDeleted declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.onDeleted;
```

## StorageModule.disconnectRealtime

Published `lib/src/storage/storage_module.dart:652`; [StorageModule.disconnectRealtime declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.disconnectRealtime();
```

## StorageModule.dispose

Published `lib/src/storage/storage_module.dart:655`; [StorageModule.dispose declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.dispose();
```

## StorageProviderConfig.StorageProviderConfig

Published `lib/src/storage/storage_types.dart:715`; [StorageProviderConfig.StorageProviderConfig declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageProviderConfig(id: id, projectId: projectId, provider: provider, isEnabled: isEnabled, isDefault: isDefault, config: config, createdAt: createdAt, updatedAt: updatedAt);
```

## StorageProviderConfig.StorageProviderConfig.fromJson

Published `lib/src/storage/storage_types.dart:727`; [StorageProviderConfig.StorageProviderConfig.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageProviderConfig.fromJson(json);
```

## StorageProviderError.StorageProviderError

Published `lib/src/storage/storage_errors.dart:57`; [StorageProviderError.StorageProviderError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageProviderError(message, status, details);
```

## StorageProviderName.StorageProviderName

Published `lib/src/storage/storage_types.dart:53`; [StorageProviderName.StorageProviderName declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageProviderName(wireValue);
```

## StorageProviderName.fromWire

Published `lib/src/storage/storage_types.dart:59`; [StorageProviderName.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StorageRealtimeEvent.StorageRealtimeEvent

Published `lib/src/storage/storage_types.dart:154`; [StorageRealtimeEvent.StorageRealtimeEvent declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageRealtimeEvent(wireValue);
```

## StorageRealtimeEvent.fromWire

Published `lib/src/storage/storage_types.dart:160`; [StorageRealtimeEvent.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StorageRealtimeMessage.StorageRealtimeMessage

Published `lib/src/storage/storage_module.dart:571`; [StorageRealtimeMessage.StorageRealtimeMessage declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageRealtimeMessage(event: event, file: file);
```

## StorageRealtimeMessage.toString

Published `lib/src/storage/storage_module.dart:580`; [StorageRealtimeMessage.toString declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StorageSignedToken.StorageSignedToken

Published `lib/src/storage/storage_types.dart:647`; [StorageSignedToken.StorageSignedToken declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageSignedToken(id: id, fileId: fileId, token: token, signedUrl: signedUrl, downloadCount: downloadCount, ipWhitelist: ipWhitelist, expiresAt: expiresAt, isRevoked: isRevoked, createdAt: createdAt, maxDownloads: maxDownloads);
```

## StorageSignedToken.StorageSignedToken.fromJson

Published `lib/src/storage/storage_types.dart:661`; [StorageSignedToken.StorageSignedToken.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageSignedToken.fromJson(json);
```

## StorageUsage.StorageUsage

Published `lib/src/storage/storage_types.dart:820`; [StorageUsage.StorageUsage declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageUsage(totalFiles: totalFiles, totalBytes: totalBytes, totalBuckets: totalBuckets, totalBandwidth: totalBandwidth, uploadsToday: uploadsToday, bytesUploadedToday: bytesUploadedToday, quotaUsedPercent: quotaUsedPercent, hasUnlimitedBucket: hasUnlimitedBucket, daily: daily, totalBytesHuman: totalBytesHuman);
```

## StorageUsage.StorageUsage.fromJson

Published `lib/src/storage/storage_types.dart:834`; [StorageUsage.StorageUsage.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageUsage.fromJson(json);
```

## StorageVisibility.StorageVisibility

Published `lib/src/storage/storage_types.dart:30`; [StorageVisibility.StorageVisibility declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageVisibility(wireValue);
```

## StorageVisibility.fromWire

Published `lib/src/storage/storage_types.dart:36`; [StorageVisibility.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StorageWebhook.StorageWebhook

Published `lib/src/storage/storage_types.dart:970`; [StorageWebhook.StorageWebhook declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageWebhook(id: id, projectId: projectId, name: name, url: url, events: events, isActive: isActive, failureCount: failureCount, createdAt: createdAt, updatedAt: updatedAt, lastFiredAt: lastFiredAt, lastStatus: lastStatus);
```

## StorageWebhook.StorageWebhook.fromJson

Published `lib/src/storage/storage_types.dart:985`; [StorageWebhook.StorageWebhook.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageWebhook.fromJson(json);
```

## StorageWebhookEvent.StorageWebhookEvent

Published `lib/src/storage/storage_types.dart:186`; [StorageWebhookEvent.StorageWebhookEvent declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StorageWebhookEvent(wireValue);
```

## StorageWebhookEvent.fromWire

Published `lib/src/storage/storage_types.dart:192`; [StorageWebhookEvent.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## UpdateBucketRequest.UpdateBucketRequest

Published `lib/src/storage/storage_module.dart:87`; [UpdateBucketRequest.UpdateBucketRequest declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UpdateBucketRequest(name: name, description: description, visibility: visibility, maxFileSize: maxFileSize, allowedTypes: allowedTypes, quotaBytes: quotaBytes, makeUnlimited: makeUnlimited, retentionDays: retentionDays, provider: provider, isActive: isActive);
```

## UpdateBucketRequest.toJson

Published `lib/src/storage/storage_module.dart:131`; [UpdateBucketRequest.toJson declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## UploadError.UploadError

Published `lib/src/storage/storage_errors.dart:43`; [UploadError.UploadError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UploadError(message, status, details);
```

## UploadFileOptions.UploadFileOptions

Published `lib/src/storage/storage_module.dart:151`; [UploadFileOptions.UploadFileOptions declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UploadFileOptions(bucketId: bucketId, path: path, visibility: visibility, metadata: metadata, tags: tags);
```

## UploadFileOptions.toFields

Published `lib/src/storage/storage_module.dart:175`; [UploadFileOptions.toFields declaration](../api/storage/storage_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toFields();
```

## UploadSession.UploadSession

Published `lib/src/storage/storage_types.dart:452`; [UploadSession.UploadSession declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UploadSession(id: id, projectId: projectId, bucketId: bucketId, fileName: fileName, mimeType: mimeType, totalSize: totalSize, chunkSize: chunkSize, totalChunks: totalChunks, uploadedChunks: uploadedChunks, receivedBytes: receivedBytes, progress: progress, status: status, expiresAt: expiresAt, createdAt: createdAt, updatedAt: updatedAt, fileId: fileId);
```

## UploadSession.UploadSession.fromJson

Published `lib/src/storage/storage_types.dart:472`; [UploadSession.UploadSession.fromJson declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UploadSession.fromJson(json);
```

## UploadSession.toString

Published `lib/src/storage/storage_types.dart:541`; [UploadSession.toString declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## UploadSessionStatus.UploadSessionStatus

Published `lib/src/storage/storage_types.dart:82`; [UploadSessionStatus.UploadSessionStatus declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UploadSessionStatus(wireValue);
```

## UploadSessionStatus.fromWire

Published `lib/src/storage/storage_types.dart:88`; [UploadSessionStatus.fromWire declaration](../api/storage/storage_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## bucketError

Published `lib/src/storage/storage_errors.dart:144`; [bucketError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
bucketError(message, status, details);
```

## providerError

Published `lib/src/storage/storage_errors.dart:152`; [providerError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
providerError(message, status, details);
```

## uploadError

Published `lib/src/storage/storage_errors.dart:148`; [uploadError declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
uploadError(message, status, details);
```

## withStorageErrors

Published `lib/src/storage/storage_errors.dart:109`; [withStorageErrors declaration](../api/storage/storage_errors.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
withStorageErrors(operation, errorFactory);
```
