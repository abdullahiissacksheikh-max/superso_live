# SDK and mocked UI recovery evidence review

Independent reviewer: `qa_recovery`; author: root; 2026-12-12. Verdict: **saved local outcome counts and stated scope reconciled**, with source-attribution limitations below. Evidence review only; no test/compiler/analyzer rerun, source change, dependency resolution, platform/browser launch or raw Flutter doctor-diagnostic read.

## npm candidate

SDK_NPM_RECOVERY_REGRESSION.json agrees with `.run/functions/npm-sdk-regression-ictp4zr8`: compiler exit0; initial test exit0; seven compiled test files. The raw text report independently contains192 passed cases and exactly two explicit monorepo-path skips, matching totals194/192/0failed/2skipped. Its SHA256 matches the recorded `78bd003f1cb39689000985de76542563284dec32e37e02567faf491ccf5e0ffc`.

The follow-up passes **exactly the two skipped case names**, `SDK ↔ backend route parity (monorepo checkout)` and `backend events.go AllEvents matches (monorepo checkout)`, with exit0,2pass/0fail/0skip. Owned layout links point to the exact current-workspace Media events source and route inventory; both recorded input hashes match independently. This supports **194 distinct cases covered across two runs**, not196 distinct cases or a single194-case unskipped invocation.

Root records that emitted output was moved by rename into the owned layout, with source links added and no test-code edits. No independent pre-move compiled hashes were retained, so byte-for-byte initial/follow-up identity is not independently proven by these artifacts. Root additionally attributes npm source stability to the pending combined capture's09:14 source-before manifest; its final source-after was not yet available for this review. No scripts, global install or existing SDK output deletion is claimed. Version0.5.2 is the repository candidate, not a newly published package.

## Flutter candidate

SDK_FLUTTER_RECOVERY_REGRESSION.json agrees with corrected-report.json and the actual corrected JSONL under `.run/functions/flutter-sdk-regression-6lgdl9j4`. Independently recounted310 testDone events are **299 nonhidden successes plus11 hidden loader successes**, zero failures/errors/skips, and one final done success:true. Only299 are counted as user test cases. Analyzer machine output independently contains82 INFO records and no ERROR/WARNING records; analyzer exit0 is recorded. Infos are not silently counted as a clean zero-diagnostic analysis.

All70 recorded lib/test/pubspec/analysis-options input hashes match both the actual `superso_flutter_sdk` workspace and the owned candidate copy. The candidate package_config self-package root is the owned copy; other dependency roots are absolute cached locations. Those cached dependency payloads were not independently requalified. Copied and existing original package_graph hashes match `feb6ca32cce2cbdc36335af563ddde0fa899b411da57a7b080299d1b43a44c48`. No dependency resolution/pub invocation or source change is inferred.

The initial report preserves test exit1, zero test outcomes and no done event. Its missing-package-graph tool crash is not counted as success. The correction copied the existing resolved graph only; initial raw doctor/crash diagnostics were not read or printed by this reviewer, and no issue creation is claimed. The older SDK310-case checkpoint belongs to its own snapshot and is not substituted for this fresh299-case run or treated as a proven regression without a separate inventory comparison.

## Dashboard mock scope

DASHBOARD_RECOVERY_REGRESSION.json agrees with `.run/functions/dashboard-regression-o8qudyi3/report.json` and raw ui.tap: independently counted **21 ok events, zero not-ok and zero skip**, with the same summary and recorded exit0. These are mocked React/jsdom/transport cases. Root confirms no separate source prehash or combined-capture UI coverage exists for this run; exact current-source attribution therefore rests on the author record, not independent before/after proof. No actual browser, responsive/visual/platform verification or acceptance of all20 complete workflows follows. The separate Chrome OS_PERMISSION block remains unverified without retry/relaxation.

All three records correctly retain local candidate scope. The reviewed counts must not be combined into a full-platform acceptance total or used as shared Development/Staging, actual Functions runtime, device/platform build, publication or release proof. Product source freeze remains root-owned. Both restricted verifications are untouched/unresolved; no whole-backend or nativeassembly source/test/review was accessed or run. Only this new report was written.
