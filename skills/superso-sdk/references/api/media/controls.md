# media: controls

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## cameraServerState

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:175`.

```ts
export declare function cameraServerState(p: MediaParticipant): MediaServerState;
```

## hostMuteServerState

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:179`.

```ts
export declare function hostMuteServerState(p: MediaParticipant): MediaServerState;
```

## MediaControlSnapshot

Root type-only export.

Evidence: `dist/src/media/controls.d.ts:8`.

```ts
export interface MediaControlSnapshot  {
  desired: boolean;
  preference: boolean;
  confirmed: boolean;
  blocked: boolean;
  pending: boolean;
}
```

## MediaServerState

Root type-only export.

Evidence: `dist/src/media/controls.d.ts:3`.

```ts
export interface MediaServerState  {
  value: boolean;
  blocked?: boolean;
}
```

## MediaStateControl

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:32`.

```ts
export declare class MediaStateControl  {
  constructor(opts: MediaStateControlOptions);
  snapshot(): MediaControlSnapshot;
  get isDisposed(): boolean;
  toggle(): Promise<void>;
  set(value: boolean): Promise<void>;
  get currentGeneration(): number;
  adopt(server: MediaServerState, readGeneration?: number): void;
  dispose(): void;
}
```

## MediaStateControlOptions

Root type-only export.

Evidence: `dist/src/media/controls.d.ts:20`.

```ts
export interface MediaStateControlOptions  {
  initial: boolean;
  applyLocal?: (on: boolean) => void;
  send: (value: boolean) => Promise<MediaServerState>;
  onChange?: (s: MediaControlSnapshot) => void;
  onError?: (err: unknown, attempted: boolean) => void;
}
```

## microphoneServerState

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:173`.

```ts
export declare function microphoneServerState(p: MediaParticipant): MediaServerState;
```

## ScreenShareLifecycle

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:138`.

```ts
export declare class ScreenShareLifecycle<T>  {
  readonly confirm: ServerConfirmation;
  readonly control: MediaStateControl;
  constructor(deps: ScreenShareLifecycleDeps<T>);
  get active(): T | null;
  snapshot(): MediaControlSnapshot;
  toggle(): Promise<void>;
  set(v: boolean): Promise<void>;
  beforeRead(): {
        seq: number;
        gen: number;
    };
  observe(serverActive: boolean, read: {
        seq: number;
        gen: number;
    }): void;
  abort(reason: string): void;
  dispose(): void;
}
```

## ScreenShareLifecycleDeps

Root type-only export.

Evidence: `dist/src/media/controls.d.ts:105`.

```ts
export interface ScreenShareLifecycleDeps<T>  {
  capture(): Promise<T>;
  onEnded(capture: T, cb: () => void): void;
  publish(capture: T): Promise<void>;
  unpublish(capture: T): Promise<void>;
  release(capture: T): void;
  context(): unknown;
  requestRead(): void;
  onChange?: (s: MediaControlSnapshot) => void;
  onError?: (err: unknown, attempted: boolean) => void;
  onLog?: (message: string) => void;
}
```

## screenShareServerState

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:177`.

```ts
export declare function screenShareServerState(p: MediaParticipant): MediaServerState;
```

## SerialTask

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:97`.

```ts
export declare class SerialTask  {
  constructor(task: () => Promise<void>);
  run(): Promise<void>;
}
```

## ServerConfirmation

Root runtime export.

Evidence: `dist/src/media/controls.d.ts:77`.

```ts
export declare class ServerConfirmation  {
  nextRead(): number;
  observe(value: boolean, readSeq: number): void;
  wait(want: boolean): Promise<void>;
  get waiting(): boolean;
  abort(reason: Error): void;
}
```
