// Sidebar regression: Analytics is enabled and routed; the Logs entry is gone;
// no other entry disappeared; per-service Logs pages/routes still exist.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

// Run from frontend/ (see analyticsModel.test.ts header).
const root = process.cwd();
const layout = readFileSync(resolve(root, 'src/pages/projects/ProjectLayout.tsx'), 'utf8');
const routes = readFileSync(resolve(root, 'src/routes/AppRoutes.tsx'), 'utf8');
const labels = [...layout.matchAll(/\{\s*label:\s*'([^']+)'/g)].map((m) => m[1]);

test('sidebar entries: Logs removed, Analytics enabled, everything else intact', () => {
  assert.deepEqual(labels, ['Overview', 'API Keys', 'Authentication', 'Database', 'Realtime', 'Media', 'Storage',
    'Notifications', 'Payment Gateways', 'AI Gateway', 'Analytics', 'Settings']);
  assert.match(layout, /label: 'Analytics',\s+path: `\$\{basePath\}\/analytics`,.*enabled: true },/);
});

test('analytics route is registered under the project layout', () => {
  assert.match(routes, /<Route path="analytics" element={<ProjectAnalytics \/>} \/>/);
});

test('service-level Logs routes are untouched', () => {
  for (const r of ['DatabaseLogs', 'NotificationLogs', 'PaymentLogs']) assert.ok(routes.includes(r), r);
  assert.ok((routes.match(/path="logs"/g) ?? []).length >= 5);
});
