// Test double for src/services/analytics.service.ts (swapped in at bundle time
// by run_ui_tests.mjs). Each call is recorded and answered by the current
// handler, so tests control loading, success and failure precisely.
import type { ActivityPage, Overview } from '../../../src/pages/projects/analytics/analyticsModel';

export interface Call { kind: 'overview' | 'activity'; projectId: string; q: Record<string, unknown> }
export const calls: Call[] = [];
export const handlers: {
  overview: (q: Record<string, unknown>) => Promise<Overview>;
  activity: (q: Record<string, unknown>) => Promise<ActivityPage>;
} = {
  overview: () => new Promise(() => {}),
  activity: () => new Promise(() => {}),
};

export const analyticsService = {
  overview(projectId: string, q: Record<string, unknown>): Promise<Overview> {
    calls.push({ kind: 'overview', projectId, q });
    return handlers.overview(q);
  },
  activity(projectId: string, q: Record<string, unknown>): Promise<ActivityPage> {
    calls.push({ kind: 'activity', projectId, q });
    return handlers.activity(q);
  },
};
