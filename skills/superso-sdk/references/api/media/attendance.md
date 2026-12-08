# media: attendance

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AttendanceModule

Root runtime export.

Evidence: `dist/src/media/attendance.d.ts:9`.

```ts
export declare class AttendanceModule implements IAttendanceModule  {
  constructor(client: HttpClient);
  summary(sessionId: string): Promise<AttendanceSummaryResult>;
  events(sessionId: string, params?: MediaPageParams): Promise<AttendanceEventsResult>;
}
```
