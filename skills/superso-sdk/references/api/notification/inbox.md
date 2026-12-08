# notification: inbox

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## InboxModule

Root runtime export.

Evidence: `dist/src/notification/inbox.d.ts:29`.

```ts
export declare class InboxModule implements IInboxModule  {
  constructor(client: HttpClient);
  list(params?: InboxListParams): Promise<ApiResponse<InboxList>>;
  listAll(params?: Omit<InboxListParams, 'user_id'>): Promise<ApiResponse<InboxList>>;
  get(id: string): Promise<ApiResponse<InboxItem>>;
  read(id: string): Promise<ApiResponse<InboxActionResult>>;
  unread(id: string): Promise<ApiResponse<InboxActionResult>>;
  readAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
  archive(id: string): Promise<ApiResponse<InboxActionResult>>;
  restore(id: string): Promise<ApiResponse<InboxActionResult>>;
  archiveAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
  star(id: string): Promise<ApiResponse<InboxActionResult>>;
  unstar(id: string): Promise<ApiResponse<InboxActionResult>>;
  click(id: string): Promise<ApiResponse<InboxActionResult>>;
  count(params?: InboxCountParams): Promise<ApiResponse<InboxCountResult>>;
  categories(params?: InboxCategoriesParams): Promise<ApiResponse<string[]>>;
  history(params?: InboxHistoryParams): Promise<ApiResponse<InboxList>>;
  search(params: InboxSearchParams): Promise<ApiResponse<InboxList>>;
  delete(id: string): Promise<ApiResponse<InboxActionResult>>;
  deletePermanent(id: string): Promise<ApiResponse<InboxActionResult>>;
  deleteAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
}
```
