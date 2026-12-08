# notification: devices

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DevicesModule

Root runtime export.

Evidence: `dist/src/notification/devices.d.ts:12`.

```ts
export declare class DevicesModule implements IDevicesModule  {
  constructor(client: HttpClient);
  register(request: DeviceRegisterRequest): Promise<ApiResponse<Device>>;
  list(params?: DeviceListParams): Promise<ApiResponse<NotificationPage<Device>>>;
  update(deviceId: string, request: DeviceUpdateRequest): Promise<ApiResponse<Device>>;
  unregister(deviceId: string): Promise<ApiResponse<NotificationActionResult>>;
}
```
