# DG03 direct-error correlation Stage A independent review

Scoped verdict: PASS. No blocking finding in the frozen shared presentation factory and Overview tuple delta. Reviewer: result_delivery, independent of this product delta and its author fixture. This verdict covers mocked React/jsdom behavior and app TypeScript checking; it is not browser, live API, or full DG03 acceptance.

## Frozen scope and preservation

- `frontend/src/components/functions/shared.tsx`: `07bb764275feec0fe4ffc788d0ba90579d7422e70093bc7e3f3ae948c423432b`.
- `frontend/src/pages/projects/functions/FunctionsOverview.tsx`: `45b9a3ed5b75c26c24c82b63a63b417c4325cb94731225a3c57386e72f014683`.
- Author fixture: `ad27a5a44e7ed4fe173080847472ef4b62e3a72236974c1ec87c0bb321fba6bf`.
- New independent fixture: `f5ccbcfb8d9494eb690250848bd38c2bd97c2a54c7a295fbbf5af03ea8182e4b`.

The 23-path before/after ledger matched throughout this capture, including protected Lifecycle, Configuration, Operations, service, M33/Audit, guidance, and root legacy UI fixtures. API-client implementation/test paths were fingerprinted only for preservation; their implementation was not inspected and their tests were not executed. Removing the exact added factory recreates the original shared hash `75b4d4d92627f85fc38dee3ebedb2d857d0742d5fd98656e8669f1722289ccbf`; reversing only Overview presentation tuples/markup recreates `ef12f7675a3dc7b4f00ca387db8e93ddd2c5504ab93888cd338efb4d82d7bac4`. Thus existing hooks, request bodies, query construction, and guards are byte-preserved by this delta.

## Independent checks

Seven new cases passed: actual ApiError identity and existing status-specific formatting; accessor-rich unknown/ordinary Error lookalikes without coercion or ID leakage; registry retry atomic clearing and static unknown fallback; simultaneous read/create tuple separation and stable retry body/key; mounted A–B–A late Load-more rejection; mounted A–B–A late create rejection and retired intent key; and captured strings detached from later mutation of the original error instance. The tests use the actual ApiError public constructor, real React/router/jsdom, and mocked Functions services. They do not parse Axios responses, headers, Blob bodies, or client-supplied IDs.

The factory copies only the existing ApiError presentation and requestId into one state value. Plain Error supplies its message without an identifier; unknown input uses the supplied static fallback. The current-visit/read guards remain responsible for accepting a completion. Clearing the same tuple removes message and ID together. No stringify/details/header/clientID fallback was introduced.

Fresh affected suites passed 137 cases: direct-error 11, legacy UI 47, dashboard closure 11, request-ID display 7, execution history 7, Audit 5, overview status 7, configuration draft 11, version handoff 14, guidance author 10, guidance reviewer 7. Together with the new seven, the capture contains **144 distinct mocked cases, zero failures or skips**. App TypeScript checking exited 0 with its incremental output isolated in the owned run directory. No package installation or browser/network/provider/native verification ran.

## Evidence and limits

Run: `.run/functions/direct-error-correlation-review-fj1yo2ac`. See `independent-result.json`, `affected-results.json`, `app-typecheck-result.json`, `independent-inverse-check.json`, `source-before.json`, `source-after.json`, and `frozen-review.json` (`d1c7b91c50d8b12023c13076f4daafa931a40b8fa82e0d96bee71953fbc3587f`). All test captures and their hashes are retained there. No failed test run occurred in this review; one tool response was context-truncated, and the completed owned result/log was collected normally.

Raw Axios errors and Blob/download request-ID extraction remain open, as specified for Stage A. No parsing fallback, transport/client change, Stage B source change, or held verification is covered. Parent retains release authority for the next separate source delta. The immutable capture completion was sent before any such release.
