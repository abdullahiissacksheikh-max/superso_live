// Trusted Linux guest entry, not a Flutter application. Compile-only on host.
import 'dart:convert';
import 'dart:io';
import '../lib/function_context.dart';
import '../lib/handler.dart' as function;

const protocol = 'superso.functions/1', maxFrame = 320 * 1024;

void finite(Object? value, [int depth = 0, Set<Object>? parents]) {
  if (depth > 32) throw const FormatException('depth');
  if (value == null || value is bool) return;
  if (value is String) {
    for (var i = 0; i < value.length; i++) {
      final c = value.codeUnitAt(i);
      if (c >= 0xd800 && c <= 0xdbff) {
        if (++i >= value.length ||
            value.codeUnitAt(i) < 0xdc00 ||
            value.codeUnitAt(i) > 0xdfff)
          throw const FormatException('unicode');
      } else if (c >= 0xdc00 && c <= 0xdfff) {
        throw const FormatException('unicode');
      }
    }
    return;
  }
  if (value is num && value.isFinite) return;
  final seen = parents ?? <Object>{};
  if (value is! List && value is! Map || !seen.add(value))
    throw const FormatException('json');
  if (value is List)
    for (final child in value) {
      finite(child, depth + 1, seen);
    }
  if (value is Map)
    for (final entry in value.entries) {
      if (entry.key is! String) throw const FormatException('key');
      finite(entry.key);
      finite(entry.value, depth + 1, seen);
    }
  seen.remove(value);
}

Future<List<int>> exact(RandomAccessFile input, int n) async {
  final result = <int>[];
  while (result.length < n) {
    final b = await input.read(n - result.length);
    if (b.isEmpty) throw const FormatException('truncated');
    result.addAll(b);
  }
  return result;
}

Future<void> main(List<String> arguments) async {
  Map<String, Object?> response;
  try {
    final readiness =
        arguments.length == 1 && arguments.single == '--readiness';
    if (arguments.isNotEmpty && !readiness) throw const FormatException('mode');
    final input = await File('/proc/self/fd/3').open();
    final h = await exact(input, 4);
    final n = h[0] * 16777216 + h[1] * 65536 + h[2] * 256 + h[3];
    if (n < 1 || n > maxFrame) throw const FormatException('frame');
    final request =
        jsonDecode(utf8.decode(await exact(input, n), allowMalformed: false))
            as Map<String, dynamic>;
    if ((await input.read(1)).isNotEmpty)
      throw const FormatException('trailing');
    await input.close();
    finite(request);
    final allowed = readiness
        ? {'protocol', 'job_id', 'lease_id', 'deadline_at', 'input', 'context'}
        : {
            'protocol',
            'execution_id',
            'execution_attempt_id',
            'lease_id',
            'attempt',
            'deadline_at',
            'input',
            'context',
          };
    if (request.keys.any((k) => !allowed.contains(k)) ||
        request['protocol'] != protocol ||
        !request.containsKey('input') ||
        request['context'] is! Map ||
        (!readiness &&
            (request['execution_id'] is! String ||
                request['attempt'] is! int ||
                (request['attempt'] as int) < 1)) ||
        utf8.encode(jsonEncode(request['input'])).length > 256 * 1024)
      throw const FormatException('request');
    final deadline = DateTime.parse(request['deadline_at'] as String).toUtc();
    if (!deadline.isAfter(DateTime.now().toUtc()))
      throw const FormatException('deadline');
    if (readiness) {
      final context = Map<String, Object?>.from(request['context'] as Map);
      const keys = {
        'project_id',
        'environment',
        'function_id',
        'deployment_id',
      };
      final uuid = RegExp(
        r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$',
      );
      bool validID(Object? v) =>
          v is String &&
          uuid.hasMatch(v) &&
          v != '00000000-0000-0000-0000-000000000000';
      if (request.length != 6 ||
          request['input'] != null ||
          !validID(request['job_id']) ||
          !validID(request['lease_id']) ||
          context.length != 4 ||
          context.keys.any((k) => !keys.contains(k)) ||
          !{'development', 'production'}.contains(context['environment']) ||
          [
            'project_id',
            'function_id',
            'deployment_id',
          ].any((k) => !validID(context[k])))
        throw const FormatException('probe');
      // Static imported function reference is compiled, never called in probe.
      response = {
        'protocol': protocol,
        'output': {'ready': true},
      };
    } else {
      final context = FunctionContext(<String, Object?>{
        ...Map<String, Object?>.from(request['context'] as Map),
        'execution_id': request['execution_id'],
        'execution_attempt_id': request['execution_attempt_id'],
        'deadline_at': request['deadline_at'],
      });
      try {
        final output = await function.handler(request['input'], context);
        finite(output);
        if (utf8.encode(jsonEncode(output)).length > 256 * 1024)
          throw const FormatException('output');
        response = {'protocol': protocol, 'output': output};
      } catch (_) {
        response = {
          'protocol': protocol,
          'error': {'code': 'USER_ERROR', 'message': 'Function failed.'},
        };
      }
    }
  } catch (_) {
    response = {
      'protocol': protocol,
      'error': {
        'code': 'PROTOCOL_ERROR',
        'message': 'Invalid runtime request.',
      },
    };
  }
  final bytes = utf8.encode(jsonEncode(response));
  if (bytes.length > maxFrame) exit(1);
  final output = await File('/proc/self/fd/4').open(mode: FileMode.writeOnly);
  final n = bytes.length;
  await output.writeFrom([
    n >> 24,
    (n >> 16) & 255,
    (n >> 8) & 255,
    n & 255,
    ...bytes,
  ]);
  await output.close();
}
