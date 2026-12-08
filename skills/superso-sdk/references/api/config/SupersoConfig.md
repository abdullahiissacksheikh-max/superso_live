# config: SupersoConfig

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## normalizeBaseUrl

Root runtime export.

Evidence: `dist/src/config/SupersoConfig.d.ts:77`.

```ts
export declare function normalizeBaseUrl(input: string): {
    url: string;
    versioned: boolean;
};
```

## SupersoConfig

Root runtime export.

Evidence: `dist/src/config/SupersoConfig.d.ts:34`.

```ts
export declare class SupersoConfig  {
  constructor(options: SupersoConfigOptions);
  get baseUrl(): string;
  get apiKey(): string | undefined;
  get defaultHeaders(): Record<string, string>;
  get timeoutMs(): number;
  setApiKey(apiKey: string): void;
  setAccessToken(accessToken: string): void;
  clearAccessToken(): void;
  getAccessToken(): string | undefined;
  setRefreshToken(refreshToken: string): void;
  clearRefreshToken(): void;
  getRefreshToken(): string | undefined;
  resolveUrl(path: string): string;
  get isVersioned(): boolean;
}
```

## SupersoConfigOptions

Root type-only export.

Evidence: `dist/src/config/SupersoConfig.d.ts:8`.

```ts
export interface SupersoConfigOptions  {
  baseUrl: string;
  allowUnversionedBaseUrl?: boolean;
  apiKey?: string;
  accessToken?: string;
  refreshToken?: string;
  defaultHeaders?: Record<string, string>;
  timeoutMs?: number;
}
```
