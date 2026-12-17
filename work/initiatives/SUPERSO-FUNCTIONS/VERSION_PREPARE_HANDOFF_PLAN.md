# Version to deployment preparation handoff — proposed design

Status: approval, root decision required before code. This is a documentation-only implementation plan, not implementation or workflow acceptance.

Choose a route-state draft handoff into the existing deployments route. A version detail form avoids state parsing and a destination read, but duplicates the existing M24 form, idempotency, configuration, errors and readiness/activation flow, or requires a larger shared-form refactor. The route-state option keeps one preparation workflow with a small, explicit untrusted-input boundary.

## Existing contract and exact scope

`VersionsPanel` selects an immutable version ID. `LifecycleInspection` already calls M20 and checks the returned ID, project, function and environment. Only that successful current inspection should offer “Prepare deployment from this version.” A list row alone is insufficient. Its internal destination is the existing `/dashboard/projects/{projectId}/functions/{functionId}/deployments` route.

M20 is the existing owner GET version resource. M24 is the existing POST deployments call, with `DeploymentCreate` version_id/configuration_id UUID fields and the existing Idempotency-Key. An accepted preparation is not readiness or activation. Existing service methods and models already support both calls.

The proposed source change is only `frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx`, plus new `frontend/tests/functions/version-prepare-handoff.test.tsx` and task/evidence updates after approval. No new endpoint, route, service/model, SDK, shared hook API or ConfigurationPanels change is needed. ConfigurationPanels was not inspected while concurrently owned.

## Draft and visit ownership

Use a small closed local record: kind `functions.prepare-from-version/1`, projectId, functionId, environment, versionId. Reject arrays, unknown fields, malformed primitives, invalid/nonzero UUID version and mismatched scope; use current workspace project/function values for calls. Do not carry configuration, a full response, manifest, authority, generation, redirect or automatic-action flags. Ignore invalid hints without dumping them or fabricating server diagnostics. No client nonce is an authorization substitute.

A private destination child must be keyed by project/function/environment **and the actual location visit**, including same-path navigation. The current outer path key is insufficient. Back/Forward A→B→A must remount/revalidate, rather than restore a cached accepted result or old configuration. Test same-path push and replace as well as ordinary navigation; location identity must come from the router, not the hint.

A fresh visit starts with empty configuration and no old selection, confirmation, error or action outcome. The valid hint may initialize the version text once as an unverified draft. Read completion must never assign draft fields. This prevents a delayed response overwriting edits. Each current valid version draft receives a fresh M20 read with existing abort and generation fences. Require exact ID/project/function/environment before enabling Prepare. Editing version immediately invalidates its validation and clears configuration; invalid/empty text makes no read. A failed read leaves an editable draft and the actual ordinary read error, with no inferred configuration.

## Mutation boundary

Navigation, effects, reads and readiness produce zero mutations. Only explicit submit with the currently validated version and a user-chosen configuration calls existing M24. Disable editing/duplicate submit while busy. Preserve the existing intent-bound idempotency behavior: unchanged uncertain retry retains its key; changed scope/version/configuration creates a distinct intent. Fence late mutation outcomes to the same visit. Validate the accepted response’s ancestry and requested version/configuration before displaying a preparation success; do not imply completion. Activation remains the existing separate ready-state and current-generation confirmation.

M20 confirms current scoped metadata, not artifact/runtime/host qualification. Do not invent a client runtime-equality rule or current/latest configuration guess; the server remains the preparation authority.

## Required independent acceptance

The companion JSON gives the exact adversarial cases. They include current-source link visibility; invalid/foreign route hints; same-path and project/function/environment A-B-A; stale ignored-abort reads; edits during reads; configuration clearing; no automatic mutation; exact M24 mapping and idempotency; stale/mismatched accepted responses; and unchanged lifecycle/readiness/request-ID behavior. Reuse the existing mocked harness and app TypeScript in isolated outputs after the author freezes the candidate. Coordinate that capture with the Configuration author; this plan runs no tests now.

Root approval is the next step. Actual browser, shared-stage, runtime and full workflow gates remain open. No held verification or generic fixture/Runner lookup is needed or authorized.
