# auth: devices

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AuthDevicesModule

Root runtime export.

Evidence: `dist/src/auth/devices.d.ts:12`.

```ts
export declare class AuthDevicesModule implements IAuthDevicesModule  {
  constructor(client: HttpClient);
  list(): Promise<ApiResponse<AuthDevice[]>>;
  trust(deviceId: string): Promise<ApiResponse<null>>;
  untrust(deviceId: string): Promise<ApiResponse<null>>;
}
```
