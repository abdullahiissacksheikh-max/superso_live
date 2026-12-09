# Coverage report — 0.7.0, 2026-12-09

Source counts derive from the exact published Dart artifact. The HTTP denominator is normalized verb plus route shape. Mock columns count routes exercised in the skill fixture only, independent of publisher tests.

| Domain | Root exports documented | Direct sites | Fixed dispatch rows | Fixed routes discovered | Documented | Source verified | Mock exercised | Missing documentation |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [ai](verification-0.7.0.md) | 15 | 1 | 1 | 1 | 1 | 1 | 1 | 0 |
| [auth](verification-0.7.0.md) | 31 | 34 | 36 | 36 | 36 | 36 | 32 | 0 |
| [database](verification-0.7.0.md) | 37 | 19 | 19 | 17 | 17 | 17 | 17 | 0 |
| [media](verification-0.7.0.md) | 78 | 60 | 105 | 105 | 105 | 105 | 5 | 0 |
| [notification](verification-0.7.0.md) | 53 | 59 | 65 | 64 | 64 | 64 | 20 | 0 |
| [payment](verification-0.7.0.md) | 29 | 19 | 19 | 19 | 19 | 19 | 19 | 0 |
| [realtime](verification-0.7.0.md) | 26 | 3 | 3 | 3 | 3 | 3 | 3 | 0 |
| [storage](verification-0.7.0.md) | 38 | 12 | 11 | 11 | 11 | 11 | 11 | 0 |

Storage also has one dynamic absolute CDN download. It is catalogued and mock exercised separately. HTTP normalization collapses variable labels in path segments. Repeated route shapes can have distinct request bodies or call sites.

| Category | Discovered | Documented | Source verified | Missing |
|---|---:|---:|---:|---:|
| Supported public library entrypoints | 1 | 1 | 1 | 0 |
| Shipped library paths | 53 | 53 | 53 | 0 |
| Root exported names | 353 | 353 | 353 | 0 |
| Root class declarations | 259 | 259 | 259 | 0 |
| Root enum declarations | 52 | 52 | 52 | 0 |
| Root typedef declarations | 5 | 5 | 5 | 0 |
| Root function declarations | 32 | 32 | 32 | 0 |
| Root variable declarations | 5 | 5 | 5 | 0 |
| Explicit public constructor declarations | 377 | 377 | 377 | 0 |
| Explicit public method declarations | 576 | 576 | 576 | 0 |
| Explicit public field declarations | 1207 | 1207 | 1207 | 0 |
| Explicit public enumValue declarations | 227 | 227 | 227 | 0 |
| Explicit public getter declarations | 91 | 91 | 91 | 0 |
| Explicit public operator declarations | 5 | 5 | 5 | 0 |
| Serializer and named decoder implementations | 111 | 111 | 111 | 0 |
| Direct service HTTP sites, including the CDN download | 207 | 207 | 207 | 0 |
| Fixed HTTP dispatch rows | 259 | 259 | 259 | 0 |
| Unique fixed HTTP verb and path shapes | 256 | 256 | 256 | 0 |
| Socket inventory transports | 4 | 4 | 4 | 0 |
| Socket inventory distinctUpgradePaths | 2 | 2 | 2 | 0 |
| Socket inventory generalServerFrames | 9 | 9 | 9 | 0 |
| Socket inventory generalClientFrameVariants | 7 | 7 | 7 | 0 |
| Socket inventory databaseEvents | 7 | 7 | 7 | 0 |
| Socket inventory mediaRoomEvents | 77 | 77 | 77 | 0 |
| Socket inventory mediaSignalingFrameVariants | 12 | 12 | 12 | 0 |
| Socket inventory mediaSignalingStreams | 9 | 9 | 9 | 0 |
| Socket inventory storageEvents | 2 | 2 | 2 | 0 |

Explicit member counts exclude language-synthesized members and count inherited declarations where defined. The signatures preserve mixin, superclass and interface relationships. The root namespace has no named public extensions. The model inventory includes classes, enums and typedefs and the serializer inventory shows shipped conversion expressions.

All fixed and dynamic HTTP operations have compiled typed call adapters. There are 11 practical example files, eight generated adapter libraries, and 40 current skill fixture tests. Selected media, notification and protocol behavior has offline runtime coverage. The guide covers all 77 media room event names, and a loopback test dispatches each. See [current verification](verification-0.7.0.md) for exact test counts and [limitations](limitations.md) for platform scope.

[Coverage inventory](../inventories/coverage.json) · [HTTP inventory](../inventories/http-routes.json) · [Socket inventory](../inventories/websocket-events.json)
