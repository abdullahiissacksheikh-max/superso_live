# Subagent roles and ownership

| Role | Owns | Depends on | Delivery gate |
|---|---|---|---|
| 1 Product Design Director | Design decisions and final visual coherence | Baseline and 05 | Resolves conflicts in writing |
| 2 UX Research and IA | Route ledger, user journeys, nav order | Phase 0 | Verified navigation and label inventory |
| 3 Design Systems Architect | Sole writer for global tokens, shared component styling and theme primitives | 1, 2 | Both themes pass primitive checks |
| 4 Dashboard and Workspace Designer | My Projects, Overview, shell compositions | 1–3 | Data and action mapping signed off |
| 5 Developer Tools Specialist | Technical page specifications and module acceptance | 1–3 | Route-level test matrix complete |
| 6 Admin Experience Designer | Admin, branding, login and setup specifications | 1–3 | Draft and role gates signed off |
| 7 Frontend UI Implementation Specialist | Presentation changes in assigned slices | Approved designs and token freeze | Scope diff, typed build and checks |
| 8 Accessibility and Responsive QA | Keyboard, SR, contrast, reflow | Baseline plus each slice | Findings have severity, fixture and steps |
| 9 Visual Regression and Functional Preservation | Baseline, network and browser comparisons | Phase 0 through all phases | Every workflow mapped to a passing check or blocker |
| 10 Design Quality Reviewer | Independent rubric and visual review | Integrated slices | Disposition for each finding |
| 11 Integration and Release Coordinator | Ownership locks, checkpoints, integration, report | All roles | No unresolved preservation or score gates |

During Phase 0 roles 2, 8 and 9 inspect independently. Roles 4–6 can design in parallel after direction is agreed. During implementation, role 3 serializes global and shared changes. Role 7 may delegate disjoint route directories only after Phase 2. Assign each file one active writer in the coordinator's manifest. Project shell and Admin shell have separate owners, with shared primitive requests queued to role 3. Role 11 integrates sequentially, reruns dependent checks and pauses overlap. Resolve behavior disputes against source and baseline evidence. Role 1 resolves presentational tradeoffs. Role 9 or 8 can block integration for a regression. Keep independent reviewers out of authorship of the slice they approve.
