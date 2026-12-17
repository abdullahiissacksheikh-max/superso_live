# Metrics range and units — implementation plan

Approval requested from root before code. Proposed files: only the MetricsPanel/private helpers in `OperationsPanels.tsx` and new `frontend/tests/functions/metrics-range-units.test.tsx`. No service/DTO, backend, canonical, shared hook, M33, Lifecycle or Configuration change. Wait for the DG04 independent capture and subsequent source release before any OpsMetrics edit.

## Actual M57/M58 contract

Both existing GETs accept only from, to and optional function_id. Native analytics resolves absent to from database wall time and absent from as resolved to minus24h. It requires from<to<=DBnow, span<=31×24h and current same-project/environment function ancestry. Canonical09 agrees on31days/default24h/hourly metrics; OpenAPI exposes date-time parameters and unchanged Usage/Metrics DTOs. This is not the M33 history contract.

Backend accepts RFC3339 offsets, normalizes responses to UTC while retaining nanoseconds, and queries `[ceilMicro(from),ceilMicro(to))`. Rounding both boundaries upward preserves exact comparisons on stored microseconds. Distinct nanosecond bounds which ceil equal are valid empty selections. Never round inputs to milliseconds/hours or reject that empty SQL grid. Metrics emits UTC hourly buckets including partial edge hours, capped745. Unknown/expired forward coverage, native physical unknowns and ambiguous function storage attribution fail unavailable, not zero. Server coverage/future/authorization decisions remain authoritative; no UI32day retention cutoff is invented.

## Narrow UI design

Replace Date.parse/new Date input normalization with a bounded explicit UTC-Z subset: four-digit years0001–9999, actual Gregorian dates/leap years, hours00–23/minutes and seconds00–59, optional1–9 ASCII fraction digits, literal T/Z. Label the subset clearly; reject whitespace, local/offset text and invalid dates without normalization. Use integer day/nanosecond arithmetic (BigInt) for exact ordering and31day duration, not UnixNano or Date milliseconds. Send the valid entered precision unchanged. No M33 helper read/reuse/refactor is required.

Start with blank bounds and omit both to request the real database24h default. Omit either independently blank bound because the backend supports independent defaults. Validate ordering/span locally when both bounds are explicit; let server decide future validity and one-sided range effects. Do not use browser time to fabricate DBnow or falsely reject clock skew. Show each response's own from/to; two independent default GETs need not share an identical DB timestamp/snapshot.

Use a project/function-keyed private Metrics workspace so draft/applied/error state resets immediately, with existing read generations masking late A-B-A completions. Draft edits never fetch until valid explicit Apply; retry uses applied values. Do not add an environment query or expand props without approved real context. Invalid input yields only local validation, no request or invented diagnostic/request ID.

## Counter wording

| API value | Proposed precise meaning |
|---|---|
| execution_count | Committed logical admissions in range, not terminal completions/physical attempts |
| cpu_ms | Recorded physical CPU milliseconds across build/readiness/execution |
| memory_mib_ms | Allocated MiB × actual milliseconds across physical pools; not RSS/peak/current memory |
| storage_bytes | Newly charged logical object bytes; not current occupancy, net storage, byte-days or erasure refund |
| broker_calls | Distinct durably initiated operations, regardless known outcome; not HTTP retries/provider invoice |
| success/failed/timed_out | Logical terminal transitions in those exact states; canceled/dead_letter not counted as failed |
| queue_p95_ms | Exact nearest-rank p95 of first execution-lease queue waits |
| duration_p95_ms | Exact nearest-rank p95 of physical execution durations, all attempts; excludes build/readiness |

Keep true numeric zero distinct from null/no observation and unavailable errors. A successful null quantile means no observations, not unknown history. Do not compute percentiles or synthesize missing samples client-side. Because current DTOs use JS number for native int64, render only nonnegative safe integers as exact; unsafe/nonfinite/malformed values must be visibly outside display precision/unavailable rather than rounded or replaced with zero. No invoice or measured-host qualification claim follows from counters.

## Acceptance and limits

The companion JSON lists boundary and stale-response cases: Gregorian/nanosecond/exact31d/ceil-equal handling, blank/one-sided defaults and actual query mapping, server400/503, zero/null/unsafe values, draft-vs-applied and project/function A-B-A. Capture fresh affected mocked tests/appTS only after approved coordinated source freeze; preserve protected source hashes and request-ID semantics. This plan ran no tests, API, SQL, provider or network operation. Existing analytics README/schema pending-integration headers are historical prose, not evidence that current integration is absent or approved. Full browser/stage/runtime and mandatory gates remain open.
