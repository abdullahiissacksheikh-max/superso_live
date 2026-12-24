"""Resolve 0.8.0 helper dispatches and render searchable API and route catalogs."""
from collections import Counter, defaultdict
import json
from pathlib import Path
import re

root = Path(__file__).resolve().parent.parent
inventory = root / 'inventories'
references = root / 'references'
domains = {
    'ai': 'ai-gateways', 'auth': 'authentication', 'database': 'database',
    'media': 'media', 'notification': 'notifications', 'payment': 'payments',
    'realtime': 'realtime', 'storage': 'storage', 'functions': 'functions',
}

def load(name):
    return json.loads((inventory / f'{name}.json').read_text())

def save(name, data):
    (inventory / f'{name}.json').write_text(json.dumps(data, indent=2, ensure_ascii=False) + '\n')

def page(name, data):
    target = references / name
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(data.strip() + '\n')

def compact(value):
    return ' '.join(value.split())

def inline(value):
    return '`' + compact(str(value)).replace('|', '\\|') + '`'

def unquote(value):
    parts = re.findall(r"'([^']*)'", value)
    if not parts:
        raise ValueError(value)
    return ''.join(parts)

def route(expr):
    expr = compact(expr)
    # 0.7.0 notification methods keep their path in a local variable (see notification_module.dart).
    local_paths = {
        'templatesPath': '/notifications/events/:id/templates',
        'testPath': '/notifications/events/:id/test',
        'retryPath': '/notifications/queue/:id/retry',
        'devicePath': '/notifications/devices/:deviceId',
        'unregisterPath': '/notifications/devices/:deviceId',
        'channelPath': '/notifications/channels/:channel',
    }
    if expr in local_paths:
        return local_paths[expr]
    helpers = {'_sessionPath': '/media/sessions/', '_sessionParticipantPath': '/media/sessions/',
               '_voicePath': '/media/voice-rooms/'}
    for helper, prefix in helpers.items():
        if expr.startswith(helper+'('):
            ids = re.match(r'\w+\(\s*(\w+)(?:,\s*(participantId))?', expr)
            first, participant = ids.groups()
            suffix = unquote(expr) if "'" in expr else ''
            expr = "'" + prefix + ':' + first + ('/participants/:'+participant if participant else '') + suffix + "'"
            break
    expr = re.sub(r'\$\{?_docPath\(collection, docId\)\}?|^_docPath\(collection, docId\)$',
                  '/database/collections/:collection/documents/:docId', expr)
    result = unquote(expr) if expr.startswith("'") else expr
    result = re.sub(r'\$\{encodeSegment\((\w+)\.toString\(\)\)\}', r':\1', result)
    result = re.sub(r'\$\{_id\((\w+)\)\}', r':\1', result)
    result = re.sub(r'\$\{encodeSegment\((\w+)\)\}', r':\1', result)
    result = re.sub(r'\$(\w+)', r':\1', result)
    if not result.startswith('/') or '$' in result or '(' in result:
        raise ValueError(f'Unresolved route {expr}')
    return result

dispatches = load('http-dispatches')
calls = load('dispatch-helper-calls')
routes = []
for site in dispatches:
    fn = site['operation']
    owner = site['owner']
    domain = site['file'].split('/')[2]
    site_id = f"{site['file']}:{site['line']}"
    expr = site['pathExpression']
    method = site['method']
    base = {'domain': domain, 'site': site_id, 'method': method,
            'operation': f'{owner}.{fn}' if owner else fn, 'pathExpression': expr,
            'wire': site['named'], 'typeArguments': site['typeArguments']}
    if site.get('transport') == 'absolute URL through package:http':
        routes.append({**base, 'path': None, 'dynamicUrl': expr,
                       'transport': site['transport']})
        continue
    if fn in ('_join', '_self', '_act', '_host', '_decide', '_item', '_list'):
        wrappers = [c for c in calls if c['file'] == site['file'] and c['callee'] == fn
                    and (c['owner'] == owner or fn == '_join')]
        if fn == '_item':
            wrappers = [c for c in wrappers if unquote(c['arguments'][0]) == method]
        assert wrappers, (site_id, fn)
        for caller in wrappers:
            args = caller['arguments']
            if fn == '_join':
                resolved = route(args[2])
            elif fn == '_list':
                resolved = route(args[0])
            elif fn == '_item':
                resolved = '/notifications/inbox/:id' + unquote(args[2])
            else:
                resolved = route(expr).replace(':action', unquote(args[2])).replace(':decision', unquote(args[2]))
            routes.append({**base, 'path': resolved,
                           'operation': f"{caller['owner']}.{caller['operation']}",
                           'dispatch': f"{caller['file']}:{caller['line']}",
                           'dispatchArguments': args})
    elif owner == 'FunctionsModule' and expr == 'path':
        # 0.8.0 Functions keep the path in a local variable (see functions_module.dart).
        local = {'invoke': '/functions/:functionId/invoke', 'invokeAsync': '/functions/:functionId/invoke',
                 'cancelExecution': '/functions/executions/:executionId/cancel'}
        routes.append({**base, 'path': local[fn]})
    elif owner == 'OAuthModule' and fn in ('start', 'complete'):
        for provider in ('google', 'facebook'):
            routes.append({**base, 'path': '/auth/' + provider + '/' + fn})
    else:
        routes.append({**base, 'path': route(expr)})
assert {r['site'] for r in routes} == {f"{x['file']}:{x['line']}" for x in dispatches}
save('http-routes', routes)

def namespace(rows):
    groups = defaultdict(list)
    for row in rows:
        groups[row['file']].append(row)
    return groups

rows = load('public-api')
members = [m for row in rows for m in row.get('members', [])]
save('models-and-types', [row for row in rows if row['kind'] in
                         {'class','enum','typedef','mixin','extension','extensionType'}])
groups = namespace(rows)
module_index = defaultdict(list)
for file, entries in sorted(groups.items()):
    parts = file.split('/')
    module = parts[2] if len(parts) > 2 else 'core'
    basename = Path(file).stem
    details = []
    for item in entries:
        sig = item['signature']
        own = item.get('members')
        if own is not None:
            sig += ' {\n' + '\n'.join('  ' + compact(m['signature']) for m in own) + '\n}'
        details.append(f"## {item['name']}\n\n{item['kind'].title()} from {inline(file+':'+str(item['line']))}.\n\n"
                       f'```dart\n{sig}\n```')
        if own:
            details.append('\n'.join(f"- {inline(m['name'])} {m['kind']} at line {m['line']}" for m in own))
    target = f'{module}/{basename}.md'
    page(f'api/{target}', f'# {basename}\n\n[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.\n\n' + '\n\n'.join(details))
    module_index[module].append(f'- [{basename}]({basename}.md) · ' +
                                ', '.join(inline(x['name']) for x in entries))
for module, links in sorted(module_index.items()):
    page(f'api/{module}/index.md', f'# {module} API\n\n[All root exports](../index.md)\n\n' + '\n'.join(links))
page('api/index.md', '# Public Dart API\n\n'
     "Import `package:superso_flutter_sdk/superso_flutter_sdk.dart`. "
     f'There are {len(rows)} exported names. The per-library signatures link declarations to their shipped source paths. '
     'Class members are counted where declared. Dart-provided inherited members, implicit field accessors, and synthesized constructors are outside the explicit declaration count. '
     'Published `lib/src/` libraries are implementation paths even when an individual declaration is re-exported from the root.\n\n'
     + '\n'.join(f'- [{mod}]({mod}/index.md)' for mod in sorted(module_index))
     + '\n\n[Root inventory](../../inventories/public-api.json) · [Export chains](../../inventories/libraries.json) · '
       '[Subpath-only declarations](../../inventories/internal-library-declarations.json) · [Serialization](../../inventories/serialization.json)')

by_domain = defaultdict(list)
for r in routes:
    by_domain[r['domain']].append(r)
for domain, records in sorted(by_domain.items()):
    headers = ['| Operation | Method and relative path | Response data type | Source |',
               '|---|---|---|---|']
    for r in records:
        target = r['path'] or r['dynamicUrl']
        data_type = ', '.join(r['typeArguments'] or []) or 'Uint8List'
        headers.append(f"| {inline(r['operation'])} | {inline(r['method']+' '+target)} | "
                       f"{inline(data_type)} | {inline(r['site'])}"
                       + (f" / {inline(r['dispatch'])}" if 'dispatch' in r else '') + ' |')
    page(f'http/{domain}.md', f'# HTTP routes for {domain}\n\n'
         f'[Domain behavior and usage](../{domains[domain]}.md). '
         'This table records concrete dispatches. Use the '
         '[route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, '
         'including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/' + domain + '.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.\n\n'
         + '\n'.join(headers))
page('http/index.md', '# HTTP contracts\n\n'
     'Relative paths below are appended to the configured base, including payment paths. CDN downloads use an absolute response URL. '
     'Path placeholders represent values, while source expressions in the inventory preserve exact encoding. '
     'OAuth URL construction, generic caller-supplied HTTP client paths and WebSocket upgrades are counted separately.\n\n'
     + '\n'.join(f'- [{domain}]({domain}.md) · {len(group)} operation dispatch rows'
                 for domain, group in sorted(by_domain.items())) +
     '\n\n[Direct call sites](../../inventories/http-dispatches.json) · '
     '[Expanded dispatches](../../inventories/http-routes.json) · [Transport sites](../../inventories/transport-sites.json)')
coverage = {
    'exportedNames': len(rows),
    'publicEntrypoints': sum(lib['entrypoint'] for lib in load('libraries')),
    'shippedLibraries': len(load('libraries')),
    'rootByKind': dict(Counter(row['kind'] for row in rows)),
    'explicitMembers': dict(Counter(m['kind'] for m in members)),
    'serializerImplementations': len(load('serialization')),
    'directSdkHttpSites': len(dispatches),
    'concreteHttpRows': sum(r['path'] is not None for r in routes),
    'dynamicAbsoluteHttpRows': sum(r['path'] is None for r in routes),
    'normalizedVerbAndPathShapes': len({(r['method'], re.sub(r':\w+', ':param', r['path'])) for r in routes if r['path'] is not None}),
    'domains': {domain: {
        'rootExports': sum(f'lib/src/{domain}/' in row['file'] for row in rows),
        'directSites': sum(f'lib/src/{domain}/' in site['file'] for site in dispatches),
        'concreteHttpRows': sum(r['path'] is not None for r in records),
        'dynamicAbsoluteHttpRows': sum(r['path'] is None for r in records),
        'routeShapes': len({(r['method'], re.sub(r':\w+', ':param', r['path'])) for r in records if r['path'] is not None}),
    } for domain, records in sorted(by_domain.items())},
}
for row in rows:
    parts = row['file'].split('/')
    module = parts[2] if len(parts) > 2 else 'core'
    doc = (references / f"api/{module}/{Path(row['file']).stem}.md").read_text()
    assert f"## {row['name']}\n" in doc
    for member in row.get('members', []):
        assert inline(member['name']) + ' ' + member['kind'] in doc
save('coverage', coverage)
print(json.dumps(coverage, indent=2))

# Compile every distinct route operation against the public root. These adapters
# show correct calls for every operation. Practical scenarios are in examples/lib.
owners = {r['name']: r for r in rows}
target = root / 'examples/lib/routes'
target.mkdir(parents=True, exist_ok=True)
for domain, records in sorted(by_domain.items()):
    content = [
        '// Generated from shipped declarations. See scripts/render.py.',
        "import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';",
    ]
    if any(r['dynamicUrl'] for r in records if 'dynamicUrl' in r):
        content.insert(1, "import 'dart:typed_data';")
    for operation in sorted({r['operation'] for r in records}):
        owner, method = operation.split('.')
        declaration = next(m for m in owners[owner]['members'] if m['name'] == method)
        # Generic methods (0.8.0 Functions: invoke<T>, getResult<T>) keep their type parameters.
        generic = re.search(r'\b' + re.escape(method) + r'(<[^>(]*>)?\(', declaration['signature'])
        type_params = generic.group(1) or ''
        params = declaration['signature'][generic.end():][:-1].strip()
        params = ', ' + params if params else ''
        parameters = declaration.get('parameters', [])
        passed = ', '.join((a['name']+': ' if a['named'] else '')+a['name']
                           for a in parameters)
        name = owner[0].lower() + owner[1:] + method[0].upper() + method[1:]
        paths = ', '.join(r['method']+' '+(r['path'] or r['dynamicUrl'])
                          for r in records if r['operation'] == operation)
        content.extend(['', f'/// {paths}',
                        f"{declaration['returnType']} {name}{type_params}({owner} receiver{params}) =>",
                        f'    receiver.{method}{type_params}({passed});'])
    (target / f'{domain}.dart').write_text('\n'.join(content) + '\n')
