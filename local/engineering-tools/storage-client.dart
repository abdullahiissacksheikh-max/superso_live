import 'dart:io';
import 'dart:typed_data';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test('resume across Flutter instances on loopback', () async {
    final url = Platform.environment['STORAGE_TEST_HTTP']!;
    expect(url, matches(RegExp(r'^http://127\.0\.0\.1:\d+/v1$')));
    Superso client() => Superso(baseUrl: url, apiKey: 'author');
    final a = client();
    final b = client();
    addTearDown(a.dispose);
    addTearDown(b.dispose);
    final first = a.storage.uploads;
    final id = (await first.create(
      bucketId: Platform.environment['STORAGE_TEST_BUCKET']!,
      fileName: 'flutter.txt',
      mimeType: 'text/plain',
      totalSize: 5,
      chunkSize: 3,
      tags: ['one,two'],
      metadata: {'source': 'flutter'},
    )).data.id;
    await first.putPart(id, 0, Uint8List.fromList([97, 98, 99]));
    final resumed = b.storage.uploads;
    final status = (await resumed.status(id)).data;
    expect(status.uploadedChunks, 1);
    expect(status.fileId, isNull);
    await resumed.putPart(id, 1, Uint8List.fromList([100, 101]));
    final result = (await resumed.complete(id)).data;
    expect(result.progress, 100);
    expect((await resumed.complete(id)).data.fileId, result.fileId);
    final file = (await b.storage.file.get(result.fileId!)).data;
    expect(file.metadata, {'source': 'flutter'});
    expect(file.tags, ['one,two']);
    await File(Platform.environment['STORAGE_RESULT']!).writeAsString(file.id);
  });
}
