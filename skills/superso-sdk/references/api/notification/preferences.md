# notification: preferences

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PreferencesModule

Root runtime export.

Evidence: `dist/src/notification/preferences.d.ts:20`.

```ts
export declare class PreferencesModule implements IPreferencesModule  {
  constructor(client: HttpClient);
  listAll(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
  list(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
  get(params?: PreferenceGetParams): Promise<ApiResponse<NotificationPreference>>;
  update(request?: PreferenceUpdateRequest): Promise<ApiResponse<NotificationPreference>>;
  reset(request?: PreferenceResetRequest): Promise<ApiResponse<PreferenceResetResult>>;
  defaults(): Promise<ApiResponse<NotificationPreference>>;
  timezones(): Promise<ApiResponse<TimezoneOption[]>>;
  frequencies(): Promise<ApiResponse<DeliveryFrequencyOption[]>>;
  categories(userId?: string): Promise<ApiResponse<PreferenceCategory[]>>;
  languages(): Promise<ApiResponse<LanguageOption[]>>;
  preview(request?: PreferencePreviewRequest): Promise<ApiResponse<PreferencePreviewResult>>;
}
```
