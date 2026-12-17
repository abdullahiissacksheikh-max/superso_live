# Permitted candidate 2223/110 evidence review

Independent reviewer: `qa_recovery`; 2026-12-12. Verdict: **scoped permitted-capture evidence passed**. Full backend verification remains **UNRESOLVED_RESTRICTED_SCOPE**. Evidence review only; no command rerun, Go discovery/build/test, restricted source read or affected-verification retry. Root retains ownership of releasing the source freeze and subsequent implementation.

Reviewed `.run/functions/permitted-current-7wq8em7s/{capture-result,source-before,source-after,stage-report}.json` and retained owned stage evidence under `.run/functions/stages/run-5v5o83hp`. Capture is completed exit0, zero stderr bytes and no changed paths. The two source manifests contain **1365 identical path/hash entries**. This independently compares recorded metadata; no current source payloads were opened or rehashed. Source categories are1019 backend,253 npm-SDK tree,71 Flutter-SDK tree,18 local tooling and4 acceptance files. Of the70 fresh Flutter recovery input hashes,69 are represented in both manifests with matching digests; pubspec.lock is not included in this combined manifest. The separate SDK evidence review matched all70 against current source and copied inputs, but this capture corroborates before/after stability only for its69 represented inputs. It does not create missing npm pre-move compiled hashes or dashboard source-prehash evidence.

The captured stage report exactly equals the retained stage `result.json`; its embedded regression object exactly equals `regression-result.json`. Unlike the historical1988 capture, this run retains sanitized terminal events. The exact `regression-outcomes.jsonl` SHA256 is **`5d3e618d23d282624c05ae7db7c7a6de7b525b5185847d8763ba3019e28d7f99`**, independently recomputed and matching the report. All2438 records contain only permitted terminal action/package/optional-test fields, with no duplicate event identities:

| Terminal outcome | Independently recounted |
|---|---:|
| Test/subtest pass |2223|
| Test skip |1|
| Test/package failure |0|
| Package pass |80|
| Package skip |134|

The one test skip is exactly `superso.io/core/internal/modules/media/tests.TestWebSDKInterop`, matching the reported explicit missing-prerequisite skip. **Package skip outcomes are separate**: their raw Output reasons were intentionally not retained, so this review does not infer134 skipped tests, assign unrecorded reasons, or hide those package outcomes. All214 selected packages have exactly one terminal package outcome. Every event's package belongs to that explicit selected set.

The only restricted exclusion is exact `superso.io/core/internal/modules/functions/nativeassembly`; no restricted package/descendant appears in selected packages or terminal events. Active-package exclusions are empty and the test filter is null. Both capture and regression records explicitly preserve UNRESOLVED_RESTRICTED_SCOPE and its restriction-evidence reference. The frozen harness digest equals the previously reviewed CLI-boundary candidate `cc8ba8d215b151960475d9fb41101504c42b688ad3501249c3f17e57942d9ba3`; this permitted regression is not a new race-run claim. Sanitized terminal outcomes make counts recountable, not a full raw diagnostic/transcript record or full-backend approval.

All **110 API checks are unique**, split55 Development-labelled and55 Staging-labelled checks. Both are owned disposable local fixtures with synthetic identities and the same retained API binary. Its independently computed SHA256 is **`46f622ba847a27911ce1cf5082b4f1998ba930a93da0d9ec3440fa3fd5677d94`**, matching the reports. Browser results are empty; Functions runtime remains explicitly blocked/unqualified and full_functions_acceptance is false. These labels do not represent shared Development/Staging, real tenant/runtime or actual browser acceptance.

Owned stage work has mode0700. Its `pg`, PostgreSQL log and both API-stage logs are absent after completion, consistent with the retained-artifact cleanup contract. This is evidence of fixture artifact cleanup, not an independent host process audit, current database query or unrelated shared-data cleanup claim.

Historical failed and successful candidate records were not replaced. This result is a frozen snapshot only; source changes after root releases the freeze require new scoped verification and are not covered by2223/110. The restricted package, earlier unknown verification, Media interop prerequisite, actual browser/platform/device, qualified host/providers/worker runtime, shared-stage, all17 tasks/126 full specifications, owner release and separately authorized deployment/publication remain open. No nativeassembly source/tests/review or interrupted hypothesis was accessed or reconstructed. Only this new report was written.
