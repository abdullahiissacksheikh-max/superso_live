# Public callable usage catalog

Every entry is a parameterized usage recipe sourced from published declarations. Supply typed, application-owned values; recipes do not invoke live services. Constructors, accessors, functions and factory-backed interfaces are counted separately. The strict examples under `examples/` demonstrate complete domain workflows. These recipes are declaration-checked catalog entries, not a claim that every recipe was runtime executed.

## AIError.constructor

Evidence: `dist/src/ai/errors.d.ts:12`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(options: SupersoErrorOptions);
```

Inputs: options: SupersoErrorOptions.

```ts
const instance = new AIError(options);
```

## AIModule.constructor

Evidence: `dist/src/ai/ai.d.ts:64`; [exact signature](api/ai/ai.md), [domain guide](ai-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new AIModule(client);
```

## AIProviderError.constructor

Evidence: `dist/src/ai/errors.d.ts:26`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new AIProviderError(message, status, details);
```

## AIProvidersModule.list

Evidence: `dist/src/ai/providers.d.ts:5`; [exact signature](api/ai/providers.md), [domain guide](ai-gateways.md).

```ts
list(): AIProvider[];
```

Inputs: none.

```ts
const result = instance.list();
```

## AIProvidersModule.get

Evidence: `dist/src/ai/providers.d.ts:7`; [exact signature](api/ai/providers.md), [domain guide](ai-gateways.md).

```ts
get(provider: string): AIProvider;
```

Inputs: provider: string.

```ts
const result = instance.get(provider);
```

## AIProvidersModule.supports

Evidence: `dist/src/ai/providers.d.ts:9`; [exact signature](api/ai/providers.md), [domain guide](ai-gateways.md).

```ts
supports(provider: string): boolean;
```

Inputs: provider: string.

```ts
const result = instance.supports(provider);
```

## AIProvidersModule.exists

Evidence: `dist/src/ai/providers.d.ts:11`; [exact signature](api/ai/providers.md), [domain guide](ai-gateways.md).

```ts
exists(provider: string): boolean;
```

Inputs: provider: string.

```ts
const result = instance.exists(provider);
```

## AITimeoutError.constructor

Evidence: `dist/src/ai/errors.d.ts:42`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new AITimeoutError(message, details);
```

## AnalyticsModule.constructor

Evidence: `dist/src/notification/analytics.d.ts:15`; [exact signature](api/notification/analytics.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new AnalyticsModule(client);
```

## AnalyticsModule.get

Evidence: `dist/src/notification/analytics.d.ts:17`; [exact signature](api/notification/analytics.md), [domain guide](notifications.md).

```ts
get(params?: AnalyticsParams): Promise<ApiResponse<Analytics>>;
```

Inputs: params: AnalyticsParams.

```ts
const result = instance.get(params);
```

## AttendanceModule.constructor

Evidence: `dist/src/media/attendance.d.ts:11`; [exact signature](api/media/attendance.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new AttendanceModule(client);
```

## AttendanceModule.summary

Evidence: `dist/src/media/attendance.d.ts:13`; [exact signature](api/media/attendance.md), [domain guide](media.md).

```ts
summary(sessionId: string): Promise<AttendanceSummaryResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.summary(sessionId);
```

## AttendanceModule.events

Evidence: `dist/src/media/attendance.d.ts:15`; [exact signature](api/media/attendance.md), [domain guide](media.md).

```ts
events(sessionId: string, params?: MediaPageParams): Promise<AttendanceEventsResult>;
```

Inputs: sessionId: string; params: MediaPageParams.

```ts
const result = instance.events(sessionId, params);
```

## AuthDevicesModule.constructor

Evidence: `dist/src/auth/devices.d.ts:14`; [exact signature](api/auth/devices.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new AuthDevicesModule(client);
```

## AuthDevicesModule.list

Evidence: `dist/src/auth/devices.d.ts:16`; [exact signature](api/auth/devices.md), [domain guide](authentication.md).

```ts
list(): Promise<ApiResponse<AuthDevice[]>>;
```

Inputs: none.

```ts
const result = instance.list();
```

## AuthDevicesModule.trust

Evidence: `dist/src/auth/devices.d.ts:18`; [exact signature](api/auth/devices.md), [domain guide](authentication.md).

```ts
trust(deviceId: string): Promise<ApiResponse<null>>;
```

Inputs: deviceId: string.

```ts
const result = instance.trust(deviceId);
```

## AuthDevicesModule.untrust

Evidence: `dist/src/auth/devices.d.ts:20`; [exact signature](api/auth/devices.md), [domain guide](authentication.md).

```ts
untrust(deviceId: string): Promise<ApiResponse<null>>;
```

Inputs: deviceId: string.

```ts
const result = instance.untrust(deviceId);
```

## AuthenticationError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:53`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new AuthenticationError(message, details);
```

## AuthModule.constructor

Evidence: `dist/src/auth/auth.d.ts:46`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new AuthModule(client);
```

## AuthModule.register

Evidence: `dist/src/auth/auth.d.ts:48`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
```

Inputs: body: RegisterRequest.

```ts
const result = instance.register(body);
```

## AuthModule.login

Evidence: `dist/src/auth/auth.d.ts:50`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: LoginRequest.

```ts
const result = instance.login(body);
```

## AuthModule.logout

Evidence: `dist/src/auth/auth.d.ts:52`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
logout(refreshToken?: string): Promise<ApiResponse<null>>;
```

Inputs: refreshToken: string.

```ts
const result = instance.logout(refreshToken);
```

## AuthModule.refresh

Evidence: `dist/src/auth/auth.d.ts:54`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
refresh(refreshToken?: string): Promise<ApiResponse<AuthTokens>>;
```

Inputs: refreshToken: string.

```ts
const result = instance.refresh(refreshToken);
```

## AuthModule.me

Evidence: `dist/src/auth/auth.d.ts:56`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
me(): Promise<ApiResponse<AuthUser>>;
```

Inputs: none.

```ts
const result = instance.me();
```

## AuthModule.deleteAccount

Evidence: `dist/src/auth/auth.d.ts:58`; [exact signature](api/auth/auth.md), [domain guide](authentication.md).

```ts
deleteAccount(): Promise<ApiResponse<null>>;
```

Inputs: none.

```ts
const result = instance.deleteAccount();
```

## AuthorizationError.constructor

Evidence: `dist/src/payment/errors.d.ts:67`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new AuthorizationError(message, status, details);
```

## BatchBuilder.constructor

Evidence: `dist/src/database/batch.d.ts:21`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new BatchBuilder(client);
```

## BatchBuilder.create

Evidence: `dist/src/database/batch.d.ts:23`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
create(collection: string, data: Record<string, unknown>, docId?: string): this;
```

Inputs: collection: string; data: Record<string, unknown>; docId: string.

```ts
const result = instance.create(collection, data, docId);
```

## BatchBuilder.update

Evidence: `dist/src/database/batch.d.ts:25`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
update(collection: string, docId: string, data: Record<string, unknown>): this;
```

Inputs: collection: string; docId: string; data: Record<string, unknown>.

```ts
const result = instance.update(collection, docId, data);
```

## BatchBuilder.patch

Evidence: `dist/src/database/batch.d.ts:27`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
patch(collection: string, docId: string, data: Record<string, unknown>): this;
```

Inputs: collection: string; docId: string; data: Record<string, unknown>.

```ts
const result = instance.patch(collection, docId, data);
```

## BatchBuilder.delete

Evidence: `dist/src/database/batch.d.ts:29`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
delete(collection: string, docId: string): this;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.delete(collection, docId);
```

## BatchBuilder.size

Evidence: `dist/src/database/batch.d.ts:31`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
size(): number;
```

Inputs: none.

```ts
const result = instance.size();
```

## BatchBuilder.commit

Evidence: `dist/src/database/batch.d.ts:33`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
commit(): Promise<ApiResponse<DatabaseBatchResult>>;
```

Inputs: none.

```ts
const result = instance.commit();
```

## BreakoutRoomsModule.constructor

Evidence: `dist/src/media/breakout-rooms.d.ts:18`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new BreakoutRoomsModule(client);
```

## BreakoutRoomsModule.list

Evidence: `dist/src/media/breakout-rooms.d.ts:20`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
list(sessionId: string): Promise<ListBreakoutRoomsResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.list(sessionId);
```

## BreakoutRoomsModule.get

Evidence: `dist/src/media/breakout-rooms.d.ts:22`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
get(sessionId: string, roomId: string): Promise<BreakoutRoomWithParticipants>;
```

Inputs: sessionId: string; roomId: string.

```ts
const result = instance.get(sessionId, roomId);
```

## BreakoutRoomsModule.create

Evidence: `dist/src/media/breakout-rooms.d.ts:24`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
create(sessionId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
```

Inputs: sessionId: string; request: BreakoutRoomRequest.

```ts
const result = instance.create(sessionId, request);
```

## BreakoutRoomsModule.update

Evidence: `dist/src/media/breakout-rooms.d.ts:26`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
update(sessionId: string, roomId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
```

Inputs: sessionId: string; roomId: string; request: BreakoutRoomRequest.

```ts
const result = instance.update(sessionId, roomId, request);
```

## BreakoutRoomsModule.close

Evidence: `dist/src/media/breakout-rooms.d.ts:28`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
close(sessionId: string, roomId: string): Promise<void>;
```

Inputs: sessionId: string; roomId: string.

```ts
const result = instance.close(sessionId, roomId);
```

## BreakoutRoomsModule.closeAll

Evidence: `dist/src/media/breakout-rooms.d.ts:30`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
closeAll(sessionId: string): Promise<CloseAllBreakoutRoomsResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.closeAll(sessionId);
```

## BreakoutRoomsModule.remove

Evidence: `dist/src/media/breakout-rooms.d.ts:32`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
remove(sessionId: string, roomId: string): Promise<void>;
```

Inputs: sessionId: string; roomId: string.

```ts
const result = instance.remove(sessionId, roomId);
```

## BreakoutRoomsModule.move

Evidence: `dist/src/media/breakout-rooms.d.ts:34`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
move(sessionId: string, roomId: string, participantId: string): Promise<BreakoutRoomParticipant>;
```

Inputs: sessionId: string; roomId: string; participantId: string.

```ts
const result = instance.move(sessionId, roomId, participantId);
```

## BreakoutRoomsModule.returnToMain

Evidence: `dist/src/media/breakout-rooms.d.ts:36`; [exact signature](api/media/breakout-rooms.md), [domain guide](media.md).

```ts
returnToMain(sessionId: string, participantId: string): Promise<void>;
```

Inputs: sessionId: string; participantId: string.

```ts
const result = instance.returnToMain(sessionId, participantId);
```

## BroadcastModule.constructor

Evidence: `dist/src/realtime/broadcast.d.ts:16`; [exact signature](api/realtime/broadcast.md), [domain guide](realtime.md).

```ts
constructor(connection: IRealtimeConnection);
```

Inputs: connection: IRealtimeConnection.

```ts
const instance = new BroadcastModule(connection);
```

## BroadcastModule.publish

Evidence: `dist/src/realtime/broadcast.d.ts:17`; [exact signature](api/realtime/broadcast.md), [domain guide](realtime.md).

```ts
publish(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.publish(channel, event, data);
```

## BroadcastModule.broadcast

Evidence: `dist/src/realtime/broadcast.d.ts:18`; [exact signature](api/realtime/broadcast.md), [domain guide](realtime.md).

```ts
broadcast(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.broadcast(channel, event, data);
```

## BroadcastModule.send

Evidence: `dist/src/realtime/broadcast.d.ts:19`; [exact signature](api/realtime/broadcast.md), [domain guide](realtime.md).

```ts
send(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.send(channel, event, data);
```

## BucketError.constructor

Evidence: `dist/src/storage/errors.d.ts:22`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new BucketError(message, status, details);
```

## BucketModule.constructor

Evidence: `dist/src/storage/bucket.d.ts:14`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new BucketModule(client);
```

## BucketModule.create

Evidence: `dist/src/storage/bucket.d.ts:16`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
create(request: CreateBucketRequest): Promise<ApiResponse<StorageBucket>>;
```

Inputs: request: CreateBucketRequest.

```ts
const result = instance.create(request);
```

## BucketModule.list

Evidence: `dist/src/storage/bucket.d.ts:18`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
list(): Promise<ApiResponse<StorageBucket[]>>;
```

Inputs: none.

```ts
const result = instance.list();
```

## BucketModule.get

Evidence: `dist/src/storage/bucket.d.ts:20`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
get(bucketId: string): Promise<ApiResponse<StorageBucket>>;
```

Inputs: bucketId: string.

```ts
const result = instance.get(bucketId);
```

## BucketModule.update

Evidence: `dist/src/storage/bucket.d.ts:26`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
update(bucketId: string, request: UpdateBucketRequest): Promise<ApiResponse<StorageBucket>>;
```

Inputs: bucketId: string; request: UpdateBucketRequest.

```ts
const result = instance.update(bucketId, request);
```

## BucketModule.delete

Evidence: `dist/src/storage/bucket.d.ts:28`; [exact signature](api/storage/bucket.md), [domain guide](storage.md).

```ts
delete(bucketId: string): Promise<ApiResponse<StorageActionResult>>;
```

Inputs: bucketId: string.

```ts
const result = instance.delete(bucketId);
```

## CaptureError.constructor

Evidence: `dist/src/payment/errors.d.ts:116`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new CaptureError(message, status, details);
```

## ChannelsModule.constructor

Evidence: `dist/src/realtime/channels.d.ts:15`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
constructor(connection: IRealtimeConnection);
```

Inputs: connection: IRealtimeConnection.

```ts
const instance = new ChannelsModule(connection);
```

## ChannelsModule.subscribe

Evidence: `dist/src/realtime/channels.d.ts:17`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
subscribe(channel: string): Promise<void>;
```

Inputs: channel: string.

```ts
const result = instance.subscribe(channel);
```

## ChannelsModule.unsubscribe

Evidence: `dist/src/realtime/channels.d.ts:19`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
unsubscribe(channel: string): Promise<void>;
```

Inputs: channel: string.

```ts
const result = instance.unsubscribe(channel);
```

## ChannelsModule.subscriptions

Evidence: `dist/src/realtime/channels.d.ts:21`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
subscriptions(): string[];
```

Inputs: none.

```ts
const result = instance.subscriptions();
```

## ChannelsModule.isSubscribed

Evidence: `dist/src/realtime/channels.d.ts:22`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
isSubscribed(channel: string): boolean;
```

Inputs: channel: string.

```ts
const result = instance.isSubscribed(channel);
```

## ChannelsModule.channelType

Evidence: `dist/src/realtime/channels.d.ts:24`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
channelType(channel: string): RealtimeChannelType;
```

Inputs: channel: string.

```ts
const result = instance.channelType(channel);
```

## ChannelsModule.reset

Evidence: `dist/src/realtime/channels.d.ts:26`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
reset(): void;
```

Inputs: none.

```ts
const result = instance.reset();
```

## ChatError.constructor

Evidence: `dist/src/ai/errors.d.ts:16`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new ChatError(message, status, details);
```

## CheckoutError.constructor

Evidence: `dist/src/payment/errors.d.ts:128`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new CheckoutError(message, status, details);
```

## CheckoutModule.constructor

Evidence: `dist/src/payment/checkout.d.ts:29`; [exact signature](api/payment/checkout.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new CheckoutModule(client);
```

## CheckoutModule.create

Evidence: `dist/src/payment/checkout.d.ts:31`; [exact signature](api/payment/checkout.md), [domain guide](payment-gateways.md).

```ts
create(request: CreateCheckoutSessionRequest, options?: CallOptions): Promise<CheckoutSession>;
```

Inputs: request: CreateCheckoutSessionRequest; options: CallOptions.

```ts
const result = instance.create(request, options);
```

## ChunkedUploadModule.constructor

Evidence: `dist/src/storage/chunked.d.ts:10`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new ChunkedUploadModule(client);
```

## ChunkedUploadModule.create

Evidence: `dist/src/storage/chunked.d.ts:12`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
create(request: InitiateUploadRequest): Promise<ApiResponse<UploadSession>>;
```

Inputs: request: InitiateUploadRequest.

```ts
const result = instance.create(request);
```

## ChunkedUploadModule.status

Evidence: `dist/src/storage/chunked.d.ts:14`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
status(uploadId: string): Promise<ApiResponse<UploadSession>>;
```

Inputs: uploadId: string.

```ts
const result = instance.status(uploadId);
```

## ChunkedUploadModule.putPart

Evidence: `dist/src/storage/chunked.d.ts:15`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
putPart(uploadId: string, index: number, bytes: Uint8Array): Promise<ApiResponse<UploadSession>>;
```

Inputs: uploadId: string; index: number; bytes: Uint8Array.

```ts
const result = instance.putPart(uploadId, index, bytes);
```

## ChunkedUploadModule.complete

Evidence: `dist/src/storage/chunked.d.ts:16`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
complete(uploadId: string): Promise<ApiResponse<UploadSession>>;
```

Inputs: uploadId: string.

```ts
const result = instance.complete(uploadId);
```

## ChunkedUploadModule.abort

Evidence: `dist/src/storage/chunked.d.ts:17`; [exact signature](api/storage/chunked.md), [domain guide](storage.md).

```ts
abort(uploadId: string): Promise<ApiResponse<UploadSession>>;
```

Inputs: uploadId: string.

```ts
const result = instance.abort(uploadId);
```

## CollectionLimitReachedError.constructor

Evidence: `dist/src/database/errors.d.ts:40`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new CollectionLimitReachedError(message, details);
```

## CollectionNotFoundError.constructor

Evidence: `dist/src/database/errors.d.ts:20`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new CollectionNotFoundError(message, details);
```

## CollectionsModule.constructor

Evidence: `dist/src/database/collections.d.ts:15`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new CollectionsModule(client);
```

## CollectionsModule.list

Evidence: `dist/src/database/collections.d.ts:20`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
list(parentPath?: string): Promise<ApiResponse<DatabaseCollection[]>>;
```

Inputs: parentPath: string.

```ts
const result = instance.list(parentPath);
```

## CollectionsModule.create

Evidence: `dist/src/database/collections.d.ts:25`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
create(body: CreateCollectionRequest): Promise<ApiResponse<DatabaseCollection>>;
```

Inputs: body: CreateCollectionRequest.

```ts
const result = instance.create(body);
```

## CollectionsModule.get

Evidence: `dist/src/database/collections.d.ts:27`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
get(path: string): Promise<ApiResponse<DatabaseCollection>>;
```

Inputs: path: string.

```ts
const result = instance.get(path);
```

## CollectionsModule.rename

Evidence: `dist/src/database/collections.d.ts:35`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
rename(path: string, newName: string): Promise<ApiResponse<DatabaseCollection>>;
```

Inputs: path: string; newName: string.

```ts
const result = instance.rename(path, newName);
```

## CollectionsModule.delete

Evidence: `dist/src/database/collections.d.ts:37`; [exact signature](api/database/collections.md), [domain guide](database.md).

```ts
delete(path: string): Promise<ApiResponse<null>>;
```

Inputs: path: string.

```ts
const result = instance.delete(path);
```

## ConfigurationError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:36`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message: string);
```

Inputs: message: string.

```ts
const instance = new ConfigurationError(message);
```

## ConflictError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:65`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new ConflictError(message, details);
```

## ConnectionError.constructor

Evidence: `dist/src/realtime/errors.d.ts:23`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
constructor(message?: string, errorCode?: string, details?: unknown);
```

Inputs: message: string; errorCode: string; details: unknown.

```ts
const instance = new ConnectionError(message, errorCode, details);
```

## CustomerError.constructor

Evidence: `dist/src/payment/errors.d.ts:120`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new CustomerError(message, status, details);
```

## CustomersModule.constructor

Evidence: `dist/src/payment/customers.d.ts:21`; [exact signature](api/payment/customers.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new CustomersModule(client);
```

## CustomersModule.create

Evidence: `dist/src/payment/customers.d.ts:23`; [exact signature](api/payment/customers.md), [domain guide](payment-gateways.md).

```ts
create(request: CreateCustomerRequest, options?: CallOptions): Promise<Customer>;
```

Inputs: request: CreateCustomerRequest; options: CallOptions.

```ts
const result = instance.create(request, options);
```

## CustomersModule.get

Evidence: `dist/src/payment/customers.d.ts:25`; [exact signature](api/payment/customers.md), [domain guide](payment-gateways.md).

```ts
get(customerId: string, options?: CallOptions): Promise<Customer>;
```

Inputs: customerId: string; options: CallOptions.

```ts
const result = instance.get(customerId, options);
```

## DatabaseError.constructor

Evidence: `dist/src/database/errors.d.ts:16`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message: string, errorCode?: string, status?: number, details?: unknown);
```

Inputs: message: string; errorCode: string; status: number; details: unknown.

```ts
const instance = new DatabaseError(message, errorCode, status, details);
```

## DatabaseModule.constructor

Evidence: `dist/src/database/database.d.ts:45`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new DatabaseModule(client);
```

## DatabaseModule.collection

Evidence: `dist/src/database/database.d.ts:47`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
collection(collection: string): QueryBuilder;
```

Inputs: collection: string.

```ts
const result = instance.collection(collection);
```

## DatabaseModule.query

Evidence: `dist/src/database/database.d.ts:49`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
query(request: DatabaseQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
```

Inputs: request: DatabaseQuery.

```ts
const result = instance.query(request);
```

## DatabaseModule.batch

Evidence: `dist/src/database/database.d.ts:51`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
batch(): BatchBuilder;
```

Inputs: none.

```ts
const result = instance.batch();
```

## DatabaseModule.count

Evidence: `dist/src/database/database.d.ts:57`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
count(collection: string, where?: WhereFilter[]): Promise<ApiResponse<DatabaseCountResult>>;
```

Inputs: collection: string; where: WhereFilter[].

```ts
const result = instance.count(collection, where);
```

## DatabaseModule.exists

Evidence: `dist/src/database/database.d.ts:65`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
exists(collection: string, where?: WhereFilter[]): Promise<ApiResponse<DatabaseExistsResult>>;
```

Inputs: collection: string; where: WhereFilter[].

```ts
const result = instance.exists(collection, where);
```

## DatabaseModule.bulkUpsert

Evidence: `dist/src/database/database.d.ts:71`; [exact signature](api/database/database.md), [domain guide](database.md).

```ts
bulkUpsert(collection: string, documents: DatabaseBulkUpsertItem[]): Promise<ApiResponse<DatabaseBatchResult>>;
```

Inputs: collection: string; documents: DatabaseBulkUpsertItem[].

```ts
const result = instance.bulkUpsert(collection, documents);
```

## DeliveryError.constructor

Evidence: `dist/src/notification/errors.d.ts:26`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new DeliveryError(message, status, details);
```

## DevicesModule.constructor

Evidence: `dist/src/notification/devices.d.ts:20`; [exact signature](api/notification/devices.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new DevicesModule(client);
```

## DevicesModule.register

Evidence: `dist/src/notification/devices.d.ts:22`; [exact signature](api/notification/devices.md), [domain guide](notifications.md).

```ts
register(request: DeviceRegisterRequest): Promise<ApiResponse<Device>>;
```

Inputs: request: DeviceRegisterRequest.

```ts
const result = instance.register(request);
```

## DevicesModule.list

Evidence: `dist/src/notification/devices.d.ts:24`; [exact signature](api/notification/devices.md), [domain guide](notifications.md).

```ts
list(params?: DeviceListParams): Promise<ApiResponse<NotificationPage<Device>>>;
```

Inputs: params: DeviceListParams.

```ts
const result = instance.list(params);
```

## DevicesModule.update

Evidence: `dist/src/notification/devices.d.ts:26`; [exact signature](api/notification/devices.md), [domain guide](notifications.md).

```ts
update(deviceId: string, request: DeviceUpdateRequest): Promise<ApiResponse<Device>>;
```

Inputs: deviceId: string; request: DeviceUpdateRequest.

```ts
const result = instance.update(deviceId, request);
```

## DevicesModule.unregister

Evidence: `dist/src/notification/devices.d.ts:28`; [exact signature](api/notification/devices.md), [domain guide](notifications.md).

```ts
unregister(deviceId: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: deviceId: string.

```ts
const result = instance.unregister(deviceId);
```

## DocumentNotFoundError.constructor

Evidence: `dist/src/database/errors.d.ts:24`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new DocumentNotFoundError(message, details);
```

## DocumentsModule.constructor

Evidence: `dist/src/database/documents.d.ts:35`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new DocumentsModule(client);
```

## DocumentsModule.create

Evidence: `dist/src/database/documents.d.ts:41`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
create(collection: string, data: Record<string, unknown>, docId?: string): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; data: Record<string, unknown>; docId: string.

```ts
const result = instance.create(collection, data, docId);
```

## DocumentsModule.set

Evidence: `dist/src/database/documents.d.ts:43`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
set(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; docId: string; data: Record<string, unknown>.

```ts
const result = instance.set(collection, docId, data);
```

## DocumentsModule.update

Evidence: `dist/src/database/documents.d.ts:45`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
update(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; docId: string; data: Record<string, unknown>.

```ts
const result = instance.update(collection, docId, data);
```

## DocumentsModule.patch

Evidence: `dist/src/database/documents.d.ts:47`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
patch(collection: string, docId: string, data: Record<string, unknown>): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; docId: string; data: Record<string, unknown>.

```ts
const result = instance.patch(collection, docId, data);
```

## DocumentsModule.delete

Evidence: `dist/src/database/documents.d.ts:49`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
delete(collection: string, docId: string): Promise<ApiResponse<null>>;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.delete(collection, docId);
```

## DocumentsModule.restore

Evidence: `dist/src/database/documents.d.ts:60`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
restore(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.restore(collection, docId);
```

## DocumentsModule.get

Evidence: `dist/src/database/documents.d.ts:62`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
get(collection: string, docId: string): Promise<ApiResponse<DatabaseDocument>>;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.get(collection, docId);
```

## DocumentsModule.exists

Evidence: `dist/src/database/documents.d.ts:71`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
exists(collection: string, docId: string): Promise<boolean>;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.exists(collection, docId);
```

## DocumentsModule.list

Evidence: `dist/src/database/documents.d.ts:73`; [exact signature](api/database/documents.md), [domain guide](database.md).

```ts
list(collection: string, query?: ListDocumentsQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
```

Inputs: collection: string; query: ListDocumentsQuery.

```ts
const result = instance.list(collection, query);
```

## E2EECrypto.generateKeyPair

Evidence: `dist/src/media/e2ee-crypto.d.ts:33`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static generateKeyPair(algorithm?: 'p-256' | 'x25519'): Promise<E2EEKeyPair>;
```

Inputs: algorithm: 'p-256' | 'x25519'.

```ts
const result = E2EECrypto.generateKeyPair(algorithm);
```

## E2EECrypto.importRemotePublicKey

Evidence: `dist/src/media/e2ee-crypto.d.ts:37`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static importRemotePublicKey(base64: string, algorithm?: 'p-256' | 'x25519'): Promise<CryptoKey>;
```

Inputs: base64: string; algorithm: 'p-256' | 'x25519'.

```ts
const result = E2EECrypto.importRemotePublicKey(base64, algorithm);
```

## E2EECrypto.deriveSharedKey

Evidence: `dist/src/media/e2ee-crypto.d.ts:42`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static deriveSharedKey(localPrivate: CryptoKey, remotePublic: CryptoKey): Promise<CryptoKey>;
```

Inputs: localPrivate: CryptoKey; remotePublic: CryptoKey.

```ts
const result = E2EECrypto.deriveSharedKey(localPrivate, remotePublic);
```

## E2EECrypto.encryptFrame

Evidence: `dist/src/media/e2ee-crypto.d.ts:47`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static encryptFrame(key: CryptoKey, plaintext: Uint8Array | ArrayBuffer, epoch: number): Promise<E2EEEncrypted>;
```

Inputs: key: CryptoKey; plaintext: Uint8Array | ArrayBuffer; epoch: number.

```ts
const result = E2EECrypto.encryptFrame(key, plaintext, epoch);
```

## E2EECrypto.decryptFrame

Evidence: `dist/src/media/e2ee-crypto.d.ts:52`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static decryptFrame(key: CryptoKey, encrypted: E2EEEncrypted): Promise<Uint8Array>;
```

Inputs: key: CryptoKey; encrypted: E2EEEncrypted.

```ts
const result = E2EECrypto.decryptFrame(key, encrypted);
```

## E2EECrypto.verifyEpochKey

Evidence: `dist/src/media/e2ee-crypto.d.ts:57`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
static verifyEpochKey(remotePublicKeyBase64: string, algorithm: E2EEAlgorithm, epoch: number): Promise<boolean>;
```

Inputs: remotePublicKeyBase64: string; algorithm: E2EEAlgorithm; epoch: number.

```ts
const result = E2EECrypto.verifyEpochKey(remotePublicKeyBase64, algorithm, epoch);
```

## E2EEModule.constructor

Evidence: `dist/src/media/e2ee.d.ts:21`; [exact signature](api/media/e2ee.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new E2EEModule(client);
```

## E2EEModule.announceKey

Evidence: `dist/src/media/e2ee.d.ts:28`; [exact signature](api/media/e2ee.md), [domain guide](media.md).

```ts
announceKey(sessionId: string, body: AnnounceKeyBody): Promise<E2EEKeyResponse>;
```

Inputs: sessionId: string; body: AnnounceKeyBody.

```ts
const result = instance.announceKey(sessionId, body);
```

## E2EEModule.listKeys

Evidence: `dist/src/media/e2ee.d.ts:34`; [exact signature](api/media/e2ee.md), [domain guide](media.md).

```ts
listKeys(sessionId: string): Promise<E2EEKeyResponse[]>;
```

Inputs: sessionId: string.

```ts
const result = instance.listKeys(sessionId);
```

## E2EEModule.generateAndAnnounce

Evidence: `dist/src/media/e2ee.d.ts:40`; [exact signature](api/media/e2ee.md), [domain guide](media.md).

```ts
generateAndAnnounce(sessionId: string, epoch: number, algorithm?: E2EEAlgorithm): Promise<import('./e2ee-crypto.js').E2EEKeyPair>;
```

Inputs: sessionId: string; epoch: number; algorithm: E2EEAlgorithm.

```ts
const result = instance.generateAndAnnounce(sessionId, epoch, algorithm);
```

## EmailModule.constructor

Evidence: `dist/src/auth/email.d.ts:13`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new EmailModule(client);
```

## EmailModule.register

Evidence: `dist/src/auth/email.d.ts:15`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
```

Inputs: body: RegisterRequest.

```ts
const result = instance.register(body);
```

## EmailModule.login

Evidence: `dist/src/auth/email.d.ts:17`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: LoginRequest.

```ts
const result = instance.login(body);
```

## EmailModule.sendVerification

Evidence: `dist/src/auth/email.d.ts:23`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
sendVerification(email: string): Promise<ApiResponse<null>>;
```

Inputs: email: string.

```ts
const result = instance.sendVerification(email);
```

## EmailModule.verify

Evidence: `dist/src/auth/email.d.ts:28`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
verify(email: string, code: string): Promise<ApiResponse<null>>;
```

Inputs: email: string; code: string.

```ts
const result = instance.verify(email, code);
```

## EmailModule.change

Evidence: `dist/src/auth/email.d.ts:35`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
change(body: ChangeEmailRequest): Promise<ApiResponse<null>>;
```

Inputs: body: ChangeEmailRequest.

```ts
const result = instance.change(body);
```

## EmailModule.confirmChange

Evidence: `dist/src/auth/email.d.ts:40`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
confirmChange(body: ConfirmEmailChangeRequest): Promise<ApiResponse<null>>;
```

Inputs: body: ConfirmEmailChangeRequest.

```ts
const result = instance.confirmChange(body);
```

## EmailModule.sendOTP

Evidence: `dist/src/auth/email.d.ts:42`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
sendOTP(body: SendEmailOtpRequest): Promise<ApiResponse<null>>;
```

Inputs: body: SendEmailOtpRequest.

```ts
const result = instance.sendOTP(body);
```

## EmailModule.verifyOTP

Evidence: `dist/src/auth/email.d.ts:44`; [exact signature](api/auth/email.md), [domain guide](authentication.md).

```ts
verifyOTP(body: VerifyEmailOtpRequest): Promise<ApiResponse<null>>;
```

Inputs: body: VerifyEmailOtpRequest.

```ts
const result = instance.verifyOTP(body);
```

## EventError.constructor

Evidence: `dist/src/notification/errors.d.ts:59`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new EventError(message, status, details);
```

## EventsModule.constructor

Evidence: `dist/src/media/events.d.ts:396`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
constructor(realtime: MediaRealtimeClient);
```

Inputs: realtime: MediaRealtimeClient.

```ts
const instance = new EventsModule(realtime);
```

## EventsModule.subscribe

Evidence: `dist/src/media/events.d.ts:397`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaRawEventHandler.

```ts
const result = instance.subscribe(sessionId, handler);
```

## EventsModule.on

Evidence: `dist/src/media/events.d.ts:398`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
on<K extends MediaEventName>(sessionId: string, event: K, handler: MediaEventHandler<K>): MediaUnsubscribe;
```

Inputs: sessionId: string; event: K; handler: MediaEventHandler<K>.

```ts
const result = instance.on(sessionId, event, handler);
```

## EventsModule.onAny

Evidence: `dist/src/media/events.d.ts:400`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAny<K extends MediaEventName>(sessionId: string, events: readonly K[], handler: (payload: MediaEventPayloadMap[K], event: K) => void): MediaUnsubscribe;
```

Inputs: sessionId: string; events: readonly K[]; handler: (payload: MediaEventPayloadMap[K], event: K) => void.

```ts
const result = instance.onAny(sessionId, events, handler);
```

## EventsModule.onSessionStarted

Evidence: `dist/src/media/events.d.ts:401`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSessionStarted(sessionId: string, handler: MediaEventHandler<'session_started'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_started'>.

```ts
const result = instance.onSessionStarted(sessionId, handler);
```

## EventsModule.onSessionUpdated

Evidence: `dist/src/media/events.d.ts:402`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSessionUpdated(sessionId: string, handler: MediaEventHandler<'session_updated'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_updated'>.

```ts
const result = instance.onSessionUpdated(sessionId, handler);
```

## EventsModule.onSessionEnded

Evidence: `dist/src/media/events.d.ts:403`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSessionEnded(sessionId: string, handler: MediaEventHandler<'session_ended'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_ended'>.

```ts
const result = instance.onSessionEnded(sessionId, handler);
```

## EventsModule.onSessionArchived

Evidence: `dist/src/media/events.d.ts:404`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSessionArchived(sessionId: string, handler: MediaEventHandler<'session_archived'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_archived'>.

```ts
const result = instance.onSessionArchived(sessionId, handler);
```

## EventsModule.onRoomEmpty

Evidence: `dist/src/media/events.d.ts:405`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRoomEmpty(sessionId: string, handler: MediaEventHandler<'room_empty'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'room_empty'>.

```ts
const result = instance.onRoomEmpty(sessionId, handler);
```

## EventsModule.onHostLeft

Evidence: `dist/src/media/events.d.ts:406`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onHostLeft(sessionId: string, handler: MediaEventHandler<'host_left'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'host_left'>.

```ts
const result = instance.onHostLeft(sessionId, handler);
```

## EventsModule.onHostReturned

Evidence: `dist/src/media/events.d.ts:407`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onHostReturned(sessionId: string, handler: MediaEventHandler<'host_returned'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'host_returned'>.

```ts
const result = instance.onHostReturned(sessionId, handler);
```

## EventsModule.onParticipantJoined

Evidence: `dist/src/media/events.d.ts:408`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onParticipantJoined(sessionId: string, handler: MediaEventHandler<'participant_joined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_joined'>.

```ts
const result = instance.onParticipantJoined(sessionId, handler);
```

## EventsModule.onParticipantLeft

Evidence: `dist/src/media/events.d.ts:409`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onParticipantLeft(sessionId: string, handler: MediaEventHandler<'participant_left'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_left'>.

```ts
const result = instance.onParticipantLeft(sessionId, handler);
```

## EventsModule.onParticipantReconnected

Evidence: `dist/src/media/events.d.ts:410`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onParticipantReconnected(sessionId: string, handler: MediaEventHandler<'participant_reconnected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_reconnected'>.

```ts
const result = instance.onParticipantReconnected(sessionId, handler);
```

## EventsModule.onKicked

Evidence: `dist/src/media/events.d.ts:411`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onKicked(sessionId: string, handler: MediaEventHandler<'participant_kicked'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_kicked'>.

```ts
const result = instance.onKicked(sessionId, handler);
```

## EventsModule.onBanned

Evidence: `dist/src/media/events.d.ts:412`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onBanned(sessionId: string, handler: MediaEventHandler<'participant_banned'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_banned'>.

```ts
const result = instance.onBanned(sessionId, handler);
```

## EventsModule.onMediaStateChanged

Evidence: `dist/src/media/events.d.ts:413`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMediaStateChanged(sessionId: string, handler: MediaEventHandler<'participant_media_state_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_media_state_changed'>.

```ts
const result = instance.onMediaStateChanged(sessionId, handler);
```

## EventsModule.onSpeakingChanged

Evidence: `dist/src/media/events.d.ts:414`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakingChanged(sessionId: string, handler: MediaEventHandler<'participant_speaking_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_speaking_changed'>.

```ts
const result = instance.onSpeakingChanged(sessionId, handler);
```

## EventsModule.onParticipantStateChanged

Evidence: `dist/src/media/events.d.ts:415`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onParticipantStateChanged(sessionId: string, handler: MediaEventHandler<'participant_state_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_state_changed'>.

```ts
const result = instance.onParticipantStateChanged(sessionId, handler);
```

## EventsModule.onRoleChanged

Evidence: `dist/src/media/events.d.ts:416`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRoleChanged(sessionId: string, handler: MediaEventHandler<'participant_role_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_role_changed'>.

```ts
const result = instance.onRoleChanged(sessionId, handler);
```

## EventsModule.onMuted

Evidence: `dist/src/media/events.d.ts:418`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMuted(sessionId: string, handler: (payload: MediaEventPayloadMap['participant_muted' | 'voice.muted']) => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['participant_muted' | 'voice.muted']) => void.

```ts
const result = instance.onMuted(sessionId, handler);
```

## EventsModule.onUnmuted

Evidence: `dist/src/media/events.d.ts:420`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onUnmuted(sessionId: string, handler: (payload: MediaEventPayloadMap['participant_unmuted' | 'voice.unmuted']) => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['participant_unmuted' | 'voice.unmuted']) => void.

```ts
const result = instance.onUnmuted(sessionId, handler);
```

## EventsModule.onForceMuted

Evidence: `dist/src/media/events.d.ts:421`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onForceMuted(sessionId: string, handler: MediaEventHandler<'participant_force_muted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_force_muted'>.

```ts
const result = instance.onForceMuted(sessionId, handler);
```

## EventsModule.onForceMuteCleared

Evidence: `dist/src/media/events.d.ts:422`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onForceMuteCleared(sessionId: string, handler: MediaEventHandler<'participant_force_mute_cleared'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_force_mute_cleared'>.

```ts
const result = instance.onForceMuteCleared(sessionId, handler);
```

## EventsModule.onVideoHidden

Evidence: `dist/src/media/events.d.ts:423`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVideoHidden(sessionId: string, handler: MediaEventHandler<'participant_video_hidden'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_video_hidden'>.

```ts
const result = instance.onVideoHidden(sessionId, handler);
```

## EventsModule.onVideoShown

Evidence: `dist/src/media/events.d.ts:424`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVideoShown(sessionId: string, handler: MediaEventHandler<'participant_video_visible'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_video_visible'>.

```ts
const result = instance.onVideoShown(sessionId, handler);
```

## EventsModule.onPinned

Evidence: `dist/src/media/events.d.ts:425`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onPinned(sessionId: string, handler: MediaEventHandler<'participant_pinned'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_pinned'>.

```ts
const result = instance.onPinned(sessionId, handler);
```

## EventsModule.onUnpinned

Evidence: `dist/src/media/events.d.ts:426`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onUnpinned(sessionId: string, handler: MediaEventHandler<'participant_unpinned'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_unpinned'>.

```ts
const result = instance.onUnpinned(sessionId, handler);
```

## EventsModule.onSpotlightOn

Evidence: `dist/src/media/events.d.ts:427`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpotlightOn(sessionId: string, handler: MediaEventHandler<'participant_spotlighted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_spotlighted'>.

```ts
const result = instance.onSpotlightOn(sessionId, handler);
```

## EventsModule.onSpotlightOff

Evidence: `dist/src/media/events.d.ts:428`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpotlightOff(sessionId: string, handler: MediaEventHandler<'participant_unspotlighted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_unspotlighted'>.

```ts
const result = instance.onSpotlightOff(sessionId, handler);
```

## EventsModule.onStageRequested

Evidence: `dist/src/media/events.d.ts:429`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onStageRequested(sessionId: string, handler: MediaEventHandler<'participant_requested_stage'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_requested_stage'>.

```ts
const result = instance.onStageRequested(sessionId, handler);
```

## EventsModule.onRequestCancelled

Evidence: `dist/src/media/events.d.ts:430`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRequestCancelled(sessionId: string, handler: MediaEventHandler<'participant_cancelled_request'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_cancelled_request'>.

```ts
const result = instance.onRequestCancelled(sessionId, handler);
```

## EventsModule.onStageApproved

Evidence: `dist/src/media/events.d.ts:431`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onStageApproved(sessionId: string, handler: MediaEventHandler<'participant_stage_approved'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_stage_approved'>.

```ts
const result = instance.onStageApproved(sessionId, handler);
```

## EventsModule.onStageRejected

Evidence: `dist/src/media/events.d.ts:432`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onStageRejected(sessionId: string, handler: MediaEventHandler<'participant_stage_rejected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_stage_rejected'>.

```ts
const result = instance.onStageRejected(sessionId, handler);
```

## EventsModule.onInvitedToStage

Evidence: `dist/src/media/events.d.ts:433`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onInvitedToStage(sessionId: string, handler: MediaEventHandler<'participant_invited_to_stage'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_invited_to_stage'>.

```ts
const result = instance.onInvitedToStage(sessionId, handler);
```

## EventsModule.onStageInviteAccepted

Evidence: `dist/src/media/events.d.ts:434`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onStageInviteAccepted(sessionId: string, handler: MediaEventHandler<'participant_invite_accepted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_invite_accepted'>.

```ts
const result = instance.onStageInviteAccepted(sessionId, handler);
```

## EventsModule.onStageInviteDeclined

Evidence: `dist/src/media/events.d.ts:435`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onStageInviteDeclined(sessionId: string, handler: MediaEventHandler<'participant_invite_declined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_invite_declined'>.

```ts
const result = instance.onStageInviteDeclined(sessionId, handler);
```

## EventsModule.onRemovedFromStage

Evidence: `dist/src/media/events.d.ts:436`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRemovedFromStage(sessionId: string, handler: MediaEventHandler<'participant_removed_stage'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_removed_stage'>.

```ts
const result = instance.onRemovedFromStage(sessionId, handler);
```

## EventsModule.onPromoted

Evidence: `dist/src/media/events.d.ts:437`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onPromoted(sessionId: string, handler: MediaEventHandler<'participant_promoted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_promoted'>.

```ts
const result = instance.onPromoted(sessionId, handler);
```

## EventsModule.onDemoted

Evidence: `dist/src/media/events.d.ts:438`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onDemoted(sessionId: string, handler: MediaEventHandler<'participant_demoted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_demoted'>.

```ts
const result = instance.onDemoted(sessionId, handler);
```

## EventsModule.onCameraRequested

Evidence: `dist/src/media/events.d.ts:439`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCameraRequested(sessionId: string, handler: MediaEventHandler<'camera_requested'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'camera_requested'>.

```ts
const result = instance.onCameraRequested(sessionId, handler);
```

## EventsModule.onMicrophoneRequested

Evidence: `dist/src/media/events.d.ts:440`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMicrophoneRequested(sessionId: string, handler: MediaEventHandler<'microphone_requested'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'microphone_requested'>.

```ts
const result = instance.onMicrophoneRequested(sessionId, handler);
```

## EventsModule.onScreenRequested

Evidence: `dist/src/media/events.d.ts:441`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenRequested(sessionId: string, handler: MediaEventHandler<'screen_requested'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_requested'>.

```ts
const result = instance.onScreenRequested(sessionId, handler);
```

## EventsModule.onCameraPermissionGranted

Evidence: `dist/src/media/events.d.ts:442`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCameraPermissionGranted(sessionId: string, handler: MediaEventHandler<'camera_permission_granted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'camera_permission_granted'>.

```ts
const result = instance.onCameraPermissionGranted(sessionId, handler);
```

## EventsModule.onCameraPermissionRevoked

Evidence: `dist/src/media/events.d.ts:443`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCameraPermissionRevoked(sessionId: string, handler: MediaEventHandler<'camera_permission_revoked'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'camera_permission_revoked'>.

```ts
const result = instance.onCameraPermissionRevoked(sessionId, handler);
```

## EventsModule.onCameraPermissionRejected

Evidence: `dist/src/media/events.d.ts:444`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCameraPermissionRejected(sessionId: string, handler: MediaEventHandler<'camera_permission_rejected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'camera_permission_rejected'>.

```ts
const result = instance.onCameraPermissionRejected(sessionId, handler);
```

## EventsModule.onMicrophonePermissionGranted

Evidence: `dist/src/media/events.d.ts:445`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMicrophonePermissionGranted(sessionId: string, handler: MediaEventHandler<'microphone_permission_granted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'microphone_permission_granted'>.

```ts
const result = instance.onMicrophonePermissionGranted(sessionId, handler);
```

## EventsModule.onMicrophonePermissionRevoked

Evidence: `dist/src/media/events.d.ts:446`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMicrophonePermissionRevoked(sessionId: string, handler: MediaEventHandler<'microphone_permission_revoked'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'microphone_permission_revoked'>.

```ts
const result = instance.onMicrophonePermissionRevoked(sessionId, handler);
```

## EventsModule.onMicrophonePermissionRejected

Evidence: `dist/src/media/events.d.ts:447`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onMicrophonePermissionRejected(sessionId: string, handler: MediaEventHandler<'microphone_permission_rejected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'microphone_permission_rejected'>.

```ts
const result = instance.onMicrophonePermissionRejected(sessionId, handler);
```

## EventsModule.onScreenPermissionGranted

Evidence: `dist/src/media/events.d.ts:448`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenPermissionGranted(sessionId: string, handler: MediaEventHandler<'screen_permission_granted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_permission_granted'>.

```ts
const result = instance.onScreenPermissionGranted(sessionId, handler);
```

## EventsModule.onScreenPermissionRevoked

Evidence: `dist/src/media/events.d.ts:449`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenPermissionRevoked(sessionId: string, handler: MediaEventHandler<'screen_permission_revoked'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_permission_revoked'>.

```ts
const result = instance.onScreenPermissionRevoked(sessionId, handler);
```

## EventsModule.onScreenPermissionRejected

Evidence: `dist/src/media/events.d.ts:450`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenPermissionRejected(sessionId: string, handler: MediaEventHandler<'screen_permission_rejected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_permission_rejected'>.

```ts
const result = instance.onScreenPermissionRejected(sessionId, handler);
```

## EventsModule.onScreenStarted

Evidence: `dist/src/media/events.d.ts:451`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenStarted(sessionId: string, handler: MediaEventHandler<'screen_share_started'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_share_started'>.

```ts
const result = instance.onScreenStarted(sessionId, handler);
```

## EventsModule.onScreenStopped

Evidence: `dist/src/media/events.d.ts:452`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onScreenStopped(sessionId: string, handler: MediaEventHandler<'screen_share_stopped'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'screen_share_stopped'>.

```ts
const result = instance.onScreenStopped(sessionId, handler);
```

## EventsModule.onVoiceRoomStarted

Evidence: `dist/src/media/events.d.ts:453`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVoiceRoomStarted(sessionId: string, handler: MediaEventHandler<'voice_room.started'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice_room.started'>.

```ts
const result = instance.onVoiceRoomStarted(sessionId, handler);
```

## EventsModule.onVoiceRoomUpdated

Evidence: `dist/src/media/events.d.ts:454`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVoiceRoomUpdated(sessionId: string, handler: MediaEventHandler<'voice_room.updated'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice_room.updated'>.

```ts
const result = instance.onVoiceRoomUpdated(sessionId, handler);
```

## EventsModule.onVoiceParticipantJoined

Evidence: `dist/src/media/events.d.ts:455`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVoiceParticipantJoined(sessionId: string, handler: MediaEventHandler<'voice.participant_joined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.participant_joined'>.

```ts
const result = instance.onVoiceParticipantJoined(sessionId, handler);
```

## EventsModule.onHandRaised

Evidence: `dist/src/media/events.d.ts:456`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onHandRaised(sessionId: string, handler: MediaEventHandler<'voice.hand_raised'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.hand_raised'>.

```ts
const result = instance.onHandRaised(sessionId, handler);
```

## EventsModule.onHandLowered

Evidence: `dist/src/media/events.d.ts:457`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onHandLowered(sessionId: string, handler: MediaEventHandler<'voice.hand_lowered'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.hand_lowered'>.

```ts
const result = instance.onHandLowered(sessionId, handler);
```

## EventsModule.onSpeakerPromoted

Evidence: `dist/src/media/events.d.ts:458`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakerPromoted(sessionId: string, handler: MediaEventHandler<'voice.speaker_promoted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.speaker_promoted'>.

```ts
const result = instance.onSpeakerPromoted(sessionId, handler);
```

## EventsModule.onSpeakerRemoved

Evidence: `dist/src/media/events.d.ts:459`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakerRemoved(sessionId: string, handler: MediaEventHandler<'voice.speaker_removed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.speaker_removed'>.

```ts
const result = instance.onSpeakerRemoved(sessionId, handler);
```

## EventsModule.onVoiceHostChanged

Evidence: `dist/src/media/events.d.ts:460`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onVoiceHostChanged(sessionId: string, handler: MediaEventHandler<'voice.host_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.host_changed'>.

```ts
const result = instance.onVoiceHostChanged(sessionId, handler);
```

## EventsModule.onModeratorAdded

Evidence: `dist/src/media/events.d.ts:461`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onModeratorAdded(sessionId: string, handler: MediaEventHandler<'voice.moderator_added'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.moderator_added'>.

```ts
const result = instance.onModeratorAdded(sessionId, handler);
```

## EventsModule.onModeratorRemoved

Evidence: `dist/src/media/events.d.ts:462`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onModeratorRemoved(sessionId: string, handler: MediaEventHandler<'voice.moderator_removed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'voice.moderator_removed'>.

```ts
const result = instance.onModeratorRemoved(sessionId, handler);
```

## EventsModule.onWaitingRoomUpdated

Evidence: `dist/src/media/events.d.ts:463`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onWaitingRoomUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned'], event: 'waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned') => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned'], event: 'waiting.participant_joined' | 'waiting.admitted' | 'waiting.rejected' | 'waiting.banned') => void.

```ts
const result = instance.onWaitingRoomUpdated(sessionId, handler);
```

## EventsModule.onAdmitted

Evidence: `dist/src/media/events.d.ts:464`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAdmitted(sessionId: string, handler: MediaEventHandler<'waiting.admitted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'waiting.admitted'>.

```ts
const result = instance.onAdmitted(sessionId, handler);
```

## EventsModule.onBreakoutUpdated

Evidence: `dist/src/media/events.d.ts:465`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onBreakoutUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted'], event: 'breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted') => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted'], event: 'breakout.created' | 'breakout.updated' | 'breakout.closed' | 'breakout.deleted') => void.

```ts
const result = instance.onBreakoutUpdated(sessionId, handler);
```

## EventsModule.onBreakoutParticipantMoved

Evidence: `dist/src/media/events.d.ts:467`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onBreakoutParticipantMoved(sessionId: string, handler: (payload: MediaEventPayloadMap['breakout.participant_joined' | 'breakout.participant_left'], event: 'breakout.participant_joined' | 'breakout.participant_left') => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['breakout.participant_joined' | 'breakout.participant_left'], event: 'breakout.participant_joined' | 'breakout.participant_left') => void.

```ts
const result = instance.onBreakoutParticipantMoved(sessionId, handler);
```

## EventsModule.onAttendanceUpdated

Evidence: `dist/src/media/events.d.ts:468`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAttendanceUpdated(sessionId: string, handler: (payload: MediaEventPayloadMap['attendance.joined' | 'attendance.left'], event: 'attendance.joined' | 'attendance.left') => void): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: (payload: MediaEventPayloadMap['attendance.joined' | 'attendance.left'], event: 'attendance.joined' | 'attendance.left') => void.

```ts
const result = instance.onAttendanceUpdated(sessionId, handler);
```

## EventsModule.onSpeakerQueueUpdated

Evidence: `dist/src/media/events.d.ts:469`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakerQueueUpdated(sessionId: string, handler: MediaEventHandler<'speaker_queue.updated'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'speaker_queue.updated'>.

```ts
const result = instance.onSpeakerQueueUpdated(sessionId, handler);
```

## EventsModule.onSpeakerQueuePromoted

Evidence: `dist/src/media/events.d.ts:470`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakerQueuePromoted(sessionId: string, handler: MediaEventHandler<'speaker_queue.promoted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'speaker_queue.promoted'>.

```ts
const result = instance.onSpeakerQueuePromoted(sessionId, handler);
```

## EventsModule.onSpeakerQueueDone

Evidence: `dist/src/media/events.d.ts:471`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSpeakerQueueDone(sessionId: string, handler: MediaEventHandler<'speaker_queue.done'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'speaker_queue.done'>.

```ts
const result = instance.onSpeakerQueueDone(sessionId, handler);
```

## EventsModule.onSuccessionOffered

Evidence: `dist/src/media/events.d.ts:473`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSuccessionOffered(sessionId: string, handler: MediaEventHandler<'succession.offered'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'succession.offered'>.

```ts
const result = instance.onSuccessionOffered(sessionId, handler);
```

## EventsModule.onSuccessionAccepted

Evidence: `dist/src/media/events.d.ts:475`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSuccessionAccepted(sessionId: string, handler: MediaEventHandler<'succession.accepted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'succession.accepted'>.

```ts
const result = instance.onSuccessionAccepted(sessionId, handler);
```

## EventsModule.onSuccessionDeclined

Evidence: `dist/src/media/events.d.ts:477`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSuccessionDeclined(sessionId: string, handler: MediaEventHandler<'succession.declined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'succession.declined'>.

```ts
const result = instance.onSuccessionDeclined(sessionId, handler);
```

## EventsModule.onCallInvited

Evidence: `dist/src/media/events.d.ts:479`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCallInvited(sessionId: string, handler: MediaEventHandler<'call.invited'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'call.invited'>.

```ts
const result = instance.onCallInvited(sessionId, handler);
```

## EventsModule.onCallAccepted

Evidence: `dist/src/media/events.d.ts:481`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCallAccepted(sessionId: string, handler: MediaEventHandler<'call.accepted'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'call.accepted'>.

```ts
const result = instance.onCallAccepted(sessionId, handler);
```

## EventsModule.onCallDeclined

Evidence: `dist/src/media/events.d.ts:483`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCallDeclined(sessionId: string, handler: MediaEventHandler<'call.declined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'call.declined'>.

```ts
const result = instance.onCallDeclined(sessionId, handler);
```

## EventsModule.onCallMissed

Evidence: `dist/src/media/events.d.ts:485`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCallMissed(sessionId: string, handler: MediaEventHandler<'call.missed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'call.missed'>.

```ts
const result = instance.onCallMissed(sessionId, handler);
```

## EventsModule.onCallCancelled

Evidence: `dist/src/media/events.d.ts:487`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onCallCancelled(sessionId: string, handler: MediaEventHandler<'call.cancelled'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'call.cancelled'>.

```ts
const result = instance.onCallCancelled(sessionId, handler);
```

## EventsModule.onConsentRequested

Evidence: `dist/src/media/events.d.ts:489`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onConsentRequested(sessionId: string, handler: MediaEventHandler<'recording.consent_requested'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'recording.consent_requested'>.

```ts
const result = instance.onConsentRequested(sessionId, handler);
```

## EventsModule.onConsentUpdated

Evidence: `dist/src/media/events.d.ts:491`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onConsentUpdated(sessionId: string, handler: MediaEventHandler<'recording.consent_updated'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'recording.consent_updated'>.

```ts
const result = instance.onConsentUpdated(sessionId, handler);
```

## EventsModule.onRecordingStarted

Evidence: `dist/src/media/events.d.ts:493`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRecordingStarted(sessionId: string, handler: MediaEventHandler<'recording.started'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'recording.started'>.

```ts
const result = instance.onRecordingStarted(sessionId, handler);
```

## EventsModule.onRecordingStopped

Evidence: `dist/src/media/events.d.ts:495`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRecordingStopped(sessionId: string, handler: MediaEventHandler<'recording.stopped'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'recording.stopped'>.

```ts
const result = instance.onRecordingStopped(sessionId, handler);
```

## EventsModule.onJobCreated

Evidence: `dist/src/media/events.d.ts:497`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onJobCreated(sessionId: string, handler: MediaEventHandler<'job.created'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'job.created'>.

```ts
const result = instance.onJobCreated(sessionId, handler);
```

## EventsModule.onJobStateChanged

Evidence: `dist/src/media/events.d.ts:499`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onJobStateChanged(sessionId: string, handler: MediaEventHandler<'job.state_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'job.state_changed'>.

```ts
const result = instance.onJobStateChanged(sessionId, handler);
```

## EventsModule.onJobDone

Evidence: `dist/src/media/events.d.ts:501`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onJobDone(sessionId: string, handler: MediaEventHandler<'job.done'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'job.done'>.

```ts
const result = instance.onJobDone(sessionId, handler);
```

## EventsModule.onJobFailed

Evidence: `dist/src/media/events.d.ts:503`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onJobFailed(sessionId: string, handler: MediaEventHandler<'job.failed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'job.failed'>.

```ts
const result = instance.onJobFailed(sessionId, handler);
```

## EventsModule.onViewerLeaseExpiring

Evidence: `dist/src/media/events.d.ts:505`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onViewerLeaseExpiring(sessionId: string, handler: MediaEventHandler<'viewer.lease_expiring'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'viewer.lease_expiring'>.

```ts
const result = instance.onViewerLeaseExpiring(sessionId, handler);
```

## EventsModule.onE2EEKeyAnnounced

Evidence: `dist/src/media/events.d.ts:507`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onE2EEKeyAnnounced(sessionId: string, handler: MediaEventHandler<'e2ee.key_announced'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'e2ee.key_announced'>.

```ts
const result = instance.onE2EEKeyAnnounced(sessionId, handler);
```

## EventsModule.onE2EEEpochChanged

Evidence: `dist/src/media/events.d.ts:509`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onE2EEEpochChanged(sessionId: string, handler: MediaEventHandler<'e2ee.epoch_changed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'e2ee.epoch_changed'>.

```ts
const result = instance.onE2EEEpochChanged(sessionId, handler);
```

## EventsModule.onRtmpSourceLive

Evidence: `dist/src/media/events.d.ts:511`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRtmpSourceLive(sessionId: string, handler: MediaEventHandler<'rtmp.source_live'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'rtmp.source_live'>.

```ts
const result = instance.onRtmpSourceLive(sessionId, handler);
```

## EventsModule.onRtmpSourceEnded

Evidence: `dist/src/media/events.d.ts:513`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onRtmpSourceEnded(sessionId: string, handler: MediaEventHandler<'rtmp.source_ended'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'rtmp.source_ended'>.

```ts
const result = instance.onRtmpSourceEnded(sessionId, handler);
```

## EventsModule.onAIJobRequested

Evidence: `dist/src/media/events.d.ts:515`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAIJobRequested(sessionId: string, handler: MediaEventHandler<'ai.job_requested'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'ai.job_requested'>.

```ts
const result = instance.onAIJobRequested(sessionId, handler);
```

## EventsModule.onAIJobCancelled

Evidence: `dist/src/media/events.d.ts:517`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAIJobCancelled(sessionId: string, handler: MediaEventHandler<'ai.job_cancelled'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'ai.job_cancelled'>.

```ts
const result = instance.onAIJobCancelled(sessionId, handler);
```

## EventsModule.onAIJobCompleted

Evidence: `dist/src/media/events.d.ts:519`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAIJobCompleted(sessionId: string, handler: MediaEventHandler<'ai.job_completed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'ai.job_completed'>.

```ts
const result = instance.onAIJobCompleted(sessionId, handler);
```

## EventsModule.onAIJobFailed

Evidence: `dist/src/media/events.d.ts:521`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onAIJobFailed(sessionId: string, handler: MediaEventHandler<'ai.job_failed'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'ai.job_failed'>.

```ts
const result = instance.onAIJobFailed(sessionId, handler);
```

## EventsModule.onSipLegDialing

Evidence: `dist/src/media/events.d.ts:523`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSipLegDialing(sessionId: string, handler: MediaEventHandler<'sip.leg_dialing'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'sip.leg_dialing'>.

```ts
const result = instance.onSipLegDialing(sessionId, handler);
```

## EventsModule.onSipLegConnected

Evidence: `dist/src/media/events.d.ts:525`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSipLegConnected(sessionId: string, handler: MediaEventHandler<'sip.leg_connected'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'sip.leg_connected'>.

```ts
const result = instance.onSipLegConnected(sessionId, handler);
```

## EventsModule.onSipLegEnded

Evidence: `dist/src/media/events.d.ts:527`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
onSipLegEnded(sessionId: string, handler: MediaEventHandler<'sip.leg_ended'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'sip.leg_ended'>.

```ts
const result = instance.onSipLegEnded(sessionId, handler);
```

## EventsModule.disconnect

Evidence: `dist/src/media/events.d.ts:528`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## FacebookModule.constructor

Evidence: `dist/src/auth/facebook.d.ts:14`; [exact signature](api/auth/facebook.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new FacebookModule(client);
```

## FacebookModule.start

Evidence: `dist/src/auth/facebook.d.ts:16`; [exact signature](api/auth/facebook.md), [domain guide](authentication.md).

```ts
start(body: OAuthStartRequest): Promise<ApiResponse<OAuthStartResponse>>;
```

Inputs: body: OAuthStartRequest.

```ts
const result = instance.start(body);
```

## FacebookModule.complete

Evidence: `dist/src/auth/facebook.d.ts:21`; [exact signature](api/auth/facebook.md), [domain guide](authentication.md).

```ts
complete(body: OAuthCompleteRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: OAuthCompleteRequest.

```ts
const result = instance.complete(body);
```

## FacebookModule.signIn

Evidence: `dist/src/auth/facebook.d.ts:26`; [exact signature](api/auth/facebook.md), [domain guide](authentication.md).

```ts
signIn(): string;
```

Inputs: none.

```ts
const result = instance.signIn();
```

## FileModule.constructor

Evidence: `dist/src/storage/file.d.ts:25`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new FileModule(client);
```

## FileModule.upload

Evidence: `dist/src/storage/file.d.ts:34`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
upload(file: UploadableFile, options: UploadFileOptions): Promise<ApiResponse<StorageFile>>;
```

Inputs: file: UploadableFile; options: UploadFileOptions.

```ts
const result = instance.upload(file, options);
```

## FileModule.list

Evidence: `dist/src/storage/file.d.ts:36`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
list(bucketId: string, params?: ListFilesParams): Promise<ApiResponse<ListFilesResult>>;
```

Inputs: bucketId: string; params: ListFilesParams.

```ts
const result = instance.list(bucketId, params);
```

## FileModule.get

Evidence: `dist/src/storage/file.d.ts:38`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
get(fileId: string): Promise<ApiResponse<StorageFile>>;
```

Inputs: fileId: string.

```ts
const result = instance.get(fileId);
```

## FileModule.delete

Evidence: `dist/src/storage/file.d.ts:40`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
delete(fileId: string): Promise<ApiResponse<StorageActionResult>>;
```

Inputs: fileId: string.

```ts
const result = instance.delete(fileId);
```

## FileModule.createToken

Evidence: `dist/src/storage/file.d.ts:47`; [exact signature](api/storage/file.md), [domain guide](storage.md).

```ts
createToken(fileId: string, options?: CreateTokenOptions): Promise<ApiResponse<StorageSignedToken>>;
```

Inputs: fileId: string; options: CreateTokenOptions.

```ts
const result = instance.createToken(fileId, options);
```

## FunctionsModule.constructor

Evidence: `dist/src/functions/functions.d.ts:7`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new FunctionsModule(client);
```

## FunctionsModule.invoke

Evidence: `dist/src/functions/functions.d.ts:8`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
invoke<T = FunctionJsonValue>(functionId: string, input: FunctionJsonValue, options: FunctionCallOptions): Promise<ApiResponse<InvocationOutcome<T>>>;
```

Inputs: functionId: string; input: FunctionJsonValue; options: FunctionCallOptions.

```ts
const result = instance.invoke(functionId, input, options);
```

## FunctionsModule.invokeAsync

Evidence: `dist/src/functions/functions.d.ts:9`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
invokeAsync(functionId: string, input: FunctionJsonValue, options: FunctionCallOptions): Promise<ApiResponse<AcceptedInvocation>>;
```

Inputs: functionId: string; input: FunctionJsonValue; options: FunctionCallOptions.

```ts
const result = instance.invokeAsync(functionId, input, options);
```

## FunctionsModule.getExecution

Evidence: `dist/src/functions/functions.d.ts:10`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
getExecution(executionId: string, options?: RequestOptions): Promise<ApiResponse<FunctionExecution>>;
```

Inputs: executionId: string; options: RequestOptions.

```ts
const result = instance.getExecution(executionId, options);
```

## FunctionsModule.getResult

Evidence: `dist/src/functions/functions.d.ts:11`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
getResult<T = FunctionJsonValue>(executionId: string, options?: RequestOptions): Promise<ApiResponse<FunctionResult<T>>>;
```

Inputs: executionId: string; options: RequestOptions.

```ts
const result = instance.getResult(executionId, options);
```

## FunctionsModule.cancelExecution

Evidence: `dist/src/functions/functions.d.ts:12`; [exact signature](api/functions/functions.md), [domain guide](functions.md).

```ts
cancelExecution(executionId: string, reason: string, options: FunctionCallOptions): Promise<ApiResponse<FunctionExecution>>;
```

Inputs: executionId: string; reason: string; options: FunctionCallOptions.

```ts
const result = instance.cancelExecution(executionId, reason, options);
```

## GatewayError.constructor

Evidence: `dist/src/ai/errors.d.ts:38`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new GatewayError(message, details);
```

## GatewayModule.constructor

Evidence: `dist/src/payment/gateway.d.ts:29`; [exact signature](api/payment/gateway.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new GatewayModule(client);
```

## GatewayModule.get

Evidence: `dist/src/payment/gateway.d.ts:30`; [exact signature](api/payment/gateway.md), [domain guide](payment-gateways.md).

```ts
get(params?: GatewayQueryParams, options?: CallOptions): Promise<Gateway>;
```

Inputs: params: GatewayQueryParams; options: CallOptions.

```ts
const result = instance.get(params, options);
```

## GoogleModule.constructor

Evidence: `dist/src/auth/google.d.ts:14`; [exact signature](api/auth/google.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new GoogleModule(client);
```

## GoogleModule.start

Evidence: `dist/src/auth/google.d.ts:16`; [exact signature](api/auth/google.md), [domain guide](authentication.md).

```ts
start(body: OAuthStartRequest): Promise<ApiResponse<OAuthStartResponse>>;
```

Inputs: body: OAuthStartRequest.

```ts
const result = instance.start(body);
```

## GoogleModule.complete

Evidence: `dist/src/auth/google.d.ts:21`; [exact signature](api/auth/google.md), [domain guide](authentication.md).

```ts
complete(body: OAuthCompleteRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: OAuthCompleteRequest.

```ts
const result = instance.complete(body);
```

## GoogleModule.signIn

Evidence: `dist/src/auth/google.d.ts:26`; [exact signature](api/auth/google.md), [domain guide](authentication.md).

```ts
signIn(): string;
```

Inputs: none.

```ts
const result = instance.signIn();
```

## HealthError.constructor

Evidence: `dist/src/payment/errors.d.ts:76`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new HealthError(message, details);
```

## HeartbeatManager.constructor

Evidence: `dist/src/realtime/heartbeat.d.ts:17`; [exact signature](api/realtime/heartbeat.md), [domain guide](realtime.md).

```ts
constructor(connection: IRealtimeConnection);
```

Inputs: connection: IRealtimeConnection.

```ts
const instance = new HeartbeatManager(connection);
```

## HeartbeatManager.start

Evidence: `dist/src/realtime/heartbeat.d.ts:19`; [exact signature](api/realtime/heartbeat.md), [domain guide](realtime.md).

```ts
start(intervalSec?: number): void;
```

Inputs: intervalSec: number.

```ts
const result = instance.start(intervalSec);
```

## HeartbeatManager.stop

Evidence: `dist/src/realtime/heartbeat.d.ts:21`; [exact signature](api/realtime/heartbeat.md), [domain guide](realtime.md).

```ts
stop(): void;
```

Inputs: none.

```ts
const result = instance.stop();
```

## HeartbeatManager.ping

Evidence: `dist/src/realtime/heartbeat.d.ts:23`; [exact signature](api/realtime/heartbeat.md), [domain guide](realtime.md).

```ts
ping(timeoutMs?: number): Promise<void>;
```

Inputs: timeoutMs: number.

```ts
const result = instance.ping(timeoutMs);
```

## HostAuthorizationError.constructor

Evidence: `dist/src/media/errors.d.ts:75`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new HostAuthorizationError(message, status, code, details, original);
```

## HPPModule.constructor

Evidence: `dist/src/payment/hpp.d.ts:22`; [exact signature](api/payment/hpp.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new HPPModule(client);
```

## HPPModule.purchase

Evidence: `dist/src/payment/hpp.d.ts:23`; [exact signature](api/payment/hpp.md), [domain guide](payment-gateways.md).

```ts
purchase(request: HPPPurchaseRequest, options?: CallOptions): Promise<HPPPurchase>;
```

Inputs: request: HPPPurchaseRequest; options: CallOptions.

```ts
const result = instance.purchase(request, options);
```

## HPPModule.refund

Evidence: `dist/src/payment/hpp.d.ts:24`; [exact signature](api/payment/hpp.md), [domain guide](payment-gateways.md).

```ts
refund(request: HPPRefundRequest, options?: CallOptions): Promise<HPPRefund>;
```

Inputs: request: HPPRefundRequest; options: CallOptions.

```ts
const result = instance.refund(request, options);
```

## InboxError.constructor

Evidence: `dist/src/notification/errors.d.ts:30`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new InboxError(message, status, details);
```

## InboxModule.constructor

Evidence: `dist/src/notification/inbox.d.ts:31`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new InboxModule(client);
```

## InboxModule.list

Evidence: `dist/src/notification/inbox.d.ts:33`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
list(params?: InboxListParams): Promise<ApiResponse<InboxList>>;
```

Inputs: params: InboxListParams.

```ts
const result = instance.list(params);
```

## InboxModule.listAll

Evidence: `dist/src/notification/inbox.d.ts:35`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
listAll(params?: Omit<InboxListParams, 'user_id'>): Promise<ApiResponse<InboxList>>;
```

Inputs: params: Omit<InboxListParams, 'user_id'>.

```ts
const result = instance.listAll(params);
```

## InboxModule.get

Evidence: `dist/src/notification/inbox.d.ts:37`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
get(id: string): Promise<ApiResponse<InboxItem>>;
```

Inputs: id: string.

```ts
const result = instance.get(id);
```

## InboxModule.read

Evidence: `dist/src/notification/inbox.d.ts:39`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
read(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.read(id);
```

## InboxModule.unread

Evidence: `dist/src/notification/inbox.d.ts:41`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
unread(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.unread(id);
```

## InboxModule.readAll

Evidence: `dist/src/notification/inbox.d.ts:43`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
readAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: userId: string.

```ts
const result = instance.readAll(userId);
```

## InboxModule.archive

Evidence: `dist/src/notification/inbox.d.ts:45`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
archive(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.archive(id);
```

## InboxModule.restore

Evidence: `dist/src/notification/inbox.d.ts:47`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
restore(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.restore(id);
```

## InboxModule.archiveAll

Evidence: `dist/src/notification/inbox.d.ts:49`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
archiveAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: userId: string.

```ts
const result = instance.archiveAll(userId);
```

## InboxModule.star

Evidence: `dist/src/notification/inbox.d.ts:51`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
star(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.star(id);
```

## InboxModule.unstar

Evidence: `dist/src/notification/inbox.d.ts:53`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
unstar(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.unstar(id);
```

## InboxModule.click

Evidence: `dist/src/notification/inbox.d.ts:55`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
click(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.click(id);
```

## InboxModule.count

Evidence: `dist/src/notification/inbox.d.ts:57`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
count(params?: InboxCountParams): Promise<ApiResponse<InboxCountResult>>;
```

Inputs: params: InboxCountParams.

```ts
const result = instance.count(params);
```

## InboxModule.categories

Evidence: `dist/src/notification/inbox.d.ts:59`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
categories(params?: InboxCategoriesParams): Promise<ApiResponse<string[]>>;
```

Inputs: params: InboxCategoriesParams.

```ts
const result = instance.categories(params);
```

## InboxModule.history

Evidence: `dist/src/notification/inbox.d.ts:61`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
history(params?: InboxHistoryParams): Promise<ApiResponse<InboxList>>;
```

Inputs: params: InboxHistoryParams.

```ts
const result = instance.history(params);
```

## InboxModule.search

Evidence: `dist/src/notification/inbox.d.ts:63`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
search(params: InboxSearchParams): Promise<ApiResponse<InboxList>>;
```

Inputs: params: InboxSearchParams.

```ts
const result = instance.search(params);
```

## InboxModule.delete

Evidence: `dist/src/notification/inbox.d.ts:65`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
delete(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.delete(id);
```

## InboxModule.deletePermanent

Evidence: `dist/src/notification/inbox.d.ts:67`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
deletePermanent(id: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.deletePermanent(id);
```

## InboxModule.deleteAll

Evidence: `dist/src/notification/inbox.d.ts:69`; [exact signature](api/notification/inbox.md), [domain guide](notifications.md).

```ts
deleteAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
```

Inputs: userId: string.

```ts
const result = instance.deleteAll(userId);
```

## IndexRequiredError.constructor

Evidence: `dist/src/database/errors.d.ts:51`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new IndexRequiredError(message, details);
```

## LimitExceededError.constructor

Evidence: `dist/src/ai/errors.d.ts:34`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new LimitExceededError(message, details);
```

## MediaAIModule.constructor

Evidence: `dist/src/media/ai.d.ts:17`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore | undefined.

```ts
const instance = new MediaAIModule(client, tokens);
```

## MediaAIModule.request

Evidence: `dist/src/media/ai.d.ts:23`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
request(sessionId: string, body: RequestAIJobBody): Promise<AIJobResponse>;
```

Inputs: sessionId: string; body: RequestAIJobBody.

```ts
const result = instance.request(sessionId, body);
```

## MediaAIModule.list

Evidence: `dist/src/media/ai.d.ts:29`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
list(sessionId: string, state?: AIJobState): Promise<AIJobResponse[]>;
```

Inputs: sessionId: string; state: AIJobState.

```ts
const result = instance.list(sessionId, state);
```

## MediaAIModule.get

Evidence: `dist/src/media/ai.d.ts:35`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
get(sessionId: string, jobId: string): Promise<AIJobResponse>;
```

Inputs: sessionId: string; jobId: string.

```ts
const result = instance.get(sessionId, jobId);
```

## MediaAIModule.process

Evidence: `dist/src/media/ai.d.ts:42`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
process(sessionId: string, jobId: string, transcript: string): Promise<AIJobResponse>;
```

Inputs: sessionId: string; jobId: string; transcript: string.

```ts
const result = instance.process(sessionId, jobId, transcript);
```

## MediaAIModule.cancel

Evidence: `dist/src/media/ai.d.ts:48`; [exact signature](api/media/ai.md), [domain guide](media.md).

```ts
cancel(sessionId: string, jobId: string): Promise<void>;
```

Inputs: sessionId: string; jobId: string.

```ts
const result = instance.cancel(sessionId, jobId);
```

## MediaAnalyticsModule.constructor

Evidence: `dist/src/media/analytics.d.ts:7`; [exact signature](api/media/analytics.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new MediaAnalyticsModule(client);
```

## MediaAnalyticsModule.overview

Evidence: `dist/src/media/analytics.d.ts:9`; [exact signature](api/media/analytics.md), [domain guide](media.md).

```ts
overview(): Promise<MediaOverview>;
```

Inputs: none.

```ts
const result = instance.overview();
```

## MediaConnection.constructor

Evidence: `dist/src/media/connection.d.ts:174`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens?: ParticipantTokenStore, tuning?: MediaConnectionTuning);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore; tuning: MediaConnectionTuning.

```ts
const instance = new MediaConnection(client, tokens, tuning);
```

## MediaConnection.connectionState

Evidence: `dist/src/media/connection.d.ts:175`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
connectionState(): MediaConnectionState;
```

Inputs: none.

```ts
const result = instance.connectionState();
```

## MediaConnection.info

Evidence: `dist/src/media/connection.d.ts:176`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
info(): MediaConnectionInfo;
```

Inputs: none.

```ts
const result = instance.info();
```

## MediaConnection.isConnected

Evidence: `dist/src/media/connection.d.ts:177`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
isConnected(): boolean;
```

Inputs: none.

```ts
const result = instance.isConnected();
```

## MediaConnection.mediaConstraints

Evidence: `dist/src/media/connection.d.ts:179`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
mediaConstraints(): MediaConstraints | undefined;
```

Inputs: none.

```ts
const result = instance.mediaConstraints();
```

## MediaConnection.connect

Evidence: `dist/src/media/connection.d.ts:181`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
connect(sessionId: string, roleOrOptions: SignalingRole | MediaConnectOptions): Promise<void>;
```

Inputs: sessionId: string; roleOrOptions: SignalingRole | MediaConnectOptions.

```ts
const result = instance.connect(sessionId, roleOrOptions);
```

## MediaConnection.disconnect

Evidence: `dist/src/media/connection.d.ts:183`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## MediaConnection.sendOffer

Evidence: `dist/src/media/connection.d.ts:184`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
sendOffer(sdp: string): void;
```

Inputs: sdp: string.

```ts
const result = instance.sendOffer(sdp);
```

## MediaConnection.sendAnswer

Evidence: `dist/src/media/connection.d.ts:185`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
sendAnswer(sdp: string): void;
```

Inputs: sdp: string.

```ts
const result = instance.sendAnswer(sdp);
```

## MediaConnection.sendIceCandidate

Evidence: `dist/src/media/connection.d.ts:186`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
sendIceCandidate(candidate: IceCandidatePayload): void;
```

Inputs: candidate: IceCandidatePayload.

```ts
const result = instance.sendIceCandidate(candidate);
```

## MediaConnection.sendTrackInfo

Evidence: `dist/src/media/connection.d.ts:201`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
sendTrackInfo(trackId: string, source: TrackLabelSource): void;
```

Inputs: trackId: string; source: TrackLabelSource.

```ts
const result = instance.sendTrackInfo(trackId, source);
```

## MediaConnection.restartIce

Evidence: `dist/src/media/connection.d.ts:203`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
restartIce(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.restartIce();
```

## MediaConnection.on

Evidence: `dist/src/media/connection.d.ts:204`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
on<K extends keyof MediaConnectionEventMap>(event: K, handler: (payload: MediaConnectionEventMap[K]) => void): MediaUnsubscribe;
```

Inputs: event: K; handler: (payload: MediaConnectionEventMap[K]) => void.

```ts
const result = instance.on(event, handler);
```

## MediaConnection.buildUrl

Evidence: `dist/src/media/connection.d.ts:218`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
buildUrl(): string;
```

Inputs: none.

```ts
const result = instance.buildUrl();
```

## MediaError.constructor

Evidence: `dist/src/media/errors.d.ts:31`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(options: SupersoErrorOptions & {
        original?: SupersoError;
    });
```

Inputs: options: SupersoErrorOptions & {
        original?: SupersoError;
    }.

```ts
const instance = new MediaError(options);
```

## MediaFrameCipher.constructor

Evidence: `dist/src/media/e2ee-crypto.d.ts:66`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
constructor(key: CryptoKey, epoch: number);
```

Inputs: key: CryptoKey; epoch: number.

```ts
const instance = new MediaFrameCipher(key, epoch);
```

## MediaFrameCipher.rotate

Evidence: `dist/src/media/e2ee-crypto.d.ts:68`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
rotate(key: CryptoKey, epoch: number): void;
```

Inputs: key: CryptoKey; epoch: number.

```ts
const result = instance.rotate(key, epoch);
```

## MediaFrameCipher.seal

Evidence: `dist/src/media/e2ee-crypto.d.ts:69`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
seal(frame: Uint8Array): Promise<Uint8Array>;
```

Inputs: frame: Uint8Array.

```ts
const result = instance.seal(frame);
```

## MediaFrameCipher.open

Evidence: `dist/src/media/e2ee-crypto.d.ts:70`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
open(packet: Uint8Array): Promise<Uint8Array>;
```

Inputs: packet: Uint8Array.

```ts
const result = instance.open(packet);
```

## MediaFrameCipher.attach

Evidence: `dist/src/media/e2ee-crypto.d.ts:72`; [exact signature](api/media/e2ee-crypto.md), [domain guide](media.md).

```ts
attach(endpoint: RTCRtpSender | RTCRtpReceiver, direction: 'send' | 'receive', signal?: AbortSignal): Promise<void>;
```

Inputs: endpoint: RTCRtpSender | RTCRtpReceiver; direction: 'send' | 'receive'; signal: AbortSignal.

```ts
const result = instance.attach(endpoint, direction, signal);
```

## MediaModule.constructor

Evidence: `dist/src/media/media.d.ts:76`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new MediaModule(client);
```

## MediaModule.onParticipantJoined

Evidence: `dist/src/media/media.d.ts:77`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onParticipantJoined(sessionId: string, handler: MediaEventHandler<'participant_joined'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_joined'>.

```ts
const result = instance.onParticipantJoined(sessionId, handler);
```

## MediaModule.onParticipantLeft

Evidence: `dist/src/media/media.d.ts:78`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onParticipantLeft(sessionId: string, handler: MediaEventHandler<'participant_left'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'participant_left'>.

```ts
const result = instance.onParticipantLeft(sessionId, handler);
```

## MediaModule.onSessionStarted

Evidence: `dist/src/media/media.d.ts:79`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onSessionStarted(sessionId: string, handler: MediaEventHandler<'session_started'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_started'>.

```ts
const result = instance.onSessionStarted(sessionId, handler);
```

## MediaModule.onSessionEnded

Evidence: `dist/src/media/media.d.ts:80`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onSessionEnded(sessionId: string, handler: MediaEventHandler<'session_ended'>): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaEventHandler<'session_ended'>.

```ts
const result = instance.onSessionEnded(sessionId, handler);
```

## MediaModule.onMuted

Evidence: `dist/src/media/media.d.ts:81`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onMuted(sessionId: string, handler: Parameters<EventsModule['onMuted']>[1]): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: Parameters<EventsModule['onMuted']>[1].

```ts
const result = instance.onMuted(sessionId, handler);
```

## MediaModule.onWebSocketClosed

Evidence: `dist/src/media/media.d.ts:83`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
onWebSocketClosed(handler: Parameters<WebSocketModule['onClose']>[0]): MediaUnsubscribe;
```

Inputs: handler: Parameters<WebSocketModule['onClose']>[0].

```ts
const result = instance.onWebSocketClosed(handler);
```

## MediaModule.subscribe

Evidence: `dist/src/media/media.d.ts:85`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaRawEventHandler.

```ts
const result = instance.subscribe(sessionId, handler);
```

## MediaModule.disconnectRealtime

Evidence: `dist/src/media/media.d.ts:87`; [exact signature](api/media/media.md), [domain guide](media.md).

```ts
disconnectRealtime(): void;
```

Inputs: none.

```ts
const result = instance.disconnectRealtime();
```

## MediaRealtimeClient.constructor

Evidence: `dist/src/media/events.d.ts:375`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new MediaRealtimeClient(client);
```

## MediaRealtimeClient.subscribe

Evidence: `dist/src/media/events.d.ts:377`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
subscribe(sessionId: string, handler: MediaRawEventHandler): MediaUnsubscribe;
```

Inputs: sessionId: string; handler: MediaRawEventHandler.

```ts
const result = instance.subscribe(sessionId, handler);
```

## MediaRealtimeClient.on

Evidence: `dist/src/media/events.d.ts:379`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
on<K extends MediaEventName>(sessionId: string, event: K, handler: MediaEventHandler<K>): MediaUnsubscribe;
```

Inputs: sessionId: string; event: K; handler: MediaEventHandler<K>.

```ts
const result = instance.on(sessionId, event, handler);
```

## MediaRealtimeClient.dispatch

Evidence: `dist/src/media/events.d.ts:381`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
dispatch(channel: string, message: MediaRealtimeMessage): void;
```

Inputs: channel: string; message: MediaRealtimeMessage.

```ts
const result = instance.dispatch(channel, message);
```

## MediaRealtimeClient.disconnect

Evidence: `dist/src/media/events.d.ts:383`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## MediaResourceNotFoundError.constructor

Evidence: `dist/src/media/errors.d.ts:79`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new MediaResourceNotFoundError(message, status, code, details, original);
```

## MediaStateControl.constructor

Evidence: `dist/src/media/controls.d.ts:46`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
constructor(opts: MediaStateControlOptions);
```

Inputs: opts: MediaStateControlOptions.

```ts
const instance = new MediaStateControl(opts);
```

## MediaStateControl.snapshot

Evidence: `dist/src/media/controls.d.ts:47`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
snapshot(): MediaControlSnapshot;
```

Inputs: none.

```ts
const result = instance.snapshot();
```

## MediaStateControl.isDisposed#get

Evidence: `dist/src/media/controls.d.ts:48`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
get isDisposed(): boolean;
```

Inputs: none.

```ts
const value = instance.isDisposed;
```

## MediaStateControl.toggle

Evidence: `dist/src/media/controls.d.ts:50`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
toggle(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.toggle();
```

## MediaStateControl.set

Evidence: `dist/src/media/controls.d.ts:52`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
set(value: boolean): Promise<void>;
```

Inputs: value: boolean.

```ts
const result = instance.set(value);
```

## MediaStateControl.currentGeneration#get

Evidence: `dist/src/media/controls.d.ts:54`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
get currentGeneration(): number;
```

Inputs: none.

```ts
const value = instance.currentGeneration;
```

## MediaStateControl.adopt

Evidence: `dist/src/media/controls.d.ts:61`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
adopt(server: MediaServerState, readGeneration?: number): void;
```

Inputs: server: MediaServerState; readGeneration: number.

```ts
const result = instance.adopt(server, readGeneration);
```

## MediaStateControl.dispose

Evidence: `dist/src/media/controls.d.ts:63`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
dispose(): void;
```

Inputs: none.

```ts
const result = instance.dispose();
```

## MessageCorrelator.constructor

Evidence: `dist/src/realtime/messages.d.ts:10`; [exact signature](api/realtime/messages.md), [domain guide](realtime.md).

```ts
constructor(emitter: IRealtimeEventEmitter);
```

Inputs: emitter: IRealtimeEventEmitter.

```ts
const instance = new MessageCorrelator(emitter);
```

## MessageCorrelator.register

Evidence: `dist/src/realtime/messages.d.ts:17`; [exact signature](api/realtime/messages.md), [domain guide](realtime.md).

```ts
register<T extends OutboundMessage>(id: string, timeoutMs: number): Promise<T>;
```

Inputs: id: string; timeoutMs: number.

```ts
const result = instance.register(id, timeoutMs);
```

## MessageCorrelator.rejectAll

Evidence: `dist/src/realtime/messages.d.ts:20`; [exact signature](api/realtime/messages.md), [domain guide](realtime.md).

```ts
rejectAll(reason: Error): void;
```

Inputs: reason: Error.

```ts
const result = instance.rejectAll(reason);
```

## ModelError.constructor

Evidence: `dist/src/ai/errors.d.ts:30`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
constructor(message: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new ModelError(message, details);
```

## ModelsModule.constructor

Evidence: `dist/src/ai/models.d.ts:26`; [exact signature](api/ai/models.md), [domain guide](ai-gateways.md).

```ts
constructor(providers: AIProvidersModule);
```

Inputs: providers: AIProvidersModule.

```ts
const instance = new ModelsModule(providers);
```

## ModelsModule.list

Evidence: `dist/src/ai/models.d.ts:28`; [exact signature](api/ai/models.md), [domain guide](ai-gateways.md).

```ts
list(): AIModelNotes[];
```

Inputs: none.

```ts
const result = instance.list();
```

## ModelsModule.byProvider

Evidence: `dist/src/ai/models.d.ts:30`; [exact signature](api/ai/models.md), [domain guide](ai-gateways.md).

```ts
byProvider(provider: string): AIModelNotes;
```

Inputs: provider: string.

```ts
const result = instance.byProvider(provider);
```

## ModerationError.constructor

Evidence: `dist/src/media/errors.d.ts:66`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new ModerationError(message, status, code, details, original);
```

## ModerationModule.constructor

Evidence: `dist/src/media/moderation.d.ts:25`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new ModerationModule(client);
```

## ModerationModule.approveCamera

Evidence: `dist/src/media/moderation.d.ts:28`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
approveCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.approveCamera(sessionId, participantId, request);
```

## ModerationModule.rejectCamera

Evidence: `dist/src/media/moderation.d.ts:30`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
rejectCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.rejectCamera(sessionId, participantId, request);
```

## ModerationModule.revokeCamera

Evidence: `dist/src/media/moderation.d.ts:32`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
revokeCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.revokeCamera(sessionId, participantId, request);
```

## ModerationModule.approveMicrophone

Evidence: `dist/src/media/moderation.d.ts:34`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
approveMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.approveMicrophone(sessionId, participantId, request);
```

## ModerationModule.rejectMicrophone

Evidence: `dist/src/media/moderation.d.ts:36`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
rejectMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.rejectMicrophone(sessionId, participantId, request);
```

## ModerationModule.revokeMicrophone

Evidence: `dist/src/media/moderation.d.ts:38`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
revokeMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.revokeMicrophone(sessionId, participantId, request);
```

## ModerationModule.approveScreen

Evidence: `dist/src/media/moderation.d.ts:40`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
approveScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.approveScreen(sessionId, participantId, request);
```

## ModerationModule.rejectScreen

Evidence: `dist/src/media/moderation.d.ts:42`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
rejectScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.rejectScreen(sessionId, participantId, request);
```

## ModerationModule.revokeScreen

Evidence: `dist/src/media/moderation.d.ts:44`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
revokeScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.revokeScreen(sessionId, participantId, request);
```

## ModerationModule.mute

Evidence: `dist/src/media/moderation.d.ts:46`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
mute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.mute(sessionId, participantId, request);
```

## ModerationModule.unmute

Evidence: `dist/src/media/moderation.d.ts:48`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
unmute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.unmute(sessionId, participantId, request);
```

## ModerationModule.forceMute

Evidence: `dist/src/media/moderation.d.ts:50`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
forceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.forceMute(sessionId, participantId, request);
```

## ModerationModule.clearForceMute

Evidence: `dist/src/media/moderation.d.ts:52`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
clearForceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.clearForceMute(sessionId, participantId, request);
```

## ModerationModule.hideVideo

Evidence: `dist/src/media/moderation.d.ts:54`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
hideVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.hideVideo(sessionId, participantId, request);
```

## ModerationModule.showVideo

Evidence: `dist/src/media/moderation.d.ts:56`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
showVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.showVideo(sessionId, participantId, request);
```

## ModerationModule.pin

Evidence: `dist/src/media/moderation.d.ts:58`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
pin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.pin(sessionId, participantId, request);
```

## ModerationModule.unpin

Evidence: `dist/src/media/moderation.d.ts:60`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
unpin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.unpin(sessionId, participantId, request);
```

## ModerationModule.spotlight

Evidence: `dist/src/media/moderation.d.ts:62`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
spotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.spotlight(sessionId, participantId, request);
```

## ModerationModule.unspotlight

Evidence: `dist/src/media/moderation.d.ts:64`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
unspotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.unspotlight(sessionId, participantId, request);
```

## ModerationModule.approveStageRequest

Evidence: `dist/src/media/moderation.d.ts:66`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
approveStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.approveStageRequest(sessionId, participantId, request);
```

## ModerationModule.rejectStageRequest

Evidence: `dist/src/media/moderation.d.ts:68`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
rejectStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.rejectStageRequest(sessionId, participantId, request);
```

## ModerationModule.inviteToStage

Evidence: `dist/src/media/moderation.d.ts:70`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
inviteToStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.inviteToStage(sessionId, participantId, request);
```

## ModerationModule.removeFromStage

Evidence: `dist/src/media/moderation.d.ts:72`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
removeFromStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.removeFromStage(sessionId, participantId, request);
```

## ModerationModule.promote

Evidence: `dist/src/media/moderation.d.ts:74`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
promote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.promote(sessionId, participantId, request);
```

## ModerationModule.demote

Evidence: `dist/src/media/moderation.d.ts:76`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
demote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.demote(sessionId, participantId, request);
```

## ModerationModule.assignRole

Evidence: `dist/src/media/moderation.d.ts:78`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
assignRole(sessionId: string, participantId: string, request: AssignRoleRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: AssignRoleRequest.

```ts
const result = instance.assignRole(sessionId, participantId, request);
```

## ModerationModule.kick

Evidence: `dist/src/media/moderation.d.ts:80`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
kick(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.kick(sessionId, participantId, request);
```

## ModerationModule.ban

Evidence: `dist/src/media/moderation.d.ts:82`; [exact signature](api/media/moderation.md), [domain guide](media.md).

```ts
ban(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: ModerationReasonRequest.

```ts
const result = instance.ban(sessionId, participantId, request);
```

## MultipartError.constructor

Evidence: `dist/src/storage/errors.d.ts:49`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new MultipartError(message, status, details);
```

## NetworkError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:73`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new NetworkError(message, details);
```

## NotFoundError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:61`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new NotFoundError(message, details);
```

## NotificationBroadcastModule.constructor

Evidence: `dist/src/notification/broadcast.d.ts:21`; [exact signature](api/notification/broadcast.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new NotificationBroadcastModule(client);
```

## NotificationBroadcastModule.broadcast

Evidence: `dist/src/notification/broadcast.d.ts:22`; [exact signature](api/notification/broadcast.md), [domain guide](notifications.md).

```ts
broadcast(request: BroadcastRequest): Promise<ApiResponse<BroadcastResult>>;
```

Inputs: request: BroadcastRequest.

```ts
const result = instance.broadcast(request);
```

## NotificationChannelsModule.constructor

Evidence: `dist/src/notification/channels.d.ts:14`; [exact signature](api/notification/channels.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new NotificationChannelsModule(client);
```

## NotificationChannelsModule.list

Evidence: `dist/src/notification/channels.d.ts:16`; [exact signature](api/notification/channels.md), [domain guide](notifications.md).

```ts
list(): Promise<ApiResponse<ChannelDetail[]>>;
```

Inputs: none.

```ts
const result = instance.list();
```

## NotificationChannelsModule.get

Evidence: `dist/src/notification/channels.d.ts:18`; [exact signature](api/notification/channels.md), [domain guide](notifications.md).

```ts
get(channel: NotificationChannel): Promise<ApiResponse<ChannelDetail>>;
```

Inputs: channel: NotificationChannel.

```ts
const result = instance.get(channel);
```

## NotificationError.constructor

Evidence: `dist/src/notification/errors.d.ts:18`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown);
```

Inputs: message: string; status: number; code: string; details: unknown.

```ts
const instance = new NotificationError(message, status, code, details);
```

## NotificationEventsModule.constructor

Evidence: `dist/src/notification/events.d.ts:31`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new NotificationEventsModule(client);
```

## NotificationEventsModule.list

Evidence: `dist/src/notification/events.d.ts:33`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
list(params?: EventListParams): Promise<ApiResponse<NotificationPage<NotificationEvent>>>;
```

Inputs: params: EventListParams.

```ts
const result = instance.list(params);
```

## NotificationEventsModule.get

Evidence: `dist/src/notification/events.d.ts:35`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
get(id: string): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string.

```ts
const result = instance.get(id);
```

## NotificationEventsModule.create

Evidence: `dist/src/notification/events.d.ts:41`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
create(request: EventCreateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: request: EventCreateRequest.

```ts
const result = instance.create(request);
```

## NotificationEventsModule.update

Evidence: `dist/src/notification/events.d.ts:49`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
update(id: string, request: EventUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string; request: EventUpdateRequest.

```ts
const result = instance.update(id, request);
```

## NotificationEventsModule.delete

Evidence: `dist/src/notification/events.d.ts:51`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.delete(id);
```

## NotificationEventsModule.mapTemplates

Evidence: `dist/src/notification/events.d.ts:58`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
mapTemplates(id: string, templates: EventTemplateMappingInput[]): Promise<ApiResponse<EventTemplateMapping[]>>;
```

Inputs: id: string; templates: EventTemplateMappingInput[].

```ts
const result = instance.mapTemplates(id, templates);
```

## NotificationEventsModule.updateStatus

Evidence: `dist/src/notification/events.d.ts:65`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
updateStatus(id: string, request: EventStatusUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string; request: EventStatusUpdateRequest.

```ts
const result = instance.updateStatus(id, request);
```

## NotificationEventsModule.getHistory

Evidence: `dist/src/notification/events.d.ts:73`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
getHistory(id: string, params?: EventHistoryParams): Promise<ApiResponse<EventHistoryResult>>;
```

Inputs: id: string; params: EventHistoryParams.

```ts
const result = instance.getHistory(id, params);
```

## NotificationEventsModule.templates

Evidence: `dist/src/notification/events.d.ts:78`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
templates(id: string): Promise<ApiResponse<EventTemplatesResult>>;
```

Inputs: id: string.

```ts
const result = instance.templates(id);
```

## NotificationEventsModule.test

Evidence: `dist/src/notification/events.d.ts:86`; [exact signature](api/notification/events.md), [domain guide](notifications.md).

```ts
test(id: string, request: EventTestRequest): Promise<ApiResponse<TriggerResult>>;
```

Inputs: id: string; request: EventTestRequest.

```ts
const result = instance.test(id, request);
```

## NotificationModule.constructor

Evidence: `dist/src/notification/notification.d.ts:60`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new NotificationModule(client);
```

## NotificationModule.send

Evidence: `dist/src/notification/notification.d.ts:62`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
send(request: NotificationSendRequest): Promise<ApiResponse<NotificationSendResult>>;
```

Inputs: request: NotificationSendRequest.

```ts
const result = instance.send(request);
```

## NotificationModule.broadcast

Evidence: `dist/src/notification/notification.d.ts:64`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
broadcast(request: BroadcastRequest): Promise<ApiResponse<BroadcastResult>>;
```

Inputs: request: BroadcastRequest.

```ts
const result = instance.broadcast(request);
```

## NotificationModule.trigger

Evidence: `dist/src/notification/notification.d.ts:66`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
trigger(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
```

Inputs: request: TriggerRequest.

```ts
const result = instance.trigger(request);
```

## NotificationModule.triggerEvent

Evidence: `dist/src/notification/notification.d.ts:68`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
triggerEvent(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
```

Inputs: request: TriggerRequest.

```ts
const result = instance.triggerEvent(request);
```

## NotificationModule.listEvents

Evidence: `dist/src/notification/notification.d.ts:70`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
listEvents(params?: EventListParams): Promise<ApiResponse<NotificationPage<NotificationEvent>>>;
```

Inputs: params: EventListParams.

```ts
const result = instance.listEvents(params);
```

## NotificationModule.getEvent

Evidence: `dist/src/notification/notification.d.ts:72`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
getEvent(id: string): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string.

```ts
const result = instance.getEvent(id);
```

## NotificationModule.createEvent

Evidence: `dist/src/notification/notification.d.ts:80`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
createEvent(request: EventCreateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: request: EventCreateRequest.

```ts
const result = instance.createEvent(request);
```

## NotificationModule.updateEvent

Evidence: `dist/src/notification/notification.d.ts:82`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
updateEvent(id: string, request: EventUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string; request: EventUpdateRequest.

```ts
const result = instance.updateEvent(id, request);
```

## NotificationModule.deleteEvent

Evidence: `dist/src/notification/notification.d.ts:84`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
deleteEvent(id: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.deleteEvent(id);
```

## NotificationModule.mapTemplates

Evidence: `dist/src/notification/notification.d.ts:90`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
mapTemplates(id: string, templates: EventTemplateMappingInput[]): Promise<ApiResponse<EventTemplateMapping[]>>;
```

Inputs: id: string; templates: EventTemplateMappingInput[].

```ts
const result = instance.mapTemplates(id, templates);
```

## NotificationModule.updateStatus

Evidence: `dist/src/notification/notification.d.ts:96`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
updateStatus(id: string, request: EventStatusUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
```

Inputs: id: string; request: EventStatusUpdateRequest.

```ts
const result = instance.updateStatus(id, request);
```

## NotificationModule.getEventHistory

Evidence: `dist/src/notification/notification.d.ts:101`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
getEventHistory(id: string, params?: EventHistoryParams): Promise<ApiResponse<EventHistoryResult>>;
```

Inputs: id: string; params: EventHistoryParams.

```ts
const result = instance.getEventHistory(id, params);
```

## NotificationModule.getEventTemplates

Evidence: `dist/src/notification/notification.d.ts:106`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
getEventTemplates(id: string): Promise<ApiResponse<EventTemplatesResult>>;
```

Inputs: id: string.

```ts
const result = instance.getEventTemplates(id);
```

## NotificationModule.testEvent

Evidence: `dist/src/notification/notification.d.ts:112`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
testEvent(id: string, request: EventTestRequest): Promise<ApiResponse<TriggerResult>>;
```

Inputs: id: string; request: EventTestRequest.

```ts
const result = instance.testEvent(id, request);
```

## NotificationModule.analytics

Evidence: `dist/src/notification/notification.d.ts:114`; [exact signature](api/notification/notification.md), [domain guide](notifications.md).

```ts
analytics(params?: AnalyticsParams): Promise<ApiResponse<Analytics>>;
```

Inputs: params: AnalyticsParams.

```ts
const result = instance.analytics(params);
```

## ParticipantError.constructor

Evidence: `dist/src/media/errors.d.ts:50`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new ParticipantError(message, status, code, details, original);
```

## ParticipantsModule.constructor

Evidence: `dist/src/media/participants.d.ts:21`; [exact signature](api/media/participants.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new ParticipantsModule(client, tokens);
```

## ParticipantsModule.list

Evidence: `dist/src/media/participants.d.ts:23`; [exact signature](api/media/participants.md), [domain guide](media.md).

```ts
list(params?: ListParticipantsParams): Promise<ListParticipantsResult>;
```

Inputs: params: ListParticipantsParams.

```ts
const result = instance.list(params);
```

## ParticipantsModule.get

Evidence: `dist/src/media/participants.d.ts:25`; [exact signature](api/media/participants.md), [domain guide](media.md).

```ts
get(participantId: string): Promise<MediaParticipantDetail>;
```

Inputs: participantId: string.

```ts
const result = instance.get(participantId);
```

## ParticipantsModule.leave

Evidence: `dist/src/media/participants.d.ts:31`; [exact signature](api/media/participants.md), [domain guide](media.md).

```ts
leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.leave(sessionId, participantId, options);
```

## ParticipantsModule.updateMediaState

Evidence: `dist/src/media/participants.d.ts:38`; [exact signature](api/media/participants.md), [domain guide](media.md).

```ts
updateMediaState(sessionId: string, participantId: string, request: MediaStateRequest, options?: ParticipantCallOptions): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string; request: MediaStateRequest; options: ParticipantCallOptions.

```ts
const result = instance.updateMediaState(sessionId, participantId, request, options);
```

## ParticipantTokenStore.constructor

Evidence: `dist/src/media/participant-tokens.d.ts:28`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
constructor(now?: () => number);
```

Inputs: now: () => number.

```ts
const instance = new ParticipantTokenStore(now);
```

## ParticipantTokenStore.set

Evidence: `dist/src/media/participant-tokens.d.ts:30`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
set(entry: StoredParticipantToken): void;
```

Inputs: entry: StoredParticipantToken.

```ts
const result = instance.set(entry);
```

## ParticipantTokenStore.get

Evidence: `dist/src/media/participant-tokens.d.ts:32`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
get(sessionId: string): StoredParticipantToken | undefined;
```

Inputs: sessionId: string.

```ts
const result = instance.get(sessionId);
```

## ParticipantTokenStore.validToken

Evidence: `dist/src/media/participant-tokens.d.ts:34`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
validToken(sessionId: string): string | undefined;
```

Inputs: sessionId: string.

```ts
const result = instance.validToken(sessionId);
```

## ParticipantTokenStore.tokenFor

Evidence: `dist/src/media/participant-tokens.d.ts:36`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
tokenFor(sessionId: string, participantId: string): string | undefined;
```

Inputs: sessionId: string; participantId: string.

```ts
const result = instance.tokenFor(sessionId, participantId);
```

## ParticipantTokenStore.tokenForParticipant

Evidence: `dist/src/media/participant-tokens.d.ts:38`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
tokenForParticipant(participantId: string): string | undefined;
```

Inputs: participantId: string.

```ts
const result = instance.tokenForParticipant(participantId);
```

## ParticipantTokenStore.setBreakoutRoom

Evidence: `dist/src/media/participant-tokens.d.ts:40`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
setBreakoutRoom(sessionId: string, breakoutRoomId: string | undefined): void;
```

Inputs: sessionId: string; breakoutRoomId: string | undefined.

```ts
const result = instance.setBreakoutRoom(sessionId, breakoutRoomId);
```

## ParticipantTokenStore.clear

Evidence: `dist/src/media/participant-tokens.d.ts:42`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
clear(sessionId: string): void;
```

Inputs: sessionId: string.

```ts
const result = instance.clear(sessionId);
```

## ParticipantTokenStore.clearAll

Evidence: `dist/src/media/participant-tokens.d.ts:44`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
clearAll(): void;
```

Inputs: none.

```ts
const result = instance.clearAll();
```

## ParticipantTokenStore.headers

Evidence: `dist/src/media/participant-tokens.d.ts:46`; [exact signature](api/media/participant-tokens.md), [domain guide](media.md).

```ts
headers(token: string | undefined): Record<string, string> | undefined;
```

Inputs: token: string | undefined.

```ts
const result = instance.headers(token);
```

## PasswordModule.constructor

Evidence: `dist/src/auth/password.d.ts:12`; [exact signature](api/auth/password.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PasswordModule(client);
```

## PasswordModule.forgot

Evidence: `dist/src/auth/password.d.ts:20`; [exact signature](api/auth/password.md), [domain guide](authentication.md).

```ts
forgot(email: string, options?: ForgotPasswordOptions): Promise<ApiResponse<null>>;
```

Inputs: email: string; options: ForgotPasswordOptions.

```ts
const result = instance.forgot(email, options);
```

## PasswordModule.reset

Evidence: `dist/src/auth/password.d.ts:25`; [exact signature](api/auth/password.md), [domain guide](authentication.md).

```ts
reset(body: ResetPasswordRequest): Promise<ApiResponse<null>>;
```

Inputs: body: ResetPasswordRequest.

```ts
const result = instance.reset(body);
```

## PaymentError.constructor

Evidence: `dist/src/payment/errors.d.ts:51`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(options: SupersoErrorOptions);
```

Inputs: options: SupersoErrorOptions.

```ts
const instance = new PaymentError(options);
```

## PaymentGatewayError.constructor

Evidence: `dist/src/payment/errors.d.ts:55`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new PaymentGatewayError(message, status, details);
```

## PaymentIntentError.constructor

Evidence: `dist/src/payment/errors.d.ts:112`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new PaymentIntentError(message, status, details);
```

## PaymentIntentsModule.constructor

Evidence: `dist/src/payment/payment-intents.d.ts:19`; [exact signature](api/payment/payment-intents.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PaymentIntentsModule(client);
```

## PaymentIntentsModule.create

Evidence: `dist/src/payment/payment-intents.d.ts:21`; [exact signature](api/payment/payment-intents.md), [domain guide](payment-gateways.md).

```ts
create(request: PaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
```

Inputs: request: PaymentIntentRequest; options: CallOptions.

```ts
const result = instance.create(request, options);
```

## PaymentIntentsModule.get

Evidence: `dist/src/payment/payment-intents.d.ts:23`; [exact signature](api/payment/payment-intents.md), [domain guide](payment-gateways.md).

```ts
get(piId: string, options?: CallOptions): Promise<PaymentIntent>;
```

Inputs: piId: string; options: CallOptions.

```ts
const result = instance.get(piId, options);
```

## PaymentIntentsModule.capture

Evidence: `dist/src/payment/payment-intents.d.ts:25`; [exact signature](api/payment/payment-intents.md), [domain guide](payment-gateways.md).

```ts
capture(piId: string, request?: CapturePaymentIntentRequest, options?: CallOptions): Promise<PaymentIntent>;
```

Inputs: piId: string; request: CapturePaymentIntentRequest; options: CallOptions.

```ts
const result = instance.capture(piId, request, options);
```

## PaymentIntentsModule.cancel

Evidence: `dist/src/payment/payment-intents.d.ts:27`; [exact signature](api/payment/payment-intents.md), [domain guide](payment-gateways.md).

```ts
cancel(piId: string, options?: CallOptions): Promise<PaymentIntent>;
```

Inputs: piId: string; options: CallOptions.

```ts
const result = instance.cancel(piId, options);
```

## PaymentModule.constructor

Evidence: `dist/src/payment/payment.d.ts:74`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PaymentModule(client);
```

## PaymentModule.purchase

Evidence: `dist/src/payment/payment.d.ts:75`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
purchase(request: PurchaseRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: request: PurchaseRequest; options: CallOptions.

```ts
const result = instance.purchase(request, options);
```

## PaymentModule.reversal

Evidence: `dist/src/payment/payment.d.ts:76`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
reversal(request: ReversalRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: request: ReversalRequest; options: CallOptions.

```ts
const result = instance.reversal(request, options);
```

## PaymentModule.preauthorize

Evidence: `dist/src/payment/payment.d.ts:77`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
preauthorize(request: PreauthorizeRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: request: PreauthorizeRequest; options: CallOptions.

```ts
const result = instance.preauthorize(request, options);
```

## PaymentModule.commit

Evidence: `dist/src/payment/payment.d.ts:78`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
commit(request: CommitRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: request: CommitRequest; options: CallOptions.

```ts
const result = instance.commit(request, options);
```

## PaymentModule.cancel

Evidence: `dist/src/payment/payment.d.ts:79`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
cancel(request: CancelRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: request: CancelRequest; options: CallOptions.

```ts
const result = instance.cancel(request, options);
```

## PaymentModule.status

Evidence: `dist/src/payment/payment.d.ts:80`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
status(params: StatusLookupParams, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: params: StatusLookupParams; options: CallOptions.

```ts
const result = instance.status(params, options);
```

## PaymentModule.transaction

Evidence: `dist/src/payment/payment.d.ts:82`; [exact signature](api/payment/payment.md), [domain guide](payment-gateways.md).

```ts
transaction(transactionId: string, options?: CallOptions): Promise<Transaction>;
```

Inputs: transactionId: string; options: CallOptions.

```ts
const result = instance.transaction(transactionId, options);
```

## PaymentTimeoutError.constructor

Evidence: `dist/src/payment/errors.d.ts:89`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new PaymentTimeoutError(message, details);
```

## PaymentTransactionsModule.constructor

Evidence: `dist/src/payment/transactions.d.ts:25`; [exact signature](api/payment/transactions.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PaymentTransactionsModule(client);
```

## PaymentTransactionsModule.get

Evidence: `dist/src/payment/transactions.d.ts:26`; [exact signature](api/payment/transactions.md), [domain guide](payment-gateways.md).

```ts
get(transactionId: string, options?: CallOptions): Promise<Transaction>;
```

Inputs: transactionId: string; options: CallOptions.

```ts
const result = instance.get(transactionId, options);
```

## PermissionDeniedError.constructor

Evidence: `dist/src/database/errors.d.ts:28`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new PermissionDeniedError(message, details);
```

## PermissionError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:57`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new PermissionError(message, details);
```

## PermissionsModule.constructor

Evidence: `dist/src/media/permissions.d.ts:25`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new PermissionsModule(client, tokens);
```

## PermissionsModule.requestStage

Evidence: `dist/src/media/permissions.d.ts:28`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
requestStage(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestStage(sessionId, participantId, request, options);
```

## PermissionsModule.cancelStageRequest

Evidence: `dist/src/media/permissions.d.ts:30`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
cancelStageRequest(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.cancelStageRequest(sessionId, participantId, options);
```

## PermissionsModule.acceptStageInvite

Evidence: `dist/src/media/permissions.d.ts:32`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
acceptStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.acceptStageInvite(sessionId, participantId, options);
```

## PermissionsModule.declineStageInvite

Evidence: `dist/src/media/permissions.d.ts:34`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
declineStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.declineStageInvite(sessionId, participantId, options);
```

## PermissionsModule.requestCamera

Evidence: `dist/src/media/permissions.d.ts:36`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestCamera(sessionId, participantId, request, options);
```

## PermissionsModule.requestMicrophone

Evidence: `dist/src/media/permissions.d.ts:38`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestMicrophone(sessionId, participantId, request, options);
```

## PermissionsModule.requestScreen

Evidence: `dist/src/media/permissions.d.ts:40`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestScreen(sessionId, participantId, request, options);
```

## PermissionsModule.cancelRequest

Evidence: `dist/src/media/permissions.d.ts:42`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
cancelRequest(sessionId: string, participantId: string, request: CancelPermissionRequestRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: CancelPermissionRequestRequest; options: ParticipantCallOptions.

```ts
const result = instance.cancelRequest(sessionId, participantId, request, options);
```

## PermissionsModule.stopScreenShare

Evidence: `dist/src/media/permissions.d.ts:44`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.stopScreenShare(sessionId, participantId, options);
```

## PermissionsModule.acceptSuccession

Evidence: `dist/src/media/permissions.d.ts:49`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
acceptSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.acceptSuccession(sessionId, participantId, options);
```

## PermissionsModule.declineSuccession

Evidence: `dist/src/media/permissions.d.ts:54`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
declineSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.declineSuccession(sessionId, participantId, options);
```

## PermissionsModule.acceptCall

Evidence: `dist/src/media/permissions.d.ts:59`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
acceptCall(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.acceptCall(sessionId, participantId, options);
```

## PermissionsModule.declineCall

Evidence: `dist/src/media/permissions.d.ts:64`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
declineCall(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.declineCall(sessionId, participantId, options);
```

## PermissionsModule.listRequests

Evidence: `dist/src/media/permissions.d.ts:66`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
listRequests(sessionId: string): Promise<ListPermissionRequestsResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.listRequests(sessionId);
```

## PermissionsModule.audit

Evidence: `dist/src/media/permissions.d.ts:68`; [exact signature](api/media/permissions.md), [domain guide](media.md).

```ts
audit(sessionId: string, params?: MediaPageParams): Promise<PermissionAuditResult>;
```

Inputs: sessionId: string; params: MediaPageParams.

```ts
const result = instance.audit(sessionId, params);
```

## PhoneModule.constructor

Evidence: `dist/src/auth/phone.d.ts:12`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PhoneModule(client);
```

## PhoneModule.sendOTP

Evidence: `dist/src/auth/phone.d.ts:14`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
sendOTP(body: SendPhoneOtpRequest): Promise<ApiResponse<null>>;
```

Inputs: body: SendPhoneOtpRequest.

```ts
const result = instance.sendOTP(body);
```

## PhoneModule.verifyOTP

Evidence: `dist/src/auth/phone.d.ts:19`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
verifyOTP(body: VerifyPhoneOtpRequest): Promise<ApiResponse<null>>;
```

Inputs: body: VerifyPhoneOtpRequest.

```ts
const result = instance.verifyOTP(body);
```

## PhoneModule.login

Evidence: `dist/src/auth/phone.d.ts:25`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
login(body: PhoneLoginRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: PhoneLoginRequest.

```ts
const result = instance.login(body);
```

## PhoneModule.change

Evidence: `dist/src/auth/phone.d.ts:30`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
change(body: ChangePhoneRequest): Promise<ApiResponse<null>>;
```

Inputs: body: ChangePhoneRequest.

```ts
const result = instance.change(body);
```

## PhoneModule.confirmChange

Evidence: `dist/src/auth/phone.d.ts:35`; [exact signature](api/auth/phone.md), [domain guide](authentication.md).

```ts
confirmChange(body: ConfirmPhoneChangeRequest): Promise<ApiResponse<null>>;
```

Inputs: body: ConfirmPhoneChangeRequest.

```ts
const result = instance.confirmChange(body);
```

## PolicyDeniedError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:123`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new PolicyDeniedError(message, details);
```

## PolicyDeniedError.policy#get

Evidence: `dist/src/errors/SupersoError.d.ts:125`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
get policy(): string | undefined;
```

Inputs: none.

```ts
const value = instance.policy;
```

## PollingError.constructor

Evidence: `dist/src/payment/errors.d.ts:136`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new PollingError(message, details);
```

## PollingModule.constructor

Evidence: `dist/src/payment/polling.d.ts:22`; [exact signature](api/payment/polling.md), [domain guide](payment-gateways.md).

```ts
constructor(paymentIntents: IStripePaymentIntentsModule);
```

Inputs: paymentIntents: IStripePaymentIntentsModule.

```ts
const instance = new PollingModule(paymentIntents);
```

## PollingModule.wait

Evidence: `dist/src/payment/polling.d.ts:24`; [exact signature](api/payment/polling.md), [domain guide](payment-gateways.md).

```ts
wait(piId: string, options?: PollingOptions): Promise<PollingResult>;
```

Inputs: piId: string; options: PollingOptions.

```ts
const result = instance.wait(piId, options);
```

## PollingModule.status

Evidence: `dist/src/payment/polling.d.ts:26`; [exact signature](api/payment/polling.md), [domain guide](payment-gateways.md).

```ts
status(piId: string): Promise<PaymentIntent>;
```

Inputs: piId: string.

```ts
const result = instance.status(piId);
```

## PollingModule.watch

Evidence: `dist/src/payment/polling.d.ts:28`; [exact signature](api/payment/polling.md), [domain guide](payment-gateways.md).

```ts
watch(piId: string, onUpdate: (paymentIntent: PaymentIntent) => void, options?: PollingOptions): () => void;
```

Inputs: piId: string; onUpdate: (paymentIntent: PaymentIntent) => void; options: PollingOptions.

```ts
const result = instance.watch(piId, onUpdate, options);
```

## PreferencesModule.constructor

Evidence: `dist/src/notification/preferences.d.ts:22`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new PreferencesModule(client);
```

## PreferencesModule.listAll

Evidence: `dist/src/notification/preferences.d.ts:29`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
listAll(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
```

Inputs: params: PreferenceListParams.

```ts
const result = instance.listAll(params);
```

## PreferencesModule.list

Evidence: `dist/src/notification/preferences.d.ts:36`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
list(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
```

Inputs: params: PreferenceListParams.

```ts
const result = instance.list(params);
```

## PreferencesModule.get

Evidence: `dist/src/notification/preferences.d.ts:42`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
get(params?: PreferenceGetParams): Promise<ApiResponse<NotificationPreference>>;
```

Inputs: params: PreferenceGetParams.

```ts
const result = instance.get(params);
```

## PreferencesModule.update

Evidence: `dist/src/notification/preferences.d.ts:44`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
update(request?: PreferenceUpdateRequest): Promise<ApiResponse<NotificationPreference>>;
```

Inputs: request: PreferenceUpdateRequest.

```ts
const result = instance.update(request);
```

## PreferencesModule.reset

Evidence: `dist/src/notification/preferences.d.ts:46`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
reset(request?: PreferenceResetRequest): Promise<ApiResponse<PreferenceResetResult>>;
```

Inputs: request: PreferenceResetRequest.

```ts
const result = instance.reset(request);
```

## PreferencesModule.defaults

Evidence: `dist/src/notification/preferences.d.ts:48`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
defaults(): Promise<ApiResponse<NotificationPreference>>;
```

Inputs: none.

```ts
const result = instance.defaults();
```

## PreferencesModule.timezones

Evidence: `dist/src/notification/preferences.d.ts:50`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
timezones(): Promise<ApiResponse<TimezoneOption[]>>;
```

Inputs: none.

```ts
const result = instance.timezones();
```

## PreferencesModule.frequencies

Evidence: `dist/src/notification/preferences.d.ts:52`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
frequencies(): Promise<ApiResponse<DeliveryFrequencyOption[]>>;
```

Inputs: none.

```ts
const result = instance.frequencies();
```

## PreferencesModule.categories

Evidence: `dist/src/notification/preferences.d.ts:60`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
categories(userId?: string): Promise<ApiResponse<PreferenceCategory[]>>;
```

Inputs: userId: string.

```ts
const result = instance.categories(userId);
```

## PreferencesModule.languages

Evidence: `dist/src/notification/preferences.d.ts:62`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
languages(): Promise<ApiResponse<LanguageOption[]>>;
```

Inputs: none.

```ts
const result = instance.languages();
```

## PreferencesModule.preview

Evidence: `dist/src/notification/preferences.d.ts:69`; [exact signature](api/notification/preferences.md), [domain guide](notifications.md).

```ts
preview(request?: PreferencePreviewRequest): Promise<ApiResponse<PreferencePreviewResult>>;
```

Inputs: request: PreferencePreviewRequest.

```ts
const result = instance.preview(request);
```

## PresenceModule.constructor

Evidence: `dist/src/realtime/presence.d.ts:17`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
constructor(connection: IRealtimeConnection, restClient: IRealtimeRestClient);
```

Inputs: connection: IRealtimeConnection; restClient: IRealtimeRestClient.

```ts
const instance = new PresenceModule(connection, restClient);
```

## PresenceModule.setPresence

Evidence: `dist/src/realtime/presence.d.ts:19`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
setPresence(channel: string, status: PresenceStatus, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; status: PresenceStatus; metadata: Record<string, unknown>.

```ts
const result = instance.setPresence(channel, status, metadata);
```

## PresenceModule.online

Evidence: `dist/src/realtime/presence.d.ts:20`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
online(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.online(channel, metadata);
```

## PresenceModule.away

Evidence: `dist/src/realtime/presence.d.ts:21`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
away(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.away(channel, metadata);
```

## PresenceModule.busy

Evidence: `dist/src/realtime/presence.d.ts:22`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
busy(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.busy(channel, metadata);
```

## PresenceModule.invisible

Evidence: `dist/src/realtime/presence.d.ts:23`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
invisible(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.invisible(channel, metadata);
```

## PresenceModule.getPresence

Evidence: `dist/src/realtime/presence.d.ts:25`; [exact signature](api/realtime/presence.md), [domain guide](realtime.md).

```ts
getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
```

Inputs: channel: string.

```ts
const result = instance.getPresence(channel);
```

## ProfileModule.constructor

Evidence: `dist/src/auth/profile.d.ts:12`; [exact signature](api/auth/profile.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new ProfileModule(client);
```

## ProfileModule.update

Evidence: `dist/src/auth/profile.d.ts:13`; [exact signature](api/auth/profile.md), [domain guide](authentication.md).

```ts
update(body: UpdateProfileRequest): Promise<ApiResponse<AuthProfile>>;
```

Inputs: body: UpdateProfileRequest.

```ts
const result = instance.update(body);
```

## ProtocolError.constructor

Evidence: `dist/src/realtime/errors.d.ts:35`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
constructor(message?: string, errorCode?: string, details?: unknown);
```

Inputs: message: string; errorCode: string; details: unknown.

```ts
const instance = new ProtocolError(message, errorCode, details);
```

## ProviderError.constructor

Evidence: `dist/src/notification/errors.d.ts:22`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new ProviderError(message, status, details);
```

## ProvidersModule.constructor

Evidence: `dist/src/notification/providers.d.ts:13`; [exact signature](api/notification/providers.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new ProvidersModule(client);
```

## ProvidersModule.list

Evidence: `dist/src/notification/providers.d.ts:15`; [exact signature](api/notification/providers.md), [domain guide](notifications.md).

```ts
list(): Promise<ApiResponse<ProviderConfigMap>>;
```

Inputs: none.

```ts
const result = instance.list();
```

## ProvidersModule.status

Evidence: `dist/src/notification/providers.d.ts:17`; [exact signature](api/notification/providers.md), [domain guide](notifications.md).

```ts
status(): Promise<ApiResponse<ProviderStatusMap>>;
```

Inputs: none.

```ts
const result = instance.status();
```

## PublishersModule.constructor

Evidence: `dist/src/media/publishers.d.ts:23`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore, permissions: PermissionsModule);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore; permissions: PermissionsModule.

```ts
const instance = new PublishersModule(client, tokens, permissions);
```

## PublishersModule.join

Evidence: `dist/src/media/publishers.d.ts:25`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
join(sessionId: string, options?: Omit<MediaConnectOptions, 'role'>): Promise<WebSocketModule>;
```

Inputs: sessionId: string; options: Omit<MediaConnectOptions, 'role'>.

```ts
const result = instance.join(sessionId, options);
```

## PublishersModule.leave

Evidence: `dist/src/media/publishers.d.ts:26`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
leave(): void;
```

Inputs: none.

```ts
const result = instance.leave();
```

## PublishersModule.requestScreen

Evidence: `dist/src/media/publishers.d.ts:28`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestScreen(sessionId, participantId, request, options);
```

## PublishersModule.stopScreenShare

Evidence: `dist/src/media/publishers.d.ts:30`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.stopScreenShare(sessionId, participantId, options);
```

## PublishersModule.requestCamera

Evidence: `dist/src/media/publishers.d.ts:32`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestCamera(sessionId, participantId, request, options);
```

## PublishersModule.requestMicrophone

Evidence: `dist/src/media/publishers.d.ts:34`; [exact signature](api/media/publishers.md), [domain guide](media.md).

```ts
requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
```

Inputs: sessionId: string; participantId: string; request: SelfServiceRequest; options: ParticipantCallOptions.

```ts
const result = instance.requestMicrophone(sessionId, participantId, request, options);
```

## PurchaseError.constructor

Evidence: `dist/src/payment/errors.d.ts:59`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, details?: unknown, status?: number);
```

Inputs: message: string; details: unknown; status: number.

```ts
const instance = new PurchaseError(message, details, status);
```

## QueryBuilder.constructor

Evidence: `dist/src/database/queries.d.ts:58`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
constructor(client: HttpClient, collection: string);
```

Inputs: client: HttpClient; collection: string.

```ts
const instance = new QueryBuilder(client, collection);
```

## QueryBuilder.where

Evidence: `dist/src/database/queries.d.ts:59`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
where(field: string, op: WhereOperator, value?: unknown, value2?: unknown): this;
```

Inputs: field: string; op: WhereOperator; value: unknown; value2: unknown.

```ts
const result = instance.where(field, op, value, value2);
```

## QueryBuilder.orderBy

Evidence: `dist/src/database/queries.d.ts:60`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
orderBy(field: string, direction?: OrderByDirection): this;
```

Inputs: field: string; direction: OrderByDirection.

```ts
const result = instance.orderBy(field, direction);
```

## QueryBuilder.limit

Evidence: `dist/src/database/queries.d.ts:61`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
limit(n: number): this;
```

Inputs: n: number.

```ts
const result = instance.limit(n);
```

## QueryBuilder.offset

Evidence: `dist/src/database/queries.d.ts:62`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
offset(n: number): this;
```

Inputs: n: number.

```ts
const result = instance.offset(n);
```

## QueryBuilder.select

Evidence: `dist/src/database/queries.d.ts:63`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
select(fields: string[]): this;
```

Inputs: fields: string[].

```ts
const result = instance.select(fields);
```

## QueryBuilder.startAfter

Evidence: `dist/src/database/queries.d.ts:64`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
startAfter(docId: string): this;
```

Inputs: docId: string.

```ts
const result = instance.startAfter(docId);
```

## QueryBuilder.startAt

Evidence: `dist/src/database/queries.d.ts:65`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
startAt(docId: string): this;
```

Inputs: docId: string.

```ts
const result = instance.startAt(docId);
```

## QueryBuilder.distinct

Evidence: `dist/src/database/queries.d.ts:66`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
distinct(field: string): this;
```

Inputs: field: string.

```ts
const result = instance.distinct(field);
```

## QueryBuilder.explain

Evidence: `dist/src/database/queries.d.ts:73`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
explain(): this;
```

Inputs: none.

```ts
const result = instance.explain();
```

## QueryBuilder.toQuery

Evidence: `dist/src/database/queries.d.ts:75`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
toQuery(): DatabaseQuery;
```

Inputs: none.

```ts
const result = instance.toQuery();
```

## QueryBuilder.get

Evidence: `dist/src/database/queries.d.ts:76`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
get(): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
```

Inputs: none.

```ts
const result = instance.get();
```

## QueryBuilder.count

Evidence: `dist/src/database/queries.d.ts:77`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
count(): Promise<ApiResponse<DatabaseCountResult>>;
```

Inputs: none.

```ts
const result = instance.count();
```

## QueryBuilder.exists

Evidence: `dist/src/database/queries.d.ts:84`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
exists(): Promise<ApiResponse<DatabaseExistsResult>>;
```

Inputs: none.

```ts
const result = instance.exists();
```

## QueryPatternInvalidError.constructor

Evidence: `dist/src/database/errors.d.ts:36`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new QueryPatternInvalidError(message, details);
```

## QueueModule.constructor

Evidence: `dist/src/notification/queue.d.ts:19`; [exact signature](api/notification/queue.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new QueueModule(client);
```

## QueueModule.list

Evidence: `dist/src/notification/queue.d.ts:21`; [exact signature](api/notification/queue.md), [domain guide](notifications.md).

```ts
list(params?: QueueListParams): Promise<ApiResponse<NotificationPage<QueueItem>>>;
```

Inputs: params: QueueListParams.

```ts
const result = instance.list(params);
```

## QueueModule.retry

Evidence: `dist/src/notification/queue.d.ts:27`; [exact signature](api/notification/queue.md), [domain guide](notifications.md).

```ts
retry(id: string): Promise<ApiResponse<null>>;
```

Inputs: id: string.

```ts
const result = instance.retry(id);
```

## QueueModule.cancel

Evidence: `dist/src/notification/queue.d.ts:29`; [exact signature](api/notification/queue.md), [domain guide](notifications.md).

```ts
cancel(id: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.cancel(id);
```

## QuotaExceededError.constructor

Evidence: `dist/src/storage/errors.d.ts:40`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new QuotaExceededError(message, details);
```

## RateLimitError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:69`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new RateLimitError(message, details);
```

## RealtimeConnection.constructor

Evidence: `dist/src/realtime/connection.d.ts:23`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
constructor(client: HttpClient, emitter: IRealtimeEventEmitter);
```

Inputs: client: HttpClient; emitter: IRealtimeEventEmitter.

```ts
const instance = new RealtimeConnection(client, emitter);
```

## RealtimeConnection.connectionState

Evidence: `dist/src/realtime/connection.d.ts:24`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
connectionState(): RealtimeConnectionState;
```

Inputs: none.

```ts
const result = instance.connectionState();
```

## RealtimeConnection.isConnected

Evidence: `dist/src/realtime/connection.d.ts:25`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
isConnected(): boolean;
```

Inputs: none.

```ts
const result = instance.isConnected();
```

## RealtimeConnection.connect

Evidence: `dist/src/realtime/connection.d.ts:27`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
connect(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.connect();
```

## RealtimeConnection.disconnect

Evidence: `dist/src/realtime/connection.d.ts:29`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## RealtimeConnection.reconnect

Evidence: `dist/src/realtime/connection.d.ts:31`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
reconnect(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.reconnect();
```

## RealtimeConnection.waitUntilConnected

Evidence: `dist/src/realtime/connection.d.ts:32`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
waitUntilConnected(timeoutMs?: number): Promise<void>;
```

Inputs: timeoutMs: number.

```ts
const result = instance.waitUntilConnected(timeoutMs);
```

## RealtimeConnection.send

Evidence: `dist/src/realtime/connection.d.ts:34`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
send(frame: InboundMessage): void;
```

Inputs: frame: InboundMessage.

```ts
const result = instance.send(frame);
```

## RealtimeConnection.sendAndAwait

Evidence: `dist/src/realtime/connection.d.ts:36`; [exact signature](api/realtime/connection.md), [domain guide](realtime.md).

```ts
sendAndAwait<T extends OutboundMessage>(frame: Record<string, unknown>, timeoutMs?: number): Promise<T>;
```

Inputs: frame: Record<string, unknown>; timeoutMs: number.

```ts
const result = instance.sendAndAwait(frame, timeoutMs);
```

## RealtimeError.constructor

Evidence: `dist/src/realtime/errors.d.ts:19`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
constructor(message: string, errorCode?: string, status?: number, details?: unknown);
```

Inputs: message: string; errorCode: string; status: number; details: unknown.

```ts
const instance = new RealtimeError(message, errorCode, status, details);
```

## RealtimeEventEmitter.on

Evidence: `dist/src/realtime/events.d.ts:20`; [exact signature](api/realtime/events.md), [domain guide](realtime.md).

```ts
on<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.on(event, handler);
```

## RealtimeEventEmitter.once

Evidence: `dist/src/realtime/events.d.ts:21`; [exact signature](api/realtime/events.md), [domain guide](realtime.md).

```ts
once<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.once(event, handler);
```

## RealtimeEventEmitter.off

Evidence: `dist/src/realtime/events.d.ts:22`; [exact signature](api/realtime/events.md), [domain guide](realtime.md).

```ts
off<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.off(event, handler);
```

## RealtimeEventEmitter.emit

Evidence: `dist/src/realtime/events.d.ts:23`; [exact signature](api/realtime/events.md), [domain guide](realtime.md).

```ts
emit<T = unknown>(event: string, payload: T): void;
```

Inputs: event: string; payload: T.

```ts
const result = instance.emit(event, payload);
```

## RealtimeEventEmitter.removeAllListeners

Evidence: `dist/src/realtime/events.d.ts:25`; [exact signature](api/realtime/events.md), [domain guide](realtime.md).

```ts
removeAllListeners(): void;
```

Inputs: none.

```ts
const result = instance.removeAllListeners();
```

## RealtimeModule.constructor

Evidence: `dist/src/realtime/realtime.d.ts:37`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new RealtimeModule(client);
```

## RealtimeModule.connect

Evidence: `dist/src/realtime/realtime.d.ts:38`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
connect(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.connect();
```

## RealtimeModule.disconnect

Evidence: `dist/src/realtime/realtime.d.ts:39`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## RealtimeModule.reconnect

Evidence: `dist/src/realtime/realtime.d.ts:40`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
reconnect(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.reconnect();
```

## RealtimeModule.isConnected

Evidence: `dist/src/realtime/realtime.d.ts:41`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
isConnected(): boolean;
```

Inputs: none.

```ts
const result = instance.isConnected();
```

## RealtimeModule.connectionState

Evidence: `dist/src/realtime/realtime.d.ts:42`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
connectionState(): RealtimeConnectionState;
```

Inputs: none.

```ts
const result = instance.connectionState();
```

## RealtimeModule.waitUntilConnected

Evidence: `dist/src/realtime/realtime.d.ts:43`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
waitUntilConnected(timeoutMs?: number): Promise<void>;
```

Inputs: timeoutMs: number.

```ts
const result = instance.waitUntilConnected(timeoutMs);
```

## RealtimeModule.ping

Evidence: `dist/src/realtime/realtime.d.ts:45`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
ping(timeoutMs?: number): Promise<void>;
```

Inputs: timeoutMs: number.

```ts
const result = instance.ping(timeoutMs);
```

## RealtimeModule.subscribe

Evidence: `dist/src/realtime/realtime.d.ts:46`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
subscribe(channel: string): Promise<void>;
```

Inputs: channel: string.

```ts
const result = instance.subscribe(channel);
```

## RealtimeModule.unsubscribe

Evidence: `dist/src/realtime/realtime.d.ts:47`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
unsubscribe(channel: string): Promise<void>;
```

Inputs: channel: string.

```ts
const result = instance.unsubscribe(channel);
```

## RealtimeModule.subscriptions

Evidence: `dist/src/realtime/realtime.d.ts:48`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
subscriptions(): string[];
```

Inputs: none.

```ts
const result = instance.subscriptions();
```

## RealtimeModule.isSubscribed

Evidence: `dist/src/realtime/realtime.d.ts:49`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
isSubscribed(channel: string): boolean;
```

Inputs: channel: string.

```ts
const result = instance.isSubscribed(channel);
```

## RealtimeModule.channelType

Evidence: `dist/src/realtime/realtime.d.ts:50`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
channelType(channel: string): RealtimeChannelType;
```

Inputs: channel: string.

```ts
const result = instance.channelType(channel);
```

## RealtimeModule.publish

Evidence: `dist/src/realtime/realtime.d.ts:51`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
publish(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.publish(channel, event, data);
```

## RealtimeModule.broadcast

Evidence: `dist/src/realtime/realtime.d.ts:52`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
broadcast(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.broadcast(channel, event, data);
```

## RealtimeModule.send

Evidence: `dist/src/realtime/realtime.d.ts:53`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
send(channel: string, event: string, data?: unknown): Promise<void>;
```

Inputs: channel: string; event: string; data: unknown.

```ts
const result = instance.send(channel, event, data);
```

## RealtimeModule.setPresence

Evidence: `dist/src/realtime/realtime.d.ts:54`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
setPresence(channel: string, status: PresenceStatus, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; status: PresenceStatus; metadata: Record<string, unknown>.

```ts
const result = instance.setPresence(channel, status, metadata);
```

## RealtimeModule.online

Evidence: `dist/src/realtime/realtime.d.ts:55`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
online(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.online(channel, metadata);
```

## RealtimeModule.away

Evidence: `dist/src/realtime/realtime.d.ts:56`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
away(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.away(channel, metadata);
```

## RealtimeModule.busy

Evidence: `dist/src/realtime/realtime.d.ts:57`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
busy(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.busy(channel, metadata);
```

## RealtimeModule.invisible

Evidence: `dist/src/realtime/realtime.d.ts:58`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
invisible(channel: string, metadata?: Record<string, unknown>): Promise<void>;
```

Inputs: channel: string; metadata: Record<string, unknown>.

```ts
const result = instance.invisible(channel, metadata);
```

## RealtimeModule.getPresence

Evidence: `dist/src/realtime/realtime.d.ts:60`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
```

Inputs: channel: string.

```ts
const result = instance.getPresence(channel);
```

## RealtimeModule.on

Evidence: `dist/src/realtime/realtime.d.ts:61`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
on<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.on(event, handler);
```

## RealtimeModule.once

Evidence: `dist/src/realtime/realtime.d.ts:62`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
once<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.once(event, handler);
```

## RealtimeModule.off

Evidence: `dist/src/realtime/realtime.d.ts:63`; [exact signature](api/realtime/realtime.md), [domain guide](realtime.md).

```ts
off<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
```

Inputs: event: string; handler: RealtimeEventHandler<T>.

```ts
const result = instance.off(event, handler);
```

## RealtimeRestClient.constructor

Evidence: `dist/src/realtime/client.d.ts:14`; [exact signature](api/realtime/client.md), [domain guide](realtime.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new RealtimeRestClient(client);
```

## RealtimeRestClient.publish

Evidence: `dist/src/realtime/client.d.ts:16`; [exact signature](api/realtime/client.md), [domain guide](realtime.md).

```ts
publish(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
```

Inputs: body: RealtimePublishRequest.

```ts
const result = instance.publish(body);
```

## RealtimeRestClient.broadcast

Evidence: `dist/src/realtime/client.d.ts:18`; [exact signature](api/realtime/client.md), [domain guide](realtime.md).

```ts
broadcast(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
```

Inputs: body: RealtimePublishRequest.

```ts
const result = instance.broadcast(body);
```

## RealtimeRestClient.presence

Evidence: `dist/src/realtime/client.d.ts:20`; [exact signature](api/realtime/client.md), [domain guide](realtime.md).

```ts
presence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
```

Inputs: channel: string.

```ts
const result = instance.presence(channel);
```

## ReconnectManager.constructor

Evidence: `dist/src/realtime/reconnect.d.ts:27`; [exact signature](api/realtime/reconnect.md), [domain guide](realtime.md).

```ts
constructor(emitter: IRealtimeEventEmitter, reconnectFn: () => Promise<void>);
```

Inputs: emitter: IRealtimeEventEmitter; reconnectFn: () => Promise<void>.

```ts
const instance = new ReconnectManager(emitter, reconnectFn);
```

## ReconnectManager.updatePolicy

Evidence: `dist/src/realtime/reconnect.d.ts:29`; [exact signature](api/realtime/reconnect.md), [domain guide](realtime.md).

```ts
updatePolicy(policy: Partial<ReconnectPolicy>): void;
```

Inputs: policy: Partial<ReconnectPolicy>.

```ts
const result = instance.updatePolicy(policy);
```

## ReconnectManager.reset

Evidence: `dist/src/realtime/reconnect.d.ts:31`; [exact signature](api/realtime/reconnect.md), [domain guide](realtime.md).

```ts
reset(): void;
```

Inputs: none.

```ts
const result = instance.reset();
```

## ReconnectManager.cancel

Evidence: `dist/src/realtime/reconnect.d.ts:33`; [exact signature](api/realtime/reconnect.md), [domain guide](realtime.md).

```ts
cancel(): void;
```

Inputs: none.

```ts
const result = instance.cancel();
```

## ReconnectManager.scheduleReconnect

Evidence: `dist/src/realtime/reconnect.d.ts:35`; [exact signature](api/realtime/reconnect.md), [domain guide](realtime.md).

```ts
scheduleReconnect(): void;
```

Inputs: none.

```ts
const result = instance.scheduleReconnect();
```

## RefundError.constructor

Evidence: `dist/src/payment/errors.d.ts:132`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new RefundError(message, status, details);
```

## RefundsModule.constructor

Evidence: `dist/src/payment/refunds.d.ts:23`; [exact signature](api/payment/refunds.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new RefundsModule(client);
```

## RefundsModule.create

Evidence: `dist/src/payment/refunds.d.ts:25`; [exact signature](api/payment/refunds.md), [domain guide](payment-gateways.md).

```ts
create(request: CreateRefundRequest, options?: CallOptions): Promise<Refund>;
```

Inputs: request: CreateRefundRequest; options: CallOptions.

```ts
const result = instance.create(request, options);
```

## ReservedFieldConflictError.constructor

Evidence: `dist/src/database/errors.d.ts:32`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new ReservedFieldConflictError(message, details);
```

## ReversalError.constructor

Evidence: `dist/src/payment/errors.d.ts:63`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new ReversalError(message, status, details);
```

## RtmpModule.constructor

Evidence: `dist/src/media/rtmp.d.ts:16`; [exact signature](api/media/rtmp.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore | undefined.

```ts
const instance = new RtmpModule(client, tokens);
```

## RtmpModule.create

Evidence: `dist/src/media/rtmp.d.ts:23`; [exact signature](api/media/rtmp.md), [domain guide](media.md).

```ts
create(sessionId: string, body: CreateRtmpSourceBody): Promise<RtmpSourceResponse>;
```

Inputs: sessionId: string; body: CreateRtmpSourceBody.

```ts
const result = instance.create(sessionId, body);
```

## RtmpModule.list

Evidence: `dist/src/media/rtmp.d.ts:29`; [exact signature](api/media/rtmp.md), [domain guide](media.md).

```ts
list(sessionId: string): Promise<RtmpSourceResponse[]>;
```

Inputs: sessionId: string.

```ts
const result = instance.list(sessionId);
```

## RtmpModule.regenerateKey

Evidence: `dist/src/media/rtmp.d.ts:35`; [exact signature](api/media/rtmp.md), [domain guide](media.md).

```ts
regenerateKey(sessionId: string, sourceId: string): Promise<RtmpSourceResponse>;
```

Inputs: sessionId: string; sourceId: string.

```ts
const result = instance.regenerateKey(sessionId, sourceId);
```

## RtmpModule.delete

Evidence: `dist/src/media/rtmp.d.ts:41`; [exact signature](api/media/rtmp.md), [domain guide](media.md).

```ts
delete(sessionId: string, sourceId: string): Promise<void>;
```

Inputs: sessionId: string; sourceId: string.

```ts
const result = instance.delete(sessionId, sourceId);
```

## ScheduleError.constructor

Evidence: `dist/src/notification/errors.d.ts:50`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new ScheduleError(message, status, details);
```

## SchedulesModule.constructor

Evidence: `dist/src/notification/schedules.d.ts:14`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SchedulesModule(client);
```

## SchedulesModule.list

Evidence: `dist/src/notification/schedules.d.ts:16`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
list(params?: ScheduleListParams): Promise<ApiResponse<NotificationPage<Schedule>>>;
```

Inputs: params: ScheduleListParams.

```ts
const result = instance.list(params);
```

## SchedulesModule.get

Evidence: `dist/src/notification/schedules.d.ts:18`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
get(id: string): Promise<ApiResponse<Schedule>>;
```

Inputs: id: string.

```ts
const result = instance.get(id);
```

## SchedulesModule.create

Evidence: `dist/src/notification/schedules.d.ts:24`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
create(request: ScheduleCreateRequest): Promise<ApiResponse<Schedule>>;
```

Inputs: request: ScheduleCreateRequest.

```ts
const result = instance.create(request);
```

## SchedulesModule.update

Evidence: `dist/src/notification/schedules.d.ts:26`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
update(id: string, request: ScheduleUpdateRequest): Promise<ApiResponse<Schedule>>;
```

Inputs: id: string; request: ScheduleUpdateRequest.

```ts
const result = instance.update(id, request);
```

## SchedulesModule.delete

Evidence: `dist/src/notification/schedules.d.ts:28`; [exact signature](api/notification/schedules.md), [domain guide](notifications.md).

```ts
delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.delete(id);
```

## ScreenShareLifecycle.constructor

Evidence: `dist/src/media/controls.d.ts:146`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
constructor(deps: ScreenShareLifecycleDeps<T>);
```

Inputs: deps: ScreenShareLifecycleDeps<T>.

```ts
const instance = new ScreenShareLifecycle(deps);
```

## ScreenShareLifecycle.active#get

Evidence: `dist/src/media/controls.d.ts:148`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
get active(): T | null;
```

Inputs: none.

```ts
const value = instance.active;
```

## ScreenShareLifecycle.snapshot

Evidence: `dist/src/media/controls.d.ts:149`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
snapshot(): MediaControlSnapshot;
```

Inputs: none.

```ts
const result = instance.snapshot();
```

## ScreenShareLifecycle.toggle

Evidence: `dist/src/media/controls.d.ts:150`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
toggle(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.toggle();
```

## ScreenShareLifecycle.set

Evidence: `dist/src/media/controls.d.ts:151`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
set(v: boolean): Promise<void>;
```

Inputs: v: boolean.

```ts
const result = instance.set(v);
```

## ScreenShareLifecycle.beforeRead

Evidence: `dist/src/media/controls.d.ts:153`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
beforeRead(): {
        seq: number;
        gen: number;
    };
```

Inputs: none.

```ts
const result = instance.beforeRead();
```

## ScreenShareLifecycle.observe

Evidence: `dist/src/media/controls.d.ts:157`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
observe(serverActive: boolean, read: {
        seq: number;
        gen: number;
    }): void;
```

Inputs: serverActive: boolean; read: {
        seq: number;
        gen: number;
    }.

```ts
const result = instance.observe(serverActive, read);
```

## ScreenShareLifecycle.abort

Evidence: `dist/src/media/controls.d.ts:162`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
abort(reason: string): void;
```

Inputs: reason: string.

```ts
const result = instance.abort(reason);
```

## ScreenShareLifecycle.dispose

Evidence: `dist/src/media/controls.d.ts:164`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
dispose(): void;
```

Inputs: none.

```ts
const result = instance.dispose();
```

## SendModule.constructor

Evidence: `dist/src/notification/send.d.ts:15`; [exact signature](api/notification/send.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SendModule(client);
```

## SendModule.send

Evidence: `dist/src/notification/send.d.ts:16`; [exact signature](api/notification/send.md), [domain guide](notifications.md).

```ts
send(request: NotificationSendRequest): Promise<ApiResponse<NotificationSendResult>>;
```

Inputs: request: NotificationSendRequest.

```ts
const result = instance.send(request);
```

## SerialTask.constructor

Evidence: `dist/src/media/controls.d.ts:101`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
constructor(task: () => Promise<void>);
```

Inputs: task: () => Promise<void>.

```ts
const instance = new SerialTask(task);
```

## SerialTask.run

Evidence: `dist/src/media/controls.d.ts:102`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
run(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.run();
```

## ServerConfirmation.nextRead

Evidence: `dist/src/media/controls.d.ts:81`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
nextRead(): number;
```

Inputs: none.

```ts
const result = instance.nextRead();
```

## ServerConfirmation.observe

Evidence: `dist/src/media/controls.d.ts:83`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
observe(value: boolean, readSeq: number): void;
```

Inputs: value: boolean; readSeq: number.

```ts
const result = instance.observe(value, readSeq);
```

## ServerConfirmation.wait

Evidence: `dist/src/media/controls.d.ts:85`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
wait(want: boolean): Promise<void>;
```

Inputs: want: boolean.

```ts
const result = instance.wait(want);
```

## ServerConfirmation.waiting#get

Evidence: `dist/src/media/controls.d.ts:86`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
get waiting(): boolean;
```

Inputs: none.

```ts
const value = instance.waiting;
```

## ServerConfirmation.abort

Evidence: `dist/src/media/controls.d.ts:88`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
abort(reason: Error): void;
```

Inputs: reason: Error.

```ts
const result = instance.abort(reason);
```

## ServerError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:77`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new ServerError(message, status, details);
```

## SessionAccessError.constructor

Evidence: `dist/src/media/errors.d.ts:46`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new SessionAccessError(message, status, code, details, original);
```

## SessionError.constructor

Evidence: `dist/src/media/errors.d.ts:37`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new SessionError(message, status, code, details, original);
```

## SessionModule.constructor

Evidence: `dist/src/auth/session.d.ts:13`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SessionModule(client);
```

## SessionModule.register

Evidence: `dist/src/auth/session.d.ts:15`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
register(body: RegisterRequest): Promise<ApiResponse<RegisterResponse>>;
```

Inputs: body: RegisterRequest.

```ts
const result = instance.register(body);
```

## SessionModule.login

Evidence: `dist/src/auth/session.d.ts:17`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
login(body: LoginRequest): Promise<ApiResponse<LoginResponse>>;
```

Inputs: body: LoginRequest.

```ts
const result = instance.login(body);
```

## SessionModule.logout

Evidence: `dist/src/auth/session.d.ts:23`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
logout(refreshToken?: string): Promise<ApiResponse<null>>;
```

Inputs: refreshToken: string.

```ts
const result = instance.logout(refreshToken);
```

## SessionModule.refresh

Evidence: `dist/src/auth/session.d.ts:29`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
refresh(refreshToken?: string): Promise<ApiResponse<AuthTokens>>;
```

Inputs: refreshToken: string.

```ts
const result = instance.refresh(refreshToken);
```

## SessionModule.me

Evidence: `dist/src/auth/session.d.ts:31`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
me(): Promise<ApiResponse<AuthUser>>;
```

Inputs: none.

```ts
const result = instance.me();
```

## SessionModule.deleteAccount

Evidence: `dist/src/auth/session.d.ts:33`; [exact signature](api/auth/session.md), [domain guide](authentication.md).

```ts
deleteAccount(): Promise<ApiResponse<null>>;
```

Inputs: none.

```ts
const result = instance.deleteAccount();
```

## SessionsModule.constructor

Evidence: `dist/src/media/sessions.d.ts:26`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new SessionsModule(client, tokens);
```

## SessionsModule.list

Evidence: `dist/src/media/sessions.d.ts:28`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
list(params?: ListSessionsParams): Promise<ListSessionsResult>;
```

Inputs: params: ListSessionsParams.

```ts
const result = instance.list(params);
```

## SessionsModule.create

Evidence: `dist/src/media/sessions.d.ts:34`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
create(request: CreateSessionRequest): Promise<MediaSession>;
```

Inputs: request: CreateSessionRequest.

```ts
const result = instance.create(request);
```

## SessionsModule.resolveJoinToken

Evidence: `dist/src/media/sessions.d.ts:36`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
resolveJoinToken(joinToken: string): Promise<JoinTokenResolution>;
```

Inputs: joinToken: string.

```ts
const result = instance.resolveJoinToken(joinToken);
```

## SessionsModule.get

Evidence: `dist/src/media/sessions.d.ts:38`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
get(sessionId: string): Promise<MediaSession>;
```

Inputs: sessionId: string.

```ts
const result = instance.get(sessionId);
```

## SessionsModule.update

Evidence: `dist/src/media/sessions.d.ts:40`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
update(sessionId: string, request: UpdateSessionRequest): Promise<MediaSession>;
```

Inputs: sessionId: string; request: UpdateSessionRequest.

```ts
const result = instance.update(sessionId, request);
```

## SessionsModule.start

Evidence: `dist/src/media/sessions.d.ts:46`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
start(sessionId: string): Promise<MediaSession>;
```

Inputs: sessionId: string.

```ts
const result = instance.start(sessionId);
```

## SessionsModule.end

Evidence: `dist/src/media/sessions.d.ts:48`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
end(sessionId: string): Promise<MediaSession>;
```

Inputs: sessionId: string.

```ts
const result = instance.end(sessionId);
```

## SessionsModule.delete

Evidence: `dist/src/media/sessions.d.ts:50`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
delete(sessionId: string): Promise<MediaSession>;
```

Inputs: sessionId: string.

```ts
const result = instance.delete(sessionId);
```

## SessionsModule.join

Evidence: `dist/src/media/sessions.d.ts:57`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
join(sessionId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
```

Inputs: sessionId: string; request: JoinSessionRequest; options: JoinOptions.

```ts
const result = instance.join(sessionId, request, options);
```

## SessionsModule.participants

Evidence: `dist/src/media/sessions.d.ts:59`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
participants(sessionId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
```

Inputs: sessionId: string; params: ListParticipantsParams.

```ts
const result = instance.participants(sessionId, params);
```

## SessionsModule.getParticipant

Evidence: `dist/src/media/sessions.d.ts:61`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
getParticipant(sessionId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: sessionId: string; participantId: string.

```ts
const result = instance.getParticipant(sessionId, participantId);
```

## SessionsModule.timeline

Evidence: `dist/src/media/sessions.d.ts:63`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
timeline(sessionId: string, params?: MediaPageParams): Promise<SessionTimelineResult>;
```

Inputs: sessionId: string; params: MediaPageParams.

```ts
const result = instance.timeline(sessionId, params);
```

## SessionsModule.tracks

Evidence: `dist/src/media/sessions.d.ts:65`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
tracks(sessionId: string, params?: MediaPageParams): Promise<SessionTracksResult>;
```

Inputs: sessionId: string; params: MediaPageParams.

```ts
const result = instance.tracks(sessionId, params);
```

## SessionsModule.getPlacement

Evidence: `dist/src/media/sessions.d.ts:67`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
getPlacement(sessionId: string): Promise<SessionPlacementResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.getPlacement(sessionId);
```

## SessionsModule.setConsent

Evidence: `dist/src/media/sessions.d.ts:69`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
setConsent(sessionId: string, body: SetConsentRequest): Promise<RecordingConsent>;
```

Inputs: sessionId: string; body: SetConsentRequest.

```ts
const result = instance.setConsent(sessionId, body);
```

## SessionsModule.getConsent

Evidence: `dist/src/media/sessions.d.ts:71`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
getConsent(sessionId: string, participantId?: string): Promise<RecordingConsent>;
```

Inputs: sessionId: string; participantId: string.

```ts
const result = instance.getConsent(sessionId, participantId);
```

## SessionsModule.createJob

Evidence: `dist/src/media/sessions.d.ts:73`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
createJob(sessionId: string, body: CreateJobRequest): Promise<ProcessingJob>;
```

Inputs: sessionId: string; body: CreateJobRequest.

```ts
const result = instance.createJob(sessionId, body);
```

## SessionsModule.listJobs

Evidence: `dist/src/media/sessions.d.ts:75`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
listJobs(sessionId: string, state?: string): Promise<ProcessingJob[]>;
```

Inputs: sessionId: string; state: string.

```ts
const result = instance.listJobs(sessionId, state);
```

## SessionsModule.getJob

Evidence: `dist/src/media/sessions.d.ts:77`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
getJob(sessionId: string, jobId: string): Promise<ProcessingJob>;
```

Inputs: sessionId: string; jobId: string.

```ts
const result = instance.getJob(sessionId, jobId);
```

## SessionsModule.cancelJob

Evidence: `dist/src/media/sessions.d.ts:79`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
cancelJob(sessionId: string, jobId: string): Promise<ProcessingJob>;
```

Inputs: sessionId: string; jobId: string.

```ts
const result = instance.cancelJob(sessionId, jobId);
```

## SessionsModule.deleteJob

Evidence: `dist/src/media/sessions.d.ts:81`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
deleteJob(sessionId: string, jobId: string): Promise<void>;
```

Inputs: sessionId: string; jobId: string.

```ts
const result = instance.deleteJob(sessionId, jobId);
```

## SessionsModule.startRecording

Evidence: `dist/src/media/sessions.d.ts:87`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
startRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
```

Inputs: sessionId: string; breakoutRoomId: string.

```ts
const result = instance.startRecording(sessionId, breakoutRoomId);
```

## SessionsModule.pauseRecording

Evidence: `dist/src/media/sessions.d.ts:88`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
pauseRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
```

Inputs: sessionId: string; breakoutRoomId: string.

```ts
const result = instance.pauseRecording(sessionId, breakoutRoomId);
```

## SessionsModule.resumeRecording

Evidence: `dist/src/media/sessions.d.ts:89`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
resumeRecording(sessionId: string, breakoutRoomId?: string): Promise<void>;
```

Inputs: sessionId: string; breakoutRoomId: string.

```ts
const result = instance.resumeRecording(sessionId, breakoutRoomId);
```

## SessionsModule.stopRecording

Evidence: `dist/src/media/sessions.d.ts:96`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
stopRecording(sessionId: string, breakoutRoomId?: string): Promise<ProcessingJob>;
```

Inputs: sessionId: string; breakoutRoomId: string.

```ts
const result = instance.stopRecording(sessionId, breakoutRoomId);
```

## SessionsModule.recordingStatus

Evidence: `dist/src/media/sessions.d.ts:98`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
recordingStatus(sessionId: string, breakoutRoomId?: string): Promise<{
        recording: boolean;
        paused: boolean;
        partial: boolean;
    }>;
```

Inputs: sessionId: string; breakoutRoomId: string.

```ts
const result = instance.recordingStatus(sessionId, breakoutRoomId);
```

## SessionsModule.issueViewerLease

Evidence: `dist/src/media/sessions.d.ts:110`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
issueViewerLease(sessionId: string, body: IssueViewerLeaseRequest, options?: {
        participantToken?: string;
    }): Promise<ViewerLease>;
```

Inputs: sessionId: string; body: IssueViewerLeaseRequest; options: {
        participantToken?: string;
    }.

```ts
const result = instance.issueViewerLease(sessionId, body, options);
```

## SessionsModule.renewViewerLease

Evidence: `dist/src/media/sessions.d.ts:114`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
renewViewerLease(leaseToken: string): Promise<ViewerLease>;
```

Inputs: leaseToken: string.

```ts
const result = instance.renewViewerLease(leaseToken);
```

## SessionsModule.revokeViewerLease

Evidence: `dist/src/media/sessions.d.ts:116`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
revokeViewerLease(leaseToken: string): Promise<void>;
```

Inputs: leaseToken: string.

```ts
const result = instance.revokeViewerLease(leaseToken);
```

## SessionsModule.thumbnailUrl

Evidence: `dist/src/media/sessions.d.ts:118`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
thumbnailUrl(leaseToken: string): string;
```

Inputs: leaseToken: string.

```ts
const result = instance.thumbnailUrl(leaseToken);
```

## SessionsModule.livePlaybackUrl

Evidence: `dist/src/media/sessions.d.ts:120`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
livePlaybackUrl(leaseToken: string): string;
```

Inputs: leaseToken: string.

```ts
const result = instance.livePlaybackUrl(leaseToken);
```

## SessionsModule.playbackUrl

Evidence: `dist/src/media/sessions.d.ts:126`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
playbackUrl(leaseToken: string): string;
```

Inputs: leaseToken: string.

```ts
const result = instance.playbackUrl(leaseToken);
```

## SessionsModule.streamDelivery

Evidence: `dist/src/media/sessions.d.ts:132`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
streamDelivery(leaseToken: string): Promise<ViewerLease>;
```

Inputs: leaseToken: string.

```ts
const result = instance.streamDelivery(leaseToken);
```

## SettingsModule.constructor

Evidence: `dist/src/media/settings.d.ts:9`; [exact signature](api/media/settings.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SettingsModule(client);
```

## SettingsModule.get

Evidence: `dist/src/media/settings.d.ts:11`; [exact signature](api/media/settings.md), [domain guide](media.md).

```ts
get(): Promise<MediaSettings>;
```

Inputs: none.

```ts
const result = instance.get();
```

## SettingsModule.update

Evidence: `dist/src/media/settings.d.ts:20`; [exact signature](api/media/settings.md), [domain guide](media.md).

```ts
update(request: UpdateMediaSettingsRequest): Promise<MediaSettings>;
```

Inputs: request: UpdateMediaSettingsRequest.

```ts
const result = instance.update(request);
```

## SettingsModule.getCapabilities

Evidence: `dist/src/media/settings.d.ts:29`; [exact signature](api/media/settings.md), [domain guide](media.md).

```ts
getCapabilities(): Promise<CapabilitiesResponse>;
```

Inputs: none.

```ts
const result = instance.getCapabilities();
```

## SettingsModule.listRegions

Evidence: `dist/src/media/settings.d.ts:37`; [exact signature](api/media/settings.md), [domain guide](media.md).

```ts
listRegions(): Promise<MediaRegion[]>;
```

Inputs: none.

```ts
const result = instance.listRegions();
```

## SetupIntentError.constructor

Evidence: `dist/src/payment/errors.d.ts:124`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new SetupIntentError(message, status, details);
```

## SetupIntentsModule.constructor

Evidence: `dist/src/payment/setup-intents.d.ts:20`; [exact signature](api/payment/setup-intents.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SetupIntentsModule(client);
```

## SetupIntentsModule.create

Evidence: `dist/src/payment/setup-intents.d.ts:22`; [exact signature](api/payment/setup-intents.md), [domain guide](payment-gateways.md).

```ts
create(request: CreateSetupIntentRequest, options?: CallOptions): Promise<SetupIntent>;
```

Inputs: request: CreateSetupIntentRequest; options: CallOptions.

```ts
const result = instance.create(request, options);
```

## SimpleEmitter.on

Evidence: `dist/src/media/events.d.ts:12`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
on<K extends keyof EventMap>(event: K, handler: (payload: EventMap[K]) => void): MediaUnsubscribe;
```

Inputs: event: K; handler: (payload: EventMap[K]) => void.

```ts
const result = instance.on(event, handler);
```

## SimpleEmitter.emit

Evidence: `dist/src/media/events.d.ts:13`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
emit<K extends keyof EventMap>(event: K, payload: EventMap[K]): void;
```

Inputs: event: K; payload: EventMap[K].

```ts
const result = instance.emit(event, payload);
```

## SimpleEmitter.clear

Evidence: `dist/src/media/events.d.ts:14`; [exact signature](api/media/events.md), [domain guide](media.md).

```ts
clear(): void;
```

Inputs: none.

```ts
const result = instance.clear();
```

## SipModule.constructor

Evidence: `dist/src/media/sip.d.ts:20`; [exact signature](api/media/sip.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens?: ParticipantTokenStore | undefined);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore | undefined.

```ts
const instance = new SipModule(client, tokens);
```

## SipModule.dial

Evidence: `dist/src/media/sip.d.ts:26`; [exact signature](api/media/sip.md), [domain guide](media.md).

```ts
dial(sessionId: string, body: DialOutBody): Promise<SipLegResponse>;
```

Inputs: sessionId: string; body: DialOutBody.

```ts
const result = instance.dial(sessionId, body);
```

## SipModule.listLegs

Evidence: `dist/src/media/sip.d.ts:32`; [exact signature](api/media/sip.md), [domain guide](media.md).

```ts
listLegs(sessionId: string): Promise<SipLegResponse[]>;
```

Inputs: sessionId: string.

```ts
const result = instance.listLegs(sessionId);
```

## SipModule.hangup

Evidence: `dist/src/media/sip.d.ts:38`; [exact signature](api/media/sip.md), [domain guide](media.md).

```ts
hangup(sessionId: string, legId: string): Promise<void>;
```

Inputs: sessionId: string; legId: string.

```ts
const result = instance.hangup(sessionId, legId);
```

## SpeakerQueueModule.constructor

Evidence: `dist/src/media/speaker-queue.d.ts:16`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new SpeakerQueueModule(client, tokens);
```

## SpeakerQueueModule.list

Evidence: `dist/src/media/speaker-queue.d.ts:18`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
list(sessionId: string): Promise<SpeakerQueueResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.list(sessionId);
```

## SpeakerQueueModule.join

Evidence: `dist/src/media/speaker-queue.d.ts:20`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
join(sessionId: string, participantId: string, request?: JoinSpeakerQueueOptions, options?: ParticipantCallOptions): Promise<SpeakerQueueEntry>;
```

Inputs: sessionId: string; participantId: string; request: JoinSpeakerQueueOptions; options: ParticipantCallOptions.

```ts
const result = instance.join(sessionId, participantId, request, options);
```

## SpeakerQueueModule.leave

Evidence: `dist/src/media/speaker-queue.d.ts:22`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
```

Inputs: sessionId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.leave(sessionId, participantId, options);
```

## SpeakerQueueModule.promote

Evidence: `dist/src/media/speaker-queue.d.ts:24`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
promote(sessionId: string, request?: PromoteSpeakerRequest): Promise<SpeakerQueueEntry>;
```

Inputs: sessionId: string; request: PromoteSpeakerRequest.

```ts
const result = instance.promote(sessionId, request);
```

## SpeakerQueueModule.endTurn

Evidence: `dist/src/media/speaker-queue.d.ts:26`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
endTurn(sessionId: string, entryId: string): Promise<void>;
```

Inputs: sessionId: string; entryId: string.

```ts
const result = instance.endTurn(sessionId, entryId);
```

## SpeakerQueueModule.remove

Evidence: `dist/src/media/speaker-queue.d.ts:28`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
remove(sessionId: string, entryId: string): Promise<void>;
```

Inputs: sessionId: string; entryId: string.

```ts
const result = instance.remove(sessionId, entryId);
```

## SpeakerQueueModule.setPriority

Evidence: `dist/src/media/speaker-queue.d.ts:30`; [exact signature](api/media/speaker-queue.md), [domain guide](media.md).

```ts
setPriority(sessionId: string, entryId: string, priority: number): Promise<void>;
```

Inputs: sessionId: string; entryId: string; priority: number.

```ts
const result = instance.setPriority(sessionId, entryId, priority);
```

## SpeakersModule.constructor

Evidence: `dist/src/media/speakers.d.ts:12`; [exact signature](api/media/speakers.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new SpeakersModule(client);
```

## SpeakersModule.list

Evidence: `dist/src/media/speakers.d.ts:14`; [exact signature](api/media/speakers.md), [domain guide](media.md).

```ts
list(sessionId: string): Promise<ActiveSpeakersResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.list(sessionId);
```

## StorageError.constructor

Evidence: `dist/src/storage/errors.d.ts:18`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown);
```

Inputs: message: string; status: number; code: string; details: unknown.

```ts
const instance = new StorageError(message, status, code, details);
```

## StorageModule.constructor

Evidence: `dist/src/storage/storage.d.ts:53`; [exact signature](api/storage/storage.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new StorageModule(client);
```

## StorageModule.onUploaded

Evidence: `dist/src/storage/storage.d.ts:55`; [exact signature](api/storage/storage.md), [domain guide](storage.md).

```ts
onUploaded(handler: StorageFileEventHandler): Unsubscribe;
```

Inputs: handler: StorageFileEventHandler.

```ts
const result = instance.onUploaded(handler);
```

## StorageModule.onDeleted

Evidence: `dist/src/storage/storage.d.ts:57`; [exact signature](api/storage/storage.md), [domain guide](storage.md).

```ts
onDeleted(handler: StorageFileEventHandler): Unsubscribe;
```

Inputs: handler: StorageFileEventHandler.

```ts
const result = instance.onDeleted(handler);
```

## StorageModule.subscribe

Evidence: `dist/src/storage/storage.d.ts:59`; [exact signature](api/storage/storage.md), [domain guide](storage.md).

```ts
subscribe(handler: StorageEventHandler): Unsubscribe;
```

Inputs: handler: StorageEventHandler.

```ts
const result = instance.subscribe(handler);
```

## StorageModule.disconnectRealtime

Evidence: `dist/src/storage/storage.d.ts:61`; [exact signature](api/storage/storage.md), [domain guide](storage.md).

```ts
disconnectRealtime(): void;
```

Inputs: none.

```ts
const result = instance.disconnectRealtime();
```

## StorageProviderError.constructor

Evidence: `dist/src/storage/errors.d.ts:36`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new StorageProviderError(message, status, details);
```

## StorageRealtimeClient.constructor

Evidence: `dist/src/storage/realtime.d.ts:33`; [exact signature](api/storage/realtime.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new StorageRealtimeClient(client);
```

## StorageRealtimeClient.onUploaded

Evidence: `dist/src/storage/realtime.d.ts:35`; [exact signature](api/storage/realtime.md), [domain guide](storage.md).

```ts
onUploaded(handler: StorageFileEventHandler): Unsubscribe;
```

Inputs: handler: StorageFileEventHandler.

```ts
const result = instance.onUploaded(handler);
```

## StorageRealtimeClient.onDeleted

Evidence: `dist/src/storage/realtime.d.ts:37`; [exact signature](api/storage/realtime.md), [domain guide](storage.md).

```ts
onDeleted(handler: StorageFileEventHandler): Unsubscribe;
```

Inputs: handler: StorageFileEventHandler.

```ts
const result = instance.onDeleted(handler);
```

## StorageRealtimeClient.subscribe

Evidence: `dist/src/storage/realtime.d.ts:39`; [exact signature](api/storage/realtime.md), [domain guide](storage.md).

```ts
subscribe(handler: StorageEventHandler): Unsubscribe;
```

Inputs: handler: StorageEventHandler.

```ts
const result = instance.subscribe(handler);
```

## StorageRealtimeClient.disconnect

Evidence: `dist/src/storage/realtime.d.ts:41`; [exact signature](api/storage/realtime.md), [domain guide](storage.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## StripeError.constructor

Evidence: `dist/src/payment/errors.d.ts:104`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(options: SupersoErrorOptions);
```

Inputs: options: SupersoErrorOptions.

```ts
const instance = new StripeError(options);
```

## StripeGatewayError.constructor

Evidence: `dist/src/payment/errors.d.ts:108`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new StripeGatewayError(message, status, details);
```

## StripeGatewayModule.constructor

Evidence: `dist/src/payment/stripe-gateway.d.ts:20`; [exact signature](api/payment/stripe-gateway.md), [domain guide](payment-gateways.md).

```ts
constructor(gatewayModule: GatewayModule);
```

Inputs: gatewayModule: GatewayModule.

```ts
const instance = new StripeGatewayModule(gatewayModule);
```

## StripeGatewayModule.get

Evidence: `dist/src/payment/stripe-gateway.d.ts:21`; [exact signature](api/payment/stripe-gateway.md), [domain guide](payment-gateways.md).

```ts
get(options?: CallOptions): Promise<StripeGateway>;
```

Inputs: options: CallOptions.

```ts
const result = instance.get(options);
```

## StripeModule.constructor

Evidence: `dist/src/payment/stripe.d.ts:70`; [exact signature](api/payment/stripe.md), [domain guide](payment-gateways.md).

```ts
constructor(client: HttpClient, sharedGateway: GatewayModule);
```

Inputs: client: HttpClient; sharedGateway: GatewayModule.

```ts
const instance = new StripeModule(client, sharedGateway);
```

## SubscribersModule.constructor

Evidence: `dist/src/media/subscribers.d.ts:13`; [exact signature](api/media/subscribers.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new SubscribersModule(client, tokens);
```

## SubscribersModule.join

Evidence: `dist/src/media/subscribers.d.ts:15`; [exact signature](api/media/subscribers.md), [domain guide](media.md).

```ts
join(sessionId: string, options?: Omit<MediaConnectOptions, 'role'>): Promise<WebSocketModule>;
```

Inputs: sessionId: string; options: Omit<MediaConnectOptions, 'role'>.

```ts
const result = instance.join(sessionId, options);
```

## SubscribersModule.leave

Evidence: `dist/src/media/subscribers.d.ts:16`; [exact signature](api/media/subscribers.md), [domain guide](media.md).

```ts
leave(): void;
```

Inputs: none.

```ts
const result = instance.leave();
```

## SubscriptionError.constructor

Evidence: `dist/src/realtime/errors.d.ts:27`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
constructor(message?: string, errorCode?: string, details?: unknown);
```

Inputs: message: string; errorCode: string; details: unknown.

```ts
const instance = new SubscriptionError(message, errorCode, details);
```

## SubscriptionRegistry.add

Evidence: `dist/src/realtime/subscriptions.d.ts:11`; [exact signature](api/realtime/subscriptions.md), [domain guide](realtime.md).

```ts
add(channel: string): void;
```

Inputs: channel: string.

```ts
const result = instance.add(channel);
```

## SubscriptionRegistry.remove

Evidence: `dist/src/realtime/subscriptions.d.ts:12`; [exact signature](api/realtime/subscriptions.md), [domain guide](realtime.md).

```ts
remove(channel: string): void;
```

Inputs: channel: string.

```ts
const result = instance.remove(channel);
```

## SubscriptionRegistry.has

Evidence: `dist/src/realtime/subscriptions.d.ts:13`; [exact signature](api/realtime/subscriptions.md), [domain guide](realtime.md).

```ts
has(channel: string): boolean;
```

Inputs: channel: string.

```ts
const result = instance.has(channel);
```

## SubscriptionRegistry.list

Evidence: `dist/src/realtime/subscriptions.d.ts:14`; [exact signature](api/realtime/subscriptions.md), [domain guide](realtime.md).

```ts
list(): string[];
```

Inputs: none.

```ts
const result = instance.list();
```

## SubscriptionRegistry.clear

Evidence: `dist/src/realtime/subscriptions.d.ts:16`; [exact signature](api/realtime/subscriptions.md), [domain guide](realtime.md).

```ts
clear(): void;
```

Inputs: none.

```ts
const result = instance.clear();
```

## Superso.constructor

Evidence: `dist/index.d.ts:44`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
constructor(options: SupersoConfigOptions);
```

Inputs: options: SupersoConfigOptions.

```ts
const instance = new Superso(options);
```

## Superso.setApiKey

Evidence: `dist/index.d.ts:46`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
setApiKey(apiKey: string): void;
```

Inputs: apiKey: string.

```ts
const result = instance.setApiKey(apiKey);
```

## Superso.setAccessToken

Evidence: `dist/index.d.ts:48`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
setAccessToken(accessToken: string): void;
```

Inputs: accessToken: string.

```ts
const result = instance.setAccessToken(accessToken);
```

## Superso.clearAccessToken

Evidence: `dist/index.d.ts:50`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
clearAccessToken(): void;
```

Inputs: none.

```ts
const result = instance.clearAccessToken();
```

## Superso.getAccessToken

Evidence: `dist/index.d.ts:52`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
getAccessToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getAccessToken();
```

## Superso.setRefreshToken

Evidence: `dist/index.d.ts:54`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
setRefreshToken(refreshToken: string): void;
```

Inputs: refreshToken: string.

```ts
const result = instance.setRefreshToken(refreshToken);
```

## Superso.clearRefreshToken

Evidence: `dist/index.d.ts:56`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
clearRefreshToken(): void;
```

Inputs: none.

```ts
const result = instance.clearRefreshToken();
```

## Superso.getRefreshToken

Evidence: `dist/index.d.ts:58`; [exact signature](api/root/root.md), [domain guide](core-architecture.md).

```ts
getRefreshToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getRefreshToken();
```

## SupersoConfig.constructor

Evidence: `dist/src/config/SupersoConfig.d.ts:42`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
constructor(options: SupersoConfigOptions);
```

Inputs: options: SupersoConfigOptions.

```ts
const instance = new SupersoConfig(options);
```

## SupersoConfig.baseUrl#get

Evidence: `dist/src/config/SupersoConfig.d.ts:43`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
get baseUrl(): string;
```

Inputs: none.

```ts
const value = instance.baseUrl;
```

## SupersoConfig.apiKey#get

Evidence: `dist/src/config/SupersoConfig.d.ts:44`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
get apiKey(): string | undefined;
```

Inputs: none.

```ts
const value = instance.apiKey;
```

## SupersoConfig.defaultHeaders#get

Evidence: `dist/src/config/SupersoConfig.d.ts:45`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
get defaultHeaders(): Record<string, string>;
```

Inputs: none.

```ts
const value = instance.defaultHeaders;
```

## SupersoConfig.timeoutMs#get

Evidence: `dist/src/config/SupersoConfig.d.ts:46`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
get timeoutMs(): number;
```

Inputs: none.

```ts
const value = instance.timeoutMs;
```

## SupersoConfig.setApiKey

Evidence: `dist/src/config/SupersoConfig.d.ts:48`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
setApiKey(apiKey: string): void;
```

Inputs: apiKey: string.

```ts
const result = instance.setApiKey(apiKey);
```

## SupersoConfig.setAccessToken

Evidence: `dist/src/config/SupersoConfig.d.ts:50`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
setAccessToken(accessToken: string): void;
```

Inputs: accessToken: string.

```ts
const result = instance.setAccessToken(accessToken);
```

## SupersoConfig.clearAccessToken

Evidence: `dist/src/config/SupersoConfig.d.ts:52`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
clearAccessToken(): void;
```

Inputs: none.

```ts
const result = instance.clearAccessToken();
```

## SupersoConfig.getAccessToken

Evidence: `dist/src/config/SupersoConfig.d.ts:54`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
getAccessToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getAccessToken();
```

## SupersoConfig.setRefreshToken

Evidence: `dist/src/config/SupersoConfig.d.ts:56`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
setRefreshToken(refreshToken: string): void;
```

Inputs: refreshToken: string.

```ts
const result = instance.setRefreshToken(refreshToken);
```

## SupersoConfig.clearRefreshToken

Evidence: `dist/src/config/SupersoConfig.d.ts:58`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
clearRefreshToken(): void;
```

Inputs: none.

```ts
const result = instance.clearRefreshToken();
```

## SupersoConfig.getRefreshToken

Evidence: `dist/src/config/SupersoConfig.d.ts:60`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
getRefreshToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getRefreshToken();
```

## SupersoConfig.resolveUrl

Evidence: `dist/src/config/SupersoConfig.d.ts:66`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
resolveUrl(path: string): string;
```

Inputs: path: string.

```ts
const result = instance.resolveUrl(path);
```

## SupersoConfig.isVersioned#get

Evidence: `dist/src/config/SupersoConfig.d.ts:68`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
get isVersioned(): boolean;
```

Inputs: none.

```ts
const value = instance.isVersioned;
```

## SupersoError.backendCode#get

Evidence: `dist/src/errors/SupersoError.d.ts:24`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
get backendCode(): string | undefined;
```

Inputs: none.

```ts
const value = instance.backendCode;
```

## SupersoError.retryAfterSeconds#get

Evidence: `dist/src/errors/SupersoError.d.ts:26`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
get retryAfterSeconds(): number | undefined;
```

Inputs: none.

```ts
const value = instance.retryAfterSeconds;
```

## SupersoError.requiredPermission#get

Evidence: `dist/src/errors/SupersoError.d.ts:28`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
get requiredPermission(): string | undefined;
```

Inputs: none.

```ts
const value = instance.requiredPermission;
```

## SupersoError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:29`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(options: SupersoErrorOptions);
```

Inputs: options: SupersoErrorOptions.

```ts
const instance = new SupersoError(options);
```

## TelemetryError.constructor

Evidence: `dist/src/media/errors.d.ts:62`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, details?: unknown, code?: string, original?: SupersoError);
```

Inputs: message: string; status: number; details: unknown; code: string; original: SupersoError.

```ts
const instance = new TelemetryError(message, status, details, code, original);
```

## TelemetryModule.constructor

Evidence: `dist/src/media/telemetry.d.ts:18`; [exact signature](api/media/telemetry.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new TelemetryModule(client, tokens);
```

## TelemetryModule.push

Evidence: `dist/src/media/telemetry.d.ts:20`; [exact signature](api/media/telemetry.md), [domain guide](media.md).

```ts
push(participantId: string, payload: TelemetryPayload, options?: ParticipantCallOptions): Promise<MediaParticipant | null>;
```

Inputs: participantId: string; payload: TelemetryPayload; options: ParticipantCallOptions.

```ts
const result = instance.push(participantId, payload, options);
```

## TelemetryModule.connectionQuality

Evidence: `dist/src/media/telemetry.d.ts:22`; [exact signature](api/media/telemetry.md), [domain guide](media.md).

```ts
connectionQuality(participant: MediaParticipant): ConnectionQuality;
```

Inputs: participant: MediaParticipant.

```ts
const result = instance.connectionQuality(participant);
```

## TemplateError.constructor

Evidence: `dist/src/notification/errors.d.ts:34`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new TemplateError(message, status, details);
```

## TemplatesModule.constructor

Evidence: `dist/src/notification/templates.d.ts:21`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new TemplatesModule(client);
```

## TemplatesModule.list

Evidence: `dist/src/notification/templates.d.ts:23`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
list(params?: TemplateListParams): Promise<ApiResponse<NotificationPage<Template>>>;
```

Inputs: params: TemplateListParams.

```ts
const result = instance.list(params);
```

## TemplatesModule.get

Evidence: `dist/src/notification/templates.d.ts:25`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
get(id: string): Promise<ApiResponse<Template>>;
```

Inputs: id: string.

```ts
const result = instance.get(id);
```

## TemplatesModule.create

Evidence: `dist/src/notification/templates.d.ts:27`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
create(request: TemplateCreateRequest): Promise<ApiResponse<Template>>;
```

Inputs: request: TemplateCreateRequest.

```ts
const result = instance.create(request);
```

## TemplatesModule.update

Evidence: `dist/src/notification/templates.d.ts:29`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
update(id: string, request: TemplateUpdateRequest): Promise<ApiResponse<Template>>;
```

Inputs: id: string; request: TemplateUpdateRequest.

```ts
const result = instance.update(id, request);
```

## TemplatesModule.delete

Evidence: `dist/src/notification/templates.d.ts:31`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
```

Inputs: id: string.

```ts
const result = instance.delete(id);
```

## TemplatesModule.preview

Evidence: `dist/src/notification/templates.d.ts:42`; [exact signature](api/notification/templates.md), [domain guide](notifications.md).

```ts
preview(templateId: string, recipientId: string, context?: Record<string, unknown>): Promise<ApiResponse<NotificationSendResult>>;
```

Inputs: templateId: string; recipientId: string; context: Record<string, unknown>.

```ts
const result = instance.preview(templateId, recipientId, context);
```

## TimeoutError.constructor

Evidence: `dist/src/realtime/errors.d.ts:31`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new TimeoutError(message, details);
```

## TokensModule.constructor

Evidence: `dist/src/auth/tokens.d.ts:13`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new TokensModule(client);
```

## TokensModule.setAccessToken

Evidence: `dist/src/auth/tokens.d.ts:14`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
setAccessToken(token: string): void;
```

Inputs: token: string.

```ts
const result = instance.setAccessToken(token);
```

## TokensModule.getAccessToken

Evidence: `dist/src/auth/tokens.d.ts:15`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
getAccessToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getAccessToken();
```

## TokensModule.clearAccessToken

Evidence: `dist/src/auth/tokens.d.ts:16`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
clearAccessToken(): void;
```

Inputs: none.

```ts
const result = instance.clearAccessToken();
```

## TokensModule.setRefreshToken

Evidence: `dist/src/auth/tokens.d.ts:17`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
setRefreshToken(token: string): void;
```

Inputs: token: string.

```ts
const result = instance.setRefreshToken(token);
```

## TokensModule.getRefreshToken

Evidence: `dist/src/auth/tokens.d.ts:18`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
getRefreshToken(): string | undefined;
```

Inputs: none.

```ts
const result = instance.getRefreshToken();
```

## TokensModule.clearRefreshToken

Evidence: `dist/src/auth/tokens.d.ts:19`; [exact signature](api/auth/tokens.md), [domain guide](authentication.md).

```ts
clearRefreshToken(): void;
```

Inputs: none.

```ts
const result = instance.clearRefreshToken();
```

## TriggerError.constructor

Evidence: `dist/src/notification/errors.d.ts:46`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new TriggerError(message, status, details);
```

## TriggerModule.constructor

Evidence: `dist/src/notification/trigger.d.ts:17`; [exact signature](api/notification/trigger.md), [domain guide](notifications.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new TriggerModule(client);
```

## TriggerModule.trigger

Evidence: `dist/src/notification/trigger.d.ts:18`; [exact signature](api/notification/trigger.md), [domain guide](notifications.md).

```ts
trigger(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
```

Inputs: request: TriggerRequest.

```ts
const result = instance.trigger(request);
```

## TrustedKeyRequiredError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:136`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new TrustedKeyRequiredError(message, details);
```

## UnsupportedOperationError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:44`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message: string);
```

Inputs: message: string.

```ts
const instance = new UnsupportedOperationError(message);
```

## UploadError.constructor

Evidence: `dist/src/storage/errors.d.ts:26`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
constructor(message?: string, status?: number, details?: unknown);
```

Inputs: message: string; status: number; details: unknown.

```ts
const instance = new UploadError(message, status, details);
```

## UploadService.constructor

Evidence: `dist/src/storage/upload.d.ts:17`; [exact signature](api/storage/upload.md), [domain guide](storage.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new UploadService(client);
```

## UploadService.upload

Evidence: `dist/src/storage/upload.d.ts:18`; [exact signature](api/storage/upload.md), [domain guide](storage.md).

```ts
upload(file: UploadableFile, options: UploadFileOptions): Promise<ApiResponse<StorageFile>>;
```

Inputs: file: UploadableFile; options: UploadFileOptions.

```ts
const result = instance.upload(file, options);
```

## UsageModule.constructor

Evidence: `dist/src/media/usage.d.ts:7`; [exact signature](api/media/usage.md), [domain guide](media.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new UsageModule(client);
```

## UsageModule.get

Evidence: `dist/src/media/usage.d.ts:9`; [exact signature](api/media/usage.md), [domain guide](media.md).

```ts
get(days?: number): Promise<DailyUsageResult>;
```

Inputs: days: number.

```ts
const result = instance.get(days);
```

## UserModule.constructor

Evidence: `dist/src/auth/user.d.ts:25`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
constructor(client: HttpClient);
```

Inputs: client: HttpClient.

```ts
const instance = new UserModule(client);
```

## UserModule.list

Evidence: `dist/src/auth/user.d.ts:27`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
list(query?: ListUsersQuery): Promise<ApiResponse<UserListResult>>;
```

Inputs: query: ListUsersQuery.

```ts
const result = instance.list(query);
```

## UserModule.get

Evidence: `dist/src/auth/user.d.ts:29`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
get(id: string): Promise<ApiResponse<AuthUser>>;
```

Inputs: id: string.

```ts
const result = instance.get(id);
```

## UserModule.update

Evidence: `dist/src/auth/user.d.ts:31`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
update(id: string, body: UpdateProfileRequest): Promise<ApiResponse<AuthUser>>;
```

Inputs: id: string; body: UpdateProfileRequest.

```ts
const result = instance.update(id, body);
```

## UserModule.delete

Evidence: `dist/src/auth/user.d.ts:33`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
delete(id: string): Promise<ApiResponse<null>>;
```

Inputs: id: string.

```ts
const result = instance.delete(id);
```

## UserModule.disable

Evidence: `dist/src/auth/user.d.ts:35`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
disable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
```

Inputs: userId: string.

```ts
const result = instance.disable(userId);
```

## UserModule.enable

Evidence: `dist/src/auth/user.d.ts:37`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
enable(userId: string): Promise<ApiResponse<DisabledUserResult>>;
```

Inputs: userId: string.

```ts
const result = instance.enable(userId);
```

## UserModule.create

Evidence: `dist/src/auth/user.d.ts:47`; [exact signature](api/auth/user.md), [domain guide](authentication.md).

```ts
create(body: CreateUserRequest): Promise<ApiResponse<AuthUser>>;
```

Inputs: body: CreateUserRequest.

```ts
const result = instance.create(body);
```

## UserTokenRequiredError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:143`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message?: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new UserTokenRequiredError(message, details);
```

## ValidationError.constructor

Evidence: `dist/src/errors/SupersoError.d.ts:49`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
constructor(message: string, details?: unknown, status?: 400 | 422);
```

Inputs: message: string; details: unknown; status: 400 | 422.

```ts
const instance = new ValidationError(message, details, status);
```

## VoiceRoomError.constructor

Evidence: `dist/src/media/errors.d.ts:54`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, status?: number, code?: string, details?: unknown, original?: SupersoError);
```

Inputs: message: string; status: number; code: string; details: unknown; original: SupersoError.

```ts
const instance = new VoiceRoomError(message, status, code, details, original);
```

## VoiceRoomsModule.constructor

Evidence: `dist/src/media/voice-rooms.d.ts:24`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new VoiceRoomsModule(client, tokens);
```

## VoiceRoomsModule.list

Evidence: `dist/src/media/voice-rooms.d.ts:26`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
list(params?: ListVoiceRoomsParams): Promise<ListVoiceRoomsResult>;
```

Inputs: params: ListVoiceRoomsParams.

```ts
const result = instance.list(params);
```

## VoiceRoomsModule.create

Evidence: `dist/src/media/voice-rooms.d.ts:28`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
create(request: CreateVoiceRoomRequest): Promise<VoiceRoom>;
```

Inputs: request: CreateVoiceRoomRequest.

```ts
const result = instance.create(request);
```

## VoiceRoomsModule.get

Evidence: `dist/src/media/voice-rooms.d.ts:30`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
get(roomId: string): Promise<VoiceRoom>;
```

Inputs: roomId: string.

```ts
const result = instance.get(roomId);
```

## VoiceRoomsModule.update

Evidence: `dist/src/media/voice-rooms.d.ts:32`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
update(roomId: string, request: UpdateVoiceRoomRequest): Promise<VoiceRoom>;
```

Inputs: roomId: string; request: UpdateVoiceRoomRequest.

```ts
const result = instance.update(roomId, request);
```

## VoiceRoomsModule.start

Evidence: `dist/src/media/voice-rooms.d.ts:34`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
start(roomId: string): Promise<VoiceRoom>;
```

Inputs: roomId: string.

```ts
const result = instance.start(roomId);
```

## VoiceRoomsModule.end

Evidence: `dist/src/media/voice-rooms.d.ts:36`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
end(roomId: string): Promise<VoiceRoom>;
```

Inputs: roomId: string.

```ts
const result = instance.end(roomId);
```

## VoiceRoomsModule.transferHost

Evidence: `dist/src/media/voice-rooms.d.ts:38`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
transferHost(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.transferHost(roomId, participantId);
```

## VoiceRoomsModule.join

Evidence: `dist/src/media/voice-rooms.d.ts:40`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
join(roomId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
```

Inputs: roomId: string; request: JoinSessionRequest; options: JoinOptions.

```ts
const result = instance.join(roomId, request, options);
```

## VoiceRoomsModule.participants

Evidence: `dist/src/media/voice-rooms.d.ts:42`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
participants(roomId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
```

Inputs: roomId: string; params: ListParticipantsParams.

```ts
const result = instance.participants(roomId, params);
```

## VoiceRoomsModule.raiseHand

Evidence: `dist/src/media/voice-rooms.d.ts:46`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
raiseHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.raiseHand(roomId, participantId, options);
```

## VoiceRoomsModule.lowerHand

Evidence: `dist/src/media/voice-rooms.d.ts:48`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
lowerHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string; options: ParticipantCallOptions.

```ts
const result = instance.lowerHand(roomId, participantId, options);
```

## VoiceRoomsModule.promote

Evidence: `dist/src/media/voice-rooms.d.ts:50`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
promote(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.promote(roomId, participantId);
```

## VoiceRoomsModule.demote

Evidence: `dist/src/media/voice-rooms.d.ts:52`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
demote(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.demote(roomId, participantId);
```

## VoiceRoomsModule.mute

Evidence: `dist/src/media/voice-rooms.d.ts:54`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
mute(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.mute(roomId, participantId);
```

## VoiceRoomsModule.unmute

Evidence: `dist/src/media/voice-rooms.d.ts:56`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
unmute(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.unmute(roomId, participantId);
```

## VoiceRoomsModule.acceptHand

Evidence: `dist/src/media/voice-rooms.d.ts:58`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
acceptHand(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.acceptHand(roomId, participantId);
```

## VoiceRoomsModule.rejectHand

Evidence: `dist/src/media/voice-rooms.d.ts:60`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
rejectHand(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.rejectHand(roomId, participantId);
```

## VoiceRoomsModule.addModerator

Evidence: `dist/src/media/voice-rooms.d.ts:62`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
addModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.addModerator(roomId, participantId);
```

## VoiceRoomsModule.removeModerator

Evidence: `dist/src/media/voice-rooms.d.ts:64`; [exact signature](api/media/voice-rooms.md), [domain guide](media.md).

```ts
removeModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
```

Inputs: roomId: string; participantId: string.

```ts
const result = instance.removeModerator(roomId, participantId);
```

## WaitingRoomModule.constructor

Evidence: `dist/src/media/waiting-room.d.ts:22`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens: ParticipantTokenStore);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore.

```ts
const instance = new WaitingRoomModule(client, tokens);
```

## WaitingRoomModule.queue

Evidence: `dist/src/media/waiting-room.d.ts:24`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
queue(sessionId: string): Promise<WaitingRoomQueue>;
```

Inputs: sessionId: string.

```ts
const result = instance.queue(sessionId);
```

## WaitingRoomModule.status

Evidence: `dist/src/media/waiting-room.d.ts:30`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
status(sessionId: string, entryId: string, options?: ParticipantCallOptions): Promise<WaitingRoomEntry>;
```

Inputs: sessionId: string; entryId: string; options: ParticipantCallOptions.

```ts
const result = instance.status(sessionId, entryId, options);
```

## WaitingRoomModule.admitAll

Evidence: `dist/src/media/waiting-room.d.ts:32`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
admitAll(sessionId: string): Promise<AdmitAllResult>;
```

Inputs: sessionId: string.

```ts
const result = instance.admitAll(sessionId);
```

## WaitingRoomModule.admit

Evidence: `dist/src/media/waiting-room.d.ts:34`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
admit(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
```

Inputs: sessionId: string; entryId: string; request: WaitingRoomDecisionRequest.

```ts
const result = instance.admit(sessionId, entryId, request);
```

## WaitingRoomModule.reject

Evidence: `dist/src/media/waiting-room.d.ts:36`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
reject(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
```

Inputs: sessionId: string; entryId: string; request: WaitingRoomDecisionRequest.

```ts
const result = instance.reject(sessionId, entryId, request);
```

## WaitingRoomModule.ban

Evidence: `dist/src/media/waiting-room.d.ts:38`; [exact signature](api/media/waiting-room.md), [domain guide](media.md).

```ts
ban(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
```

Inputs: sessionId: string; entryId: string; request: WaitingRoomDecisionRequest.

```ts
const result = instance.ban(sessionId, entryId, request);
```

## WebhookError.constructor

Evidence: `dist/src/payment/errors.d.ts:85`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
constructor(message: string, details?: unknown);
```

Inputs: message: string; details: unknown.

```ts
const instance = new WebhookError(message, details);
```

## WebSocketError.constructor

Evidence: `dist/src/media/errors.d.ts:58`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
constructor(message: string, code?: string, details?: unknown);
```

Inputs: message: string; code: string; details: unknown.

```ts
const instance = new WebSocketError(message, code, details);
```

## WebSocketModule.constructor

Evidence: `dist/src/media/websocket.d.ts:51`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
constructor(client: HttpClient, tokens?: ParticipantTokenStore, tuning?: MediaConnectionTuning);
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore; tuning: MediaConnectionTuning.

```ts
const instance = new WebSocketModule(client, tokens, tuning);
```

## WebSocketModule.connect

Evidence: `dist/src/media/websocket.d.ts:53`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
connect(sessionId: string, roleOrOptions: SignalingRole | MediaConnectOptions): Promise<void>;
```

Inputs: sessionId: string; roleOrOptions: SignalingRole | MediaConnectOptions.

```ts
const result = instance.connect(sessionId, roleOrOptions);
```

## WebSocketModule.disconnect

Evidence: `dist/src/media/websocket.d.ts:55`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
disconnect(): void;
```

Inputs: none.

```ts
const result = instance.disconnect();
```

## WebSocketModule.restartIce

Evidence: `dist/src/media/websocket.d.ts:57`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
restartIce(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.restartIce();
```

## WebSocketModule.isConnected

Evidence: `dist/src/media/websocket.d.ts:58`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
isConnected(): boolean;
```

Inputs: none.

```ts
const result = instance.isConnected();
```

## WebSocketModule.info

Evidence: `dist/src/media/websocket.d.ts:60`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
info(): MediaConnectionInfo;
```

Inputs: none.

```ts
const result = instance.info();
```

## WebSocketModule.mediaConstraints

Evidence: `dist/src/media/websocket.d.ts:62`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
mediaConstraints(): MediaConstraints | undefined;
```

Inputs: none.

```ts
const result = instance.mediaConstraints();
```

## WebSocketModule.sendOffer

Evidence: `dist/src/media/websocket.d.ts:63`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
sendOffer(sdp: string): void;
```

Inputs: sdp: string.

```ts
const result = instance.sendOffer(sdp);
```

## WebSocketModule.sendAnswer

Evidence: `dist/src/media/websocket.d.ts:64`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
sendAnswer(sdp: string): void;
```

Inputs: sdp: string.

```ts
const result = instance.sendAnswer(sdp);
```

## WebSocketModule.sendIceCandidate

Evidence: `dist/src/media/websocket.d.ts:65`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
sendIceCandidate(candidate: IceCandidatePayload): void;
```

Inputs: candidate: IceCandidatePayload.

```ts
const result = instance.sendIceCandidate(candidate);
```

## WebSocketModule.sendTrackInfo

Evidence: `dist/src/media/websocket.d.ts:67`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
sendTrackInfo(trackId: string, source: TrackLabelSource): void;
```

Inputs: trackId: string; source: TrackLabelSource.

```ts
const result = instance.sendTrackInfo(trackId, source);
```

## WebSocketModule.onOpen

Evidence: `dist/src/media/websocket.d.ts:68`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onOpen(handler: () => void): MediaUnsubscribe;
```

Inputs: handler: () => void.

```ts
const result = instance.onOpen(handler);
```

## WebSocketModule.onReady

Evidence: `dist/src/media/websocket.d.ts:70`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onReady(handler: (payload: MediaConnectionEventMap['ready']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['ready']) => void.

```ts
const result = instance.onReady(handler);
```

## WebSocketModule.onClose

Evidence: `dist/src/media/websocket.d.ts:71`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onClose(handler: (info: MediaConnectionEventMap['close']) => void): MediaUnsubscribe;
```

Inputs: handler: (info: MediaConnectionEventMap['close']) => void.

```ts
const result = instance.onClose(handler);
```

## WebSocketModule.onError

Evidence: `dist/src/media/websocket.d.ts:72`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onError(handler: (error: MediaConnectionEventMap['error']) => void): MediaUnsubscribe;
```

Inputs: handler: (error: MediaConnectionEventMap['error']) => void.

```ts
const result = instance.onError(handler);
```

## WebSocketModule.onDisconnect

Evidence: `dist/src/media/websocket.d.ts:74`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onDisconnect(handler: (payload: MediaConnectionEventMap['disconnect']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['disconnect']) => void.

```ts
const result = instance.onDisconnect(handler);
```

## WebSocketModule.onTerminated

Evidence: `dist/src/media/websocket.d.ts:76`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onTerminated(handler: (payload: MediaConnectionEventMap['terminated']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['terminated']) => void.

```ts
const result = instance.onTerminated(handler);
```

## WebSocketModule.onReconnecting

Evidence: `dist/src/media/websocket.d.ts:77`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onReconnecting(handler: (info: MediaConnectionEventMap['reconnecting']) => void): MediaUnsubscribe;
```

Inputs: handler: (info: MediaConnectionEventMap['reconnecting']) => void.

```ts
const result = instance.onReconnecting(handler);
```

## WebSocketModule.onReconnected

Evidence: `dist/src/media/websocket.d.ts:78`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onReconnected(handler: () => void): MediaUnsubscribe;
```

Inputs: handler: () => void.

```ts
const result = instance.onReconnected(handler);
```

## WebSocketModule.onReconnectFailed

Evidence: `dist/src/media/websocket.d.ts:79`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onReconnectFailed(handler: (info: MediaConnectionEventMap['reconnect_failed']) => void): MediaUnsubscribe;
```

Inputs: handler: (info: MediaConnectionEventMap['reconnect_failed']) => void.

```ts
const result = instance.onReconnectFailed(handler);
```

## WebSocketModule.onAuthMissing

Evidence: `dist/src/media/websocket.d.ts:80`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onAuthMissing(handler: (info: MediaConnectionEventMap['auth_missing']) => void): MediaUnsubscribe;
```

Inputs: handler: (info: MediaConnectionEventMap['auth_missing']) => void.

```ts
const result = instance.onAuthMissing(handler);
```

## WebSocketModule.onOffer

Evidence: `dist/src/media/websocket.d.ts:81`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onOffer(handler: (payload: MediaConnectionEventMap['offer']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['offer']) => void.

```ts
const result = instance.onOffer(handler);
```

## WebSocketModule.onAnswer

Evidence: `dist/src/media/websocket.d.ts:82`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onAnswer(handler: (payload: MediaConnectionEventMap['answer']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['answer']) => void.

```ts
const result = instance.onAnswer(handler);
```

## WebSocketModule.onIceCandidate

Evidence: `dist/src/media/websocket.d.ts:83`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
onIceCandidate(handler: (payload: MediaConnectionEventMap['ice_candidate']) => void): MediaUnsubscribe;
```

Inputs: handler: (payload: MediaConnectionEventMap['ice_candidate']) => void.

```ts
const result = instance.onIceCandidate(handler);
```

## buildChatRequestBody

Evidence: `dist/src/ai/client.d.ts:11`; [exact signature](api/ai/client.md), [domain guide](ai-gateways.md).

```ts
export declare function buildChatRequestBody(params: {
    messages: ChatRequestBody['messages'];
    provider?: string;
    model?: string;
    temperature?: number;
    maxTokens?: number;
    stream?: boolean;
    userId?: string;
}): ChatRequestBody;
```

Inputs: params: {
    messages: ChatRequestBody['messages'];
    provider?: string;
    model?: string;
    temperature?: number;
    maxTokens?: number;
    stream?: boolean;
    userId?: string;
}.

```ts
const result = buildChatRequestBody(params);
```

## buildUploadFormData

Evidence: `dist/src/storage/multipart.d.ts:32`; [exact signature](api/storage/multipart.md), [domain guide](storage.md).

```ts
export declare function buildUploadFormData(file: UploadableFile, options: UploadFileOptions): FormData;
```

Inputs: file: UploadableFile; options: UploadFileOptions.

```ts
const result = buildUploadFormData(file, options);
```

## bulkUpsert

Evidence: `dist/src/database/batch.d.ts:45`; [exact signature](api/database/batch.md), [domain guide](database.md).

```ts
export declare function bulkUpsert(client: HttpClient, collection: string, documents: DatabaseBulkUpsertItem[]): Promise<ApiResponse<DatabaseBatchResult>>;
```

Inputs: client: HttpClient; collection: string; documents: DatabaseBulkUpsertItem[].

```ts
const result = bulkUpsert(client, collection, documents);
```

## cameraServerState

Evidence: `dist/src/media/controls.d.ts:175`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
export declare function cameraServerState(p: MediaParticipant): MediaServerState;
```

Inputs: p: MediaParticipant.

```ts
const result = cameraServerState(p);
```

## cancel

Evidence: `dist/src/payment/cancel.d.ts:10`; [exact signature](api/payment/cancel.md), [domain guide](payment-gateways.md).

```ts
export declare function cancel(client: HttpClient, request: CancelRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; request: CancelRequest; options: CallOptions.

```ts
const result = cancel(client, request, options);
```

## candidateOf

Evidence: `dist/src/media/signaling.d.ts:88`; [exact signature](api/media/signaling.md), [domain guide](media.md).

```ts
export declare function candidateOf(frame: SignalingIceFrame): IceCandidatePayload | undefined;
```

Inputs: frame: SignalingIceFrame.

```ts
const result = candidateOf(frame);
```

## commit

Evidence: `dist/src/payment/commit.d.ts:10`; [exact signature](api/payment/commit.md), [domain guide](payment-gateways.md).

```ts
export declare function commit(client: HttpClient, request: CommitRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; request: CommitRequest; options: CallOptions.

```ts
const result = commit(client, request, options);
```

## createChatModule

Evidence: `dist/src/ai/chat.d.ts:16`; [exact signature](api/ai/chat.md), [domain guide](ai-gateways.md).

```ts
export declare function createChatModule(client: HttpClient): IChatModule;
```

Inputs: client: HttpClient.

```ts
const result = createChatModule(client);
```

## createDatabaseChannels

Evidence: `dist/src/realtime/channels.d.ts:62`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
export declare function createDatabaseChannels(channels: ChannelsModule, emitter: IRealtimeEventEmitter): DatabaseChannels;
```

Inputs: channels: ChannelsModule; emitter: IRealtimeEventEmitter.

```ts
const result = createDatabaseChannels(channels, emitter);
```

## createMediaSocket

Evidence: `dist/src/media/websocket.d.ts:40`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
export declare function createMediaSocket(url: string): MediaSocketLike;
```

Inputs: url: string.

```ts
const result = createMediaSocket(url);
```

## createPkcePair

Evidence: `dist/src/auth/pkce.d.ts:14`; [exact signature](api/auth/pkce.md), [domain guide](authentication.md).

```ts
export declare function createPkcePair(): Promise<PkcePair>;
```

Inputs: none.

```ts
const result = createPkcePair();
```

## createWebSocket

Evidence: `dist/src/realtime/websocket.d.ts:34`; [exact signature](api/realtime/websocket.md), [domain guide](realtime.md).

```ts
export declare function createWebSocket(url: string): WebSocketLike;
```

Inputs: url: string.

```ts
const result = createWebSocket(url);
```

## decodeMessage

Evidence: `dist/src/realtime/protocol.d.ts:106`; [exact signature](api/realtime/protocol.md), [domain guide](realtime.md).

```ts
export declare function decodeMessage(raw: string): OutboundMessage;
```

Inputs: raw: string.

```ts
const result = decodeMessage(raw);
```

## decodeSignalingMessage

Evidence: `dist/src/media/signaling.d.ts:84`; [exact signature](api/media/signaling.md), [domain guide](media.md).

```ts
export declare function decodeSignalingMessage(raw: string): ServerSignalingMessage;
```

Inputs: raw: string.

```ts
const result = decodeSignalingMessage(raw);
```

## documentReference

Evidence: `dist/src/database/references.d.ts:14`; [exact signature](api/database/references.md), [domain guide](database.md).

```ts
export declare function documentReference(collection: string, docId: string): DatabaseDocumentReference;
```

Inputs: collection: string; docId: string.

```ts
const result = documentReference(collection, docId);
```

## encodeMessage

Evidence: `dist/src/realtime/protocol.d.ts:99`; [exact signature](api/realtime/protocol.md), [domain guide](realtime.md).

```ts
export declare function encodeMessage(message: InboundMessage): string;
```

Inputs: message: InboundMessage.

```ts
const result = encodeMessage(message);
```

## encodeSignalingMessage

Evidence: `dist/src/media/signaling.d.ts:83`; [exact signature](api/media/signaling.md), [domain guide](media.md).

```ts
export declare function encodeSignalingMessage(message: ClientSignalingMessage): string;
```

Inputs: message: ClientSignalingMessage.

```ts
const result = encodeSignalingMessage(message);
```

## errorFromResponse

Evidence: `dist/src/errors/SupersoError.d.ts:167`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
export declare function errorFromResponse(status: number, message: string, details?: unknown): SupersoError;
```

Inputs: status: number; message: string; details: unknown.

```ts
const result = errorFromResponse(status, message, details);
```

## executeCount

Evidence: `dist/src/database/queries.d.ts:28`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
export declare function executeCount(client: HttpClient, query: Omit<DatabaseQuery, 'count'>): Promise<ApiResponse<DatabaseCountResult>>;
```

Inputs: client: HttpClient; query: Omit<DatabaseQuery, 'count'>.

```ts
const result = executeCount(client, query);
```

## executeExists

Evidence: `dist/src/database/queries.d.ts:38`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
export declare function executeExists(client: HttpClient, query: Omit<DatabaseQuery, 'count'>): Promise<ApiResponse<DatabaseExistsResult>>;
```

Inputs: client: HttpClient; query: Omit<DatabaseQuery, 'count'>.

```ts
const result = executeExists(client, query);
```

## executeQuery

Evidence: `dist/src/database/queries.d.ts:12`; [exact signature](api/database/queries.md), [domain guide](database.md).

```ts
export declare function executeQuery(client: HttpClient, query: DatabaseQuery): Promise<ApiResponse<DatabasePage<DatabaseDocument>>>;
```

Inputs: client: HttpClient; query: DatabaseQuery.

```ts
const result = executeQuery(client, query);
```

## extractMediaCode

Evidence: `dist/src/media/errors.d.ts:84`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
export declare function extractMediaCode(details: unknown): string | undefined;
```

Inputs: details: unknown.

```ts
const result = extractMediaCode(details);
```

## generateRequestId

Evidence: `dist/src/realtime/messages.d.ts:4`; [exact signature](api/realtime/messages.md), [domain guide](realtime.md).

```ts
export declare function generateRequestId(prefix?: string): string;
```

Inputs: prefix: string.

```ts
const result = generateRequestId(prefix);
```

## hostMuteServerState

Evidence: `dist/src/media/controls.d.ts:179`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
export declare function hostMuteServerState(p: MediaParticipant): MediaServerState;
```

Inputs: p: MediaParticipant.

```ts
const result = hostMuteServerState(p);
```

## increment

Evidence: `dist/src/database/converters.d.ts:21`; [exact signature](api/database/converters.md), [domain guide](database.md).

```ts
export declare function increment(n: number): DatabaseIncrement;
```

Inputs: n: number.

```ts
const result = increment(n);
```

## inferChannelType

Evidence: `dist/src/realtime/types.d.ts:44`; [exact signature](api/realtime/types.md), [domain guide](realtime.md).

```ts
export declare function inferChannelType(channel: string): RealtimeChannelType;
```

Inputs: channel: string.

```ts
const result = inferChannelType(channel);
```

## isAuthorizationPolicyError

Evidence: `dist/src/errors/SupersoError.d.ts:160`; [exact signature](api/errors/SupersoError.md), [domain guide](core-architecture.md).

```ts
export declare function isAuthorizationPolicyError(err: unknown): err is SupersoError;
```

Inputs: err: unknown.

```ts
const result = isAuthorizationPolicyError(err);
```

## isBrowserRuntime

Evidence: `dist/src/storage/multipart.d.ts:24`; [exact signature](api/storage/multipart.md), [domain guide](storage.md).

```ts
export declare function isBrowserRuntime(): boolean;
```

Inputs: none.

```ts
const result = isBrowserRuntime();
```

## isMediaError

Evidence: `dist/src/media/errors.d.ts:92`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
export declare function isMediaError(err: unknown, code?: MediaErrorCode | MediaDisconnectCode): err is MediaError;
```

Inputs: err: unknown; code: MediaErrorCode | MediaDisconnectCode.

```ts
const result = isMediaError(err, code);
```

## joinAndStore

Evidence: `dist/src/media/sessions.d.ts:13`; [exact signature](api/media/sessions.md), [domain guide](media.md).

```ts
export declare function joinAndStore(client: HttpClient, tokens: ParticipantTokenStore, path: string, sessionId: string, request: JoinSessionRequest | undefined, options: JoinOptions | undefined, context: 'default' | 'voice'): Promise<MediaJoinResult>;
```

Inputs: client: HttpClient; tokens: ParticipantTokenStore; path: string; sessionId: string; request: JoinSessionRequest | undefined; options: JoinOptions | undefined; context: 'default' | 'voice'.

```ts
const result = joinAndStore(client, tokens, path, sessionId, request, options, context);
```

## mapDatabaseError

Evidence: `dist/src/database/errors.d.ts:62`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
export declare function mapDatabaseError(err: unknown): SupersoError;
```

Inputs: err: unknown.

```ts
const result = mapDatabaseError(err);
```

## mapRealtimeErrorFrame

Evidence: `dist/src/realtime/errors.d.ts:41`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
export declare function mapRealtimeErrorFrame(frame: ErrorFrame): SupersoError;
```

Inputs: frame: ErrorFrame.

```ts
const result = mapRealtimeErrorFrame(frame);
```

## mapRealtimeRestError

Evidence: `dist/src/realtime/errors.d.ts:49`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
export declare function mapRealtimeRestError(err: unknown): SupersoError;
```

Inputs: err: unknown.

```ts
const result = mapRealtimeRestError(err);
```

## mediaErrorCode

Evidence: `dist/src/media/errors.d.ts:90`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
export declare function mediaErrorCode(err: unknown): string | undefined;
```

Inputs: err: unknown.

```ts
const result = mediaErrorCode(err);
```

## mediaReconnectDecision

Evidence: `dist/src/media/connection.d.ts:57`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
export declare function mediaReconnectDecision(code: string | undefined, role: SignalingRole, reason?: string): MediaReconnectDecision;
```

Inputs: code: string | undefined; role: SignalingRole; reason: string.

```ts
const result = mediaReconnectDecision(code, role, reason);
```

## microphoneServerState

Evidence: `dist/src/media/controls.d.ts:173`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
export declare function microphoneServerState(p: MediaParticipant): MediaServerState;
```

Inputs: p: MediaParticipant.

```ts
const result = microphoneServerState(p);
```

## normalizeBaseUrl

Evidence: `dist/src/config/SupersoConfig.d.ts:77`; [exact signature](api/config/SupersoConfig.md), [domain guide](core-architecture.md).

```ts
export declare function normalizeBaseUrl(input: string): {
    url: string;
    versioned: boolean;
};
```

Inputs: input: string.

```ts
const result = normalizeBaseUrl(input);
```

## normalizeChatResponse

Evidence: `dist/src/ai/client.d.ts:27`; [exact signature](api/ai/client.md), [domain guide](ai-gateways.md).

```ts
export declare function normalizeChatResponse(body: ChatResponseBody): ChatResponse;
```

Inputs: body: ChatResponseBody.

```ts
const result = normalizeChatResponse(body);
```

## normalizeCheckoutSession

Evidence: `dist/src/payment/responses.d.ts:200`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizeCheckoutSession(body: CheckoutSessionBody): CheckoutSession;
```

Inputs: body: CheckoutSessionBody.

```ts
const result = normalizeCheckoutSession(body);
```

## normalizeCustomer

Evidence: `dist/src/payment/responses.d.ts:196`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizeCustomer(body: CustomerBody): Customer;
```

Inputs: body: CustomerBody.

```ts
const result = normalizeCustomer(body);
```

## normalizePaymentIntent

Evidence: `dist/src/payment/responses.d.ts:194`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizePaymentIntent(body: PaymentIntentBody): PaymentIntent;
```

Inputs: body: PaymentIntentBody.

```ts
const result = normalizePaymentIntent(body);
```

## normalizePaymentResult

Evidence: `dist/src/payment/responses.d.ts:131`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizePaymentResult(body: PaymentResultBody): PaymentResult;
```

Inputs: body: PaymentResultBody.

```ts
const result = normalizePaymentResult(body);
```

## normalizeRefund

Evidence: `dist/src/payment/responses.d.ts:202`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizeRefund(body: RefundBody): Refund;
```

Inputs: body: RefundBody.

```ts
const result = normalizeRefund(body);
```

## normalizeSetupIntent

Evidence: `dist/src/payment/responses.d.ts:198`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizeSetupIntent(body: SetupIntentBody): SetupIntent;
```

Inputs: body: SetupIntentBody.

```ts
const result = normalizeSetupIntent(body);
```

## normalizeTransaction

Evidence: `dist/src/payment/responses.d.ts:133`; [exact signature](api/payment/responses.md), [domain guide](payment-gateways.md).

```ts
export declare function normalizeTransaction(body: TransactionBody): Transaction;
```

Inputs: body: TransactionBody.

```ts
const result = normalizeTransaction(body);
```

## parseDocumentReference

Evidence: `dist/src/database/references.d.ts:16`; [exact signature](api/database/references.md), [domain guide](database.md).

```ts
export declare function parseDocumentReference(path: string): DatabaseDocumentReference;
```

Inputs: path: string.

```ts
const result = parseDocumentReference(path);
```

## parseRemoteStreamId

Evidence: `dist/src/media/connection.d.ts:89`; [exact signature](api/media/connection.md), [domain guide](media.md).

```ts
export declare function parseRemoteStreamId(streamId: string | undefined | null): RemoteStreamIdentity | null;
```

Inputs: streamId: string | undefined | null.

```ts
const result = parseRemoteStreamId(streamId);
```

## preauthorize

Evidence: `dist/src/payment/preauthorize.d.ts:11`; [exact signature](api/payment/preauthorize.md), [domain guide](payment-gateways.md).

```ts
export declare function preauthorize(client: HttpClient, request: PreauthorizeRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; request: PreauthorizeRequest; options: CallOptions.

```ts
const result = preauthorize(client, request, options);
```

## purchase

Evidence: `dist/src/payment/purchase.d.ts:10`; [exact signature](api/payment/purchase.md), [domain guide](payment-gateways.md).

```ts
export declare function purchase(client: HttpClient, request: PurchaseRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; request: PurchaseRequest; options: CallOptions.

```ts
const result = purchase(client, request, options);
```

## requireNonEmptyId

Evidence: `dist/src/payment/validators.d.ts:3`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function requireNonEmptyId(value: unknown, field: string): void;
```

Inputs: value: unknown; field: string.

```ts
const result = requireNonEmptyId(value, field);
```

## resolveCloudinaryResourceType

Evidence: `dist/src/storage/cloudinary.d.ts:22`; [exact signature](api/storage/cloudinary.md), [domain guide](storage.md).

```ts
export declare function resolveCloudinaryResourceType(mimeType: string): CloudinaryResourceType;
```

Inputs: mimeType: string.

```ts
const result = resolveCloudinaryResourceType(mimeType);
```

## reversal

Evidence: `dist/src/payment/reversal.d.ts:10`; [exact signature](api/payment/reversal.md), [domain guide](payment-gateways.md).

```ts
export declare function reversal(client: HttpClient, request: ReversalRequest, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; request: ReversalRequest; options: CallOptions.

```ts
const result = reversal(client, request, options);
```

## screenShareServerState

Evidence: `dist/src/media/controls.d.ts:177`; [exact signature](api/media/controls.md), [domain guide](media.md).

```ts
export declare function screenShareServerState(p: MediaParticipant): MediaServerState;
```

Inputs: p: MediaParticipant.

```ts
const result = screenShareServerState(p);
```

## sdpOf

Evidence: `dist/src/media/signaling.d.ts:86`; [exact signature](api/media/signaling.md), [domain guide](media.md).

```ts
export declare function sdpOf(frame: SignalingSdpFrame): SessionDescriptionPayload;
```

Inputs: frame: SignalingSdpFrame.

```ts
const result = sdpOf(frame);
```

## seg

Evidence: `dist/src/media/client.d.ts:9`; [exact signature](api/media/client.md), [domain guide](media.md).

```ts
export declare function seg(value: string): string;
```

Inputs: value: string.

```ts
const result = seg(value);
```

## serverTimestamp

Evidence: `dist/src/database/converters.d.ts:14`; [exact signature](api/database/converters.md), [domain guide](database.md).

```ts
export declare function serverTimestamp(): DatabaseServerTimestamp;
```

Inputs: none.

```ts
const result = serverTimestamp();
```

## sessionParticipantPath

Evidence: `dist/src/media/client.d.ts:13`; [exact signature](api/media/client.md), [domain guide](media.md).

```ts
export declare function sessionParticipantPath(sessionId: string, participantId: string, suffix?: string): string;
```

Inputs: sessionId: string; participantId: string; suffix: string.

```ts
const result = sessionParticipantPath(sessionId, participantId, suffix);
```

## sessionPath

Evidence: `dist/src/media/client.d.ts:11`; [exact signature](api/media/client.md), [domain guide](media.md).

```ts
export declare function sessionPath(sessionId: string, suffix?: string): string;
```

Inputs: sessionId: string; suffix: string.

```ts
const result = sessionPath(sessionId, suffix);
```

## status

Evidence: `dist/src/payment/status.d.ts:12`; [exact signature](api/payment/status.md), [domain guide](payment-gateways.md).

```ts
export declare function status(client: HttpClient, params: StatusLookupParams, options?: CallOptions): Promise<PaymentResult>;
```

Inputs: client: HttpClient; params: StatusLookupParams; options: CallOptions.

```ts
const result = status(client, params, options);
```

## toMediaError

Evidence: `dist/src/media/errors.d.ts:86`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
export declare function toMediaError(err: unknown, context?: MediaErrorContext): unknown;
```

Inputs: err: unknown; context: MediaErrorContext.

```ts
const result = toMediaError(err, context);
```

## toMediaQuery

Evidence: `dist/src/media/client.d.ts:7`; [exact signature](api/media/client.md), [domain guide](media.md).

```ts
export declare function toMediaQuery<T extends object>(params?: T): Record<string, string | number | boolean | undefined> | undefined;
```

Inputs: params: T.

```ts
const result = toMediaQuery(params);
```

## toNotificationQuery

Evidence: `dist/src/notification/client.d.ts:16`; [exact signature](api/notification/client.md), [domain guide](notifications.md).

```ts
export declare function toNotificationQuery<T extends object>(params?: T): Record<string, string | number | boolean> | undefined;
```

Inputs: params: T.

```ts
const result = toNotificationQuery(params);
```

## toPage

Evidence: `dist/src/database/pagination.d.ts:15`; [exact signature](api/database/pagination.md), [domain guide](database.md).

```ts
export declare function toPage<T = Record<string, unknown>>(raw: RawDocumentListResult<T> | DatabaseQueryResult<T>): DatabasePage<DatabaseDocument<T>>;
```

Inputs: raw: RawDocumentListResult<T> | DatabaseQueryResult<T>.

```ts
const result = toPage(raw);
```

## toStorageQuery

Evidence: `dist/src/storage/client.d.ts:9`; [exact signature](api/storage/client.md), [domain guide](storage.md).

```ts
export declare function toStorageQuery<T extends object>(params?: T): Record<string, string | number | boolean> | undefined;
```

Inputs: params: T.

```ts
const result = toStorageQuery(params);
```

## validateBroadcastRequest

Evidence: `dist/src/notification/validators.d.ts:14`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateBroadcastRequest(request: BroadcastRequest): void;
```

Inputs: request: BroadcastRequest.

```ts
const result = validateBroadcastRequest(request);
```

## validateCancelPermissionRequestRequest

Evidence: `dist/src/media/validators.d.ts:6`; [exact signature](api/media/validators.md), [domain guide](media.md).

```ts
export declare function validateCancelPermissionRequestRequest(request: CancelPermissionRequestRequest): void;
```

Inputs: request: CancelPermissionRequestRequest.

```ts
const result = validateCancelPermissionRequestRequest(request);
```

## validateCancelRequest

Evidence: `dist/src/payment/validators.d.ts:8`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCancelRequest(request: CancelRequest): void;
```

Inputs: request: CancelRequest.

```ts
const result = validateCancelRequest(request);
```

## validateCapturePaymentIntentRequest

Evidence: `dist/src/payment/validators.d.ts:13`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCapturePaymentIntentRequest(piId: unknown, request?: CapturePaymentIntentRequest): void;
```

Inputs: piId: unknown; request: CapturePaymentIntentRequest.

```ts
const result = validateCapturePaymentIntentRequest(piId, request);
```

## validateChatMessages

Evidence: `dist/src/ai/validators.d.ts:9`; [exact signature](api/ai/validators.md), [domain guide](ai-gateways.md).

```ts
export declare function validateChatMessages(messages: ChatMessage[]): void;
```

Inputs: messages: ChatMessage[].

```ts
const result = validateChatMessages(messages);
```

## validateCommitRequest

Evidence: `dist/src/payment/validators.d.ts:7`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCommitRequest(request: CommitRequest): void;
```

Inputs: request: CommitRequest.

```ts
const result = validateCommitRequest(request);
```

## validateCreateBucketRequest

Evidence: `dist/src/storage/validators.d.ts:9`; [exact signature](api/storage/validators.md), [domain guide](storage.md).

```ts
export declare function validateCreateBucketRequest(request: CreateBucketRequest): void;
```

Inputs: request: CreateBucketRequest.

```ts
const result = validateCreateBucketRequest(request);
```

## validateCreateCheckoutSessionRequest

Evidence: `dist/src/payment/validators.d.ts:16`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCreateCheckoutSessionRequest(request: CreateCheckoutSessionRequest): void;
```

Inputs: request: CreateCheckoutSessionRequest.

```ts
const result = validateCreateCheckoutSessionRequest(request);
```

## validateCreateCustomerRequest

Evidence: `dist/src/payment/validators.d.ts:14`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCreateCustomerRequest(request: CreateCustomerRequest): void;
```

Inputs: request: CreateCustomerRequest.

```ts
const result = validateCreateCustomerRequest(request);
```

## validateCreateRefundRequest

Evidence: `dist/src/payment/validators.d.ts:17`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCreateRefundRequest(request: CreateRefundRequest): void;
```

Inputs: request: CreateRefundRequest.

```ts
const result = validateCreateRefundRequest(request);
```

## validateCreateSessionRequest

Evidence: `dist/src/media/validators.d.ts:2`; [exact signature](api/media/validators.md), [domain guide](media.md).

```ts
export declare function validateCreateSessionRequest(request: CreateSessionRequest): void;
```

Inputs: request: CreateSessionRequest.

```ts
const result = validateCreateSessionRequest(request);
```

## validateCreateSetupIntentRequest

Evidence: `dist/src/payment/validators.d.ts:15`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateCreateSetupIntentRequest(request: CreateSetupIntentRequest): void;
```

Inputs: request: CreateSetupIntentRequest.

```ts
const result = validateCreateSetupIntentRequest(request);
```

## validateCreateVoiceRoomRequest

Evidence: `dist/src/media/validators.d.ts:3`; [exact signature](api/media/validators.md), [domain guide](media.md).

```ts
export declare function validateCreateVoiceRoomRequest(request: CreateVoiceRoomRequest): void;
```

Inputs: request: CreateVoiceRoomRequest.

```ts
const result = validateCreateVoiceRoomRequest(request);
```

## validateHPPPurchaseRequest

Evidence: `dist/src/payment/validators.d.ts:9`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateHPPPurchaseRequest(request: HPPPurchaseRequest): void;
```

Inputs: request: HPPPurchaseRequest.

```ts
const result = validateHPPPurchaseRequest(request);
```

## validateHPPRefundRequest

Evidence: `dist/src/payment/validators.d.ts:10`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateHPPRefundRequest(request: HPPRefundRequest): void;
```

Inputs: request: HPPRefundRequest.

```ts
const result = validateHPPRefundRequest(request);
```

## validateInitiateUploadRequest

Evidence: `dist/src/storage/validators.d.ts:13`; [exact signature](api/storage/validators.md), [domain guide](storage.md).

```ts
export declare function validateInitiateUploadRequest(request: InitiateUploadRequest): void;
```

Inputs: request: InitiateUploadRequest.

```ts
const result = validateInitiateUploadRequest(request);
```

## validateParticipantId

Evidence: `dist/src/media/validators.d.ts:5`; [exact signature](api/media/validators.md), [domain guide](media.md).

```ts
export declare function validateParticipantId(participantId: string): void;
```

Inputs: participantId: string.

```ts
const result = validateParticipantId(participantId);
```

## validatePaymentIntentRequest

Evidence: `dist/src/payment/validators.d.ts:12`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validatePaymentIntentRequest(request: PaymentIntentRequest): void;
```

Inputs: request: PaymentIntentRequest.

```ts
const result = validatePaymentIntentRequest(request);
```

## validatePreauthorizeRequest

Evidence: `dist/src/payment/validators.d.ts:6`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validatePreauthorizeRequest(request: PreauthorizeRequest): void;
```

Inputs: request: PreauthorizeRequest.

```ts
const result = validatePreauthorizeRequest(request);
```

## validatePurchaseRequest

Evidence: `dist/src/payment/validators.d.ts:4`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validatePurchaseRequest(request: PurchaseRequest): void;
```

Inputs: request: PurchaseRequest.

```ts
const result = validatePurchaseRequest(request);
```

## validateReversalRequest

Evidence: `dist/src/payment/validators.d.ts:5`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateReversalRequest(request: ReversalRequest): void;
```

Inputs: request: ReversalRequest.

```ts
const result = validateReversalRequest(request);
```

## validateSendRequest

Evidence: `dist/src/notification/validators.d.ts:12`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateSendRequest(request: NotificationSendRequest): void;
```

Inputs: request: NotificationSendRequest.

```ts
const result = validateSendRequest(request);
```

## validateStatusLookupParams

Evidence: `dist/src/payment/validators.d.ts:11`; [exact signature](api/payment/validators.md), [domain guide](payment-gateways.md).

```ts
export declare function validateStatusLookupParams(params: StatusLookupParams): void;
```

Inputs: params: StatusLookupParams.

```ts
const result = validateStatusLookupParams(params);
```

## validateTelemetryPayload

Evidence: `dist/src/media/validators.d.ts:4`; [exact signature](api/media/validators.md), [domain guide](media.md).

```ts
export declare function validateTelemetryPayload(payload: TelemetryPayload): void;
```

Inputs: payload: TelemetryPayload.

```ts
const result = validateTelemetryPayload(payload);
```

## validateTemplateCreateRequest

Evidence: `dist/src/notification/validators.d.ts:23`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateTemplateCreateRequest(request: TemplateCreateRequest): void;
```

Inputs: request: TemplateCreateRequest.

```ts
const result = validateTemplateCreateRequest(request);
```

## validateTemplateSlug

Evidence: `dist/src/notification/validators.d.ts:27`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateTemplateSlug(slug: string): void;
```

Inputs: slug: string.

```ts
const result = validateTemplateSlug(slug);
```

## validateTemplateUpdateRequest

Evidence: `dist/src/notification/validators.d.ts:25`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateTemplateUpdateRequest(request: TemplateUpdateRequest): void;
```

Inputs: request: TemplateUpdateRequest.

```ts
const result = validateTemplateUpdateRequest(request);
```

## validateTriggerRequest

Evidence: `dist/src/notification/validators.d.ts:16`; [exact signature](api/notification/validators.md), [domain guide](notifications.md).

```ts
export declare function validateTriggerRequest(request: TriggerRequest): void;
```

Inputs: request: TriggerRequest.

```ts
const result = validateTriggerRequest(request);
```

## validateUploadFileOptions

Evidence: `dist/src/storage/validators.d.ts:11`; [exact signature](api/storage/validators.md), [domain guide](storage.md).

```ts
export declare function validateUploadFileOptions(options: UploadFileOptions): void;
```

Inputs: options: UploadFileOptions.

```ts
const result = validateUploadFileOptions(options);
```

## verifyMediaMembership

Evidence: `dist/src/media/e2ee.d.ts:47`; [exact signature](api/media/e2ee.md), [domain guide](media.md).

```ts
export declare function verifyMediaMembership(row: E2EEKeyResponse, trustedIssuer: Uint8Array, expected: {
    project: string;
    session: string;
    participant: string;
    epoch: number;
}): Promise<boolean>;
```

Inputs: row: E2EEKeyResponse; trustedIssuer: Uint8Array; expected: {
    project: string;
    session: string;
    participant: string;
    epoch: number;
}.

```ts
const result = verifyMediaMembership(row, trustedIssuer, expected);
```

## voiceRoomPath

Evidence: `dist/src/media/client.d.ts:15`; [exact signature](api/media/client.md), [domain guide](media.md).

```ts
export declare function voiceRoomPath(roomId: string, suffix?: string): string;
```

Inputs: roomId: string; suffix: string.

```ts
const result = voiceRoomPath(roomId, suffix);
```

## withAIErrors

Evidence: `dist/src/ai/errors.d.ts:55`; [exact signature](api/ai/errors.md), [domain guide](ai-gateways.md).

```ts
export declare function withAIErrors<T>(fn: () => Promise<T>): Promise<T>;
```

Inputs: fn: () => Promise<T>.

```ts
const result = withAIErrors(fn);
```

## withDatabaseErrors

Evidence: `dist/src/database/errors.d.ts:64`; [exact signature](api/database/errors.md), [domain guide](database.md).

```ts
export declare function withDatabaseErrors<T>(operation: () => Promise<T>): Promise<T>;
```

Inputs: operation: () => Promise<T>.

```ts
const result = withDatabaseErrors(operation);
```

## withMediaErrors

Evidence: `dist/src/media/errors.d.ts:88`; [exact signature](api/media/errors.md), [domain guide](media.md).

```ts
export declare function withMediaErrors<T>(fn: () => Promise<T>, context?: MediaErrorContext): Promise<T>;
```

Inputs: fn: () => Promise<T>; context: MediaErrorContext.

```ts
const result = withMediaErrors(fn, context);
```

## withNotificationErrors

Evidence: `dist/src/notification/errors.d.ts:71`; [exact signature](api/notification/errors.md), [domain guide](notifications.md).

```ts
export declare function withNotificationErrors<T>(operation: () => Promise<T>, ErrorClass: NotificationErrorConstructor): Promise<T>;
```

Inputs: operation: () => Promise<T>; ErrorClass: NotificationErrorConstructor.

```ts
const result = withNotificationErrors(operation, ErrorClass);
```

## withOptionalUserId

Evidence: `dist/src/notification/client.d.ts:22`; [exact signature](api/notification/client.md), [domain guide](notifications.md).

```ts
export declare function withOptionalUserId<T extends {
    user_id?: string;
}>(body: T): T;
```

Inputs: body: T.

```ts
const result = withOptionalUserId(body);
```

## withPaymentErrors

Evidence: `dist/src/payment/errors.d.ts:101`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
export declare function withPaymentErrors<T>(operation: 'purchase' | 'reversal' | 'authorization' | 'gateway' | 'lookup', fn: () => Promise<T>): Promise<T>;
```

Inputs: operation: 'purchase' | 'reversal' | 'authorization' | 'gateway' | 'lookup'; fn: () => Promise<T>.

```ts
const result = withPaymentErrors(operation, fn);
```

## withRealtimeRestErrors

Evidence: `dist/src/realtime/errors.d.ts:51`; [exact signature](api/realtime/errors.md), [domain guide](realtime.md).

```ts
export declare function withRealtimeRestErrors<T>(operation: () => Promise<T>): Promise<T>;
```

Inputs: operation: () => Promise<T>.

```ts
const result = withRealtimeRestErrors(operation);
```

## withStorageErrors

Evidence: `dist/src/storage/errors.d.ts:61`; [exact signature](api/storage/errors.md), [domain guide](storage.md).

```ts
export declare function withStorageErrors<T>(operation: () => Promise<T>, ErrorClass: StorageErrorConstructor): Promise<T>;
```

Inputs: operation: () => Promise<T>; ErrorClass: StorageErrorConstructor.

```ts
const result = withStorageErrors(operation, ErrorClass);
```

## withStripeErrors

Evidence: `dist/src/payment/errors.d.ts:148`; [exact signature](api/payment/errors.md), [domain guide](payment-gateways.md).

```ts
export declare function withStripeErrors<T>(operation: 'gateway' | 'paymentIntent' | 'capture' | 'customer' | 'setupIntent' | 'checkout' | 'refund', fn: () => Promise<T>): Promise<T>;
```

Inputs: operation: 'gateway' | 'paymentIntent' | 'capture' | 'customer' | 'setupIntent' | 'checkout' | 'refund'; fn: () => Promise<T>.

```ts
const result = withStripeErrors(operation, fn);
```

## IChatModule.[signature]

Evidence: `dist/src/ai/interfaces.d.ts:5`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
(request: ChatRequest): Promise<ChatResponse>;
```

Inputs: request: ChatRequest.

```ts
const result = chat(request);
```

## IChatModule.create

Evidence: `dist/src/ai/interfaces.d.ts:6`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
create(request: ChatRequest): Promise<ChatResponse>;
```

Inputs: request: ChatRequest.

```ts
const result = instance.create(request);
```

## IChatModule.complete

Evidence: `dist/src/ai/interfaces.d.ts:7`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
complete(messages: ChatMessage[] | string, options?: CompleteOptions): Promise<ChatResponse>;
```

Inputs: messages: ChatMessage[] | string; options: CompleteOptions.

```ts
const result = instance.complete(messages, options);
```

## IChatModule.session

Evidence: `dist/src/ai/interfaces.d.ts:8`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
session(options?: ConversationOptions): IConversationSession;
```

Inputs: options: ConversationOptions.

```ts
const result = instance.session(options);
```

## IConversationSession.send

Evidence: `dist/src/ai/interfaces.d.ts:12`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
send(content: string, options?: ConversationSendOptions): Promise<string>;
```

Inputs: content: string; options: ConversationSendOptions.

```ts
const result = instance.send(content, options);
```

## IConversationSession.history

Evidence: `dist/src/ai/interfaces.d.ts:13`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
history(): ChatMessage[];
```

Inputs: none.

```ts
const result = instance.history();
```

## IConversationSession.clear

Evidence: `dist/src/ai/interfaces.d.ts:14`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
clear(): void;
```

Inputs: none.

```ts
const result = instance.clear();
```

## IConversationSession.reset

Evidence: `dist/src/ai/interfaces.d.ts:15`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
reset(): void;
```

Inputs: none.

```ts
const result = instance.reset();
```

## IAIProvidersModule.list

Evidence: `dist/src/ai/interfaces.d.ts:24`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
list(): AIProvider[];
```

Inputs: none.

```ts
const result = instance.list();
```

## IAIProvidersModule.get

Evidence: `dist/src/ai/interfaces.d.ts:25`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
get(provider: string): AIProvider;
```

Inputs: provider: string.

```ts
const result = instance.get(provider);
```

## IAIProvidersModule.supports

Evidence: `dist/src/ai/interfaces.d.ts:26`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
supports(provider: string): boolean;
```

Inputs: provider: string.

```ts
const result = instance.supports(provider);
```

## IAIProvidersModule.exists

Evidence: `dist/src/ai/interfaces.d.ts:27`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
exists(provider: string): boolean;
```

Inputs: provider: string.

```ts
const result = instance.exists(provider);
```

## IModelsModule.list

Evidence: `dist/src/ai/interfaces.d.ts:31`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
list(): AIModelNotes[];
```

Inputs: none.

```ts
const result = instance.list();
```

## IModelsModule.byProvider

Evidence: `dist/src/ai/interfaces.d.ts:32`; [exact signature](api/ai/interfaces.md), [domain guide](ai-gateways.md).

```ts
byProvider(provider: string): AIModelNotes;
```

Inputs: provider: string.

```ts
const result = instance.byProvider(provider);
```

## DatabaseChannels.collection

Evidence: `dist/src/realtime/channels.d.ts:57`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
collection(name: string): DatabaseChannelHandle;
```

Inputs: name: string.

```ts
const result = instance.collection(name);
```

## DatabaseChannels.document

Evidence: `dist/src/realtime/channels.d.ts:59`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
document(collection: string, docId: string): DatabaseChannelHandle;
```

Inputs: collection: string; docId: string.

```ts
const result = instance.document(collection, docId);
```

## DatabaseChannelHandle.subscribe

Evidence: `dist/src/realtime/channels.d.ts:40`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
subscribe(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.subscribe();
```

## DatabaseChannelHandle.unsubscribe

Evidence: `dist/src/realtime/channels.d.ts:41`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
unsubscribe(): Promise<void>;
```

Inputs: none.

```ts
const result = instance.unsubscribe();
```

## DatabaseChannelHandle.document.created

Evidence: `dist/src/realtime/channels.d.ts:43`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
created(handler: (payload: DatabaseEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseEventPayload) => void.

```ts
const result = instance.document.created(handler);
```

## DatabaseChannelHandle.document.updated

Evidence: `dist/src/realtime/channels.d.ts:44`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
updated(handler: (payload: DatabaseEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseEventPayload) => void.

```ts
const result = instance.document.updated(handler);
```

## DatabaseChannelHandle.document.patched

Evidence: `dist/src/realtime/channels.d.ts:45`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
patched(handler: (payload: DatabaseEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseEventPayload) => void.

```ts
const result = instance.document.patched(handler);
```

## DatabaseChannelHandle.document.deleted

Evidence: `dist/src/realtime/channels.d.ts:46`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
deleted(handler: (payload: DatabaseEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseEventPayload) => void.

```ts
const result = instance.document.deleted(handler);
```

## DatabaseChannelHandle.document.restored

Evidence: `dist/src/realtime/channels.d.ts:47`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
restored(handler: (payload: DatabaseEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseEventPayload) => void.

```ts
const result = instance.document.restored(handler);
```

## DatabaseChannelHandle.collection.created

Evidence: `dist/src/realtime/channels.d.ts:50`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
created(handler: (payload: DatabaseCollectionEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseCollectionEventPayload) => void.

```ts
const result = instance.collection.created(handler);
```

## DatabaseChannelHandle.collection.deleted

Evidence: `dist/src/realtime/channels.d.ts:51`; [exact signature](api/realtime/channels.md), [domain guide](realtime.md).

```ts
deleted(handler: (payload: DatabaseCollectionEventPayload) => void): void;
```

Inputs: handler: (payload: DatabaseCollectionEventPayload) => void.

```ts
const result = instance.collection.deleted(handler);
```

## WebSocketLike.send

Evidence: `dist/src/realtime/websocket.d.ts:23`; [exact signature](api/realtime/websocket.md), [domain guide](realtime.md).

```ts
send(data: string): void;
```

Inputs: data: string.

```ts
const result = instance.send(data);
```

## WebSocketLike.close

Evidence: `dist/src/realtime/websocket.d.ts:24`; [exact signature](api/realtime/websocket.md), [domain guide](realtime.md).

```ts
close(code?: number, reason?: string): void;
```

Inputs: code: number; reason: string.

```ts
const result = instance.close(code, reason);
```

## MediaSocketLike.send

Evidence: `dist/src/media/websocket.d.ts:29`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
send(data: string): void;
```

Inputs: data: string.

```ts
const result = instance.send(data);
```

## MediaSocketLike.close

Evidence: `dist/src/media/websocket.d.ts:30`; [exact signature](api/media/websocket.md), [domain guide](media.md).

```ts
close(code?: number, reason?: string): void;
```

Inputs: code: number; reason: string.

```ts
const result = instance.close(code, reason);
```
