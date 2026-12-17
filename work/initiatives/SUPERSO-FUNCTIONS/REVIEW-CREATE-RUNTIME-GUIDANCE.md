# Independent create-runtime guidance review

Reviewer: result_delivery; 2026-12-12. **Scoped independent review PASSED; no blocking product or legacy-fixture finding.** This reviewer did not author the new Overview guidance or root's two create-fixture corrections. Earlier unrelated Functions UI work is not reapproved by this review.

Reviewed frozen product `FunctionsOverview.tsx` SHA `ef12f7675a3dc7b4f00ca387db8e93ddd2c5504ab93888cd338efb4d82d7bac4`, author guidance tests `5964d1fbbb3c0324f2a61bc77f0feb3a74a0abdf4d44a31b10c8bcb100406cf5`, and root legacy fixture `ui.test.tsx` SHA `57aa206c3f386d821bfc214e48e2679bd2ac8caf2dc6e7a849bd4ece2848cf7f`. All22 captured product/protected/fixture/runner/config hashes matched before and after verification. Full records: `.run/functions/create-runtime-guidance-review-q472lne3`.

## Product source conclusions

- Create scope uses the actual Outlet project's name/environment/ID and a canonical nonzero route UUID match. Missing/mismatched/invalid context disables creation without adding a fallback project or changing list/status behavior. Case-only UUID identity remains the same logical create scope.
- Guidance shows the **current selected** qualified M06 row's ID/language/toolchain/OS/architecture/protocol. Capability strings are React text; malformed capability metadata is reported unavailable. No language-specific filename guessing, new runtime/readiness request, worker-capacity claim or privileged data path. Registry qualification is explicitly distinguished from server build/worker/readiness checks.
- Submit repeats current-scope/current-registry/current-qualified-selection checks, with a synchronous duplicate-create ref. A revoked/injected old option cannot create. Create payload remains exactly name/description/runtime_id and the existing project path/idempotency contract.
- Create visit identity is separate from list-query state: ordinary search/status/registry reload preserves draft/busy state while suppressing stale facts/submission; actual context/project/environment retirement remounts only the create state. Query-generation/reference and abort guards protect M02/M06 responses.
- Late retired create success/error cannot notify, close, clear or refresh a new visit, including mounted valid A→B→A and same-route A→invalid→A. Same current intent retains its body/key across uncertain retry and harmless context rename/canonical-case changes; a genuinely retired visit receives a fresh key. Context-name updates show the actual new name without invented requests.

These conclusions are client/component behavior under actual React/router/jsdom with mocked owner services, not proof that a registry/runtime/host is qualified or that backend authorization can be replaced by a UI check.

## Independent root legacy-fixture correction review

Compared the recoverable backup `.run/functions/create-guidance-legacy-fixture-btu9xjjn/ui-before.tsx` (verified SHA `36f6b3dce0d98198d3c1f404061fc3ff72c7f3ffae29b49362731e3f208d707a`) against frozen57aa206. The delta is limited to:

1. Mount helper accepts optional project name and optional navigation mapping; default A/B link paths remain identical for the other45 cases. It passes through existing context, with no fabricated production fallback.
2. The two Overview-create cases use canonical project UUID/context/name and corresponding navigation/response project IDs. The A→B→A expected visit values change to those actual route UUIDs.

Original pending/busy, duplicate mutation, body/stale-result and no-late-refresh assertions are retained. This supplies valid context for the stricter create contract instead of weakening assertions or bypassing product guards. The unchanged corrected47-case suite passed freshly during this review; root's correction is independently accepted within this fixture-only scope.

## New reviewer cases and fresh verification

NEW reviewer fixture `frontend/tests/functions/create_runtime_guidance_recovery_review.test.tsx`, SHA `2f43daef02f4def52bf7316d0919c682b9f6b40cdce0896354c9564b9918f3b5`, adds seven cases:

- Refreshed revocation removes a formerly selected runtime and rejects an injected retired option before permitting the actual qualified choice.
- Mounted same-route A→invalid→A discards a late error and gives a new identical intent a fresh key.
- Canonical context-ID case/name update preserves a current uncertain-create replay without guidance requests.
- Late tenant-A M06 completion cannot replace tenant-B facts, unabort the old request or change B's create binding.
- Same qualified ID refresh displays new actual facts and honest malformed-capability fallback, preserving the draft.
- M02 failure hides stale registry facts and blocks synthetic create until the existing retry succeeds.
- Fully valid mounted A→B→A ignores stale create success without clearing/closing/refreshing the current same-intent draft.

Fresh results: **119 existing affected mocked cases +7 independent cases =126 distinct final cases,0failed/0skipped**. Existing groups: guidance10, legacy author47, prior closure reviewer11, request-ID7, M33filters7, audit5, overview status7, configuration draft11, version handoff14. App TypeScript exited0 with no diagnostics; its build info is under this unique owned run, not the shared source/tool tree. Source invariance and all captures are recorded in the companion review JSON.

The first reviewer six-case capture had4pass/2fail because this reviewer's request-count assertions omitted the **pre-existing successful-create list/registry refresh**. Original fixture/capture are preserved. Corrected assertions check no extra request before create and exactly one existing refresh afterward; product files were never changed. The corrected six-case pass is a subset, not added to the final count. A seventh mounted-valid-ABA case was then added and the final reviewer seven-case run passed. Existing119 and app TypeScript were not needlessly rerun after adding a test-only file; their product/config inputs remained byte-identical through the final capture.

## Scope and immutable handoff

Only the new reviewer fixture/report/evidence were authored. Lifecycle, Configuration, Operations, service/shared transport, M33/Audit, author product/test, root legacy fixture and other captured files remain unchanged. Final immutable source capture SHA `ec1aac820ae5c09aee3811fee09e8e2b2be427a1cc624d064df13183e850b76f` was signaled to root before later production edits; future changes define a new candidate and are not covered here.

No browser/network/backend/provider/install/SDK/Flutter/private-worker/root-Metric held document or held verification was accessed/run. Flutter source archive and current npm artifact remain frozen under their own reviews. No actual browser accessibility, visual/platform/device, live Development/Staging, tenant/runtime, all20screens×7states or whole IMP09 completion is claimed. Root owns integration/task advancement beyond this scoped independent implementation/fixture review.
