# Scaling, quotas and resources

Updated 2026-12-06. Architecture proposal for owner review; no Functions feature has been implemented or runtime-verified. Existing claims are classified explicitly; all unqualified design requirements below are PROPOSED.

## Evidence and initial topology
E28 shows an API systemd deployment template; E31 leaves real capacity, kernel, KVM, disk and production topology UNKNOWN. No SSH/production access occurred. All numbers here are proposed qualification defaults, not measurements or approved purchases.

Keep current API/PostgreSQL topology untouched during research. Future isolated development topology: control API+metadata DB, private artifact gateway, one dedicated builder VM/host and one dedicated execution VM/host, private worker control listener and broker. Public multi-tenant release requires Linux/KVM-capable worker hosts and independently durable artifact/backup service (D02); no tenant guest shares API/DB host. Initial development disk store is not a public durability promise. A small pilot can operate one worker per pool with documented outage during failure; public availability target and redundancy require Q01/Q02 approval.

## Proposed defaults
| Resource | Default | Hard ceiling / behavior |
|---|---|---|
| Execution memory |256 MiB|512 MiB; kill/record OOM |
| CPU |0.5 vCPU|1 vCPU; host enforced |
| Total execution deadline |30s|60s including queue+boot+run |
| Sync wait |20s|Return 202 handle if not terminal |
| Execution tmp/PIDs |64 MiB /64|Kill over limit; no host writes |
| Input/output |256 KiB each|413 before admission / OUTPUT_TOO_LARGE failure |
| Logs |1 MiB/attempt|16 KiB/s then visible truncation |
| Build |1 vCPU,1 GiB RAM,1 GiB writable disk|5min;1 concurrent/project |
| Project execution concurrency |2|Operator cap 4; global cap from measured host |
| Queued executions |100/project|1,000 global;429 on full |
| Invocation rate |60/min/project,10/min/subject|Burst10/project,3/subject; distributed counters |
| Source/archive |10 MiB compressed|50 MiB extracted,2,000 files,100x ratio |
| Artifact |100 MiB/version|1 GiB/project total; refuse build promotion if budget exhausted |
| Versions |5 retained successful|Also keep active/inflight;30d unreferenced cleanup |
| Broker calls |100/execution|Service-specific smaller budget applies |

Owner may lower limits; raises stay within operator ceilings and trigger new config/deployment. Environment shares project's quotas rather than duplicating budgets. Admission transaction reserves worst-case runtime/storage budget; terminal usage releases unused reservation, lost-worker reconciler settles measured usage conservatively. No billing charge is implied by proposed usage accounting.

## Capacity model and fairness
Runner slots <= min(floor((hostRAM-hostReserve)/(guestRAM+measuredSandboxOverhead)), floor((cores-controlReserve)/reservedCPU), configuredPoolSlots, IO-safe slots). Example only: 8 GiB/4 vCPU host with 2 GiB/1 vCPU reserve, estimated256 MiB guest+128 MiB overhead, CPU reservation0.5 yields memory16 slots, CPU6 slots; pilot cap 2 until measured. Guest kernel/VM overhead and disk/network bottlenecks must be benchmarked; do not provision from this illustration alone. Build pool separate; same example does not prove build capacity.

Admission per project and actor plus equal-weight project scheduling prevents one tenant filling all running slots. Scheduler batches at most one eligible job/project/pass initially; age priority within project. Reserve control-plane DB connections, job statements timeouts, bounded polling and vacuum/index monitoring. Global queue count must be updated under lock/transaction; COUNT alone is not concurrency-safe admission. Backpressure precedes disk/memory exhaustion.

No warm sandbox reuse initially; read-only verified images cached by digest, access authorization retained. Later same deployment+config+grant epoch reuse only after zeroization and cross-invocation leakage tests; never cross-project reuse. Scale worker pools horizontally using same fenced leases; do not scale process-local realtime/SFU blindly (E16/E17). Separate control components only when measured DB latency/backlog justifies it. Optional later queue partitioning/outbox transport can change implementation without changing public API or execution IDs.

## Recovery and operator gates
Worker failure: revoke expired grants, reconcile fenced jobs, dead-letter uncertain effects. Artifact outage: stop admissions/build promotions that need unavailable artifacts; never run unverified cached bytes. DB outage: stop claims and broker side effects, kill on lease expiry; do not accept non-durable202. Capacity approval requires measured mixed-tenant p95 latency, OOM/escape resource tests, IO saturation, restore rehearsal and cost model (compute+storage+egress+operations). Release gate records approved ceilings, pool owner and rollback-to-disabled procedure.
