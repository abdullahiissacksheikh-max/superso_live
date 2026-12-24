import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/storage.dart';

const _base = 'https://superso.example.invalid/v1';
const _bucketId = 'bucket/one';
const _fileId = 'file one';
const _uploadId = 'upload/one';
const _cdn = 'https://cdn.example.invalid/report.txt';
const _bucketPath = '/storage/buckets/bucket%2Fone';
const _filePath = '/storage/files/file%20one';
const _uploadPath = '/storage/uploads/upload%2Fone';
const _bucket = <String, dynamic>{
  'id': _bucketId,
  'name': 'Attachments',
  'provider': 'local',
  'visibility': 'private',
};
const _file = <String, dynamic>{
  'id': _fileId,
  'bucket_id': _bucketId,
  'name': 'report.txt',
  'cdn_url': _cdn,
};

typedef _Call = ({
  String method,
  String path,
  Object? body,
  Object? data,
  int status,
  bool multipart,
});

_Call _call(
  String method,
  String path, {
  Object? body,
  Object? data,
  int status = 200,
  bool multipart = false,
}) =>
    (
      method: method,
      path: path,
      body: body,
      data: data,
      status: status,
      multipart: multipart,
    );

Superso _fixture(List<_Call> calls) {
  var index = 0;
  final transport = MockClient((request) async {
    final expected = calls[index++];
    expect(request.url.toString(), '$_base${expected.path}');
    expect(request.method, expected.method);
    expect(request.headers['x-api-key'], 'fixture-key');
    expect(request.headers['authorization'], 'Bearer fixture-token');
    final contentType = request.headers['content-type'];
    if (expected.multipart) {
      expect(contentType, startsWith('multipart/form-data; boundary='));
      final body = request.body;
      for (final part in <String, String>{
        'bucket_id': _bucketId,
        'path': 'attachments',
        'visibility': 'private',
        'metadata': '{"category":"document"}',
        // 0.8.0 fix: tags are comma-joined (0.7.0 sent a JSON array string).
        'tags': 'project,attachment',
      }.entries) {
        expect(body, contains('name="${part.key}"\r\n\r\n${part.value}'));
      }
      expect(body, contains('name="file"; filename="report.txt"'));
      expect(body, contains('content-type: text/plain'));
      expect(body, contains('\r\n\r\nfixture\r\n'));
    } else {
      expect(contentType, 'application/json');
      expect(
        request.body.isEmpty ? null : jsonDecode(request.body),
        expected.body,
      );
    }
    if (expected.status == 204) return http.Response('', 204);
    return http.Response(
      jsonEncode(
        expected.status < 400
            ? {'success': true, 'message': '', 'data': expected.data}
            : expected.data,
      ),
      expected.status,
      headers: {'content-type': 'application/json'},
    );
  });
  final sdk = Superso(
    baseUrl: _base,
    httpClient: SupersoHttpClient(
      SupersoConfig(
        baseUrl: _base,
        apiKey: 'fixture-key',
        accessToken: 'fixture-token',
        retryPolicy: RetryPolicy.none,
      ),
      httpClient: transport,
    ),
  );
  addTearDown(() async {
    await sdk.dispose();
    transport.close();
    expect(index, calls.length);
  });
  return sdk;
}

class _SocketPeer {
  _SocketPeer(this.requestUri, this.socket) {
    socket.listen(
      (frame) {
        if (!firstFrame.isCompleted) firstFrame.complete(frame);
      },
      onDone: closed.complete,
    );
  }

  final Uri requestUri;
  final WebSocket socket;
  final firstFrame = Completer<dynamic>();
  final closed = Completer<void>();
}

void main() {
  test('all storage REST operations encode requests and decode results',
      () async {
    const session = <String, dynamic>{'id': _uploadId, 'status': 'pending'};
    final sdk = _fixture([
      _call('POST', '/storage/buckets',
          body: {
            'name': 'Attachments',
            'provider': 'local',
            'visibility': 'private',
            'quota_bytes': 5000000,
          },
          data: _bucket),
      _call('GET', '/storage/buckets', data: [_bucket]),
      _call('GET', _bucketPath, data: _bucket),
      _call('PATCH', _bucketPath, body: {
        'allowed_types': ['text/plain'],
        'quota_bytes': null,
      }, data: {
        ..._bucket,
        'is_unlimited': true
      }),
      _call('POST', '/storage/files/upload', data: _file, multipart: true),
      _call('GET', _filePath, data: _file),
      _call('GET', '$_bucketPath/files?limit=25&offset=0', data: {
        'files': [_file],
        'total': 1,
        'limit': 25,
        'offset': 0,
      }),
      _call('POST', '/storage/uploads',
          body: {
            'bucket_id': _bucketId,
            'file_name': 'report.txt',
            'mime_type': 'text/plain',
            'total_size': 1000,
            'chunk_size': 100,
          },
          data: session),
      _call('GET', _uploadPath, data: session),
      _call('GET', _uploadPath,
          data: {...session, 'status': 'in_progress', 'progress': 0.5}),
      _call('GET', _uploadPath,
          data: {...session, 'status': 'complete', 'progress': 1}),
      _call('DELETE', _filePath, status: 204),
      _call('DELETE', _bucketPath, data: {'success': true}),
    ]);
    final bucket = await provisionAttachmentBucket(sdk);
    expect(bucket.id, _bucketId);
    expect(bucket.isUnlimited, isTrue);
    final stored = await uploadAttachment(
      sdk,
      bucket.id,
      Uint8List.fromList(utf8.encode('fixture')),
      'report.txt',
    );
    expect(stored.file.cdnUrl, _cdn);
    expect(stored.page.files.single.id, _fileId);
    final sessionInfo = await startAttachmentSession(
      sdk,
      bucketId: bucket.id,
      filename: 'report.txt',
      totalSize: 1000,
      chunkSize: 100,
    );
    expect((await readAttachmentSession(sdk, sessionInfo.id)).status,
        UploadSessionStatus.pending);
    final updates = await watchAttachmentSession(
      sdk,
      sessionInfo.id,
      interval: Duration.zero,
    ).toList();
    expect(updates.map((item) => item.status),
        [UploadSessionStatus.inProgress, UploadSessionStatus.complete]);
    expect(updates.map((item) => item.progress), [0.5, 1]);
    expect((await removeAttachment(sdk, _fileId)).data.success, isTrue);
    expect((await removeAttachmentBucket(sdk, _bucketId)).data.success, isTrue);
  });

  test('local validation and status-based error mapping are distinct',
      () async {
    final sdk = _fixture([
      _call('GET', _filePath, status: 413, data: {'message': 'full'}),
      _call('GET', _filePath, status: 415, data: {'message': 'bad media'}),
      _call('GET', _bucketPath, status: 404, data: {'message': 'missing'}),
      _call('GET', _filePath, status: 401, data: {'message': 'unauthorized'}),
    ]);
    final files = sdk.storage.file;
    expect(
      () => files.upload(
        bytes: Uint8List(0),
        filename: 'report.txt',
        options: const UploadFileOptions(bucketId: _bucketId),
      ),
      throwsA(isA<ValidationError>()),
    );
    expect(
      () => sdk.storage.uploads.create(
        bucketId: _bucketId,
        fileName: 'report.txt',
        mimeType: 'text/plain',
        totalSize: 10,
        chunkSize: 0,
      ),
      throwsA(isA<ValidationError>()),
    );
    await expectLater(files.get(_fileId), throwsA(isA<QuotaExceededError>()));
    await expectLater(files.get(_fileId), throwsA(isA<MultipartError>()));
    await expectLater(
      sdk.storage.bucket.get(_bucketId),
      throwsA(isA<BucketError>().having((err) => err.status, 'status', 404)),
    );
    await expectLater(files.get(_fileId), throwsA(isA<AuthenticationError>()));
  });

  test('direct CDN download uses no shared client or credentials', () async {
    final sdk = _fixture([]);
    final file = StorageFile.fromJson(_file);
    var count = 0;
    Future<Uint8List> download(int status) => http.runWithClient(
          () => downloadAttachment(sdk, file),
          () => MockClient((request) async {
            count++;
            expect(request.method, 'GET');
            expect(request.url.toString(), _cdn);
            expect(request.headers, isEmpty);
            return http.Response.bytes([1, 2, 3], status);
          }),
        );
    expect(await download(200), [1, 2, 3]);
    await expectLater(
      download(403),
      throwsA(isA<UploadError>().having((err) => err.status, 'status', 403)),
    );
    expect(count, 2);
  });

  test('storage socket opens on getter, dispatches, reconnects and cleans up',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final peers = StreamController<_SocketPeer>();
    final incoming = StreamIterator(peers.stream);
    final serve = server.listen((request) async {
      final socket = await WebSocketTransformer.upgrade(request);
      peers.add(_SocketPeer(request.uri, socket));
    });
    final sdk = Superso(
      baseUrl: 'http://127.0.0.1:${server.port}/v1',
      apiKey: 'fixture & key',
      accessToken: 'fixture token',
    );
    addTearDown(() async {
      await sdk.dispose();
      await serve.cancel();
      await incoming.cancel();
      await peers.close();
      await server.close(force: true);
    });

    final events = sdk.storage.events;
    expect(await incoming.moveNext().timeout(const Duration(seconds: 5)), true);
    final first = incoming.current;
    expect(first.requestUri.path, '/v1/realtime');
    expect(first.requestUri.queryParameters,
        {'api_key': 'fixture & key', 'token': 'fixture token'});
    expect(jsonDecode(await first.firstFrame.future as String),
        {'type': 'subscribe', 'channel': 'storage'});

    final uploaded = Completer<StorageFile>();
    final deleted = Completer<StorageFile>();
    final seen = <StorageRealtimeEvent>[];
    final all = events.listen((message) => seen.add(message.event));
    final stop = watchAttachmentEvents(
      sdk,
      onUploaded: uploaded.complete,
      onDeleted: deleted.complete,
    );
    addTearDown(all.cancel);
    addTearDown(stop);

    first.socket.add([1, 2]);
    first.socket.add('malformed');
    first.socket.add(jsonEncode({'event': 'file.updated', 'data': _file}));
    first.socket.add(jsonEncode({'event': 'file.uploaded', 'data': 'bad'}));
    first.socket.add(jsonEncode({'event': 'file.uploaded', 'data': _file}));
    first.socket.add(jsonEncode({
      'type': 'event',
      'channel': 'other',
      'event': 'file.deleted',
      'data': _file,
    }));
    expect((await uploaded.future).id, _fileId);
    expect((await deleted.future).id, _fileId);
    expect(seen,
        [StorageRealtimeEvent.fileUploaded, StorageRealtimeEvent.fileDeleted]);

    sdk.setAccessToken('refreshed fixture');
    await first.socket.close();
    expect(await incoming.moveNext().timeout(const Duration(seconds: 5)), true);
    final second = incoming.current;
    expect(second.requestUri.queryParameters['token'], 'refreshed fixture');
    expect(jsonDecode(await second.firstFrame.future as String),
        {'type': 'subscribe', 'channel': 'storage'});
    await stop();
    await all.cancel();
    await closeAttachmentEvents(sdk);
    await second.closed.future.timeout(const Duration(seconds: 5));
  });
}
