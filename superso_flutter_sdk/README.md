# superso_flutter_sdk

**Unpublished 0.8.0 candidate.** Test with the paired local archive and matching backend. The installation instructions below target the published runtime until release. See CHANGELOG.md for Media request changes, Functions and resumable uploads.


Official Flutter SDK for **Superso Core** — a unified backend platform providing
Auth, Database, Storage, Realtime, Media, Notifications, Payments, and AI behind
a single strongly-typed client.

This package is the Dart/Flutter counterpart to the official JavaScript SDK
(`supersosdk`). It mirrors that SDK module for module and endpoint for endpoint,
adapted to idiomatic Dart.

---

New project API keys start with `superso_dev_` or `superso_live_`. Keys issued earlier with `sp_test_` or `sp_live_` keep working; the prefix is never proof of environment or authority.


> **Availability on superso.live for 0.8.0:** Auth, Database and Realtime were exercised against `https://api.superso.live` with a pre-release candidate; final acceptance on this release candidate is recorded in the release manifest. Notifications, Payments and AI keep their 0.7.0 behaviour. The 0.8.0 Storage additions need a storage provider configured for the project. The management entrypoint is for trusted developer tooling only, never for applications, and its end-to-end use against superso.live is not yet verified. **Functions are NOT available on superso.live**: the methods are included, but calls fail until a later platform release. **Media is NOT available on superso.live** (calls, SFU rooms, recording, RTMP/SIP ingest, live HLS, Media AI jobs, encrypted media): it is a separate future milestone. Some Media control routes respond with authentication, but transport, recording and processing do not work. Do not build production features on Functions or Media yet. This notice describes superso.live only; it makes no claim that Functions or Media work on self-hosted deployments.

## Status

All eight modules are ported. Ported in the SDK does not mean available on superso.live: Media and Functions are NOT available there (see the availability notice above). Endpoint parity with the JavaScript SDK is
**136 / 136**, verified by extracting every endpoint from both codebases and
diffing them.

| Module | State |
|---|---|
| Core (config, HTTP client, errors, types, utils, interfaces) | ✅ Complete |
| `auth` | ✅ Complete |
| `database` | ✅ Complete |
| `storage` | ✅ Complete |
| `realtime` | ✅ Complete |
| `media` | ✅ Complete |
| `notification` | ✅ Complete |
| `payment` | ✅ Complete |
| `ai` | ✅ Complete |

Where the JavaScript SDK deliberately omits an operation because no
`X-API-Key` route exists for it — Admin-Dashboard-only surfaces such as
storage usage, media analytics, or payment logs — this SDK omits it too, and
says so in the relevant class documentation. Shipping a method that reliably
404s would be worse than not shipping it.

---

## Install

```yaml
dependencies:
  superso_flutter_sdk: ^0.7.0
```

Use one client with the versioned base URL (`https://api.superso.live/v1`) for every module, payments included. Since 0.6.0 a base without the version segment throws `ConfigurationError` (`allowUnversionedBaseUrl: true` is an explicit opt-out for a reverse proxy that adds the version itself). See the [changelog](CHANGELOG.md) for the 0.7.0 notification additions and the 0.6.0 breaking changes and migration notes.

### Auth vNext candidate migration

All existing auth routes and response envelopes remain. `register`, first-time `phone.login`, and `profile.update` accept optional project-defined metadata. A phone-only account may call `email.change(newEmail: ...)` without a password after recent sign-in, then confirm with the actor-bound email OTP. Password accounts still send their current password. An email account links a phone through the existing `phone.change` and `confirmChange` flow.

```dart
await superso.auth.register(email: email, password: password,
    metadata: {'grade': 4});
await superso.auth.profile.update(UpdateProfileRequest(metadata: {'grade': 5}));
// Error objects expose backendCode and retryAfterSeconds when supplied.
```

`auth.users.*` (including `auth.users.create`, 0.6.0) is admitted for a signed-in app admin whom the project's `users.read` / `users.create` / `users.update` / `users.disable` / `users.delete` policy allows (default deny; e.g. a role kept in one of your own write-protected collections), or for a trusted server key / legacy `users:admin` key. Never embed a server key in Flutter, web, or mobile applications. Client keys remain project-scoped and permission-checked but are not confidential.

```dart
// Signed in as an app admin allowed by the users.create policy:
try {
  await superso.auth.users.create(
      const CreateUserRequest(email: 'new@example.com', fullName: 'New User'));
} on PolicyDeniedError catch (e) {
  print('denied by ${e.policy}'); // users.create
}
```

The signed-in user's devices: `auth.devices.list()`, `trust(id)`, `untrust(id)`.

---

## Quick start

```dart
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

final superso = Superso(
  baseUrl: 'https://api.superso.live/v1',
  apiKey: 'superso_live_xxxxxxxxx',
);
```

The hosted API base includes `/v1`. For local development or a self-hosted
deployment, pass your own versioned base URL (for example,
`http://localhost:8080/v1` when the client can reach that host). The SDK derives
`wss://` from an HTTPS base and `ws://` from an HTTP base for realtime and media
signaling.

Create the instance **once** for the app's lifetime — a provider, a
service-locator singleton, or an `InheritedWidget` — and call
`superso.dispose()` when it is no longer needed.

---

## Auth

Tokens are captured automatically on every authentication call. You never need
to call `setAccessToken()` by hand after a successful sign-in.

```dart
// Email + password
final res = await superso.auth.login(
  email: 'ada@example.com',
  password: 'correct horse battery staple',
);
print(res.data.user.id);

// Register
await superso.auth.register(
  email: 'ada@example.com',
  password: 'correct horse battery staple',
  name: 'Ada Lovelace',
  options: const RegisterOptions(sendWelcomeEmail: true),
);

// Passwordless phone
await superso.auth.phone.sendOtp(phone: '+252612345678');
await superso.auth.phone.login(phone: '+252612345678', code: '123456');

// Current user, profile, sign-out
final me = await superso.auth.me();
await superso.auth.profile.update(
  const UpdateProfileRequest(fullName: 'Ada L.', timezone: 'Africa/Mogadishu'),
);
await superso.auth.logout();
```

### Reacting to auth state

```dart
StreamBuilder<AuthState>(
  stream: superso.auth.authStateChanges,
  builder: (context, snapshot) => (snapshot.data?.isSignedIn ?? false)
      ? const HomeScreen()
      : const LoginScreen(),
);
```

### Restoring a session at app start

The SDK deliberately does not persist tokens itself — where they are stored
(`flutter_secure_storage`, Keychain, an encrypted database) is an application
security decision. Restore them yourself:

```dart
final saved = await secureStorage.read(key: 'access_token');
if (saved != null) {
  superso.auth.restoreSession(accessToken: saved);
}
```

### Password recovery

```dart
await superso.auth.password.forgot('ada@example.com');
await superso.auth.password.reset(
  email: 'ada@example.com',
  code: '123456',
  newPassword: 'a new passphrase',
);
```

### OAuth

Available since 0.5.2; needs your redirect URI on the project's allowlist.
The SDK has no SHA-256 of its own: hash the verifier in your app (here with
`package:crypto`, added to your app's dependencies).

```dart
final verifier = Pkce.generateCodeVerifier();
final challenge =
    Pkce.codeChallenge(sha256.convert(ascii.encode(verifier)).bytes);
final started = await superso.auth.google.start(
  redirectUri: 'myapp://auth',
  codeChallenge: challenge,
);
// Open started.data.authorizationUrl in the browser. The deep link returns
// ?code=...&provider=google, or ?error=<code>.
await superso.auth.google.complete(code: code, codeVerifier: verifier);
// Tokens are stored and authStateChanges emits.
```

Keep the verifier until `complete`. `superso.auth.facebook` works the same
way. Neither call is retried. `signInUrl()` is deprecated: it cannot work.

---

## Database

### Fluent queries

```dart
final page = await superso.database
    .collection('posts')
    .where('published', WhereOperator.equal, true)
    .where('score', WhereOperator.between, 10, 100)
    .orderBy('created_at', OrderByDirection.desc)
    .limit(20)
    .get();

for (final doc in page.data.items) {
  print('${doc.docId}: ${doc.data['title']}');
}
if (page.data.hasMore) {
  // Paginate with the returned cursor.
  await superso.database
      .collection('posts')
      .startAfter(page.data.items.last.docId)
      .limit(20)
      .get();
}
```

### Document CRUD

```dart
final created = await superso.database.documents.create('posts', {
  'title': 'Hello',
  'created': serverTimestamp(),
});

// ALWAYS use docId — never `id` — for follow-up operations.
final id = created.data.docId;

await superso.database.documents.patch('posts', id, {'views': increment(1)});
await superso.database.documents.set('posts', id, {'title': 'Replaced'});
final exists = await superso.database.documents.exists('posts', id);
await superso.database.documents.delete('posts', id);   // soft-delete
await superso.database.documents.restore('posts', id);  // recoverable
```

> **`id` vs `docId`** — both look like UUIDs by default. `docId` is the only
> valid lookup key; `id` is the internal row UUID and passing it where `docId`
> is expected fails with `DocumentNotFoundError`.

### Counting and existence

```dart
final count = await superso.database
    .collection('posts')
    .where('published', WhereOperator.equal, true)
    .count();
print('${count.data.count} of ${count.data.total}');
```

### Batches and transactions

```dart
// Independent writes — partial success is possible.
await superso.database.batch([
  const DatabaseBatchOperation(
    operation: DatabaseBatchOperationType.create,
    collection: 'posts',
    data: {'title': 'A'},
  ),
  const DatabaseBatchOperation(
    operation: DatabaseBatchOperationType.delete,
    collection: 'posts',
    docId: 'old-doc',
  ),
]);

// All-or-nothing — rolls back entirely on any failure.
await superso.database.transaction([...]);
```

### Diagnosing a slow query

```dart
final page = await superso.database
    .collection('posts')
    .where('author', WhereOperator.equal, 'ada')
    .explain()
    .get();

final plan = page.data.explain!;
print('${plan.scanType}, ${plan.executionMs}ms');
print(plan.recommendedIndex); // non-null when an index would help
```

---

## Storage

```dart
final bucket = await superso.storage.bucket.create(
  const CreateBucketRequest(
    name: 'avatars',
    provider: StorageProviderName.cloudinary,
  ),
);

// Upload. Pass raw bytes — Dart has no single cross-platform file type
// (dart:io's File does not exist on Web), so bytes are the one representation
// that works identically everywhere.
final picked = await ImagePicker().pickImage(source: ImageSource.gallery);
final uploaded = await superso.storage.file.upload(
  bytes: await picked!.readAsBytes(),
  filename: picked.name,
  options: UploadFileOptions(bucketId: bucket.data.id, tags: ['avatar']),
);
print(uploaded.data.cdnUrl);

// Chunked upload for files over 100 MB, with a progress stream
final session = await superso.storage.uploads.create(
  bucketId: bucket.data.id,
  fileName: 'movie.mp4',
  mimeType: 'video/mp4',
  totalSize: bytes.length,
  chunkSize: 5 * 1024 * 1024,
);
superso.storage.uploads
    .watch(session.data.id)
    .listen((s) => print('${(s.progress * 100).toStringAsFixed(0)}%'));

// Realtime file events
superso.storage.onUploaded.listen((file) => print('new: ${file.name}'));
```

---

## Realtime

```dart
await superso.realtime.connect();
await superso.realtime.subscribe('database:posts');

superso.realtime.events.listen((frame) {
  print('${frame.channel}: ${frame.event}');
});

// Typed database bridge — no hand-built channel names
final posts = superso.realtime.databaseCollection('posts');
await posts.subscribe();
posts.onDocumentCreated.listen((e) => print('created ${e.docId}'));

// Presence
await superso.realtime.online('presence/lobby', metadata: {'name': 'Ada'});
final present = await superso.realtime.getPresence('presence/lobby');

// Broadcast
await superso.realtime.publish(
  channel: 'broadcast/chat',
  event: 'message.sent',
  data: {'text': 'hello'},
);
```

Reconnection is automatic with exponential backoff. Watch
`onConnectionStateChanged` to drive a connection indicator, and check
`clientInfo?.authenticated` — a `false` there means the connection is a guest,
which is the usual explanation for missing user-scoped events.

---

## Media

```dart
final session = await superso.media.sessions.create(title: 'Standup');
await superso.media.sessions.start(session.data.id);

// Admission: the participant token is stored automatically and sent as
// X-Media-Participant-Token on self-service calls and on signaling.
final join = await superso.media.sessions.join(session.data.id);
if (join.data.isWaiting) {
  // In the waiting room until a host calls waitingRoom.admit(...)
}
await superso.media.permissions
    .requestCamera(session.data.id, join.data.participant.id);

// Realtime session events
superso.media
    .on(session.data.id, MediaParticipantEvents.joined)
    .listen((e) => print('${e.asParticipant.displayName} joined'));

// Host moderation — requires the host to be signed in
await superso.media.moderation.mute(sessionId, participantId);
await superso.media.moderation.spotlight(sessionId, participantId);
await superso.media.moderation
    .assignRole(sessionId, participantId, ClassroomRole.coHost);

// Publish: open the signaling socket, then drive your own WebRTC plugin
// (e.g. flutter_webrtc) — this SDK does not bundle one, exactly like the
// JS SDK. See docs/media.md §12 "Publisher Flow".
final connection = await superso.media.publishers.join(
  session.data.id,
  breakoutRoomId: join.data.breakoutRoomId,
);
connection.onReady.listen((ready) {
  // Configure your RTCPeerConnection with ready.iceServers, add your
  // camera/microphone tracks, create an offer, then:
  // connection.sendOffer(offer.sdp);
});
connection.onAnswer.listen((answer) {
  // yourPeerConnection.setRemoteDescription(answer.sdp)
});
connection.onIceCandidate.listen((candidate) {
  // yourPeerConnection.addIceCandidate(candidate)
});
```

> **Moderation needs a host, not just an API key.** Every method on
> `media.moderation` requires an end-user access token belonging to that
> session's host, teacher, co-host, or moderator. A caller without standing
> gets a `HostAuthorizationError` (`MEDIA_NOT_HOST` /
> `MEDIA_INSUFFICIENT_RANK`); every other failure is a `MediaError` whose
> `code` is the backend's `MEDIA_*` code. A session's creator becomes its host
> automatically on first join, provided they were signed in when it was
> created.

> **Signaling is transport-only.** `media.publishers`/`media.subscribers`/
> `media.websocket` exchange the documented `ready`/`offer`/`answer`/
> `ice_candidate` frames and reconnect automatically, but do not create a
> `RTCPeerConnection` or capture the camera/microphone — the host
> application owns its own WebRTC stack and drives it from the events these
> connections expose.

---

## Notifications

```dart
// Register for push
await superso.notification.devices.register(
  // userId is optional for the signed-in user (0.7.0).
  deviceToken: fcmToken,
  platform: DevicePlatform.android,
);

await superso.notification.send(
  channel: NotificationChannel.push,
  recipientId: user.id,
  title: 'Order shipped',
  body: 'Your order is on its way.',
);

// The inbox is the signed-in user's: no userId needed (a different one is
// rejected with FORBIDDEN_USER).
final inbox = await superso.notification.inbox.list();
print('${inbox.data.unreadCount} unread');
await superso.notification.inbox.read(inbox.data.items.first.id);

// Events — create without mappings (Workflow A), map channels later.
final event = await superso.notification.createEvent(
  eventKey: 'user.registered',
  name: 'User Registered',
  category: 'authentication',
);
await superso.notification.mapTemplates(event.data.id, [
  const EventTemplateMapping(
    channel: NotificationChannel.email,
    templateSlug: 'welcome-email',
    isTemplateActive: true,
  ),
]);
await superso.notification.triggerEvent(
  eventKey: 'user.registered',
  recipientId: user.id,
);
final history = await superso.notification.getEventHistory(event.data.id);
print('${history.data.total} delivery attempts');
final mappings = await superso.notification.getEventTemplates(event.data.id);
print('${mappings.data.total} channels mapped');

// 0.7.0: channels, preference categories/languages and a dry preview.
final channels = await superso.notification.channels.list();
final email = await superso.notification.channels.get(NotificationChannel.email);
final categories = await superso.notification.preferences.categories();
final languages = await superso.notification.preferences.languages();
final preview = await superso.notification.preferences.preview(
  channel: NotificationChannel.email,
  category: 'marketing',
);
print('would receive: ${preview.data.willReceive}');

// Server-side only (notifications.send policy or a trusted server key):
// await superso.notification.queue.retry(queueItemId);
// await superso.notification.testEvent(event.data.id,
//     recipientId: user.id, dryRun: true); // omit dryRun → real delivery
```

Preferences and devices are user-scoped like the inbox (backend behaviour, SDK 0.7.0): with a signed-in user the user id comes from the access token, so `userId` is optional and sent only when given in `preferences.get()` / `update()` / `reset()` / `categories()` / `preview()` and `devices.register()` / `list()`. A different `userId` → `PermissionError` (`backendCode` `FORBIDDEN_USER`), even in report-only projects. Reading another user's preferences/devices requires a trusted server key without a user token. `preferences.list()` / `listAll()` are project-wide listings for a trusted server key (`TrustedKeyRequiredError` otherwise); with a user token use `preferences.get()`. Payments: a public key without a user token gets 404 for a user's payment.

The backend compatibility aliases `PUT /events/:id`, `PUT /events/:id/templates`, `GET /inbox/users/:userId` and `GET /preferences/users/:userId` are intentionally not exposed: the SDK already calls the equivalent `PATCH` / `?user_id=` routes.

---

## Payments

```dart
// WaafiPay family. Omit `currency` — the backend resolves the merchant's
// configured currency, which is the single source of truth.
final result = await superso.payment.purchase(
  accountNo: '252615000000',
  amount: 10.50,
);
if (result.data.isApproved) { /* ... */ }

// Hosted payment page, with a live status stream
final hpp = await superso.payment.hpp.purchase(
  accountNo: '252615000000',
  amount: 10.50,
);
launchUrl(Uri.parse(hpp.data.hppUrl!));
superso.payment
    .watch(transactionId: hpp.data.transactionId)
    .listen((r) => print(r.status.wireValue));

// Stripe — hand the client secret to flutter_stripe; card details never
// touch your server or this package.
final intent = await superso.payment.stripe.createPaymentIntent(
  amountMinor: 1050,
  orderId: 'order-123',
);
```

> An unrecognized payment status decodes as `pending`, never `declined` —
> a status the SDK does not know must never be mistaken for a definitive
> failure, or you could double-charge or wrongly refund.

---

## AI

```dart
final reply = await superso.ai.complete('Write a haiku about the ocean.');

final response = await superso.ai.chat(
  messages: [const ChatMessage.user('Explain CRDTs briefly.')],
  provider: 'anthropic',
);
print('${response.data.text} (${response.data.totalTokens} tokens)');

// Stateful multi-turn conversation
final chat = superso.ai.session(systemPrompt: 'You are a terse assistant.');
print(await chat.send('What does Iterable.fold do?'));
print(await chat.send('Show me an example.'));
```

---

## Error handling

Every failure is a `SupersoError` subclass. Switch on the type, or on
`error.code` for the machine-readable identifier.

```dart
try {
  await superso.database.documents.get('posts', id);
} on DocumentNotFoundError {
  // 404 with error.code == 'DOCUMENT_NOT_FOUND'
} on PolicyDeniedError catch (e) {
  // 403 POLICY_DENIED — the project's policy (e.policy) denies this user.
} on PermissionError catch (e) {
  // 403 — e.backendCode / e.requiredPermission explain the rejection
  // (e.g. INSUFFICIENT_PERMISSIONS, FORBIDDEN_USER).
  print(e.backendCode);
} on UserTokenRequiredError {
  // 401 — sign the user in first.
} on NetworkError {
  // Never reached the server.
} on SupersoError catch (e) {
  print('${e.code}: ${e.message}');
}
```

| Class | Status | Meaning |
|---|---|---|
| `ValidationError` | 400 / 422 | Payload failed validation |
| `AuthenticationError` | 401 | Missing / invalid / expired credentials |
| `UserTokenRequiredError` | 401 | A signed-in user is required (`MISSING_ACCESS_TOKEN`); an `AuthenticationError` |
| `PermissionError` | 403 | Authenticated but not authorized |
| `PolicyDeniedError` | 403 | The project's policy denies the user (`POLICY_DENIED`, `policy` getter); a `PermissionError` |
| `TrustedKeyRequiredError` | 403 | Needs a trusted server key (`TRUSTED_KEY_REQUIRED`); a `PermissionError` |
| `NotFoundError` | 404 | Resource does not exist |
| `ConflictError` | 409 | Already exists |
| `RateLimitError` | 429 | Too many requests |
| `ServerError` | 5xx | Server-side failure |
| `NetworkError` | — | Never reached the server |
| `CancelledError` | — | Aborted via a `CancelToken` |

`SupersoError.backendCode` carries the server's code; `AuthorizationErrorCodes` lists the authorization codes (`POLICY_DENIED`, `TRUSTED_KEY_REQUIRED`, `MISSING_ACCESS_TOKEN`, `POLICY_UNAVAILABLE`, `FORBIDDEN_USER`, `USER_ID_REQUIRED`, `ROLE_SOURCE_NOT_PROTECTED`, `ROLE_SOURCE_IN_USE`); `isAuthorizationPolicyError(e)` is true for `PolicyDeniedError`, `TrustedKeyRequiredError`, `UserTokenRequiredError` and a 503 `POLICY_UNAVAILABLE`. `POLICY_UNAVAILABLE` (503) stays a `ServerError`, also inside module calls.

Intentional difference from the JavaScript SDK: plain 403s such as `FORBIDDEN_USER` are rethrown as `PermissionError` by every Flutter module (Media included), whereas JS wraps them in the module's error class; `backendCode` is the same in both.

---

## Cancellation

Dart has no `AbortSignal`; `CancelToken` is the equivalent. Pass one token to
any number of requests and cancel them all at once — useful in `dispose()`.

```dart
final token = CancelToken();

@override
void dispose() {
  token.cancel('screen closed');
  super.dispose();
}

await superso.database.documents.list(
  'posts',
  // ...
);
```

---

## Retries, timeouts, logging, interceptors

Unlike the JS SDK — where `fetch` is called once and any failure surfaces
immediately — this SDK retries by default, because a request issued while a
phone switches between Wi-Fi and cellular fails for reasons that resolve on
their own. Retries are restricted to cases where they are provably safe:
transport failures and 5xx/429 responses **on idempotent verbs only**. A `POST`
that reached the server is never retried.

```dart
final superso = Superso(
  baseUrl: '...',
  apiKey: '...',
  timeout: const Duration(seconds: 15),
  retryPolicy: const RetryPolicy(maxAttempts: 4),
  // retryPolicy: RetryPolicy.none,  // match the JS SDK exactly
  logger: (level, message, [error]) => debugPrint('[$level] $message'),
);

superso.config.addRequestInterceptor((request) async {
  request.headers['x-trace-id'] = newTraceId();
  return request;
});
```

---

## Relationship to the JavaScript SDK

| JavaScript | Dart |
|---|---|
| structural `interface` | immutable class + `fromJson` / `toJson` |
| `Promise<T>` | `Future<T>` |
| callback subscriptions | `Stream<T>` |
| `AbortSignal` | `CancelToken` |
| `snake_case` model fields | `camelCase` properties, `snake_case` on the wire |
| garbage-collected sockets | explicit `dispose()` |
| no retry layer | `RetryPolicy`, safe verbs only |

Endpoint paths, request bodies, response shapes, and error codes are **identical**
— the two SDKs speak the same protocol to the same backend.

---

## Testing

```bash
flutter pub get
flutter analyze
flutter test
```

---

## License

MIT — see [LICENSE](LICENSE).

## Functions (included in 0.8.0, NOT available on superso.live)

Functions are not available on superso.live yet: calls fail until a later platform release. The module uses the existing authenticated shared client and exposes exactly five application methods: `invoke`, `invokeAsync`, `getExecution`, `getResult`, and `cancelExecution`. No owner management, logs, secrets or worker APIs are exposed. Invocation and cancellation require exact `functions:invoke` plus legacy write permission; metadata and results require `functions:read-execution` plus legacy read. Function policy, tenant ancestry and application subject checks remain enforced by the server.

```dart
final response = await superso.functions.invoke<Map<String, Object?>>(
  functionId, {'name': 'Ada'}, idempotencyKey: requestUuid,
  decoder: (value) => Map<String, Object?>.from(value as Map));
if (response.data case CompletedInvocation<Map<String, Object?>>(result: final result)) {
  if (result case FunctionSuccess<Map<String, Object?>>(output: final output)) {
    // Use output. A failure remains FunctionFailure data, not an HTTP exception.
  }
}
final accepted = await superso.functions.invokeAsync(functionId, null,
  idempotencyKey: anotherRequestUuid);
await superso.functions.getExecution(accepted.data.execution.id);
await superso.functions.cancelExecution(accepted.data.execution.id,
  reason: 'user canceled', idempotencyKey: cancelRequestUuid);
```

`invoke<T>` and `getResult<T>` require an explicit output decoder; use `<Object?>` with `(value) => value` for raw JSON. A decoder is not run for failure results. A successful output can be null; a missing output is invalid. Pending results throw shared errors (409 `RESULT_NOT_READY`), expired results return 410 `RESULT_EXPIRED`. Inspect `SupersoError.status` and `backendCode`. `RequestOptions.cancelToken` cancels the client wait; use `cancelExecution` for explicit server cancellation. Mutations disable automatic retries even if a custom retry policy enables POST. Retry uncertain transport outcomes only with the original UUID idempotency key and input.

Configure `https://api.superso.live/v1` or an authorized nonproduction URL without adding another `/v1` to module paths. Keep owner credentials out of mobile/web applications. No availability on superso.live and no qualified server language is claimed for these methods.

## Infrastructure management from trusted Dart tooling (0.8.0)

The `superso_management.dart` library is new in 0.8.0 (not in 0.7.0). It is for trusted developer tooling only. End-to-end use against superso.live has not yet been verified for this release.

Application configuration remains the ordinary `Superso` client with `SUPERSO_BASE_URL` and `SUPERSO_API_KEY`. Trusted developer tooling separately imports `package:superso_flutter_sdk/superso_management.dart`, with an explicit project and caller-supplied `ManagementCredentialProvider` for authorized short-lived project-bound management credentials. App keys/users/admin roles/trusted runtime keys do not implicitly grant infrastructure authority. Never put management credentials or this tooling into a distributed Flutter/mobile/web/desktop application, generated configuration or logs. Web management transport rejects; IO availability is not proof of authorization or protection against embedding secrets. Core enforces authority.

The [source-only Dart tool helpers](example/tool/management.dart) are separate from the existing Flutter widget example and perform no network request when imported. They are local examples, not additional SDK APIs. Use the existing Flutter SDK/toolchain to resolve this package for trusted Dart tools.

1. Obtain authorized developer access using official `authorization.start` / `authorization.complete` and separate existing owner confirmation, or a separately authorized supported CI grant. Pass a credential provider; the example supplies no default credential or owner-session fallback.
2. Pull infrastructure, preserve its baseline and exported `base_url`, edit desired state and explicitly prepare. `prepareConfiguration` validates then plans using the original baseline; it does not deploy or silently rebase dashboard changes. `observed` metadata is read-only observation, not authority.
3. Inspect plan ID/digest/commands/impact and open `ownerConfirmationPath` on the matching candidate dashboard. `readOwnerApproval` only reads the separate owner's decision. `configuration.approve` can redeem an already confirmed receipt, never manufacture owner consent.
4. Make a separate apply decision. `applyConfirmedPlan` requires matching live approval and a **caller-retained UUID**. Core checks project CAS and plan/approval identity. An uncertain response must not cause a new UUID, implicit retry or replacement plan; inspect the same durable operation where known. A transport failure is not proof that no work was queued.
5. Observe explicitly with bounded reads. HTTP acceptance and physical `staged`/`activated` phases are not success. Inspect final state, phase, steps/residuals, index `physicalVerified` and unique `constraintEnforced`. Unknown states remain observations, not success. Cancellation is best effort and does not undo work.
6. Prepare cleanup with `prepareCleanup` only after inspecting a failed/recovery operation. It sends only current `base_revision` plus `recovery_operation_id`, requires fresh owner approval and separate apply, and never replays original commands. Cancelled catalogue definitions may remain reserved until a separately approved deletion/rebuild.

For collection restoration, use **two separately approved plans** when indexes are involved: restore-only first, observe success, then pull a fresh baseline and prepare the index plan. Restore initializes deny-live rules, not application access; later access requires explicit rule deployment. Index changes for the restored collection/descendants cannot share its restore plan (`COLLECTION_RESTORE_REQUIRES_SEPARATE_PLAN`). Helpers never chain approval/apply automatically.

`readFilteredAudit` uses official `audit.list` filters: RFC3339 `from`/`to`, half-open `[from,to)` interval no longer than 30 days, exact actor UUID, and exact canonical command `resource` route (for example `/database/indexes`), not a collection label, generated resource-ID search or prefix. Keep filters and limit unchanged with a cursor. Counts/audit/convergence are not runtime or authorization proof. This example demonstrates no provider access, Production operation, published artifact or live application acceptance.

## Signed Media membership in 0.8.0

Use `media.listE2EEKeys` to obtain the latest key and optional `membership` proof. Pin the raw 32-byte Ed25519 issuer through an independent trusted channel. Pass the listed row, issuer and expected project, session, participant and epoch to `verifyMediaMembership`. Supply the expected values from trusted application state. Reject an absent, expired or mismatched proof when signed membership is required. Refresh the listing before the 30-second lifetime expires and require a fresh proof on membership changes. Keep clocks synchronized. Bind device identity and key possession separately and rotate frame keys when the participant set changes.
