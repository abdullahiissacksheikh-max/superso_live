// Build-only adapter for the existing setup and auth service. No configurable
// backend, token store, redirects or caller-supplied request options.
const allowed = new Set([
  'GET /admin/setup', 'POST /admin/setup', 'POST /admin/login',
  'GET /session', 'GET /admin/me', 'POST /admin/logout',
]);

async function request<T>(method: 'GET' | 'POST', path: string, body?: unknown, signal?: AbortSignal) {
  if (!allowed.has(method + ' ' + path)) throw new Error('Unavailable in limited service.');
  const timeout = AbortSignal.timeout(15000);
  const response = await fetch('/api/v1' + path, {
    method, mode: 'same-origin', credentials: 'same-origin', cache: 'no-store', redirect: 'error',
    signal: signal ? AbortSignal.any([timeout, signal]) : timeout,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok || response.headers.get('X-Superso-Profile') !== 'owner-access') {
    throw new Error('Request unsuccessful. Check your details and try again.');
  }
  const data = await response.json();
  if (data?.success !== true) throw new Error('Request unsuccessful.');
  return { data: data as T };
}

export default {
  get<T>(path: string, options?: { signal?: AbortSignal }) { return request<T>('GET', path, undefined, options?.signal); },
  post<T>(path: string, body?: unknown) { return request<T>('POST', path, body); },
};
