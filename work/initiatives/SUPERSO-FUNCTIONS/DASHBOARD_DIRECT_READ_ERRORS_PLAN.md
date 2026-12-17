# Direct dashboard errors and read visits — exact proposal

Read-only DG03 candidate, 2026-12-12. Guidance source stays frozen under independent review; no source/test release active.

| Current path | Exact gap | Existing guard / narrow change |
|---|---|---|
| FunctionsOverview initial M02/M06 catch | e instanceof Error ? e.message : fallback drops ApiError.requestId/code presentation | AbortController +generation +renderQuery identity; listQuery-tag immediately hides old query/project data. Already avoids stale success/error for that native query scope. One atomic error presentation tuple; keep exact existing query guards/startclear/successclear. Render optional actual ID inside existing error alert, no setter/header/clientID fallback |
| FunctionsOverview Load more catch | Same string-only setError discards actual validatedID | Current query/list checks, ownedcontroller+generation+identity, duplicate-loadmore ref and cleanup including unmount. Same presentation tuple under existing request guard; no new API, correlation UUID or pagination policy |
| Overview CreateDraftPanel catch | Child e.message string drops ID from actual ApiError | alive +isCurrentScope and creation-only keyed p/context/env retirement; private stablebody/idempotency replay already correct. Atomic message/RID under same creationvisit guard, clear on nextsubmit/success/scope. Keep body/key/currentqualifiedruntime/context gates and read Retry behavior unchanged; no useAction migration |
| SourcesPanel.download | Catch passes e.message to manual string-only action.setError; any actualApiError ID lost | No local AbortSignal or request/visit/alive check around awaitedBlob, createObjectURL or anchor.click; revoke only afterclicknormalpath, not finally. Download-only currentvisit/ownedcontroller/latest sequence; row ancestry beforeGET, existing signal parameter, current checks afterawait and beforeURL/click; URL revoke in finally. Local readerrorpresentation scoped/tagged independently from source upload mutation state. Never inspect/log/previewBlob bytes or run source |
| ExecutionDetailPanel terminal result read | Catch action.setError(String(e)) loses actualID and structured safe code/status message | Current result state is plain useState unknown; direct callback awaits svc.result then unconditionally setResult. No local cancellation/identity/alive guard; button onlyterminal +mutationbusy checks. Result-only owned visit/controller/latest seq and scope-tagged data/error; pass existing signal; validate current M34 ancestry beforeGET, returned execution_id/knownM35state beforedisplay; old success/error ignored even abortnotobeyed. No mutation key or extra GET needed |

## Existing boundaries

**ApiError:** Only actual instanceof ApiError and its already validated optionalrequestId. Existing APIclient accepts actual body/header sources with Unicode/UTF8/size/conflict rules; no changes proposed to it

**shared:** problem(error) already formats safe401/403/404/409/code/message. ErrorState accepts string+optionalrequestId+retry. useAction.setError(error:string) is stablewithinvisit and clearsID, run capturesID but appends mutation uncertainty and allocatesintentUUID. Neither run nor stringsetter should be used as a fake read transport

**source_api:** M11 source content existing svc.downloadSource(p,f,id,signal?) responseTypeblob, returns Blob; M10 Source DTO already has id/project/function/environment. No service change needed

**result_api:** M35 existing svc.result(p,f,executionId,signal?) already accepts optionalAbortSignal. Result DTO has execution_id/expires_at/state plus outputORerror, NOTproject/function/env. Do not invent those fields; current M34 source ancestry and nativeGET authority supply parents

**binary_error_limit:** responseTypeblob errors may be rawAxiosError rather than ApiError because existing interceptor recognizes JSON data.error/errors, not Blob payload. UI preserves an ApiError ID when it exists; rawAxiosError receives no inventedID. No blob.text(), header fallback, response.details traversal or transport/RIDvalidator modification in this plan

## Minimal shared presentation choice

**choice:** One small exported pure presentation factory beside existing problem/ErrorState, e.g. captureProblem(error,fallbackStaticMessage) -> {error:string,requestId?:string}. Every caller stores its output atomically with its existing/local visit tag

**rules:** ApiError uses existing problem() and its optionalvalidatedproperty; Ordinary Error preserves itsmessage; unknown values use staticcallsite fallback, never stringify/serialize arbitraryvalue; No details/response/config/header/body/stack retention; no ID normalization/generation/fallback; No activity/auth claim: callers must hold currentvisit/controller/generation guards

**why_not_run:** READs must not allocate/reuse mutationidempotency keys or display requestmayhavebeenaccepted mutationcopy

**setter:** Keep useAction.setError(string) signature/identity/manualclear behavior unchanged. Existing hooks/run/resource paths do not need refactor

**optional_alternative:** If root prefers hookmethod, additive captureError(unknown,staticfallback) must use same activevisit/alive guards and atomicstatus without changingpending/running/notice/mutationkey; still cannot alone guard download/result SUCCESS. Purefactory+localreadtuple is smaller and avoids mixing read/mutation lifecycle

## Guard both read success and error

**scope:** Dedicated readvisit observed from current p/function/environment and actual router location visit; result adds executionId. Use monotonic observation of latest locationobject/scope, not cache by reused location.key or data-suppliednonce. Do NOTremount/reset entire SourcesPanel/source editor just to fence download

**visibility:** Localreadstate stores visit+request sequence; renderdata/error onlyif exactcurrentvisit. Scopechange hides previousdata/ID immediately beforeeffectcleanup. Newread clears priorreaderror/ID/resultfor that request

**cancellation:** Own AbortController perlatestread; superseding request aborts previous; effectcleanup on scope/unmount aborts. After everyawait check alive/currentvisit/currentrequest/controller beforedata/error/sideeffect. Abortignored => stale outcomes ignored, not claimed stoppednativework

**source:** Validate selectedSource id and p/f/env beforeGET. OnlycurrentmatchingBlob maygetownedobjectURL, then recheckcurrent beforeanchorclick. Revoke exactly that ownedURL in finally evenclickthrows/visitretires. Staleblob neverclicks. No bytes/text/digest/ZIPparse/log/export beyond intended currentowner download

**result:** Validate currentM34 row id/p/f/env and terminal state beforeGET; returned M35 execution_id must match canonical currentID and state be known terminal union beforeJsonValue. Do not require nonexistentparentfields or infer runtimeproof. WrongID/staticinvalidshape => staticunavailableerror beforeoutputcanarydisplay

**mutation_independence:** Do not alter source editor packaging/validation/hash/upload, build/deploy handoff, execution cancel/retry, M33 filters, guest framing or broker/worker code. Readrequest state is local, no sharedpending mutationkey. Keep nativeownerAPIauthority unchanged

**limits:** Clientabort is best-effort; a clickeddownload cannot be retracted. No Blobzeroization/globalRSS/servercancel/drain/workerlog proof claimed

## Staged source ownership after exact release

**A correlation surface +Overview:** frontend/src/components/functions/shared.tsx additivepurecapturehelper only (or approved additivehookmethod); frontend/src/pages/projects/functions/FunctionsOverview.tsx error tuple/catches/render only; NEW frontend/tests/functions/direct-error-correlation.test.tsx. Existing Overview initial/more query guards and childcreatescopeguard retained; no creation/list refactor beyond atomicpresentation

**B guarded source download:** frontend/src/pages/projects/functions/panels/LifecyclePanels.tsx SourcesPanel.download/read-only local controller/presentation slice; NEW frontend/tests/functions/source-download-visit.test.tsx. Do not touch source packaging/editor/upload/handoff; actualcurrentlocation/scope readguard, no wholepanelreset

**C guarded terminal result:** frontend/src/pages/projects/functions/panels/ExecutionPanels.tsx ExecutionDetailPanel result-read-only slice; NEW frontend/tests/functions/execution-result-visit.test.tsx. No M33 helper/history/RunPanel/cancel/retry semanticchange; service alreadyhas signal

No service/APIclient/DTO/backend/SDK change is needed: both existing owner read methods already accept signals. Do not change frozen capture sources now.

## Permitted future mocked checks

- Helper and Overview: actualApiError ID/code/statuspresentation vs lookalike/noID/unknown Error; no values/details/headerfallback; atomicclears underexistingquery/createguards
- Source: stubBlob/ownedURL/anchorclick only, no actualOSdownload; late success/error acrossp/f/env/location/A-B-A/unmount ignored evenignoredAbort; URL revoked on throw; wrong row noGET/URL/click; no blobcontent DOM/log
- Result: syntheticfiniteJSON only; late success/error/currentM34ancestry/same-execution repeats/actualroutervisits fenced, wrongexecution_id payloadcanary neverrendered, succeedednull valid DTO preserved
- Read calls receive AbortSignal, issue once, never mutate/cancel/retry/UUID/idempotency method; shared setError(string) and mutationrun behavior preserved
- Meaningful fresh affected mockedOverview/M33/config/handoff/request-ID suites/appTS after every relevant coordinated source freeze; no browser/network/API/DB/provider
- Preserve initialfailures/sourcehashes and independentreview; no old122/119snapshot reused as newsourceproof

## Decisions requested

- Approve minimalpurecapturefactory versus additivehookcaptureError; recommendpurefactory withlocalreadvisit state
- Approve staged A/B/C exactsource/testownership afterGuideindependentcapturefreeze, not active now
- Acknowledge binaryrawAxios error ID limit as separate transport gap; no blob/header/RIDvalidator changes in this slice

The binary-error limitation matters: preserving only actual ApiError correlation is honest, but cannot promise IDs for rawAxios/Blob errors. No reading/printing Bloberrorbody or rawheaderfallback is authorized by this UIproposal. No tests/source/actualpayload/heldscope action occurred. Report approval requested, not implementation approval.
