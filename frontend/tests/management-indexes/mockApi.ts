export class ApiError extends Error {
  constructor(message: string, public code?: string) {
    super(message);
  }
}
export const fixture = {
  gets: [] as string[], posts: [] as {
    path: string;
    body: unknown;
    options: unknown;
  }[], value: undefined as unknown, postValue: undefined as unknown, deferred: undefined as Promise<void> | undefined, getDeferred: undefined as Promise<void> | undefined, error: undefined as Error | undefined
};
export default {
  async get(path: string) {
    fixture.gets.push(path);
    if (path.endsWith('/context'))
      return { data: { success: true, data: { project_revision: '7' } } };
    const value = fixture.value;
    if (fixture.getDeferred)
      await fixture.getDeferred;
    if (fixture.error)
      throw fixture.error;
    return { data: { success: true, data: value } };
  },
  async post(path: string, body: unknown, options: unknown) {
    fixture.posts.push({ path, body, options });
    if (fixture.deferred)
      await fixture.deferred;
    if (fixture.error)
      throw fixture.error;
    return { data: { success: true, data: fixture.postValue ?? fixture.value } };
  },
};
