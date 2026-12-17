import api from './api';
import { canonicalRevision, canonicalUUID, isIntentView, canApplyIntent, type IndexIntentRequest, type IndexIntentView } from '../types/dashboardManagement.types';
const base = (project: string) => {
  if (!canonicalUUID(project))
    throw new Error('Invalid project');
  return `/projects/${project}/management/intents`;
};
function view(raw: unknown, project: string, id?: string): IndexIntentView {
  if (!isIntentView(raw, project, id))
    throw new Error('Invalid intent response');
  return raw;
}
export const dashboardManagementService = {
  async context(project: string, signal?: AbortSignal): Promise<string> {
    const { data } = await api.get(`${base(project)}/context`, { signal });
    if (!data.success || !canonicalRevision(data.data?.project_revision))
      throw new Error('Project revision unavailable');
    return data.data.project_revision;
  },
  async prepare(project: string, request: IndexIntentRequest, key: string): Promise<IndexIntentView> {
    if (!canonicalUUID(key) || !canonicalRevision(request.base_revision))
      throw new Error('Invalid intent request');
    const { data } = await api.post(base(project), request, { headers: { 'Idempotency-Key': key } });
    if (!data.success)
      throw new Error('Unable to prepare intent');
    const result = view(data.data, project);
    if (result.kind !== request.kind)
      throw new Error('Unexpected intent kind');
    return result;
  },
  async get(project: string, id: string, signal?: AbortSignal): Promise<IndexIntentView> {
    if (!canonicalUUID(id))
      throw new Error('Invalid intent ID');
    const { data } = await api.get(`${base(project)}/${id}`, { signal });
    if (!data.success)
      throw new Error('Unable to read intent');
    return view(data.data, project, id);
  },
  async apply(project: string, intent: IndexIntentView): Promise<IndexIntentView> {
    if (!isIntentView(intent, project, intent.id) || !canApplyIntent(intent) || !intent.plan || !intent.approval)
      throw new Error('A matching unexpired plan approval is required');
    const { data } = await api.post(`${base(project)}/${intent.id}/apply`, { approval_id: intent.approval.id, expected_plan_digest: intent.plan.digest });
    if (!data.success)
      throw new Error('Apply outcome unavailable');
    return view(data.data, project, intent.id);
  },
  async cancel(project: string, id: string): Promise<IndexIntentView> {
    if (!canonicalUUID(id))
      throw new Error('Invalid intent ID');
    const { data } = await api.post(`${base(project)}/${id}/cancel`, {});
    if (!data.success)
      throw new Error('Cancellation outcome unavailable');
    return view(data.data, project, id);
  },
};
