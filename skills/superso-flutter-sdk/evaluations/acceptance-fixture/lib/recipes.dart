import 'dart:typed_data';

import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<ApiResponse<AuthUser>> loginAndLoadProfile(
  Superso sdk, {
  required String email,
  required String password,
}) async {
  final login = await sdk.auth.login(email: email, password: password);
  if (!login.success || login.data.accessToken.isEmpty) {
    throw StateError('Login did not return an access token.');
  }
  // The same SDK instance automatically uses the captured token for me().
  return sdk.auth.me();
}

Future<ApiResponse<DatabasePage<DatabaseDocument<Map<String, dynamic>>>>>
    listOpenTasks(Superso sdk) {
  return sdk.database
      .collection('tasks')
      .where('status', WhereOperator.equal, 'open')
      .limit(5)
      .get();
}

/// Publishes through REST. A live listener can attach to
/// `sdk.realtime.channel('broadcast/tasks')` before calling
/// `await sdk.realtime.connect()` and `await sdk.realtime.subscribe('broadcast/tasks')`.
/// Set the access token before connecting. Cancel the listener, unsubscribe
/// while connected, then disconnect when the socket owner is finished.
/// After an automatic reconnect, subscribe again to receive future events.
Future<ApiResponse<RealtimePublishResult>> publishTaskUpdate(
  Superso sdk,
  String taskId,
) {
  return sdk.realtime.rest.publish(
    channel: 'broadcast/tasks',
    event: 'task.updated',
    data: {'task_id': taskId},
  );
}

/// Decodes the candidate object carried by a media ice_candidate frame.
IceCandidatePayload decodeMediaCandidate(Map<String, dynamic> candidate) {
  return IceCandidatePayload.fromJson(candidate);
}

Future<ApiResponse<StorageFile>> uploadNote(
  Superso sdk,
  Uint8List bytes, {
  required String bucketId,
}) {
  return sdk.storage.file.upload(
    bytes: bytes,
    filename: 'note.txt',
    contentType: 'text/plain',
    options: UploadFileOptions(bucketId: bucketId, tags: ['notes']),
  );
}

Future<ApiResponse<InboxItem>> readInboxItem(Superso sdk, String itemId) {
  return sdk.notification.inbox.read(itemId);
}

/// Uses the same versioned API base configured for the rest of the SDK.
Future<ApiResponse<StripeCheckoutSession>> createCheckout(
  Superso sdk, {
  required String priceId,
  required String successUrl,
  required String cancelUrl,
}) {
  return sdk.payment.stripe.createCheckoutSession(
    mode: StripeCheckoutMode.payment,
    lineItems: [LineItemInput(priceId: priceId, quantity: 1)],
    successUrl: successUrl,
    cancelUrl: cancelUrl,
  );
}

Future<String> askWithFollowUp(
  Superso sdk, {
  required String prompt,
  required String followUp,
}) async {
  final conversation = sdk.ai.session(systemPrompt: 'Keep replies brief.');
  await conversation.send(prompt);
  return conversation.send(followUp);
}
