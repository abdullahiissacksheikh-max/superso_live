// Authored compile fixture only, replaced by isolated tenant source packaging.
import 'function_context.dart';

Future<Object?> handler(Object? input, FunctionContext context) async =>
    <String, Object?>{'fixture': true};
