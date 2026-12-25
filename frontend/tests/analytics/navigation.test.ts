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

// Functions is a build-flag-gated entry: present only inside the
// VITE_FUNCTIONS_ENABLED === 'true' spread, first in the list, never unconditional.
const functionsGate = /\.\.\.\(import\.meta\.env\.VITE_FUNCTIONS_ENABLED === 'true' \? \[\{ label: 'Functions', path: `\$\{basePath\}\/functions`,[^\]]*\}\] : \[\]\),/;

test('Functions sidebar entry exists only behind the VITE_FUNCTIONS_ENABLED flag', () => {
  assert.match(layout, functionsGate);
  assert.equal(labels.filter((l) => l === 'Functions').length, 1, 'exactly one Functions entry');
  assert.equal(labels[0], 'Functions', 'the gated entry is first');
  assert.equal(layout.replace(functionsGate, '').includes("label: 'Functions'"), false, 'no unconditional Functions entry');
});

test('sidebar entries: Logs removed, Analytics enabled, everything else intact', () => {
  assert.deepEqual(labels.slice(1), ['Overview', 'API Keys', 'Authentication', 'Database', 'Realtime', 'Media', 'Storage',
    'Notifications', 'Payment Gateways', 'AI Gateway', 'Analytics', 'Settings']);
  assert.match(layout, /label: 'Analytics',\s+path: `\$\{basePath\}\/analytics`,.*enabled: true },/);
});

test('every sidebar entry, including gated Functions, has an icon', () => {
  // A missing NAV_ICONS key renders an empty icon slot and misaligns the label
  // (found in the 25 December 2026 browser acceptance run for Functions).
  const icons = layout.slice(layout.indexOf('const NAV_ICONS'));
  const keys = new Set([...icons.matchAll(/^ {2,4}(?:'([^']+)'|([A-Za-z]+)): \(/gm)].map((m) => m[1] ?? m[2]));
  for (const label of labels) assert.ok(keys.has(label), `NAV_ICONS has ${label}`);
});

test('analytics route is registered under the project layout', () => {
  assert.match(routes, /<Route path="analytics" element={<ProjectAnalytics \/>} \/>/);
});

test('service-level Logs routes are untouched', () => {
  for (const r of ['DatabaseLogs', 'NotificationLogs', 'PaymentLogs']) assert.ok(routes.includes(r), r);
  assert.ok((routes.match(/path="logs"/g) ?? []).length >= 5);
});
