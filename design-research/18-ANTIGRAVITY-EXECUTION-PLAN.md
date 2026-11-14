# Antigravity execution plan

Maintain a checkpoint ledger with phase, baseline reference, owner, allowed paths, changed files, test evidence, open findings and decision. A phase with missing evidence stays open. Use separate worktrees for parallel changes when needed, and preserve existing operator changes.

| Phase | Work | Exit evidence |
|---|---|---|
| 0 Baseline | Record HEAD, status, route/action map and allowed paths. Capture same-fixture photos and sanitized request traces. Record blockers and existing failures. | Signed route and workflow baseline, fixture isolation confirmed |
| 1 Foundations | Lock semantic colors, type, spacing, variants, theme compatibility aliases | Measured contrast and both-theme snapshots of primitives |
| 2 Shell | Update developer and Admin shell, nav, breadcrumbs and compact menu | Deep links, focus return, history, role guards and request cadence match |
| 3 Dashboard | My Projects then Overview, verify identity and controls | Search, create, archive, restore, delete and every overview field verified |
| 4 Workspace | Ship API Keys and Database as separate slices, then remaining module folders | Per-route ledger and critical interactions pass |
| 5 Administration | Developer lifecycle, Website Settings, login and setup | Roles, draft/preview/publication, upload errors and existing appearance variants pass |
| 6 Polish | Refine motion, density, error states, themes and responsive behavior | Reduced motion, reflow, parity and no unresolved visual issues |
| 7 Verification | Full frontend and fixture checks, route and request-parity review, keyboard and SR | [20](20-TESTING-AND-VISUAL-REGRESSION.md) gates passed or recorded |
| 8 Handoff | Review diff, score rubric independently, document limitations and integration status | Approved review packet, no unauthorized Git or deployment operations |

For Antigravity, task scheduling follows the ownership matrix, regardless of which UI or capabilities the installed tool exposes. Google describes the agent manager and artifacts as coordination and review surfaces. Repository diffs and test evidence remain authoritative. [Google Antigravity overview](https://developers.googleblog.com/en/build-with-google-antigravity-our-new-agentic-development-platform/)
