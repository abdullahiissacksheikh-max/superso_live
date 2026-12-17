# Documentation organization and protected knowledge

Status: current owner-authorized policy, 7 December 2026. Owner: engineering lead. This is repository governance; the local checker reports defects but does not enforce remote protection or guarantee that an AI client loads instructions.

## Before creating or moving documentation

Search [PROJECT_INDEX](../../PROJECT_INDEX.md), the relevant service and active task first. Update the canonical document when it already covers the subject. Create a file only for a genuine gap, with descriptive names consistent with its category; register it in the nearest index or initiative, update affected references and check links/anchors. Small fixes need proportionate task evidence, not a new report set. Temporary notes belong in an approved ignored scratch location, without secrets or sensitive provider responses.

New root Markdown requires documented justification and explicit owner approval unless required by an established repository convention. Do not create ad hoc `FINAL_REPORT_V2.md`, `TEMP_STATUS.md` or similar root reports. Existing retained root exceptions and their reference constraints are listed in the [disposition](../../work/initiatives/ENGINEERING-FINAL-INTEGRATION/disposition.md); retention does not authorize new root reports.

## Placement and canonical authority

| Subject | Existing authoritative location |
|---|---|
| Agent startup and navigation | root AGENTS, CLAUDE, README, PROJECT_INDEX |
| Project current state | [PROJECT_STATUS](../../PROJECT_STATUS.md), linking dated evidence |
| Tasks and initiative progress | [registry](../../work/TASK_REGISTRY.md), `work/tasks/`, `work/initiatives/`; no parallel task database |
| Long-lived service knowledge and contracts | `docs/services/`, linked API references and source DTO/route registrations |
| Architecture and decisions | `docs/architecture/`, `docs/decisions/` |
| Security and environment policy | `docs/security/`, `docs/environments/` |
| Engineering tools and promotion gates | `docs/engineering/`, `docs/engineering/tools/` |
| Release and deployment evidence | `releases/`, operational runbooks in `docs/operations/` |
| Historical tests, audits and owner decisions | owning initiative, existing acceptance/internal/archive category when appropriate |

Use a substantial feature initiative for durable acceptance/evidence; do not create empty archive directories or duplicate service categories. Current AUTH contracts remain current knowledge even after an implementation release. Existing root AUTH paths remain valid until their reference constraints are safely resolved. [Source-of-truth rules](sdlc.md#sources-of-truth) distinguish implementation, intended behavior, verification and release state.

## Protected knowledge and no-loss rule

Entrypoints, indexes/status, architecture, security/environment policies, API/SDK contracts, ADRs, task/verification/release/incident history, audits, owner decisions and archived missions are protected knowledge. Permanent deletion requires separate explicit owner authorization. This mission permits safe organization, not deletion. Do not use broad deletion, force operations or destructive Git commands; preserve pre-existing edits and concurrent work.

For an outdated document: identify its replacement; mark the superseded scope/date and reason; preserve historical content/evidence; inspect references in docs, scripts, workflows, tests, tooling and agent instructions; relocate only if safe; update relative paths and references; verify byte preservation of historical content and discoverability. Record original/final path, classification, reason and preservation result in the owning initiative. Uncertain external references require retention or an explicitly designed compatibility path. Do not manufacture historical passes or rewrite dated outcomes. Avoid redundant backups and never copy secret material into preservation records.

## Living documentation and context loading

Load entrypoint → index → current status → relevant task/handover → service/tool references → targeted source. Do not repeat completed repository discovery or research without a specific evidence gap. Retain raw evidence when correctness needs it; RTK output bytes are not measured subscription or token savings. Scope subagents to disjoint files and a distinct question; review must be by a different reviewer, labelled AI when applicable.

Every change updates affected canonical knowledge, task evidence, status and handover according to the [change-impact matrix](sdlc.md#change-impact-matrix). A dated historical statement never overrides later qualified evidence. Use clear current/proposed/verified/superseded/archived markers; task status itself uses only `pending → in-progress → approval → passed → done`. Deployment is recorded separately. Keep unresolved external acceptance open.

Every product feature, fix, SDK/security/infrastructure change follows Development → Staging (same candidate where applicable) → Owner Release Approval → Production → Post-release Verification. [SDLC](sdlc.md#official-feature-and-update-workflow-owner-mission-2026-12-04) and [quality gates](quality-gates.md) define evidence. Documentation-only changes record runtime/release gates not applicable with reasons. No direct Production fallback, secret retrieval, shared migration, provider cost, publishing or global tool change is authorized by documentation rules.

## Repeatable validation

Run `python3 local/engineering-tools/check-docs.py` from the repository root, then the synthetic checker tests documented in the [toolkit](tools/README.md). The checker is read-only and dependency-free: reports protection, organization, link/anchor and task consistency issues; never moves, deletes or edits files. Review its coverage and any explicit legacy exceptions; a local pass is not remote branch protection or CI enforcement. Use the [final integration evidence](../../work/initiatives/ENGINEERING-FINAL-INTEGRATION/verification.md) for exact measured results and limitations.

Official SDK skill sources and generated distributions use the single registered `skills/` location under [living skill policy](sdk-skills.md). Do not duplicate editable skill copies or distribute private operational references. Preserve immutable releases; synchronize only affected public contract knowledge and record actual evidence.
