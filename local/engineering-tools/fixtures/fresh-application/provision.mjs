import { SupersoManagement } from 'supersosdk/management';

export function createTool(baseUrl, projectId, credentialProvider) {
  return new SupersoManagement({ baseUrl, projectId, credentialProvider });
}

export async function plan(tool, path) {
  await tool.configuration.discover();
  const { data: current } = await tool.configuration.pull();
  const revision = current.baseline?.project_revision;
  if (typeof revision !== 'string' || !revision) throw new Error('Missing project baseline.');
  const scope = 'ref:' + path;
  const collections = current.collections ?? [];
  const rules = current.rules ?? [];
  if (collections.some(collection => collection.path === path) || rules.some(rule => rule.scope === scope)) {
    throw new Error('Choose a new collection path.');
  }
  const desired = {
    ...current,
    collections: [...collections, { path }],
    rules: [...rules, {
      scope, deploy: true,
      rules: { read: 'owner', write: 'auth', list: false, create: 'auth', update: 'owner', delete: 'owner' },
    }],
  };
  const { data: validation } = await tool.configuration.validate(desired);
  if (!validation.valid) throw new Error('Desired configuration failed validation.');
  return (await tool.configuration.plan({ configuration: desired, base_revision: revision })).data;
}

export async function apply(tool, prepared, receipt, idempotencyKey) {
  if (!receipt?.id || !prepared?.id || !prepared.digest || receipt.plan_id !== prepared.id ||
      receipt.digest !== prepared.digest || ![receipt.expires_at, prepared.expires_at].every(
        timestamp => Date.parse(timestamp) > Date.now())) {
    throw new Error('A matching, unexpired owner approval is required.');
  }
  if (typeof idempotencyKey !== 'string' || !idempotencyKey.trim()) throw new Error('Missing idempotency key.');
  return (await tool.configuration.apply(prepared.id, receipt.id, {
    ifMatch: JSON.stringify(prepared.base_revision), idempotencyKey,
  })).data;
}
