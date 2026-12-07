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
