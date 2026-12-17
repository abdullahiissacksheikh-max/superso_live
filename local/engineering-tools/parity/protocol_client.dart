import 'dart:convert';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test('native URL consumer', () async {
    final input = (jsonDecode(Platform.environment['PROTOCOL_INPUT']!) as Map)
        .cast<String, String>();
    final storage = input['storage']!;
    final media = input['media']!;
    for (final base in [storage, media]) {
      expect(base, matches(RegExp(r'^http://127\.0\.0\.1:\d+$')));
    }
    Superso sdk(String origin) =>
        Superso(baseUrl: '$origin/v1', apiKey: input['key']!);
    final token = (await sdk(storage).storage.file.createToken(
      input['file']!,
      expiresIn: 120,
      maxDownloads: 1,
    )).data;
    final link = Uri.parse(token.signedUrl);
    expect(link.origin, storage);
    expect(link.path, '/v1/storage/files/download');
    expect(link.queryParameters['token'], token.token);
    final http = HttpClient()..findProxy = (_) => 'DIRECT';
    addTearDown(() => http.close(force: true));
    Future<List<int>> get(Uri uri, {bool denied = false}) async {
      final request = await http.getUrl(uri);
      request.followRedirects = false;
      final result = await request.close();
      expect(
        result.statusCode,
        denied ? equals(404) : equals(200),
      );
      return result.fold<List<int>>([], (data, bytes) => data..addAll(bytes));
    }

    expect(utf8.decode(await get(link)), 'parity-fixture');
    await get(link, denied: true);
    final stream = Uri.parse(
      sdk(media).media.sessions.playbackUrl(input['lease']!),
    );
    expect(stream.origin, media);
    expect(stream.path, '/v1/media/leases/${input["lease"]}/stream');
    final segments = const LineSplitter()
        .convert(utf8.decode(await get(stream)))
        .where((line) => line.isNotEmpty && !line.startsWith('#'));
    expect(segments.length, greaterThanOrEqualTo(2));
    for (final path in segments) {
      expect(path, matches(RegExp(r'^segments/[0-9a-f-]{36}$')));
      expect((await get(stream.resolve(path))).first, 0x47);
    }
    print('PASS protocol-client flutter');
  });
}
