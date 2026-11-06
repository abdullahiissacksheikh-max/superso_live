import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { test } from 'node:test';
import { createQueryWorkbook } from '../../src/pages/projects/database/queryExport.ts';

const iso = '2026-04-05T12:34:56.000Z';

function doc(id, data) {
  return { doc_id: id, created_at: iso, updated_at: iso, data };
}

// An independent standard-library ZIP/XML reader checks emitted OOXML cell
// types and values. Using the writer's object model would miss output defects.
async function readWorkbook(documents) {
  const workbook = await createQueryWorkbook(documents);
  const blob = await workbook.toBlob();
  assert.equal(blob.type, 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet');
  const output = execFileSync('python3', ['-c', String.raw`
import io, json, re, sys, zipfile
from xml.etree import ElementTree as ET

ns = {"s": "http://schemas.openxmlformats.org/spreadsheetml/2006/main"}
def decode(s):
    return re.sub(r"_x([0-9a-fA-F]{4})_", lambda m: chr(int(m.group(1), 16)), s)
with zipfile.ZipFile(io.BytesIO(sys.stdin.buffer.read())) as archive:
    assert archive.testzip() is None
    workbook = ET.fromstring(archive.read("xl/workbook.xml"))
    sheets = [sheet.attrib["name"] for sheet in workbook.findall("s:sheets/s:sheet", ns)]
    strings = ET.fromstring(archive.read("xl/sharedStrings.xml"))
    values = [decode(t.text or "") for t in strings.findall("s:si/s:t", ns)]
    sheet = ET.fromstring(archive.read("xl/worksheets/sheet1.xml"))
    rows = []
    formulas = len(sheet.findall(".//s:f", ns))
    for row in sheet.findall("s:sheetData/s:row", ns):
        result = []
        for cell in row.findall("s:c", ns):
            col = re.match(r"[A-Z]+", cell.attrib["r"])[0]
            index = 0
            for letter in col:
                index = index * 26 + ord(letter) - ord("A") + 1
            result.extend([None] * (index - len(result) - 1))
            val = cell.findtext("s:v", namespaces=ns)
            kind = cell.get("t", "n")
            result.append(
                values[int(val)] if kind == "s" else
                decode(cell.findtext("s:is/s:t", default="", namespaces=ns)) if kind == "inlineStr" else
                val == "1" if kind == "b" else
                float(val) if kind == "n" and val is not None else val
            )
        rows.append(result)
    print(json.dumps({"sheets": sheets, "rows": rows, "formulas": formulas}))
`], { input: Buffer.from(await blob.arrayBuffer()), maxBuffer: 8 * 1024 * 1024 });
  return JSON.parse(output.toString());
}

test('Excel workbook round-trips typed values, document fields, dates and Unicode', async () => {
  const data = {
    count: 0,
    amount: 7.25,
    disabled: false,
    enabled: true,
    nested: { city: 'Nairobi' },
    array: [1, 'two', null],
    nullValue: null,
    undefinedValue: undefined,
    timestamp: iso,
    date: new Date(iso),
    unicode: '  Café 😀 你好 �\t\n\r\u0003 _x1234_ _X3456_ \ud800 \u{1fffe}Z \u{10ffff} X  ',
  };
  const { sheets, rows, formulas } = await readWorkbook([
    doc('one', data), doc('two', { amount: -7.25, toString: 'constructor', tail: 'last', ['__proto__']: '__proto__' }),
  ]);
  assert.deepEqual(sheets, ['Results']);
  assert.equal(formulas, 0);
  assert.deepEqual(rows, [
    ['doc_id', 'created_at', 'updated_at', ...Object.keys(data), 'toString', 'tail', '__proto__'],
    ['one', iso, iso, 0, 7.25, false, true, '{"city":"Nairobi"}', '[1,"two",null]', null, null, iso, JSON.stringify(iso), data.unicode],
    ['two', iso, iso, null, -7.25, ...Array(9).fill(null), 'constructor', 'last', '__proto__'],
  ]);
});

test('formula-like headers and values are literal text and never OOXML formulas', async () => {
  const payloads = ['=1+2', '+2+3', '-2+3', '@SUM(A1:A2)', '\t=1+2', '\r=1+2', ' =1+2', '<f>1+2</f>'];
  const { rows, formulas } = await readWorkbook([doc('one', Object.fromEntries(payloads.map(p => [p, p])))]);
  assert.equal(formulas, 0);
  assert.deepEqual(rows[0].slice(3), payloads);
  assert.deepEqual(rows[1].slice(3), payloads);
});

test('empty results produce an empty Results worksheet', async () => {
  const { sheets, rows, formulas } = await readWorkbook([]);
  assert.deepEqual(sheets, ['Results']);
  assert.deepEqual(rows, []);
  assert.equal(formulas, 0);
});

test('a maximum-sized 1000-row query page retains every record', async () => {
  const documents = Array.from({ length: 1000 }, (_, index) => doc(String(index), {
    index, active: index % 2 === 0, name: `Value ${index}`,
  }));
  const { rows } = await readWorkbook(documents);
  assert.equal(rows.length, 1001);
  for (const [index, row] of rows.slice(1).entries()) {
    assert.deepEqual(row, [String(index), iso, iso, index, index % 2 === 0, `Value ${index}`]);
  }
});

test('oversized sheets and cells reject rather than losing data silently', async () => {
  await assert.rejects(createQueryWorkbook([doc('one', { value: 'x'.repeat(32768) })]), /32,767/);
  const columns = Object.fromEntries(Array.from({ length: 16382 }, (_, index) => [`field-${index}`, null]));
  await assert.rejects(createQueryWorkbook([doc('one', columns)]), /16,384/);
});

test('empty strings stay text while null remains blank', async () => {
  const { rows } = await readWorkbook([doc('one', { empty: '', nullValue: null, tail: 'last' })]);
  assert.deepEqual(rows, [
    ['doc_id', 'created_at', 'updated_at', 'empty', 'nullValue', 'tail'],
    ['one', iso, iso, '', null, 'last'],
  ]);
});
