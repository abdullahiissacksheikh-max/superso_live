// Render references/media-events.md rows from inventories/media-events.json (published MediaEventPayloadMap).
import fs from 'node:fs';
import { fileURLToPath } from 'node:url';
const file = p => fileURLToPath(new URL('../' + p, import.meta.url));
const events = JSON.parse(fs.readFileSync(file('inventories/media-events.json'), 'utf8')).realtime.events;
const head = '| Event | Payload | Helper | Declaration line |\n|---|---|---|---:|\n';
const text = fs.readFileSync(file('references/media-events.md'), 'utf8');
const [before, after] = text.split(head);
if (after === undefined) throw Error('media-events.md table header not found');
const footer = after.slice(after.indexOf('\n\n'));
const cell = v => String(v).replace(/\s+/g, ' ').replaceAll('|', '\\|');
const rows = events.map(e => `| \`${e.name}\` | \`${cell(e.payload)}\` | ${e.helpers.map(h => '`' + h.method + '`').join(', ') || '—'} | ${e.declaration.split(':').at(-1)} |`).join('\n');
fs.writeFileSync(file('references/media-events.md'), before + head + rows + footer);
console.log(`media-events.md: ${events.length} events`);
