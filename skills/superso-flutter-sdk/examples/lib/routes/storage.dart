// Generated from shipped declarations. See scripts/render.py.
import 'dart:typed_data';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// POST /storage/buckets
Future<ApiResponse<StorageBucket>> bucketModuleCreate(
        BucketModule receiver, CreateBucketRequest request) =>
    receiver.create(request);

/// DELETE /storage/buckets/:bucketId
Future<ApiResponse<StorageActionResult>> bucketModuleDelete(
        BucketModule receiver, String bucketId) =>
    receiver.delete(bucketId);

/// GET /storage/buckets/:bucketId
Future<ApiResponse<StorageBucket>> bucketModuleGet(
        BucketModule receiver, String bucketId) =>
    receiver.get(bucketId);

/// GET /storage/buckets
Future<ApiResponse<List<StorageBucket>>> bucketModuleList(
        BucketModule receiver) =>
    receiver.list();

/// PATCH /storage/buckets/:bucketId
Future<ApiResponse<StorageBucket>> bucketModuleUpdate(
  BucketModule receiver,
  String bucketId,
  UpdateBucketRequest request,
) =>
    receiver.update(bucketId, request);

/// POST /storage/uploads
Future<ApiResponse<UploadSession>> chunkedUploadModuleCreate(
  ChunkedUploadModule receiver, {
  required String bucketId,
  required String fileName,
  required String mimeType,
  required int totalSize,
  required int chunkSize,
}) =>
    receiver.create(
        bucketId: bucketId,
        fileName: fileName,
        mimeType: mimeType,
        totalSize: totalSize,
        chunkSize: chunkSize);

/// GET /storage/uploads/:uploadId
Future<ApiResponse<UploadSession>> chunkedUploadModuleStatus(
        ChunkedUploadModule receiver, String uploadId) =>
    receiver.status(uploadId);

/// DELETE /storage/files/:fileId
Future<ApiResponse<StorageActionResult>> fileModuleDelete(
        FileModule receiver, String fileId) =>
    receiver.delete(fileId);

/// GET Uri.parse(file.cdnUrl)
Future<Uint8List> fileModuleDownload(FileModule receiver, StorageFile file) =>
    receiver.download(file);

/// GET /storage/files/:fileId
Future<ApiResponse<StorageFile>> fileModuleGet(
        FileModule receiver, String fileId) =>
    receiver.get(fileId);

/// GET /storage/buckets/:bucketId/files
Future<ApiResponse<ListFilesResult>> fileModuleList(
  FileModule receiver,
  String bucketId, {
  int? limit,
  int? offset,
}) =>
    receiver.list(bucketId, limit: limit, offset: offset);

/// POST /storage/files/upload
Future<ApiResponse<StorageFile>> fileModuleUpload(
  FileModule receiver, {
  required Uint8List bytes,
  required String filename,
  required UploadFileOptions options,
  String? contentType,
}) =>
    receiver.upload(
        bytes: bytes,
        filename: filename,
        options: options,
        contentType: contentType);
