"""Render references/media-events.md from inventories/media-contracts.json (MediaEvents.all)."""
import json
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
events = json.loads((root / 'inventories/media-contracts.json').read_text())['realtime']['events']
page = root / 'references/media-events.md'
text = page.read_text()
header, _, rest = text.partition('| Event | Dart constant | Bundled description | Source line |\n|---|---|---|---:|\n')
footer = rest[rest.index('\n\n'):] if '\n\n' in rest else '\n'
header = re.sub(r'The tables list all \d+ names', f'The tables list all {len(events)} names', header)
cell = lambda v: str(v).replace('|', '\\|')
rows = ''.join(f"| `{e['name']}` | `{e['symbol']}` | {cell(e['description'])} | {e['source'].rsplit(':', 1)[1]} |\n" for e in events)
page.write_text(header + '| Event | Dart constant | Bundled description | Source line |\n|---|---|---|---:|\n' + rows.rstrip('\n') + footer)
print(f'media-events.md: {len(events)} events')
