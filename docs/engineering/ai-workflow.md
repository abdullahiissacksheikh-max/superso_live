# AI and multi-agent workflow

Status: approved (see [ADR-0001](../decisions/ADR-0001-documentation-driven-system.md)); referenced by [AGENTS.md](../../AGENTS.md). Owner: project owner. Original evidence: 2026-12-04; documentation reconciled 2026-12-06 (static only).

## Roles
| Role | Owns |
|---|---|
| Owner | priorities, approvals, production |
| Engineering manager | registry, assignment, status accuracy |
| Architect | contracts, ADRs |
| Implementation | assigned files only |
| Security | threat review, negative tests |
| QA | independent verification and evidence |
| UI/UX | design and accessibility review |
| Documentation | living docs and index |

One agent may hold several roles but may not independently review its own work. Each task lists file ownership. Parallel implementers use disjoint file ownership; separate branches/worktrees require task authorization and must stay within the owner workspace boundary. Escalate when contracts conflict or scope changes.

## Environments
Follow the approved architecture in [AGENTS.md](../../AGENTS.md). Never read env values into output.

## Continuity
Checkpoint at start, significant change, decision, test result, blocker and session end, in the task record and [handover](../../work/HANDOVER.md). The permanent resume prompt is in the handover.

## Resume contract
Use [the current handover](../../work/HANDOVER.md), then the assigned task record and canonical initiative status. State the exact next action, stage, needed tool, acceptance evidence and blocker before writing. Read the relevant [toolkit](tools/README.md); tool discovery is not permission to install, retrieve secrets or call a service. If two agents need the same file, wait for its owner to release it.

Manager owns assignment/status; architect owns contract decisions; implementer owns the declared paths; QA/security independently reproduces authorized checks; documentation owner reconciles evidence. One agent can fill several roles but cannot approve its own review gate. An interrupted agent leaves current paths, partial checks and next action in its task and handover. Markdown records are authoritative; Beads/jj remain optional until an approved synchronization policy exists.

## Permanent entrypoint and knowledge discipline

For every request, including a short feature prompt, follow the startup sequence in [AGENTS](../../AGENTS.md), then the [documentation policy](documentation-policy.md). The index identifies canonical subjects; use targeted context and preserve historical evidence. Simulated Claude/Codex entrypoint exercises are evidence of document usability only, not verified automatic loading by those model clients. Use the same task registry, lifecycle and stage gates; do not create a second rule system or ad hoc root reports.

## Permanent operational handover

Use [operations navigation](../operations/README.md) and the [Production Master Runbook](../operations/SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK.md) for the established operator-driven VPS method. Load only relevant phases/stop conditions for the approved candidate; do not repeat host discovery without a changed condition. [Release rules](../operations/release.md) distinguish existing Flutter publication, configured npm OIDC awaiting a genuine release and optional automation. [Credential policy](tools/infisical-and-clipboard.md) separates owner-described tools from scoped identity/runtime verification. Keep reasoning/evidence in canonical documents and a focused handover, not only chats. Never turn an earlier 'unattended automation unqualified' statement into a claim that established manual deployment/publication is unavailable.
