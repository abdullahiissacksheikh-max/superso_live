import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/src/media/media_cipher.dart';

Future<void> main() async {
  final a = MediaFrameCipher(List.filled(32, 7), 4);
  final b = MediaFrameCipher(List.filled(32, 8), 4);
  var count = 0;
  await for (final line
      in stdin.transform(utf8.decoder).transform(const LineSplitter())) {
    if (count++ == 4) {
      a.rotate(List.filled(32, 9), 5);
      b.rotate(List.filled(32, 10), 5);
    }
    stdout
        .writeln(base64Encode(await b.seal(await a.open(base64Decode(line)))));
  }
}
