import { readFileSync } from 'node:fs';
import { randomUUID } from 'node:crypto';
import { createTool, plan, apply } from './provision.mjs';
import { verifyRuntime } from './app.mjs';
import { readOwnerApproval, observeOperation } from './management-example.js';

const p = JSON.parse(readFileSync(0, 'utf8'));
async function execute() {
  if (p.mode === 'runtime') {
    return { verified: await verifyRuntime(process.env.SUPERSO_BASE_URL, process.env.SUPERSO_API_KEY, p.users[0], p.users[1], p.path) };
  }
  const tool = createTool(p.base, p.project, () => ({ projectId: p.project, accessToken: p.grant, expiresAt: p.expires }));
  if (p.mode === 'plan') {
    const prepared = await plan(tool, p.path);
    return { id: prepared.id, digest: prepared.digest };
  }
  if (p.mode !== 'apply') throw new Error();
  const prepared = (await tool.configuration.getPlan(p.id)).data;
  const receipt = await readOwnerApproval(tool, p.id);
  const accepted = await apply(tool, prepared, receipt, randomUUID());
  const operation = await observeOperation(tool, accepted.id ?? accepted.operation_id, 120, 250);
  return { verified: operation.plan_id === p.id && operation.state === 'succeeded' };
}
try { console.log(JSON.stringify(await execute())); } catch { process.exitCode = 1; }
