> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Specialist 06 — Notifications

Source: verified pub.dev archive for `superso_flutter_sdk@0.5.1`. Reviewed `notification.dart`, `notification_module.dart`, and `notification_types.dart`, the shared HTTP client, and the generated route inventory.

| Check | Status | Evidence |
| --- | --- | --- |
| Public surfaces and route evidence | PASS | Reconciled notification façade, exported submodules and models with 53 direct transport call sites, 61 resolved dispatch rows, and 60 distinct method/path pairs. The two preference GET forms share a route. |
| Event and push boundary | PASS | Notification events are stored REST definitions with trigger/history operations. Device registration sends existing tokens over REST. The module has no WebSocket or event subscription. |
| Dart example and test analysis | PASS | `dart analyze lib/notifications.dart test/notifications_test.dart` from `examples/` reported no issues with strict language checks. |
| Mocked workflows | PASS | Four scenarios in `flutter test --no-pub --reporter expanded test/notifications_test.dart`. Covered headers, encoded IDs, wire keys, event dry run and template test send, event mappings, inbox click PATCH (historical 0.5.1 behavior; 0.5.3 sends POST), schedule/device/preference writes, analytics default filter and validation/error mapping. |
| Live notifications and device push delivery | NOT RUN | Tests used an injected HTTP mock. |

Key runtime differences from potentially misleading comments: the Flutter package has no template preview method, the shared result retains broadcast and trigger specifics under `raw`, and HTTP 422 from trigger maps to base `NotificationError` rather than the exported `EventError` subclass.
