import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// Use an independently owned SDK instance for this sign-in session.
Future<DatabasePage<DatabaseDocument<Map<String, dynamic>>>> readPublishedNotes(
  Superso sdk, {
  required String email,
  required String password,
}) async {
  var signedIn = false;
  try {
    final session = await sdk.auth.login(email: email, password: password);
    if (!session.success) throw StateError(session.message);
    signedIn = true;
    final notes = await sdk.database
        .collection('notes')
        .where('published', WhereOperator.equal, true)
        .limit(20)
        .get();
    if (!notes.success) throw StateError(notes.message);
    return notes.data;
  } finally {
    try {
      if (signedIn) await sdk.auth.logout();
    } finally {
      sdk.clearAccessToken();
      sdk.clearRefreshToken();
      await sdk.dispose();
    }
  }
}
