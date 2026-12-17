#008 schema extension request

Author: build_recovery. State: proposed, awaiting independent review and root
registration/lifecycle integration. Namespace: functions_008_analytics_events.

The canonical31entities/290constraints remain an unchanged historical baseline.
008 adds exactly TWO implementation entities:

| Entity | Role | Lifetime/index bounds |
|---|---|---|
| functions_analytics_events | Fixed typed forward observations, immutable and unique(kind,source_id); native project/environment/function ancestry |32days; project/time, project/function/time and retention indexes |
| functions_analytics_coverage | One global versioned installation/floor row; no project/function ownership or relabel resource | Durable; floor advances atomically before bounded pruning |

The two new tables add20 checks/PK/FK constraints. ONE additional deferred
constraint-trigger on existing functions_objects resolves end-TX storage
attribution; PostgreSQL lists it as contype='t', so it is separately counted as
an implementation extension. Existing original constraint definitions and005
daily rollups remain byte/source unchanged. Additive triggers
observe actual executions, physical leases/meters, first object charges and broker
operation insertion. Native write paths must supply truthful clocks/ancestry;
unknown historical collection is not silently reinterpreted.

Root integration requested AFTER independent review:

- Append exported migrations.AnalyticsExtension to migrations.All; no startup or
  shared-stage migration is authorized by author fixtures.
- Register registerAnalytics before /:functionId, within existing native JWT,
  current project/owner request-budget/no-store middleware.
- Include functions_analytics_events before function/project hard erase and in
  actual relabel-resource compatibility checks. Retain function tombstones for
  historical usage; do not add singleton coverage to project resource checks.
- Assign explicit bounded Prune maintenance ownership. A read GET never prunes.
- Record the additive entity/constraint inventory and migration/restore evidence
  separately from31/290, and retain the canonical baseline unmodified.

Rollback/recovery: Runner applies schema, observers, preflight and coverage
atomically; failed lock/clock upgrades leave no tables or applied008 row. After
successful publication, do not drop observations or claim a destructive down
migration as a verified rollback. Disable the read assembly while preserving
events, restore an owned reviewed snapshot when separately authorized, and verify
native producer/observer coverage before reopening exact analytics.
