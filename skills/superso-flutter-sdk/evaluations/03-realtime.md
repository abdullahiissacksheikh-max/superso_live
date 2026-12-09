> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 03 — Realtime

Source: verified pub.dev archive for `superso_flutter_sdk@0.5.1`. Review covered the complete realtime barrel, module, socket, models, errors, and relevant shared HTTP and URL helpers. The general realtime module has three HTTP call sites and one default WebSocket handshake path. Separate storage and media uses of the socket helper are covered in those domains.

| Check | Status | Evidence |
| --- | --- | --- |
| Public API and wire inventory | PASS | Facade and transport declarations reconciled against all four realtime implementation files. Nine known server frame types, five unique outbound frame types (seven send variants), five local state values, and seven typed database event filters. |
| Dart example and test analysis | PASS | `dart analyze lib/realtime.dart test/realtime_test.dart` from `examples/`. No issues with strict casts, inference, and raw types. |
| Loopback WebSocket lifecycle | PASS | `flutter test --no-pub --reporter expanded test/realtime_test.dart`. A local VM WebSocket peer verified query credential encoding, transport readiness before identity, correlated acknowledgments, database and presence dispatch, typed errors, timeout, and disconnect. |
| Loopback reconnect | PASS | Verified automatic transport reconnect leaves the previous registry entry but sends no replay subscribe. An explicit re-subscribe sent the expected frame. |
| Mocked REST | PASS | Verified publish, broadcast, and presence through public calls. Checked typed response decoding, encoded presence path, shared credential headers and no socket. |
| Browser runtime | NOT RUN | Local loopback tests run under the Flutter VM. |
| Live Superso project | NOT RUN | Tests use only a loopback peer and injected HTTP transport. |

Discrepancies carried into the reference: façade event getters are passive despite their constructor comment, transport readiness precedes server identity, handshake URLs can enter the logger, settings do not alter the transport policy, and automatic reconnect does not restore manual subscriptions.
