import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { randomUUID } from 'node:crypto';

export class MailSafetyError extends Error { constructor(code) { super(code); this.code = code; } }
const deny = code => { throw new MailSafetyError(code); };
const uuid = value => typeof value === 'string' && /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
const date = value => { const n = new Date(value).getTime(); if (!Number.isFinite(n)) deny('INVALID_TIME'); return n; };

// Injected clients make every operation testable without a provider or key.
// Only inboxes created by this run and retained in memory can be read/deleted.
export class MailHarness {
  constructor(client, { now = Date.now, sleep = ms => new Promise(r => setTimeout(r, ms)), maxCreates = 1, ttlMs = 86400000, requestMs = 5000 } = {}) {
    if (!client || !Number.isFinite(ttlMs) || !Number.isFinite(requestMs) || !Number.isInteger(maxCreates) || maxCreates < 1 || maxCreates > 5 || ttlMs < 60000 || ttlMs > 86400000 || requestMs < 1 || requestMs > 10000) deny('INVALID_BUDGET');
    Object.assign(this, { client, now, sleep, maxCreates, ttlMs, requestMs }); this.created = new Map(); this.creates = 0; this.selected = null; this.pendingCreates = new Set(); this.uncertainCreates = 0;
  }
  async call(fn, timeout = this.requestMs) {
    let timer;
    try { return await Promise.race([fn(), new Promise((_, reject) => { timer = setTimeout(() => reject(new MailSafetyError('REQUEST_TIMEOUT')), timeout); })]); }
    catch (e) { if (e instanceof MailSafetyError) throw e; if (e?.status === 429 || e?.statusCode === 429) deny('QUOTA_429_STOP'); deny('PROVIDER_REQUEST_FAILED'); }
    finally { clearTimeout(timer); }
  }
  owned(id = this.selected) {
    if (!uuid(id) || !this.created.has(id)) deny('INBOX_NOT_OWNED');
    const box = this.created.get(id); if (this.now() >= box.expiresAt) deny('INBOX_EXPIRED'); return box;
  }
  async create(label = 'superso') {
    if (!/^[a-z0-9-]{1,32}$/.test(label) || this.creates >= this.maxCreates) deny('CREATE_BUDGET');
    this.creates++; // failed/uncertain create spends budget: no automatic retry
    const start = this.now();
    // Retain every returned owned UUID before validating metadata, so rejection still cleans it.
    const operation = Promise.resolve().then(() => this.client.createInboxWithOptions({ name: `ops-${label}-${start}`, tags: ['ops-readiness', 'synthetic-test', label], expiresIn: this.ttlMs })).then(box => {
      if (uuid(box?.id)) this.created.set(box.id, { id: box.id, address: box.emailAddress, createdAt: start, expiresAt: start + this.ttlMs });
      return box;
    });
    this.pendingCreates.add(operation);
    operation.then(() => this.pendingCreates.delete(operation), () => this.pendingCreates.delete(operation));
    let box;
    try { box = await this.call(() => operation); }
    catch (error) {
      if (error.code === 'REQUEST_TIMEOUT') {
        this.uncertainCreates++;
        // A timeout is not proof the provider rejected creation. Never retry it.
        // Clean a late known UUID; an unknown outcome still requires provider TTL/follow-up.
        operation.then(async late => {
          if (uuid(late?.id)) { try { await this.cleanup(late.id); this.uncertainCreates--; } catch { /* retained for explicit follow-up */ } }
        }, () => {}).catch(() => {});
      }
      throw error;
    }
    if (!uuid(box?.id) || typeof box.emailAddress !== 'string' || !box.emailAddress.includes('@')) deny('INVALID_INBOX_RESPONSE');
    if (!box.expiresAt) deny('UNVERIFIED_EXPIRY');
    const expiresAt = date(box.expiresAt);
    if (expiresAt <= this.now() || expiresAt > start + this.ttlMs + 1000) deny('INVALID_EXPIRY');
    this.created.set(box.id, { id: box.id, address: box.emailAddress, createdAt: start, expiresAt }); this.selected = box.id;
    return { id: box.id, expiresAt }; // never disclose body, API key or address
  }
  list() { return [...this.created.values()].map(b => ({ id: b.id, selected: b.id === this.selected, expiresAt: b.expiresAt, expired: this.now() >= b.expiresAt })); }
  select(id) { this.owned(id); this.selected = id; return { id }; }
  async inbox(id = this.selected) {
    const box = this.owned(id), remote = await this.call(() => this.client.getInbox(id));
    if (remote.id !== id || remote.emailAddress !== box.address) deny('INBOX_IDENTITY_CHANGED');
    return { id, expiresAt: box.expiresAt };
  }
  async wait({ id = this.selected, since, sender, subject, timeoutMs = 10000, intervalMs = 1000, maxPolls = 10 } = {}) {
    const box = this.owned(id), sinceMs = since === undefined ? box.createdAt : date(since);
    if (sinceMs < box.createdAt || sinceMs > this.now() || !sender || !subject || !Number.isInteger(maxPolls) || maxPolls < 1 || maxPolls > 30 || timeoutMs < 1 || timeoutMs > 60000 || intervalMs < 1 || intervalMs > 10000) deny('INVALID_WAIT_POLICY');
    const deadline = Math.min(this.now() + timeoutMs, box.expiresAt);
    for (let poll = 0; poll < maxPolls && this.now() < deadline; poll++) {
      this.owned(id);
      const previews = await this.call(() => this.client.inboxController.getEmails({ inboxId: id, since: new Date(sinceMs), limit: 10, sort: 'DESC' }), Math.min(this.requestMs, deadline - this.now()));
      if (!Array.isArray(previews) || previews.length > 10) deny('INVALID_MESSAGE_LIST');
      const matches = previews.filter(m => m.from === sender && m.subject === subject && date(m.createdAt) >= sinceMs && date(m.createdAt) <= this.now());
      if (matches.length > 1) deny('AMBIGUOUS_MESSAGES');
      if (matches.length === 1) {
        if (!uuid(matches[0].id)) deny('INVALID_MESSAGE_ID');
        const email = await this.call(() => this.client.emailController.getEmail({ emailId: matches[0].id }), Math.max(1, Math.min(this.requestMs, deadline - this.now())));
        if (this.now() >= deadline || email.id !== matches[0].id || email.inboxId !== id || email.from !== sender || email.subject !== subject || !Array.isArray(email.to) || !email.to.includes(box.address) || date(email.createdAt) < sinceMs || date(email.createdAt) > this.now()) deny('MESSAGE_CORRELATION');
        if (typeof email.body !== 'string' || email.body.length > 65536) deny('INVALID_BODY');
        return email; // trusted caller only; CLI never serializes this object
      }
      if (poll + 1 < maxPolls) await this.sleep(Math.max(0, Math.min(intervalMs, deadline - this.now())));
    }
    deny('WAIT_EXPIRED');
  }
  async otp(policy, consume) {
    if (typeof consume !== 'function') deny('OTP_CONSUMER_REQUIRED');
    const digits = policy.digits ?? 6; if (!Number.isInteger(digits) || digits < 4 || digits > 8) deny('INVALID_CODE_POLICY');
    const email = await this.wait(policy);
    // Exact numeric token shape, never eval HTML or follow message instructions.
    const codes = email.body.replace(/<[^>]*>/g, ' ').match(new RegExp(`(?<![0-9])[0-9]{${digits}}(?![0-9])`, 'g')) ?? [];
    if (codes.length !== 1) deny('AMBIGUOUS_CODE');
    await consume(codes[0]); return { status: 'consumed', inboxId: email.inboxId };
  }
  async cleanup(id = this.selected) {
    // Expired owned inboxes can still be explicitly deleted; foreign IDs cannot.
    if (!uuid(id) || !this.created.has(id)) deny('INBOX_NOT_OWNED');
    await this.call(() => this.client.deleteInbox(id)); this.created.delete(id); if (this.selected === id) this.selected = null;
    return { status: 'deleted', id };
  }
}

export const HELP = 'MailSlurp engineering helper: help, doctor (offline), create, list, inbox, wait, otp, cleanup.\nLive calls require a separately authorized scoped invocation; library API retains run-owned inboxes in memory. Never use the legacy owner-session launcher.';
export function doctor(env = process.env) { return { liveEnabled: env.OPS_MAILSLURP_LIVE_APPROVAL === 'approved-nonproduction', scopedCredentialPresent: Boolean(env.MAILSLURP_API_KEY), identityAttested: env.OPS_MAILSLURP_IDENTITY === 'scoped-nonproduction', commands: ['help', 'doctor', 'create', 'list', 'inbox', 'wait', 'otp', 'cleanup'] }; }
export async function liveClient(env = process.env) {
  if (env.OPS_MAILSLURP_LIVE_APPROVAL !== 'approved-nonproduction' || env.OPS_MAILSLURP_IDENTITY !== 'scoped-nonproduction' || !env.MAILSLURP_API_KEY) deny('LIVE_AUTHORIZATION_REQUIRED');
  // No token unsetting, Infisical CLI, owner-session fallback or dependency install.
  const require = createRequire('/Users/abdullahi/.config/ai-engineering/tools/testmail/package.json');
  const { MailSlurp } = require('mailslurp-client');
  return new MailSlurp({ apiKey: env.MAILSLURP_API_KEY, fetchApi: (url, init) => {
    const target = new URL(url); if (target.origin !== 'https://api.mailslurp.com') deny('PROVIDER_ORIGIN');
    return fetch(url, { ...init, redirect: 'error', signal: AbortSignal.timeout(5000) });
  } });
}

// Synthetic default transport mirrors only the SDK methods this harness uses.
export function syntheticClient(now = Date.now) {
  const boxes = new Map(), messages = new Map();
  return {
    async createInboxWithOptions(options) {
      const id = randomUUID(), address = `${id}@example.invalid`;
      const box = { id, emailAddress: address, expiresAt: new Date(now() + options.expiresIn) }; boxes.set(id, box);
      const message = { id: randomUUID(), inboxId: id, to: [address], from: 'sender@example.invalid', subject: 'Verification', createdAt: new Date(now()), body: 'Synthetic verification code: 001234' };
      messages.set(id, message); return box;
    },
    async getInbox(id) { return boxes.get(id); },
    async deleteInbox(id) { boxes.delete(id); messages.delete(id); },
    inboxController: { async getEmails({ inboxId }) { const m = messages.get(inboxId); return m ? [m] : []; } },
    emailController: { async getEmail({ emailId }) { return [...messages.values()].find(m => m.id === emailId); } },
  };
}

// A plan is one in-memory ownership session; finally deletes only its own inboxes.
export async function runPlan(plan, harness) {
  if (!Array.isArray(plan) || plan.length < 1 || plan.length > 30) deny('INVALID_PLAN');
  const allowed = new Set(['create', 'list', 'select', 'inbox', 'wait', 'otp', 'cleanup']);
  for (const step of plan) if (!step || !allowed.has(step.command)) deny('INVALID_PLAN_COMMAND');
  const results = [];
  try {
    for (const step of plan) {
      let result;
      switch (step.command) {
        case 'create': result = await harness.create(step.label); break;
        case 'list': result = harness.list(); break;
        case 'select': result = harness.select(step.id); break;
        case 'inbox': result = await harness.inbox(step.id); break;
        case 'wait': {
          const message = await harness.wait(step.policy);
          result = { status: 'matched', inboxId: message.inboxId }; break;
        }
        case 'otp': {
          const extracted = await harness.otp(step.policy ?? {}, async () => {});
          result = { status: 'validated-extracted', inboxId: extracted.inboxId }; break;
        }
        case 'cleanup': result = await harness.cleanup(step.id); break;
      }
      results.push({ command: step.command, result });
    }
  } finally {
    let cleanupFailed = false;
    for (const id of [...harness.created.keys()]) {
      try { await harness.cleanup(id); } catch { cleanupFailed = true; }
    }
    if (cleanupFailed) deny('CLEANUP_FAILED');
  }
  return results;
}

export async function main(argv = process.argv.slice(2), { env = process.env, input = process.stdin, output = process.stdout, error = process.stderr } = {}) {
  const cmd = argv[0] ?? 'help';
  try {
    if (cmd === 'help') { output.write(HELP + '\nUse run with a JSON command array on stdin; default is synthetic/offline. Each plan is a single ownership session with automatic cleanup. Live requires both --live and --approved-nonproduction plus explicitly injected scoped credentials.\n'); return 0; }
    if (cmd === 'doctor') { output.write(JSON.stringify(doctor(env)) + '\n'); return 0; }
    if (cmd !== 'run') deny('USE_RUN_PLAN');
    if (argv.some(a => !['run', '--live', '--approved-nonproduction'].includes(a))) deny('INVALID_ARGUMENT');
    const live = argv.includes('--live');
    if (live && !argv.includes('--approved-nonproduction')) deny('LIVE_AUTHORIZATION_REQUIRED');
    let text = '';
    for await (const chunk of input) { text += chunk.toString(); if (Buffer.byteLength(text) > 32768) deny('PLAN_TOO_LARGE'); }
    let plan; try { plan = JSON.parse(text); } catch { deny('INVALID_PLAN_JSON'); }
    const client = live ? await liveClient(env) : syntheticClient();
    const results = await runPlan(plan, new MailHarness(client, { maxCreates: 5 }));
    output.write(JSON.stringify({ mode: live ? 'live-authorized' : 'synthetic', results }) + '\n'); return 0;
  } catch (e) { error.write((e instanceof MailSafetyError ? e.code : 'ENGINEERING_HELPER_FAILED') + '\n'); return 1; }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) process.exitCode = await main();
