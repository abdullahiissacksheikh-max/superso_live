# media: settings

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SettingsModule

Root runtime export.

Evidence: `dist/src/media/settings.d.ts:7`.

```ts
export declare class SettingsModule implements ISettingsModule  {
  constructor(client: HttpClient);
  get(): Promise<MediaSettings>;
  update(request: UpdateMediaSettingsRequest): Promise<MediaSettings>;
  getCapabilities(): Promise<CapabilitiesResponse>;
  listRegions(): Promise<MediaRegion[]>;
}
```
