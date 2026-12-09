> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 5 · Storage

Scope was the published pub.dev package `superso_flutter_sdk@0.5.1`. The reference uses evidence from the Storage module, shared HTTP client, MIME helpers, and shared `RealtimeSocket`.

| Check | Status | Evidence |
|---|---|---|
| REST and direct download inventory | PASS | Eleven distinct Superso route templates plus a separate direct CDN GET with a dynamic URL from `StorageFile.cdnUrl`. |
| Dart example and test analysis | PASS | `dart analyze --fatal-infos lib/storage.dart test/storage_test.dart` reported no issues. |
| Mock HTTP verification | PASS | The four-test suite exercised 17 shared-client requests and two direct CDN requests. It verified route encoding, auth headers, multipart boundary, MIME, JSON-array tags, quota clearing, polling, error mapping, and direct CDN isolation from SDK credentials and injected transport. |
| Local socket verification | PASS | A loopback WebSocket fixture checked lazy getter connection, credential query, subscribe frames, both typed events, filtering, reconnect with the current token, and explicit close. Heartbeat timing is source-verified. |
| Live integration | NOT RUN | All checks used a mock HTTP client or a local socket fixture. No remote service request was made. |
