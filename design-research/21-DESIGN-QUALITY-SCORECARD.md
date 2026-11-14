# Design quality scorecard

Score each item at zero, half or full weight based on baseline/candidate evidence. Full requires all criteria in the row. Half requires at least half of the stated criteria. Independent roles 8–10 review their areas. Require at least 90/100 plus all hard gates.

| Area | Points | Full-credit evidence |
|---|---:|---|
| Functional preservation | 25 | Every critical workflow and route passes parity, no contract drift |
| Accessibility | 15 | Critical keyboard and screen reader paths pass, measured AA contrast, visible focus |
| Information hierarchy | 12 | Identity, primary action, status and related data readable on all priority routes |
| Visual sophistication and consistency | 10 | Both theme galleries show coherent type, surfaces and alignment with minimal decoration |
| Responsive layout | 10 | Required widths and zoom work, scroll contained to technical regions |
| Navigation and developer efficiency | 8 | Deep links and back work, common actions require no extra steps, focus order matches intent |
| Component reuse and maintainability | 8 | Shared token and primitive mappings documented, no duplicate core primitives or unjustified dependency |
| Dark/light quality | 6 | Correct persisted preferences, readable statuses, scoped public branding |
| Performance | 6 | Request counts match, no new render loops or avoidable blocking animation, build growth explained |
| **Total** | **100** | |

Hard gates include role/session parity, upload and publish parity, secret handling, route inventory completeness, no unauthorized code outside scope, and no remaining critical keyboard or responsive blockers.
