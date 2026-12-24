# Migration to supersosdk 0.8.0

Additive minor release over 0.7.0. Auth, database, realtime, notification, payment and AI declarations are unchanged.

- **Storage (new):** `storage.uploads.putPart`, `complete`, `abort` and `storage.file.createToken`. `StorageActionResult` is `{ deleted: true }`; `StorageFile.cdn_url` is now optional, so guard before using it. See [storage](storage.md).
- **Functions (new, NOT available on superso.live):** see [functions](functions.md).
- **Management entrypoint (new, trusted tooling only):** `supersosdk/management`; see [management](management.md).
- **Package exports:** `package.json` now declares `exports`. The root, `./management` and existing `dist/...` deep paths remain resolvable.
- **Media (NOT available on superso.live), TypeScript-breaking:** `CreateJobRequest` excludes standalone thumbnail and caption inputs and `IssueViewerLeaseRequest` excludes DASH and low-latency HLS. Code that read `job_id`, `leg_id` or `source_id` from AI, SIP or RTMP events must use `ai_job_id`, `sip_leg_id` and `rtmp_source_id`. `recordingStatus` includes paused and partial.
