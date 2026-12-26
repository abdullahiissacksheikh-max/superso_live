# Migration to superso_flutter_sdk 0.8.0

Additive minor release over 0.7.0.

- **Security:** realtime connection errors and debug logs no longer contain the API key or user token. A failed connect throws `SupersoError` with code `REALTIME_CONNECT_FAILED`, and `disconnect()` returns after one.
- **Storage (new):** `storage.uploads.putPart`, `complete`, `abort` and `storage.file.createToken`; upload `tags` are now sent correctly. See [storage](storage.md).
- **Functions (new, NOT available on superso.live):** see [functions](functions.md).
- **Management library (new, trusted tooling only):** see [management](management.md).
- **Media (NOT available on superso.live):** recording details (`recordingDetails` reports paused/partial; `recordingStatus` still returns a boolean), `getConsent(participantId)`, AI/RTMP/SIP/lease/E2EE additions and the native frame cipher adapter. AI, SIP and RTMP event payload IDs are `ai_job_id`, `sip_leg_id` and `rtmp_source_id`.
