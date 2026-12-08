"""Validate published evidence, inventory schema boundaries and local links."""

import json
from pathlib import Path
import re
from urllib.parse import unquote

root = Path(__file__).resolve().parent.parent
inventories = {p.stem: json.loads(p.read_text()) for p in (root / 'inventories').glob('*.json')}
required = {
    'provenance', 'public-api', 'libraries', 'http-routes', 'http-dispatches',
    'models-and-types', 'serialization', 'websocket-events', 'media-contracts',
    'coverage', 'realtime-events', 'storage-events',
}
assert required <= set(inventories), required - set(inventories)
published = {x['path'] for x in inventories['provenance']['files']}
assert inventories['provenance']['sha256'] == inventories['provenance']['publisherSha256']
root_exports = inventories['public-api']
assert all(r['file'] in published for r in root_exports)
assert len({r['name'] for r in root_exports}) == len(root_exports)
routes = inventories['http-routes']
raw = inventories['http-dispatches']
assert {r['site'] for r in routes} == {f"{x['file']}:{x['line']}" for x in raw}
assert all(r.get('path') or r.get('dynamicUrl') for r in routes)
assert all(r['site'].split(':')[0] in published for r in routes)
assert all(r.get('dispatch', r['site']).split(':')[0] in published for r in routes)
owner_names = {row['name']: {m['name'] for m in row.get('members', [])}
               for row in root_exports}
for row in routes:
    owner, operation = row['operation'].split('.')
    assert operation in owner_names[owner], row['operation']

bad = []
count = 0
for f in root.rglob('*.md'):
    content = re.sub(r'(?ms)^\s*```.*?^\s*```[^\n]*', '', f.read_text())
    for target in re.findall(r'\[[^\]\n]+\]\(([^\s)]+)\)', content):
        if re.match(r'^https?://', target):
            continue
        count += 1
        path, _, anchor = unquote(target).partition('#')
        resolved = (f.parent / path).resolve() if path else f.resolve()
        if not resolved.is_relative_to(root) or not resolved.is_file():
            bad.append(f'{f.relative_to(root)} -> {target}')
        elif anchor and resolved.suffix == '.md':
            anchors = {re.sub(r'[^\w -]', '', title.lower().strip()).replace(' ', '-')
                       for title in re.findall(r'(?m)^#{1,6} (.+)$', resolved.read_text())}
            if anchor not in anchors:
                bad.append(f'{f.relative_to(root)} -> {target}')
if bad:
    raise SystemExit('\n'.join(bad))
print(f'PASS: {count} local links, {len(inventories)} JSON inventories and route/public-operation reconciliation')
