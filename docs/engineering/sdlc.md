# SDLC, coding standards and living documentation

Status: approved process (ADR-0001); documentation rules are not automated enforcement. Owner: project owner. Original static evidence: 2026-12-04; documentation reconciled 2026-12-06 (no runtime checks).

## Flow
Requirement → task record → design (ADR if a decision) → implement on a branch → tests → documentation → review → staging acceptance → owner-approved release → post-release checks → learnings.

## Definition of done
Implementation is not complete until affected documentation, contracts, SDK compatibility, tests and task evidence are updated.

## Sources of truth
| Question | Source |
|---|---|
| Actual behaviour | code and verified tests |
| Intended behaviour | approved requirements |
| API contract | route registrations/DTOs (no versioned schema yet) |
| Database structure | registered migrations |
| Design tokens | `frontend/src/theme/index.css` |
| Task status | [task registry](../../work/TASK_REGISTRY.md); AUTH VNEXT detail in its own status file |
| Releases | candidate manifests exist; approved releases/tags not established |
| Decisions | [ADRs](../decisions/README.md) |
| Production health | actual monitoring (none documented as operating) |

Contradictions are recorded with a proposed resolution, never silently reconciled.

## Coding standards (observed conventions)
Follow the nearest sibling module; keep project scoping in repositories; use shared response helpers and the shared Axios client; theme tokens in UI; no secrets or payloads in logs; add migrations as new files, never edit applied ones; commit lockfiles with dependency changes. `gofmt`, `go vet`, `tsc` are the static checks; no repository-wide lint gate is established. Note `.gitignore` excludes `pubspec.lock`.

## Document header
Status, scope, evidence paths, last verified date, owner.

See [testing](testing.md), [quality gates](quality-gates.md), [Git policy](git-policy.md), [AI workflow](ai-workflow.md), [quick start](quick-start.md).

## Official feature and update workflow (owner mission, 2026-12-04)
**Phase 1, Development:** register the task as `pending`; read architecture and requirements; implement; test; verify in local Development; record evidence.
**Phase 2, Staging:** identify the exact release candidate (commit; with uncommitted work, a file hash manifest); run that candidate in local Staging; integration and regression tests; verify authentication, authorization, database behaviour and affected features; independent review; record readiness and limitations.
**Phase 3, Production:** only after 1 and 2 pass: release manifest, migration and rollback instructions, explicit owner approval, deployment under a separately authorized release task. Production is never a feature-testing environment; its health checks and monitoring belong to that release task.
Commands: [quick start](quick-start.md).

## Change-impact matrix

Owner: engineering manager; last reconciled 2026-12-06 from current routes, manifests and canonical records. Applies to future authorized changes; this governance mission runs documentation checks only.

| Change | Required documentation and evidence | Reviewer |
|---|---|---|
| API path, DTO, response or permission | Route inventory, service/API contract, consumer migration, both SDK compatibility fixtures | architect + SDK/security |
| Database schema or retention | Data model, new migration ID, duplicate preflight, upgrade/restore/rollback evidence | database + QA |
| Authentication or identity | Threat model, provider policy matrix, tenant and abuse negative cases, role/metadata boundaries | security |
| UI | Design tokens, both themes, keyboard/focus, narrow viewport, loading/errors | UX + QA |
| SDK | Typed models, examples, changelog, version rationale, wire tests, skill release addendum | SDK + QA |
| Environment | Stage matrix, isolation/identity evidence, startup authorization, runbooks | operations + security |
| Feature | Product requirement, service map, roadmap, task acceptance, current status | product + QA |
| Tool | Tool inventory, safe commands, permissions, observed capability vs proposal | tool owner |
| Release | Manifest, immutable artifact identity, component versions, changelog, owner approval and rollback | release manager |

Each evidence entry records command/method, date, revision plus dirty-state identity, environment, executor, expected/actual result, exclusions and reviewer. A simulated example never promotes runtime acceptance. On contradiction keep historical evidence, identify the later source and update the canonical summary. Do not rewrite historical task outcomes.

## Documentation-only change-impact exercise

Simulated change: add an auth request field. Required updates would be the route/DTO contract, auth service guide, JS and Flutter request models/examples, provider/security matrix, migration plan only if storage changes, task and release compatibility record. Since no application change is authorized here, no source or fixture is modified or executed. The reviewer checks this dependency reasoning, not endpoint behavior.
