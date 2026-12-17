import 'dart:convert';
import 'dart:typed_data';
import 'lib/function_context.dart';

void main() {
  const id = 'eeeeeeee-aaaa-4444-8888-000000000001';
  for (final variant in ['success', 'foreign', 'denied', 'missing', 'empty']) {
    var accepted = false;
    try {
      final value = GuestFrames.exchange(
        id.toUpperCase(),
        'ai.chat',
        'ai/chat',
        {},
        (data) {
          final fields = jsonDecode(utf8.decode(data.sublist(4)));
          if (ByteData.sublistView(data).getUint32(0) != data.length - 4 ||
              fields.length != 4 ||
              fields['action'] != 'ai.chat' ||
              fields['operation_id'] != id)
            throw Exception('request');
          if (variant == 'empty') return Uint8List(0);
          return utf8.encode(
            jsonEncode({
              'operation_id': variant == 'foreign' ? 'other' : id,
              'ok': variant != 'denied',
              if (variant != 'missing') 'output': 42,
            }),
          );
        },
      );
      accepted = value == 42;
    } on StateError {
      accepted = false;
    }
    if (accepted != (variant == 'success')) throw Exception('response');
  }
}
