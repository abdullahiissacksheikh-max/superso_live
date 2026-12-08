import 'dart:async';
import 'dart:typed_data';

import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<StorageBucket> provisionAttachmentBucket(Superso sdk) async {
  final buckets = sdk.storage.bucket;
  final created = await buckets.create(
    const CreateBucketRequest(
      name: 'Attachments',
      provider: StorageProviderName.local,
      visibility: StorageVisibility.private,
      quotaBytes: 5000000,
    ),
  );
  await buckets.list();
  await buckets.get(created.data.id);
  final updated = await buckets.update(
    created.data.id,
    const UpdateBucketRequest(
      allowedTypes: ['text/plain'],
      makeUnlimited: true,
    ),
  );
  return updated.data;
}

Future<ApiResponse<StorageActionResult>> removeAttachmentBucket(
  Superso sdk,
  String bucketId,
) =>
    sdk.storage.bucket.delete(bucketId);

Future<({StorageFile file, ListFilesResult page})> uploadAttachment(
  Superso sdk,
  String bucketId,
  Uint8List bytes,
  String filename,
) async {
  final files = sdk.storage.file;
  final uploaded = await files.upload(
    bytes: bytes,
    filename: filename,
    options: UploadFileOptions(
      bucketId: bucketId,
      path: 'attachments',
      visibility: StorageVisibility.private,
      metadata: const {'category': 'document'},
      tags: const ['project', 'attachment'],
    ),
  );
  final file = await files.get(uploaded.data.id);
  final page = await files.list(bucketId, limit: 25, offset: 0);
  return (file: file.data, page: page.data);
}

Future<ApiResponse<StorageActionResult>> removeAttachment(
  Superso sdk,
  String fileId,
) =>
    sdk.storage.file.delete(fileId);

Future<Uint8List> downloadAttachment(Superso sdk, StorageFile file) =>
    sdk.storage.file.download(file);

Future<UploadSession> startAttachmentSession(
  Superso sdk, {
  required String bucketId,
  required String filename,
  required int totalSize,
  required int chunkSize,
}) async {
  final result = await sdk.storage.uploads.create(
    bucketId: bucketId,
    fileName: filename,
    mimeType: inferMimeType(filename),
    totalSize: totalSize,
    chunkSize: chunkSize,
  );
  return result.data;
}

Future<UploadSession> readAttachmentSession(
    Superso sdk, String sessionId) async {
  final response = await sdk.storage.uploads.status(sessionId);
  return response.data;
}

Stream<UploadSession> watchAttachmentSession(
  Superso sdk,
  String sessionId, {
  Duration interval = const Duration(seconds: 2),
}) =>
    sdk.storage.uploads.watch(sessionId, interval: interval);

Future<void> Function() watchAttachmentEvents(
  Superso sdk, {
  required void Function(StorageFile) onUploaded,
  required void Function(StorageFile) onDeleted,
}) {
  final uploaded = sdk.storage.onUploaded.listen(onUploaded);
  final deleted = sdk.storage.onDeleted.listen(onDeleted);
  return () async {
    await uploaded.cancel();
    await deleted.cancel();
  };
}

Future<void> closeAttachmentEvents(Superso sdk) =>
    sdk.storage.disconnectRealtime();
