// Local contract-shaped mock of /api/v1 for Functions dashboard browser acceptance.
// No real backend, no credentials. Fake token only.
import http from 'node:http';
const PORT = Number(process.env.MOCK_PORT || 4599);
const P = '6f1c2a4e-8b3d-4c5e-9f70-1a2b3c4d5e6f';
const F = '0a1b2c3d-4e5f-4a6b-8c7d-9e0f1a2b3c4d';
const S = '11111111-2222-4333-8444-555555555555';
const B = '22222222-3333-4444-8555-666666666666';
const V = '33333333-4444-4555-8666-777777777777';
const C = '44444444-5555-4666-8777-888888888888';
const D = '55555555-6666-4777-8888-999999999999';
const E = '66666666-7777-4888-8999-aaaaaaaaaaaa';
const t = '2026-12-25T10:00:00Z';
const env = 'development';
const base = { project_id: P, environment: env, created_at: t };
const admin = { id: '99999999-0000-4000-8000-000000000001', username: 'acceptance', email: 'owner@example.test', full_name: 'Acceptance Owner', phone: '', country: 'SO', role: 'developer', status: 'active', avatar_url: null, email_verified: true, last_login_at: t, created_at: t };
const project = { id: P, developer_id: admin.id, name: 'Acceptance Project', slug: 'acceptance-project', description: 'Mock project', environment: env, status: 'active', logo_url: null, color: 'blue', region: 'eu-central', timezone: 'UTC', is_archived: false, last_activity_at: t, created_at: t, updated_at: t };
const runtime = { id: 'node-22-amd64', language: 'node', toolchain_version: '22.11.0', image_digest: 'sha256:' + 'a'.repeat(64), adapter_digest: 'sha256:' + 'b'.repeat(64), os: 'linux', arch: 'amd64', protocol: 'superso.functions/1', status: 'qualified', capabilities: ['http-json'], family: 'node' };
const functions = [{ id: F, ...base, name: 'hello-world', description: 'Mock function', runtime_id: runtime.id, enabled: true, state: 'enabled', generation: 3, active_deployment_id: D, updated_at: t }];
const manifest = { runtime_id: runtime.id, entry_point: 'index.js', dependency_manifest: 'package.json', lockfile: 'package-lock.json', protocol: 'superso.functions/1' };
const source = { id: S, ...base, function_id: F, sha256: 'c'.repeat(64), manifest, size_bytes: 2048, state: 'validated' };
const build = { id: B, ...base, function_id: F, source_id: S, state: 'succeeded', version_id: V, cancel_requested: false };
const version = { id: V, ...base, function_id: F, build_id: B, number: 1, artifact_id: '77777777-8888-4999-8aaa-bbbbbbbbbbbb', runtime_id: runtime.id, sha256: 'd'.repeat(64) };
const configuration = { id: C, ...base, function_id: F, revision: 1, environment_variables: { GREETING: 'hello' }, secrets: [], grants: [], limits: { memory_mib: 256, cpu_millis: 500, deadline_seconds: 30, tmp_mib: 64 }, invocation_policy: { mode: 'authenticated', allowed_key_ids: [], max_per_minute: 60 }, retry_policy: { mode: 'none', max_attempts: 1, side_effects: 'none' } };
const deployments = [
  { id: D, ...base, function_id: F, version_id: V, configuration_id: C, state: 'active', generation: 3, cancel_requested: false },
  { id: '88888888-9999-4aaa-8bbb-cccccccccccc', ...base, function_id: F, version_id: V, configuration_id: C, state: 'preparing', generation: 3, cancel_requested: false },
];
const execution = { id: E, ...base, function_id: F, deployment_id: D, state: 'succeeded', attempt_count: 1, deadline_at: '2026-12-25T10:00:30Z', cancel_requested: false };
const result = { execution_id: E, expires_at: '2026-12-26T10:00:00Z', state: 'succeeded', output: { message: 'hello from mock', ok: true } };
const logs = { items: [{ sequence: 1, timestamp: t, source: 'stdout', severity: 'info', message: 'mock log line one' }, { sequence: 2, timestamp: t, source: 'stdout', severity: 'info', message: 'mock log line two' }], next_cursor: null, complete: true, truncated: false };
const page = items => ({ items, page: { next_cursor: null, has_more: false } });

let loggedIn = false;
let mode = 'ok'; // ok | 401 | 403 | 503 | 404route
const unknown = new Set();
const ok = (res, data, status = 200) => send(res, status, { success: true, data });
const fail = (res, status, code, message) => send(res, status, { success: false, error: { code, message, details: { request_id: 'req-mock-' + status } } }, { 'X-Request-Id': 'req-mock-' + status });
function send(res, status, body, headers = {}) { res.writeHead(status, { 'Content-Type': 'application/json', ...headers }); res.end(JSON.stringify(body)); }

function functionsRoute(method, rest, res) {
  if (mode === '401') return fail(res, 401, 'UNAUTHORIZED', 'Authentication required');
  if (mode === '403') return fail(res, 403, 'FORBIDDEN', 'You do not have permission for this Functions resource');
  if (mode === '503') return fail(res, 503, 'SERVICE_UNAVAILABLE', 'Functions service unavailable');
  if (mode === '404route') { res.writeHead(404, { 'Content-Type': 'application/json' }); return res.end(JSON.stringify({ success: false, error: { code: 'ERROR', message: `Cannot ${method} /api/v1/projects/${P}/functions${rest}` } })); }
  const r = rest.replace(/\?.*$/, '');
  if (r === '' && method === 'GET') return ok(res, page(functions));
  if (r === '' && method === 'POST') return ok(res, { ...functions[0], id: 'abababab-cdcd-4efe-8a0a-121212121212', name: 'created-fn', state: 'draft', generation: 1, active_deployment_id: null }, 201);
  if (r === '/runtimes') return ok(res, page([runtime]));
  if (r === `/runtimes/${runtime.id}`) return ok(res, runtime);
  if (['/secrets', '/audit'].includes(r)) return ok(res, page([]));
  if (r === '/quotas') return ok(res, { max_concurrency: 10, max_queue: 100, max_storage_bytes: 1e9, revision: 1, running: 0, queued: 0, storage_bytes: 2048 });
  if (r === '/usage') return ok(res, { from: t, to: t, execution_count: 1, cpu_ms: 10, memory_mib_ms: 100, storage_bytes: 2048, broker_calls: 0 });
  if (r === '/metrics') return ok(res, { from: t, to: t, buckets: [{ at: t, success: 1, failed: 0, timed_out: 0, queue_p95_ms: 5, duration_p95_ms: 12 }] });
  const fp = `/${F}`;
  if (!r.startsWith(fp)) return fail(res, 404, 'NOT_FOUND', 'Function not found');
  const s = r.slice(fp.length);
  if (s === '') return ok(res, functions[0]);
  if (s === '/sources') return ok(res, page([source]));
  if (s === `/sources/${S}`) return ok(res, source);
  if (s === '/builds') return ok(res, page([build]));
  if (s === `/builds/${B}`) return ok(res, build);
  if (s === `/builds/${B}/logs`) return ok(res, logs);
  if (s === '/versions') return ok(res, page([version]));
  if (s === `/versions/${V}`) return ok(res, version);
  if (s === '/configurations') return ok(res, page([configuration]));
  if (s === `/configurations/${C}`) return ok(res, configuration);
  if (s === '/deployments') return ok(res, page(deployments));
  if (s.startsWith('/deployments/') && s.endsWith('/logs')) return ok(res, logs);
  const dep = deployments.find(d => s === `/deployments/${d.id}`); if (dep) return ok(res, dep);
  if (s === '/invoke' && method === 'POST') return ok(res, { kind: 'completed', execution, result });
  if (s === '/executions') return ok(res, page([execution]));
  if (s === `/executions/${E}`) return ok(res, execution);
  if (s === `/executions/${E}/result`) return ok(res, result);
  if (s === `/executions/${E}/logs`) return ok(res, logs);
  if (s === '/triggers') return ok(res, page([]));
  if (s === '/retention') return ok(res, { unreferenced_days: 30, successful_versions: 5 });
  unknown.add(`${method} functions${s}`);
  return fail(res, 404, 'NOT_FOUND', 'Functions resource not found');
}

http.createServer((req, res) => {
  let body = ''; req.on('data', c => { body += c; }); req.on('end', () => {
    const url = req.url || ''; const method = req.method || 'GET';
    if (url.startsWith('/__mock/mode/')) { mode = url.slice('/__mock/mode/'.length); return ok(res, { mode }); }
    if (url === '/__mock/unknown') return ok(res, [...unknown]);
    if (!url.startsWith('/api/v1/')) return fail(res, 404, 'NOT_FOUND', 'Not found');
    const path = url.slice('/api/v1'.length).replace(/\?.*$/, '');
    if (path === '/session') return loggedIn ? ok(res, admin) : fail(res, 401, 'UNAUTHORIZED', 'No session');
    if (path === '/admin/login' && method === 'POST') { loggedIn = true; return ok(res, { token: 'fake-acceptance-token', admin }); }
    if (path === '/admin/logout') { loggedIn = false; return ok(res, {}); }
    if (path === '/admin/me') return ok(res, admin);
    if (path === '/projects' && method === 'GET') return ok(res, [project]);
    if (path === `/projects/${P}`) return ok(res, project);
    const fbase = `/projects/${P}/functions`;
    if (path === fbase || path.startsWith(fbase + '/')) return functionsRoute(method, url.slice('/api/v1'.length + fbase.length), res);
    unknown.add(`${method} ${path}`);
    return fail(res, 404, 'NOT_FOUND', 'Mock: route not stubbed');
  });
}).listen(PORT, '127.0.0.1', () => console.log('mock api on', PORT));
export { P, F, E };
