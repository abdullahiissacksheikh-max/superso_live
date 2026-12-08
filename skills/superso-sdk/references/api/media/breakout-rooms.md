# media: breakout-rooms

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BreakoutRoomsModule

Root runtime export.

Evidence: `dist/src/media/breakout-rooms.d.ts:16`.

```ts
export declare class BreakoutRoomsModule implements IBreakoutRoomsModule  {
  constructor(client: HttpClient);
  list(sessionId: string): Promise<ListBreakoutRoomsResult>;
  get(sessionId: string, roomId: string): Promise<BreakoutRoomWithParticipants>;
  create(sessionId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
  update(sessionId: string, roomId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
  close(sessionId: string, roomId: string): Promise<void>;
  closeAll(sessionId: string): Promise<CloseAllBreakoutRoomsResult>;
  remove(sessionId: string, roomId: string): Promise<void>;
  move(sessionId: string, roomId: string, participantId: string): Promise<BreakoutRoomParticipant>;
  returnToMain(sessionId: string, participantId: string): Promise<void>;
}
```
