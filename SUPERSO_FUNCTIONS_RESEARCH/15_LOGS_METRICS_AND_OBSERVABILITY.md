# Logs, metrics and observability

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Existing basis and proposed model
E27 verifies slog and service-specific audit/usage patterns, not universal tracing. Reuse structured Go logs and correlation conventions; Functions adds its own durable metadata, bounded log objects and aggregate usage. Realtime can notify UI that data changed but polling APIs remain authoritative. No new observability SaaS required initially.

Log record: timestamp, severity, project/environment, function/version/build/deployment/execution/attempt/job IDs as applicable, request_id, trace_id, span_id, source (`supervisor|adapter|user`), sequence, sanitized message, truncation flag. Untrusted user text stays a string; never promote its JSON keys to trusted metadata. API assigns correlation ID, propagates through job/build/deploy/runner/broker. Trace context received from tenant is untrusted and may be linked rather than adopted. No payload, secret, API key, cookie, bearer token or raw provider response by default.

Logs append in <=64 KiB chunks to private object storage via fenced lease, with monotonic sequence and digest. Retry same chunk ID/digest is idempotent; conflicting chunk409. 1 MiB per attempt/build log stream, rate 16 KiB/s, excess discarded with visible truncation counter; secrets redacted before persistence and UI escapes text. Completion may include `logs_incomplete:true` when upload unavailable; do not rerun successful side effects solely to recover logs. Owner-only polling supports cursor/sequence and `complete` flag for live tail; refresh each2s while active, exponential backoff max 30s; no new SSE endpoint required.

## Metering
| Metric | Source and unit | Aggregation / diagnostic use |
|---|---|---|
| queue_wait_ms | admitted_at→lease start | p50/p95/p99; saturation versus runtime slowness |
| cold_start_ms | sandbox launch→adapter ready | per runtime/digest; qualification comparison |
| duration_ms | host monotonic execution interval | runtime/function status; histogram |
| admission_total_ms | admitted→terminal | deadline/SLO envelope |
| cpu_ms, peak_memory_bytes | trusted VM/cgroup supervisor | per attempt; round usage policy explicitly before billing |
| success/failure/timeout/cancel/retry | terminal transitions and attempt table | counters; denominator excludes rejected admissions |
| workers_available, lease_expiry, backlog_age | supervisor heartbeats + DB jobs | pool health, worker loss, backpressure |
| output/log/artifact/storage_bytes | trusted byte counters | quota and cleanup pressure |
| service_calls, denied_calls, estimated_cost | broker operation ledger | resource/abuse budget; not proof of provider billing |

Store usage unique(lease_id,meter) to prevent duplicate accounting; uncertain attempts retain measured usage, no fabricated zero. Daily project/function/environment aggregates preserve totals after detailed data expiry. Metrics label runtime/status/pool; do not expose project/user/execution IDs as unbounded Prometheus labels. Audit stores actor/action/resource/request/outcome/revision, metadata changes and denial reason without request body.

## Retention, alarms and runbooks
Result/input encrypted references7d; logs 7d; detailed attempts/executions30d; usage daily aggregates 13 months; audit/tombstones90d; object cleanup reconciled daily. Policy is proposed and subject to privacy/cost review Q05. Every query includes owner or subject filter. Browser errors give safe summaries, owner diagnostics may include sanitized stack. Build/deployment errors distinguish dependency, validation, timeout, protocol, artifact and readiness classes.

Initial alert thresholds are illustrative: oldest runnable job>15s for5min; worker missing>20s; failure rate>10% with >=20 attempts/5min; artifact free space<20%; heartbeat completion conflict burst; any signature/integrity mismatch quarantines and pages operator. No promised uptime or latency SLA before load measurement. Queue delay diagnosis: inspect admission quota→pool heartbeat→lease→sandbox boot→broker latency; isolate one pool, stop admission if integrity/secret incident, retain active deployment unless compromised. Define operator and alert destination during implementation; no messages or alerts were sent in this mission.

## Finalized trusted meter and stream identity
Use functions_job_leases for every physical pool attempt. Log chunk sequence is unique within lease_id, aggregate read order generation then sequence. Meter rows unique(lease_id,meter), not build_id or execution-attempt alone. Record leased_at/sandbox_started_at/adapter_ready_at/finished_at and host duration/cold_start/CPU/peak memory; derive queue wait from control admission/lease. memory_mib_ms is configured allocatedMiB×duration_ms, not sampled/peak-derived consumption or a billing promise. Full recovery/rollup definitions in26.
