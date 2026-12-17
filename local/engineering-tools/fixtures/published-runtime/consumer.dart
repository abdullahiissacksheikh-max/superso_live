import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<bool> denied(Future<Object?> Function() action, List<int> statuses) async {
  try { await action(); } catch (e) { return statuses.contains((e as dynamic).status); }
  return false;
}

Future<void> main() async {
  final fixture = jsonDecode(await stdin.transform(utf8.decoder).join());
  Superso client() => Superso(baseUrl: Platform.environment['SUPERSO_BASE_URL']!, apiKey: Platform.environment['SUPERSO_API_KEY']!);
  final owner = client(), other = client(), guest = client();
  final passed = <String>[];
  void check(String name, bool result) {
    if (!result) throw StateError(name);
    passed.add(name);
  }
  final String collection = fixture['collection'], id = fixture['id'];
  try {
    check('owner-login', (await owner.auth.login(email: fixture['owner']['email'], password: fixture['owner']['password'])).success);
    final doc = (await owner.database.documents.get(collection, id)).data;
    check('document-read', doc.docId == id && doc.data['body'] == 'after');
    final page = (await owner.database.collection(collection).where('title', WhereOperator.equal, 'stable_value').get()).data;
    check('query', page.items.any((item) => item.docId == id));
    check('owner-policy', (await owner.auth.users.list()).success);
    check('other-login', (await other.auth.login(email: fixture['other']['email'], password: fixture['other']['password'])).success);
    check('other-policy-denial', await denied(() => other.auth.users.list(), [403]));
    check('guest-document-denial', await denied(() => guest.database.documents.get(collection, id), [401, 403]));
    stdout.write(jsonEncode(passed));
  } catch (_) {
    exitCode = 1;
  } finally {
    await guest.dispose();
    await other.dispose();
    await owner.dispose();
  }
}
