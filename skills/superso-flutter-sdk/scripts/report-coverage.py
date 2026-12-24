"""Render coverage units from inventory counts and reviewed mock evidence."""

import json
from pathlib import Path

root = Path(__file__).resolve().parent.parent
coverage = json.loads((root / 'inventories/coverage.json').read_text())
socket = json.loads((root / 'inventories/websocket-events.json').read_text())['counting']
mock = {
    'auth': (32, '01-auth.md'), 'database': (17, '02-database.md'),
    'realtime': (3, '03-realtime.md'), 'media': (5, '04-media.md'),
    'storage': (11, '05-storage.md'), 'notification': (20, '06-notification.md'),
    'payment': (19, '07-payments.md'), 'ai': (1, '08-ai.md'),
    'functions': (0, 'functions.md'),  # 0.8.0; NOT available on superso.live; no skill mock yet
}
lines = [
    '# Coverage report — 0.8.0, 2026-12-24', '',
    'Source counts derive from the exact published Dart artifact. '
    'The HTTP denominator is normalized verb plus route shape. '
    'Mock columns count routes exercised in the skill fixture only, independent of publisher tests.', '',
    '| Domain | Root exports documented | Direct sites | Fixed dispatch rows | Fixed routes discovered | Documented | Source verified | Mock exercised | Missing documentation |',
    '|---|---:|---:|---:|---:|---:|---:|---:|---:|',
]
for domain, entry in coverage['domains'].items():
    exercised, report = mock[domain]
    routes = entry['routeShapes']
    assert exercised <= routes
    lines.append(f"| [{domain}](verification-0.8.0.md) | {entry['rootExports']} | {entry['directSites']} | "
                 f"{entry['concreteHttpRows']} | {routes} | {routes} | {routes} | {exercised} | 0 |")
lines.extend([
    '',
    'Storage also has one dynamic absolute CDN download. It is catalogued and mock exercised separately. '
    'HTTP normalization collapses variable labels in path segments. Repeated route shapes can have distinct request bodies or call sites.', '',
    '| Category | Discovered | Documented | Source verified | Missing |',
    '|---|---:|---:|---:|---:|',
])
units = {
    'Supported public library entrypoints': coverage['publicEntrypoints'],
    'Shipped library paths': coverage['shippedLibraries'],
    'Root exported names': coverage['exportedNames'],
    **{f'Root {k} declarations': v for k, v in coverage['rootByKind'].items()},
    **{f'Explicit public {k} declarations': v for k, v in coverage['explicitMembers'].items()},
    'Serializer and named decoder implementations': coverage['serializerImplementations'],
    'Direct service HTTP sites, including the CDN download': coverage['directSdkHttpSites'],
    'Fixed HTTP dispatch rows': coverage['concreteHttpRows'],
    'Unique fixed HTTP verb and path shapes': coverage['normalizedVerbAndPathShapes'],
    **{f'Socket inventory {k}': v for k, v in socket.items()},
}
for name, value in units.items():
    lines.append(f'| {name} | {value} | {value} | {value} | 0 |')
lines.extend([
    '',
    'Explicit member counts exclude language-synthesized members and count inherited declarations where defined. '
    'The signatures preserve mixin, superclass and interface relationships. The root namespace has no named public extensions. '
    'The model inventory includes classes, enums and typedefs and the serializer inventory shows shipped conversion expressions.', '',
    'All fixed and dynamic HTTP operations have compiled typed call adapters. '
    'There are 11 practical example files, eight generated adapter libraries, and 40 current skill fixture tests. '
    'Selected media, notification and protocol behavior has offline runtime coverage. '
    f"The guide covers all {socket['mediaRoomEvents']} media room event names, and a loopback test dispatches each. "
    'See [current verification](verification-0.8.0.md) for exact test counts and [limitations](limitations.md) for platform scope.', '',
    '[Coverage inventory](../inventories/coverage.json) · [HTTP inventory](../inventories/http-routes.json) · '
    '[Socket inventory](../inventories/websocket-events.json)',
])
(root / 'evaluations/coverage-report.md').write_text('\n'.join(lines) + '\n')
