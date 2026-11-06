// Project archive/delete UI rules. Free of React and imports so they can be
// unit-tested (tests/api-keys). Server behaviour: project/service/lifecycle.go.

/** What permanent deletion removes (shown before confirming). */
export const DELETE_CATEGORIES: string[] = [
  'API keys (every key stops working immediately)',
  'Authentication: end users, sessions, devices, settings, templates, webhooks',
  'Database: collections, documents, history, rules, indexes, audit logs',
  'Realtime: channels, settings, usage and audit logs; open connections are closed',
  'Media: sessions, participants, recordings metadata, logs; live sessions are ended',
  'Storage: buckets and files, including the stored objects in your storage provider',
  'Notifications, Payment Gateways, Stripe and AI Gateway configuration, logs and history',
];

/** What archiving does (shown before confirming). */
export const ARCHIVE_IMPACT =
  'All API keys of this project stop working, open realtime connections are closed and live media sessions are ended. ' +
  'No data is deleted; you can restore the project at any time from your dashboard or its settings.';

export type ProjectFilter = 'active' | 'archived' | 'all';

export function filterProjects<T extends { is_archived: boolean }>(projects: T[], f: ProjectFilter): T[] {
  if (f === 'all') return projects;
  return projects.filter((p) => (f === 'archived' ? p.is_archived : !p.is_archived));
}

/** True when deletion stopped because stored objects could not be removed
 *  from the external storage provider (the only step that may be forced). */
export function isExternalCleanupFailure(err: unknown): boolean {
  const e = err as { code?: string; message?: string } | null;
  return !!e && e.code === 'PROJECT_DELETE_INCOMPLETE' && /stored objects/.test(e.message ?? '');
}
