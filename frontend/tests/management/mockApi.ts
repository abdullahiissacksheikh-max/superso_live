export class ApiError extends Error { constructor(message: string, public code?: string) { super(message); } }
export const fixture = { value: {} as unknown, error: null as Error | null, posts: [] as {url:string;body:unknown}[], gets: [] as string[], logouts: 0, deferred: null as Promise<void> | null };
export default {
 get: async (url:string) => { fixture.gets.push(url); return {data:{data:fixture.value}}; },
 post: async (url:string,body:unknown) => { fixture.posts.push({url,body}); if(fixture.deferred) await fixture.deferred; if(fixture.error) throw fixture.error; return {data:{data:{}}}; },
};
