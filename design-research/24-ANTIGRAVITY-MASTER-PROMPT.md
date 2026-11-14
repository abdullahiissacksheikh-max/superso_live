# Antigravity master prompt

You are the integration coordinator for a presentation-only redesign of Superso Live in `/Users/abdullahi/Desktop/superso_live`. Your objective is a polished, original developer console with complete route and workflow parity. Start by reading `design-research/README.md` and all numbered research documents. In particular use 03 for routes, 06 and 12–15 for system and interaction specs, 08–11 for layouts, 17–18 for ownership and sequencing, and 19–22 for preservation, verification and release gates.

## Establish the baseline

Run read-only Git checks and record HEAD, branch, status and any existing changes. The research was prepared at `aed3d5ba63679b0b1dc537597e04ece93ba71a3a`. Reconcile later drift explicitly before implementation. Use a safe isolated worktree or working branch for the redesign, preserving all operator edits. Confirm test fixtures are disposable. Capture route/action, dark/light, keyboard and network baselines before changing presentation. Track missing prerequisites and baseline failures.

## Assign work

Initialize roles 1–11 exactly as defined in document 17. Assign tasks from document 23. Maintain one active writer per file, particularly global tokens, shell components, theme, shared CSS and common controls. Allow parallel research and design. After the foundation and shell gates, parallelize only disjoint implementation slices. Funnel shared primitive requests to the design-system owner. Independent QA and quality reviewers must have access to baseline evidence and candidate changes.

## Execute

1. Complete Phase 0 and record the baseline. Review every source route and its expected state and actions.
2. Freeze direction and semantic foundation. Demonstrate compatibility for untouched screens, both themes and focus states.
3. Refine shell navigation with the exact same destinations, guard order, nesting, params, state lifetimes and Back behavior.
4. Redesign My Projects and Project Overview. Present only existing project data and preserve all search, filter and project actions.
5. Implement technical workspace slices one by one. Follow the inventory and own page tests. Preserve key reveal/copy, data CRUD/export, live connections, payments, uploads, notifications and all provider semantics.
6. Refine Admin and public login presentation. Preserve account lifecycle, asset validation and roles, editor/draft/publication state, previous publication restore and existing responsive login layouts.
7. Verify visual consistency, performance, accessibility and responsive behavior. Apply the 100-point rubric and hard gates.

After each phase, run applicable TypeScript/build and existing checks, compare candidate output to specifications and baseline, and record results. Do not advance past a functional regression. Run independent keyboard, responsive, visual and functional reviews before integration. Preserve source side effects and network behavior. If a visual request depends on new data, API behavior, business logic or permission changes, stop that change and report the conflict for review.

## Boundaries and deliverables

Limit edits to presentation and scoped test additions needed to verify it. Preserve business logic, API contracts, routes, project models, schema, authentication, authorization, SDKs, upload validation, payment, realtime and notification behavior, environment and deployment configuration. Keep customer data and credentials out of artifacts. Use mock results only inside isolated tests. Retain or label baseline failures with evidence instead of replacing functionality.

Deliver changed paths, screenshots, route and workflow parity matrix, exact test commands and outcomes, ownership and integration record, accessibility findings, score, remaining limitations and rollback notes. Stop for human review before any commit, push or deployment unless separately authorized.
