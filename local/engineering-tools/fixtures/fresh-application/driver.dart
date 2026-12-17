import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/superso_management.dart';
import 'package:superso_native_application_fixture/management_example.dart' as example;
import 'provision.dart' as provisioning;
import 'runtime.dart' as app;

Future<Map<String, Object?>> execute(Map<String, dynamic> p) async {
  if (p['mode'] == 'runtime') {
    return {'verified': await app.verifyRuntime(Platform.environment['SUPERSO_BASE_URL']!,
        Platform.environment['SUPERSO_API_KEY']!, p['users'][0], p['users'][1], p['path'])};
  }
  final tool = SupersoManagement(baseUrl: p['base'], projectId: p['project'],
      credentialProvider: () => ManagementCredential(projectId: p['project'],
          accessToken: p['grant'], expiresAt: DateTime.parse(p['expires'])));
  if (p['mode'] == 'plan') {
    final prepared = await provisioning.plan(tool, p['path']);
    return {'id': prepared.id, 'digest': prepared.digest};
  }
  if (p['mode'] != 'apply') throw StateError('Invalid mode.');
  final prepared = (await tool.configuration.getPlan(p['id'])).data;
  final receipt = await example.readOwnerApproval(tool, prepared.id);
  final completed = await provisioning.apply(tool, prepared, receipt!, p['key']);
  return {'verified': completed.planId == prepared.id && completed.state == 'succeeded'};
}
Future<void> main() async {
  try {
    final payload = jsonDecode(await stdin.transform(utf8.decoder).join());
    stdout.writeln(jsonEncode(await execute(payload)));
  } catch (_) { exitCode = 1; }
}
