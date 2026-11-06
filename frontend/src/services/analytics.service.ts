import api from './api';
import type { ApiResponse } from './api';
import type { ActivityPage, Overview } from '../pages/projects/analytics/analyticsModel';

const base = (projectId: string) => `/projects/${projectId}/analytics`;

export interface AnalyticsQuery {
  from: string;
  to: string;
  services?: string[];
}

function params(q: AnalyticsQuery): Record<string, string> {
  const p: Record<string, string> = { from: q.from, to: q.to };
  if (q.services && q.services.length > 0) p.services = q.services.join(',');
  return p;
}

export const analyticsService = {
  overview(projectId: string, q: AnalyticsQuery): Promise<Overview> {
    return api.get<ApiResponse<Overview>>(`${base(projectId)}/overview`, { params: params(q) }).then((r) => r.data.data as Overview);
  },

  activity(
    projectId: string,
    q: AnalyticsQuery & { outcome?: 'success' | 'failure' | ''; limit: number; offset: number },
  ): Promise<ActivityPage> {
    const p: Record<string, string | number> = { ...params(q), limit: q.limit, offset: q.offset };
    if (q.outcome) p.outcome = q.outcome;
    return api.get<ApiResponse<ActivityPage>>(`${base(projectId)}/activity`, { params: p }).then((r) => r.data.data as ActivityPage);
  },
};
