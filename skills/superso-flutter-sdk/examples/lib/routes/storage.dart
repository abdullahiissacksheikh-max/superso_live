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

/// DELETE /storage/uploads/:uploadId
Future<ApiResponse<UploadSession>> chunkedUploadModuleAbort(
        ChunkedUploadModule receiver, String uploadId) =>
    receiver.abort(uploadId);

/// POST /storage/uploads/:uploadId/complete
Future<ApiResponse<UploadSession>> chunkedUploadModuleComplete(
        ChunkedUploadModule receiver, String uploadId) =>
    receiver.complete(uploadId);

/// POST /storage/uploads
Future<ApiResponse<UploadSession>> chunkedUploadModuleCreate(
  ChunkedUploadModule receiver, {
  required String bucketId,
  required String fileName,
  required String mimeType,
  required int totalSize,
  required int chunkSize,
  String? path,
  List<String>? tags,
  Map<String, dynamic>? metadata,
}) =>
    receiver.create(
        bucketId: bucketId,
        fileName: fileName,
        mimeType: mimeType,
        totalSize: totalSize,
        chunkSize: chunkSize,
        path: path,
        tags: tags,
        metadata: metadata);

/// PUT /storage/uploads/:uploadId/parts/:index
Future<ApiResponse<UploadSession>> chunkedUploadModulePutPart(
        ChunkedUploadModule receiver,
        String uploadId,
        int index,
        Uint8List bytes) =>
    receiver.putPart(uploadId, index, bytes);

/// GET /storage/uploads/:uploadId
Future<ApiResponse<UploadSession>> chunkedUploadModuleStatus(
        ChunkedUploadModule receiver, String uploadId) =>
    receiver.status(uploadId);

/// POST /storage/files/:fileId/tokens
Future<ApiResponse<StorageSignedToken>> fileModuleCreateToken(
  FileModule receiver,
  String fileId, {
  int expiresIn = 3600,
  int? maxDownloads,
  List<String>? ipWhitelist,
}) =>
    receiver.createToken(fileId,
        expiresIn: expiresIn,
        maxDownloads: maxDownloads,
        ipWhitelist: ipWhitelist);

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
