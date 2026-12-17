// Export exactly the visible filtered page. Do not include recipients or payloads.
const columns = ['id', 'channel', 'source', 'provider', 'status', 'attempts', 'created_at'] as const;
type Row = Record<(typeof columns)[number], string | number>;

function cell(value: string | number) {
  const text = String(value ?? '');
  const safe = /^[\s\u0000-\u001f]*[=+@-]/.test(text) ? "'" + text : text;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function queueCsv(rows: Row[]): string {
  return [columns.join(','), ...rows.map(row => columns.map(k => cell(row[k])).join(','))].join('\r\n') + '\r\n';
}

export function downloadQueuePage(rows: Row[]) {
  const link = document.createElement('a');
  link.href = URL.createObjectURL(new Blob([queueCsv(rows)], { type: 'text/csv;charset=utf-8' }));
  link.download = 'notification-queue.csv';
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 1000);
}
