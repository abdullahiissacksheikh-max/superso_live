/// Runtime guest context, unrelated to the Flutter application SDK.
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

final class FunctionContext {
  FunctionContext(Map<String, Object?> values)
    : values = Map.unmodifiable(values);
  final Map<String, Object?> values;
  String? get executionId => values['execution_id'] as String?;
  DateTime get deadline =>
      DateTime.parse(values['deadline_at'] as String).toUtc();

  Object? chat(String operationId, Object? input) =>
      call(operationId, 'ai.chat', 'ai/chat', input);

  // One bounded synchronous exchange. VM teardown enforces the outer deadline.
  Object? call(
    String operationId,
    String action,
    String resource,
    Object? input,
  ) {
    if (!deadline.isAfter(DateTime.now())) throw StateError('deadline');
    return GuestFrames.exchange(operationId, action, resource, input, (frame) {
      final send = File('/proc/self/fd/6').openSync(mode: FileMode.writeOnly);
      try {
        send.writeFromSync(frame);
      } finally {
        send.closeSync();
      }
      final reply = File('/proc/self/fd/5').openSync();
      try {
        Uint8List read(int n) {
          final buf = Uint8List(n);
          for (int i = 0; i < n;) {
            final count = reply.readIntoSync(buf, i, n);
            if (count <= 0) throw StateError('service unavailable');
            i += count;
          }
          return buf;
        }

        final size = ByteData.sublistView(read(4)).getUint32(0);
        if (size == 0 || size > 320 * 1024)
          throw StateError('service unavailable');
        return read(size);
      } finally {
        reply.closeSync();
      }
    });
  }
}

/// The supervisor binds identity, policies and grants outside the guest.
abstract final class GuestFrames {
  static Object? exchange(
    String id,
    String action,
    String resource,
    Object? input,
    Uint8List Function(Uint8List) send,
  ) {
    id = id.toLowerCase();
    if (!RegExp(
          r'^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$',
        ).hasMatch(id) ||
        id == '00000000-0000-0000-0000-000000000000' ||
        action.isEmpty ||
        resource.isEmpty)
      throw ArgumentError('operation');
    final data = utf8.encode(
      jsonEncode({
        'operation_id': id,
        'action': action,
        'resource': resource,
        'input': input,
      }),
    );
    if (data.length > 65536) throw ArgumentError('size');
    final frame = Uint8List(4 + data.length);
    ByteData.sublistView(frame).setUint32(0, data.length);
    frame.setRange(4, frame.length, data);
    final bytes = send(frame);
    if (bytes.isEmpty || bytes.length > 320 * 1024)
      throw StateError('service unavailable');
    final v = jsonDecode(utf8.decode(bytes));
    if (v is! Map ||
        v['operation_id'] != id ||
        v['ok'] != true ||
        !v.containsKey('output'))
      throw StateError('service unavailable');
    return v['output'];
  }
}
