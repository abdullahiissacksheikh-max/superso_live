# root: root

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## Superso

Root runtime export.

Evidence: `dist/index.d.ts:32`.

```ts
export declare class Superso  {
  readonly auth: AuthModule;
  readonly database: DatabaseModule;
  readonly storage: StorageModule;
  readonly realtime: RealtimeModule;
  readonly media: MediaModule;
  readonly notification: NotificationModule;
  readonly payment: PaymentModule;
  readonly ai: AIModule;
  readonly functions: FunctionsModule;
  constructor(options: SupersoConfigOptions);
  setApiKey(apiKey: string): void;
  setAccessToken(accessToken: string): void;
  clearAccessToken(): void;
  getAccessToken(): string | undefined;
  setRefreshToken(refreshToken: string): void;
  clearRefreshToken(): void;
  getRefreshToken(): string | undefined;
}
```
