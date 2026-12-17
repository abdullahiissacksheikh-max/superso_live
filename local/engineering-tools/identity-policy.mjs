/** Nonsecret policy specification. This is not an applied Infisical permission. */
export const catalog = Object.freeze(Object.fromEntries(Object.entries({
  '/resend': ['RESEND_API_KEY', 'RESEND_FROM_EMAIL', 'RESEND_REPLY_TO'],
  '/africas-talking': ['AFRICAS_TALKING_API_KEY', 'AFRICAS_TALKING_USERNAME', 'AFRICAS_TALKING_SENDER_ID'],
  '/hormuud': ['HORMUUD_USERNAME', 'HORMUUD_PASSWORD'],
  '/google': ['GOOGLE_CLIENT_ID', 'GOOGLE_CLIENT_SECRET'],
  '/facebook': ['FACEBOOK_APP_ID', 'FACEBOOK_APP_SECRET'],
  '/waafipay': ['WAAFIPAY_MERCHANT_UID', 'WAAFIPAY_API_USER_ID', 'WAAFIPAY_API_KEY', 'WAAFIPAY_API_URL'],
  '/test-accounts': ['SUPER_ADMIN_EMAIL', 'SUPER_ADMIN_PASSWORD', 'DEVELOPER_EMAIL', 'DEVELOPER_PASSWORD'],
}).map(([path, keys]) => [path, Object.freeze(keys)])));
export const provisioningTemplate = Object.freeze({
  version: 1, endpoint: 'https://app.infisical.com/api', organization: 'Personal Engineering Center',
  project: 'Superso Live', projectId: '87ce25b8-d9b0-44f9-b212-4fb14d11f9b4', environment: 'dev',
  identityId: 'OWNER_CREATED_DEVELOPMENT_MACHINE_IDENTITY_ID',
  tokenSource: 'INFISICAL_TOKEN', lifetimeSeconds: 900, maximumLifetimeSeconds: 3600,
  access: [{ path: '/test-accounts', keys: catalog['/test-accounts'], actions: ['read'] }],
  denied: ['production', 'prod', 'staging', 'writes', 'unrelated-projects', 'imports', 'personal-overrides'],
  approvedBy: 'owner-directive-2026-12-15', expiresAt: '2026-12-16T00:00:00.000Z',
});
export function policyError(code = 'IDENTITY_POLICY_DENIED') { const error = new Error(code); error.code = code; return error; }
/** Production is forbidden independently of any caller supplied policy. */
export function authorizeReference(policy, reference, { now = Date.now() } = {}) {
  if (!policy || !reference || policy.environment !== 'dev' || reference.environment !== 'dev' ||
      policy.project !== 'Superso Live' || reference.project !== 'Superso Live' ||
      !/^[a-zA-Z0-9-]{8,128}$/.test(policy.projectId ?? '') || policy.projectId.startsWith('OWNER_') ||
      !policy.approvedBy || policy.approvedBy.startsWith('OWNER_') ||
      !Number.isFinite(Date.parse(policy.expiresAt)) || Date.parse(policy.expiresAt) <= now ||
      !Number.isFinite(policy.lifetimeSeconds) || policy.lifetimeSeconds < 1 || policy.lifetimeSeconds > 3600 ||
      Date.parse(policy.expiresAt) - now > policy.lifetimeSeconds * 1000 ||
      !reference.path || reference.path !== '/test-accounts' ||
      !catalog[reference.path]?.includes(reference.key) || reference.action !== 'read') throw policyError();
  const grant = policy.access?.find(g => g.path === reference.path);
  if (!grant?.keys?.includes(reference.key) || grant.actions?.length !== 1 || grant.actions[0] !== 'read') throw policyError();
  return Object.freeze({ projectId: policy.projectId, environment: 'dev', path: reference.path, key: reference.key });
}
/** Prepare argv only. Does not execute CLI, retrieve a value or alter credentials. */
export function infisicalGetArguments(policy, reference, options) {
  const permitted = authorizeReference(policy, reference, options);
  return ['secrets', 'get', permitted.key, '--projectId', permitted.projectId,
    '--env', permitted.environment, '--path', permitted.path, '--expand=false', '--include-imports=false', '--output=json'];
}
export function requireScopedIdentity(provenance, environment) {
  if (!provenance || provenance.type !== 'machine' || provenance.environment !== 'dev' ||
      provenance.environment !== environment || provenance.permissionEvidence !== 'owner-verified' ||
      !provenance.identityId || provenance.identityId.startsWith('OWNER_') ||
      provenance.credentialVariable !== 'INFISICAL_TOKEN') throw policyError('SCOPED_IDENTITY_UNVERIFIED');
  // This checks an owner-attested manifest only; the actual provider must verify token identity/scope.
  return true;
}
