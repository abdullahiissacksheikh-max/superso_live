# Project response identity delta

2026-12-14 · Independent static review · pending → in-progress → passed for the two named files and saved output only. Reviewer owns this report.

Compared frontend/src/pages/projects/ProjectLayout.tsx and frontend/tests/functions/project-layout-identity.test.tsx with their saved predecessors in .run/functions/project-response-scope-ha283apq.

* The only production delta is the response guard in the getById success callback. It returns for retired visits and accepts the exact requested ID or a case-only difference for UUID-shaped route IDs. Missing, non-string or mismatched IDs set a fixed error and return before setProject. The existing loading, error and outlet branches prevent the mismatched project from reaching the child. Route keys, cleanup, navigation and context shape are unchanged.
* The fixture appends one case without modifying previous checks. It rejects B on A's active request, verifies no B label or outlet and checks subsequent successful navigation using uppercase UUID route and lowercase response.
* Saved test.tap matches the five case names, reports 5 passed with zero failures, cancellations or skips, and test.stderr is empty. The fixture header still describes its historical pre-run status. The saved TAP has no embedded source fingerprint. This review records the observed digests separately.

| Item | SHA-256 |
|---|---|
| Before layout | 262e30e0b7b1ba9aa1a38a499e9b5702a4c5c72237bcd8b637a3073939a01ece |
| Current layout | 7a3a2e33ef98cba39505897e39b361f2127e75eb640898ab02d90a20bba39b0d |
| Before fixture | adfd95f13c5081a97c212a2d0e6c10c6b7f588e4571bb532c80976d0994edd98 |
| Current fixture | 184dc9db62a291c5e643e1b3fafd33fc715e4e288e5cd02b80389398a4614802 |
| Saved TAP | 17aeb3708b2ea283ecd2d0699f1d275229c399115add9e94c3e745b40a313c4d |

No independent execution, live authorization, browser or stage verification. The previous coordinated archive remains unchanged and represents the previous layout and fixture.
