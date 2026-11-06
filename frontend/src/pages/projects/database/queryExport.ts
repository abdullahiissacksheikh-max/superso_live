import type { Cell, SheetData } from 'write-excel-file/browser';
import type { Document } from '../../../types/database.types';

export function flattenDocumentsForExport(docs: Document[]): Record<string, unknown>[] {
  return docs.map((doc) => Object.fromEntries([
    ['doc_id', doc.doc_id],
    ['created_at', doc.created_at],
    ['updated_at', doc.updated_at],
    ...Object.entries(doc.data ?? {}).map(([key, value]) =>
      [key, value !== null && typeof value === 'object' ? JSON.stringify(value) : value]),
  ]));
}

function escapeSpreadsheetCharacter(character: string): string {
  return `_x${character.charCodeAt(0).toString(16).padStart(4, '0')}_`;
}

function textCell(value: string): Cell {
  if (value === '') return { type: String, value, format: '@' };
  if (value.length > 32767) throw new Error('Excel cells cannot exceed 32,767 characters.');
  // Preserve control characters using SpreadsheetML escapes. Escape literal
  // lookalikes first so Excel reads them as text instead of decoding them.
  let text = value
    .replace(/_(?=x[0-9a-f]{4}_)/gi, '_x005F_')
    .replace(/[\x00-\x08\x0b-\x1f\x7f-\x9f\ud800-\udfff\ufdd0-\ufdef\ufffd-\uffff]/gu,
      escapeSpreadsheetCharacter)
    .replace(/[\u{10000}-\u{10ffff}]/gu, (character) =>
      (character.codePointAt(0)! & 0xffff) < 0xfffe ? character :
        escapeSpreadsheetCharacter(character[0]) + escapeSpreadsheetCharacter(character[1]));
  // The writer's shared-string index inherits Object.prototype. Escape
  // collisions to keep the cell addressable without changing its text.
  if (Object.hasOwn(Object.prototype, text)) {
    text = escapeSpreadsheetCharacter(text[0]) + text.slice(1);
  }
  // A string cell is never a formula, even if it starts with =, +, - or @.
  return { type: String, value: text };
}

function valueCell(value: unknown): Cell {
  if (value == null) return null;
  if (typeof value === 'number' || typeof value === 'boolean') return value;
  return textCell(String(value));
}

export async function createQueryWorkbook(docs: Document[]) {
  const { default: writeExcelFile } = await import('write-excel-file/browser');
  const rows = flattenDocumentsForExport(docs);
  const columns = new Map<string, number>();
  for (const row of rows) {
    for (const name of Object.keys(row)) {
      if (!columns.has(name)) columns.set(name, columns.size);
    }
  }
  if (columns.size > 16384) throw new Error('Excel worksheets cannot exceed 16,384 columns.');

  const data: SheetData = columns.size ? [[...columns.keys()].map(textCell)] : [];
  for (const row of rows) {
    const cells: Cell[] = [];
    for (const [key, value] of Object.entries(row)) cells[columns.get(key)!] = valueCell(value);
    data.push(cells);
  }
  return writeExcelFile(data, { sheet: 'Results' }, {
    features: [{
      files: {
        transform: {
          'xl/worksheets/sheet{id}.xml': {
            // The writer emits an empty styled cell for ''. It is the only
            // styled blank we emit. Keep it distinct from null/undefined.
            transform: (xml) => xml.replace(
              /<c (r="[A-Z]+[1-9]\d*" s="\d+")\/>/g,
              '<c $1 t="inlineStr"><is><t></t></is></c>',
            ),
          },
        },
      },
    }],
  });
}
