# Research index

This inventory lists every Markdown deliverable in the consolidated folder. Dependency names identify where its claims should be checked. Current status refers to research only. Initial registration was pending, authoring in-progress, and the complete set passed independent integrated review and is integrated as done. Final lifecycle transitions are appended in the [ledger](RESEARCH_STATUS.md).

| Document | Purpose | Depends on | Research status |
|---|---|---|---|
| [README.md](README.md) | Entry point and scope | Report, index, ledger | done |
| [RESEARCH_INDEX.md](RESEARCH_INDEX.md) | Every-document inventory and dependencies | All research documents | done |
| [RESEARCH_STATUS.md](RESEARCH_STATUS.md) | Preserved checkpoints and research lifecycle | Independent review and validation | done |
| [FINAL_RESEARCH_REPORT.md](FINAL_RESEARCH_REPORT.md) | Owner-facing conclusions, trade-offs and next decisions | All reviewed evidence | done |
| [SOURCE_EVIDENCE_INDEX.md](SOURCE_EVIDENCE_INDEX.md) | Source symbols, provenance and preservation receipts | Current audit and SDK receipts | done |
| [CAPABILITY_AND_GAP_MATRIX.md](CAPABILITY_AND_GAP_MATRIX.md) | Existing implementation, qualification and missing capabilities | Current audit, HTTP, SDK | done |
| [TARGET_ARCHITECTURE.md](TARGET_ARCHITECTURE.md) | System diagram, state ownership, profiles and four planes | Current audit, technology, ADRs | done |
| [INTEGRATIONS_AND_SECURITY.md](INTEGRATIONS_AND_SECURITY.md) | Eleven service boundaries and defensive threat/acceptance matrix | Current source, proposed contracts, standards | done |
| [PROPOSED_CONTRACTS.md](PROPOSED_CONTRACTS.md) | Proposed typed HTTP/event/error and recovery contracts | Existing inventory, security and SDK | done |
| [APPLICATION_PROFILES_AND_DASHBOARD.md](APPLICATION_PROFILES_AND_DASHBOARD.md) | Eight app variants, shared policy and target dashboard mapping | Target, current dashboard, proposed APIs | done |
| [OWNER_REVIEW_AND_APPROVAL.md](OWNER_REVIEW_AND_APPROVAL.md) | Pending owner choices and external implementation gates | ADRs, models, future registry | done |
| [current/CURRENT_STATE.md](current/CURRENT_STATE.md) | Go/SFU/domain/schema audit and historical evidence reconciliation | Source index, source and recorded tests | done |
| [current/HTTP_INVENTORY.md](current/HTTP_INVENTORY.md) | 111 logical operations expanded to216 source routes | Routes, middleware, DTOs/models, SDK manifests | done |
| [current/SIGNALING_AND_EVENTS.md](current/SIGNALING_AND_EVENTS.md) | Wire negotiation, SSE and77 domain event payloads | Signaling/emitters, existing matrices | done |
| [current/DASHBOARD.md](current/DASHBOARD.md) | Fourteen existing tabs, detail actions and actual metric sources | Frontend service calls and handlers | done |
| [current/INDEPENDENT_ARCHITECTURE_REVIEW.md](current/INDEPENDENT_ARCHITECTURE_REVIEW.md) | Source specialist independent review of lead architecture slice | Named root document hashes and source | done |
| [sdk/SDK_AUDIT.md](sdk/SDK_AUDIT.md) | Published/candidate identity, platform, errors, retry and device ownership | Retained archives, current source and skill receipts | done |
| [sdk/DUAL_SDK_PARITY.md](sdk/DUAL_SDK_PARITY.md) | 105 HTTP pairs,77 events and method/helper catalogs | Versioned inventories and actual SDK declarations | done |
| [sdk/DEVELOPER_JOURNEYS.md](sdk/DEVELOPER_JOURNEYS.md) | Five application journeys and future AI/skill integration rules | Verified SDK methods, target design | done |
| [sdk/INDEPENDENT_BLUEPRINT_REVIEW.md](sdk/INDEPENDENT_BLUEPRINT_REVIEW.md) | SDK specialist independent review and corrections | ADRs, blueprint, prompt and owner gates | done |
| [research/INDUSTRY_COMPARISON.md](research/INDUSTRY_COMPARISON.md) | Named vendors/OSS, overlap, licensing and adoption gates | Public official interfaces/licenses | done |
| [research/TRANSPORT_AND_PROCESSING.md](research/TRANSPORT_AND_PROCESSING.md) | WebRTC/codecs/adaptation, processing and dated standards | Primary public standards and actual SFU source | done |
| [research/CAPACITY_AND_OPERATIONS.md](research/CAPACITY_AND_OPERATIONS.md) | Workload formulas,32 scenarios,8 current alternatives, costs and scale | Explicit assumptions, source fanout and operating records | done |
| [decisions/ARCHITECTURE_DECISIONS.md](decisions/ARCHITECTURE_DECISIONS.md) | Eight proposed ADRs with alternatives and acceptance | Source/SDK/research and owner requirements | done |
| [implementation/IMPLEMENTATION_BLUEPRINT.md](implementation/IMPLEMENTATION_BLUEPRINT.md) | Twelve pending packages, dependency graph, migration and rollback | ADRs, gaps, acceptance and owner choices | done |
| [implementation/IMPLEMENTATION_MASTER_PROMPT.md](implementation/IMPLEMENTATION_MASTER_PROMPT.md) | Future separately authorized bounded implementation handoff | Registry, security, contracts and SDLC | done |
| [references/RESEARCH_METHODOLOGY_AND_GLOSSARY.md](references/RESEARCH_METHODOLOGY_AND_GLOSSARY.md) | Evidence classes, primary-source map, tools and vocabulary | Source index, public research receipts | done |
| [verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md](verification/FUTURE_ACCEPTANCE_SPECIFICATIONS.md) | 20 future ATcases, fault matrix, SLO/load/interoperability plan | Source baseline, proposed contracts and models | done |
| [verification/REQUIREMENTS_TRACEABILITY.md](verification/REQUIREMENTS_TRACEABILITY.md) | All29 mission sections and18research completion criteria | All corresponding documents and final review | done |
| [verification/DOCUMENTATION_VALIDATION.md](verification/DOCUMENTATION_VALIDATION.md) | Actual read-only checks and preservation scope | Checker, supplemental links, hashes and independent results | done |
| [verification/INDEPENDENT_REVIEW.md](verification/INDEPENDENT_REVIEW.md) | Distinct final reviewer findings, corrections and final verdict | Source/artifacts, math, primary sources and final corpus | done |

All future implementation task statuses and owner architecture decisions remain pending. The initial interrupted ledger remains intact as historical checkpoint evidence. Its appended current-state table takes precedence.

## Owner briefing addendum

The original 31 research rows above retain their completed status and original review. This separately requested briefing explains those decisions and packages for the owner without changing implementation approval.

| Document | Purpose | Depends on | Research status |
|---|---|---|---|
| [OWNER_ARCHITECTURE_BRIEFING.md](OWNER_ARCHITECTURE_BRIEFING.md) | Eight ADR briefings, twelve package impact assessments, bounded pilot and paused-initiative boundaries | Complete original corpus, especially ADRs/blueprint/acceptance | done |
