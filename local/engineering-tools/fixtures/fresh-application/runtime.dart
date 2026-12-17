import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<String> _signIn(Superso sdk, Map<String, dynamic> credentials) async {
  final session = (await sdk.auth.login(
    email: credentials['email'] as String,
    password: credentials['password'] as String,
  )).data;
  if (session.user.id.isEmpty || session.accessToken.isEmpty) {
    throw StateError('A signed-in notes user is required.');
  }
  return session.user.id;
}

Future<bool> _denied(
  Future<Object?> Function() action, {
  bool guest = false,
}) async {
  try {
    await action();
    return false;
  } on SupersoError catch (error) {
    if (error.status == 403 || (guest && error.status == 401)) return true;
    rethrow;
  }
}

Future<bool> verifyRuntime(
  String baseUrl,
  String apiKey,
  Map<String, dynamic> ownerLogin,
  Map<String, dynamic> otherLogin,
  String path,
) async {
  Superso client() => Superso(baseUrl: baseUrl, apiKey: apiKey);
  final owner = client();
  final other = client();
  final guest = client();
  try {
    final ownerId = await _signIn(owner, ownerLogin);
    final otherId = await _signIn(other, otherLogin);
    if (ownerId == otherId)
      throw StateError('Two distinct users are required.');
    final notes = owner.database.documents;
    final note = (await notes.create(path, {'text': 'Draft'})).data;
    final id = note.docId;
    if (id.isEmpty ||
        (await notes.get(path, id)).data.data['text'] != 'Draft') {
      return false;
    }
    await notes.update(path, id, {'text': 'Revised'});
    if ((await notes.get(path, id)).data.data['text'] != 'Revised')
      return false;
    if (!await _denied(() => other.database.documents.get(path, id)))
      return false;
    if (!await _denied(
      () => guest.database.documents.get(path, id),
      guest: true,
    ))
      return false;
    if (!await _denied(
      () => other.database.documents.update(path, id, {'text': 'Other'}),
    )) {
      return false;
    }
    return (await notes.get(path, id)).data.data['text'] == 'Revised';
  } finally {
    await Future.wait([owner.dispose(), other.dispose(), guest.dispose()]);
  }
}
