export const calls: unknown[][] = [];
export const state = {
  deleted: false,
  failDelete: false,
  documents: null as Promise<unknown> | null,
};
export const collection = {
  id: 'disposable-collection', path: 'disposable_items', name: 'disposable_items',
  document_count: 701, size_bytes: 1, created_at: '', updated_at: '', parent_path: null,
};
export const document = {
  id: 'disposable-document', doc_id: 'disposable-document', collection: collection.path,
  path: `${collection.path}/disposable-document`, data: { sample: 'disposable' },
  version: 1, size_bytes: 1, created_at: '', updated_at: '', created_by: null, updated_by: null,
};
export const databaseService = {
  async listCollections(project: string) {
    calls.push(['listCollections', project]);
    return state.deleted ? [] : [collection];
  },
  async listDocuments(project: string, path: string) {
    calls.push(['listDocuments', project, path]);
    return state.documents ?? { documents: [document], total: 701 };
  },
  async deleteCollection(project: string, path: string, confirmation: string) {
    calls.push(['deleteCollection', project, path, confirmation]);
    if (state.failDelete) throw new Error('Deletion could not commit');
    state.deleted = true;
  },
};
