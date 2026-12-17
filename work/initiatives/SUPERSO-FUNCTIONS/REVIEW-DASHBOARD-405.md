# Dashboard 405 route/API static review

Verdict: findings reported; no full dashboard integration acceptance. The six reviewed source files match their 405-input manifest SHA-256 declarations exactly. Both supplied endpoint inventories agree on methods and paths for all 62 management entries. Only saved manifest metadata and named dashboard/service/navigation source were inspected. No patch, Git/tree object, test, analyzer, browser, API, database, provider or held verification was used. No DG10 implementation was read or qualified.

## D40501 — project route loader can publish a stale visit

`ProjectLayout.tsx` lines 49–57 starts `projectService.getById(id)` on each id change and unconditionally applies success, failure and finally. It has no cleanup/abort, alive flag or visit sequence; it does not clear prior error on a fresh request. With A and B pending, a late A result can overwrite project B, and A's finally can dismiss B's loading state. A stale failure can also remain after B succeeds. This is a source-visible ordering defect, not an executed reproduction or backend authorization bypass.

The layout passes its project through Outlet at line 418. FunctionsWorkspace's parent-context comparison denies a mismatched function environment/project, so stale parent state can block the legitimate current workspace rather than proving cross-tenant backend access. The common ProjectLayout loader needs a separately released fix using current visit identity/abort and fenced success/error/finally plus fresh error reset. Synthetic controlled-promise A→B→A, late success/failure, unmount and recovery cases are a proposed future check, not run here. Existing create/context safeguards must remain intact.

## D40502 — service does not represent four management detail reads

The service represents 58 of 62 management method/path combinations. It has no wrapper for M11 GET source metadata, M23 GET configuration detail, M41 GET trigger detail or M50 GET secret metadata. Corresponding list/version endpoints exist, so this does not by itself demonstrate a broken currently registered panel or missing backend. It does mean the dashboard transport cannot be claimed to cover every management endpoint. If full endpoint representation is required, release additive typed, encoded, abort-aware GET wrappers and finite mocked transport cases separately. Do not infer a need to read secret values: M50 is metadata only.

## Matching integration behavior and limits

Both project navigation and Functions route registration require the same exact `VITE_FUNCTIONS_ENABLED === 'true'` flag. The routes are nested in ProtectedRoute and ProjectLayout. Explicit new/settings/audit/secrets/metrics routes coexist with function-ID wildcard routing. FunctionDetails delegates to FunctionsWorkspace, which routes the expected source/build/version/deployment/run/execution/configuration/trigger/schedule/metrics/limits/audit/settings views and renders an explicit unavailable page for unknown suffixes. Actual ProtectedRoute authentication implementation was not part of this review.

The named service uses encoded project/function/resource segments, idempotency headers for mutations, explicit upload FormData and an abort signal for direct source download. M33 has the approved deployment/time query type. All represented relative method/path pairs correspond to the canonical management inventory, including the separate M61 deployment logs and M62 source content routes. Base API-prefix/environment/CORS/auth enforcement and runtime field/body validation are not established by this limited source mapping; no server wiring or request was verified. Project quotas/secrets/metrics routes do not imply function-specific ancestry in the wire contract.

Existing endpoint implementation metadata still labels candidate slices and leaves Development/Staging verification false; its presence is not acceptance evidence. The 405 manifest is an input-hash declaration, not test or integrated-tree proof. The historical restricted removals, analyzers and other holds remain unchanged.

## Reviewed hashes

- `frontend/src/services/functions.service.ts`: `423d4de7b2f09275d2b5998af718719bcf7cfe01a35ba08a83eaec3c526c42eb`
- `frontend/src/routes/AppRoutes.tsx`: `c9a3678616f7e3d595dd2bb7d9a5e51d9a6d6aefb2d9f7568e4bb889b1ac42d0`
- `frontend/src/pages/projects/ProjectLayout.tsx`: `b40061ca849bb8fb778efc6c307c2ae64ca0c157ed4e858204273d3113aac5a1`
- `frontend/src/pages/projects/functions/FunctionsWorkspace.tsx`: `cfb580a1e452c43c509563733402a2a1317a5f35fe97760efea613b2fa4753e2`
- `frontend/src/pages/projects/functions/FunctionDetails.tsx`: `01e3b763f89c190c73fb2661f82e9597ea6b146a9832b96692eb381f65698f5f`
- `frontend/src/pages/projects/functions/FunctionsProjectSettings.tsx`: `2c62ffa92f116d8ea31dc8cee1cdf6582e728d5bc8f45e020d02a8a347c02ae4`
- `.run/functions/integration-candidate-iydnq3h2/freeze-hqeieusz/manifest.json`: `a072df450459c0bd216fc7f391819f92b3c4c483d6b027b5166e493bda2e2454`
- `SUPERSO_FUNCTIONS_RESEARCH/ENDPOINT_INVENTORY.json`: `316882f0a4321731444bf15a350f16a0664b3a7caf7b233f67b5fcc4eaee6a84`
- `work/initiatives/SUPERSO-FUNCTIONS/ENDPOINT_IMPLEMENTATION.json`: `cf58bed0097fedbd975639edc8fcea7b080051b88acdde40bff472e3bcbfba6b`
