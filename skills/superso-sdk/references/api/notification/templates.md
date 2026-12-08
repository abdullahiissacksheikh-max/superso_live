# notification: templates

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## TemplatesModule

Root runtime export.

Evidence: `dist/src/notification/templates.d.ts:19`.

```ts
export declare class TemplatesModule implements ITemplatesModule  {
  constructor(client: HttpClient);
  list(params?: TemplateListParams): Promise<ApiResponse<NotificationPage<Template>>>;
  get(id: string): Promise<ApiResponse<Template>>;
  create(request: TemplateCreateRequest): Promise<ApiResponse<Template>>;
  update(id: string, request: TemplateUpdateRequest): Promise<ApiResponse<Template>>;
  delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
  preview(templateId: string, recipientId: string, context?: Record<string, unknown>): Promise<ApiResponse<NotificationSendResult>>;
}
```
