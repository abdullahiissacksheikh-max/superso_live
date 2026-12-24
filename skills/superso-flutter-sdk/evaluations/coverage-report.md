# Coverage report — 0.8.0, 2026-12-24

Source counts derive from the exact published Dart artifact. The HTTP denominator is normalized verb plus route shape. Mock columns count routes exercised in the skill fixture only, independent of publisher tests.

| Domain | Root exports documented | Direct sites | Fixed dispatch rows | Fixed routes discovered | Documented | Source verified | Mock exercised | Missing documentation |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [ai](verification-0.8.0.md) | 15 | 1 | 1 | 1 | 1 | 1 | 1 | 0 |
| [auth](verification-0.8.0.md) | 31 | 34 | 36 | 36 | 36 | 36 | 32 | 0 |
| [database](verification-0.8.0.md) | 37 | 19 | 19 | 17 | 17 | 17 | 17 | 0 |
| [functions](verification-0.8.0.md) | 9 | 5 | 5 | 4 | 4 | 4 | 0 | 0 |
| [media](verification-0.8.0.md) | 102 | 94 | 143 | 142 | 142 | 142 | 5 | 0 |
| [notification](verification-0.8.0.md) | 53 | 59 | 65 | 64 | 64 | 64 | 20 | 0 |
| [payment](verification-0.8.0.md) | 29 | 19 | 19 | 19 | 19 | 19 | 19 | 0 |
| [realtime](verification-0.8.0.md) | 26 | 3 | 3 | 3 | 3 | 3 | 3 | 0 |
| [storage](verification-0.8.0.md) | 38 | 16 | 15 | 15 | 15 | 15 | 11 | 0 |

Storage also has one dynamic absolute CDN download. It is catalogued and mock exercised separately. HTTP normalization collapses variable labels in path segments. Repeated route shapes can have distinct request bodies or call sites.

| Category | Discovered | Documented | Source verified | Missing |
|---|---:|---:|---:|---:|
| Supported public library entrypoints | 2 | 2 | 2 | 0 |
| Shipped library paths | 66 | 66 | 66 | 0 |
| Root exported names | 457 | 457 | 457 | 0 |
| Root class declarations | 349 | 349 | 349 | 0 |
| Root enum declarations | 60 | 60 | 60 | 0 |
| Root typedef declarations | 8 | 8 | 8 | 0 |
| Root extension declarations | 1 | 1 | 1 | 0 |
| Root function declarations | 34 | 34 | 34 | 0 |
| Root variable declarations | 5 | 5 | 5 | 0 |
| Explicit public constructor declarations | 471 | 471 | 471 | 0 |
| Explicit public field declarations | 1425 | 1425 | 1425 | 0 |
| Explicit public getter declarations | 180 | 180 | 180 | 0 |
| Explicit public method declarations | 706 | 706 | 706 | 0 |
| Explicit public enumValue declarations | 267 | 267 | 267 | 0 |
| Explicit public operator declarations | 5 | 5 | 5 | 0 |
| Serializer and named decoder implementations | 142 | 142 | 142 | 0 |
| Direct service HTTP sites, including the CDN download | 250 | 250 | 250 | 0 |
| Fixed HTTP dispatch rows | 306 | 306 | 306 | 0 |
| Unique fixed HTTP verb and path shapes | 301 | 301 | 301 | 0 |
| Socket inventory transports | 4 | 4 | 4 | 0 |
| Socket inventory distinctUpgradePaths | 2 | 2 | 2 | 0 |
| Socket inventory generalServerFrames | 9 | 9 | 9 | 0 |
| Socket inventory generalClientFrameVariants | 7 | 7 | 7 | 0 |
| Socket inventory databaseEvents | 7 | 7 | 7 | 0 |
| Socket inventory mediaRoomEvents | 105 | 105 | 105 | 0 |
| Socket inventory mediaSignalingFrameVariants | 12 | 12 | 12 | 0 |
| Socket inventory mediaSignalingStreams | 9 | 9 | 9 | 0 |
| Socket inventory storageEvents | 2 | 2 | 2 | 0 |

Explicit member counts exclude language-synthesized members and count inherited declarations where defined. The signatures preserve mixin, superclass and interface relationships. The root namespace has no named public extensions. The model inventory includes classes, enums and typedefs and the serializer inventory shows shipped conversion expressions.

All fixed and dynamic HTTP operations have compiled typed call adapters. There are 11 practical example files, eight generated adapter libraries, and 40 current skill fixture tests. Selected media, notification and protocol behavior has offline runtime coverage. The guide covers all 105 media room event names, and a loopback test dispatches each. See [current verification](verification-0.8.0.md) for exact test counts and [limitations](limitations.md) for platform scope.

[Coverage inventory](../inventories/coverage.json) · [HTTP inventory](../inventories/http-routes.json) · [Socket inventory](../inventories/websocket-events.json)
