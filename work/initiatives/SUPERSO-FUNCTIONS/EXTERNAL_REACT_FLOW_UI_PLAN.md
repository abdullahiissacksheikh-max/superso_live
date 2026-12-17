# Interactive external React SDK workflow — plan before code

Approval requested. Current App only renders pending text and verifyFunctions is uninvoked; the completed static build does not close this software gap. This plan changes no source and calls no SDK method.

## Exact source and public API scope

Propose new `acceptance/functions-external/react/src/App.tsx`, a narrow main.tsx change to mount it, new `tests/flows.test.tsx` and new React README. Preserve the existing verifyFunctions export as an uninvoked helper; the UI does not invoke its automatic multi-step chain. No SDK/client/transport, backend, frontend product panel, canonical or frozen-run edits.

Declarations and targeted public methods were read from the reviewed0395 artifact, with hashes in the JSON. Use only new Superso({baseUrl,apiKey,timeoutMs}), auth.login, public token setters/clearers and functions.invoke/invokeAsync/getExecution/getResult/cancelExecution. Functions RequestOptions supports signal. Login has no public signal parameter; do not invent one. Cancellation reason is at most200 Unicode codepoints in this artifact. The five methods map to the existing four Functions routes; no custom HTTP service or guessed method is needed.

## Explicit nonproduction configuration and login

App receives a readonly approvedTargets policy: exact Development/Staging target label, versioned API baseURL, project UUID and logical project environment. The canonical entry defaults to an empty list, blank fields and disabled connection. No production/baseURL/key/token default or auto configuration from env, URL, storage, cookies or owner session. The user cannot make an arbitrary server safe by selecting a stage label; root separately approves target tuples before a real fixture release. Reject userinfo/query/fragment and nonmatching URLs. Synthetic .invalid targets are injected only in future mocked tests.

Explicit Configure constructs the official client without making a request. Login takes application-user email/password and uses auth.login with the public alert options explicitly false; no management identity is synthesized. Only the same current client/login visit may install returned access_token. Do not echo full session/user/token responses, store a refresh token in App, or automatically call auth/me/refresh. Local Disconnect clears public access/refresh token state and retires the client; it does not claim server logout/revocation.

Clear the API-key input after configuration and password on submit/every outcome. Keep credentials only in current memory, never app logs/persistent storage, error objects or query strings. Drop references on retirement; immutable JS strings and browser password managers are outside a cryptographic-erasure claim. Eventual real login remains separately authorized account/provider-policy work, not performed here.

## Visit, intent and response ownership

Any configuration draft edit/target change/disconnect retires the old client and clears auth/handles/results/intents/errors immediately. A→B→A is a new visit even with identical text. Login cannot be aborted through its public signature: fence its completion to the captured client/config/login attempt and never reuse an abandoned client. A new login retires prior subject-bound handles.

Function/input edits similarly invalidate old invocation/receipt/result/cancel UI before another request. Immediate refs/generations prevent same-event old-field submission; busy mutation fields are disabled/ref-guarded. Function requests receive a genuine AbortSignal. Local stop-waiting only stops the HTTP wait; it does not cancel admitted server work. A current-action sequence prevents late reads from overwriting newer cancellation/visit state.

Every mutation captures a fixed intent: function/input/mode plus current config/auth epoch, or execution/reason. Generate one UUID, retain it for explicit Retry same request after unknown outcome, and use a fresh controller for each retry. Do not automatically retry or generate another key after timeout/abort/uncertain5xx. Starting another invocation is an explicit new intent with a warning that earlier work may exist. Never replay an old intent after config/subject changes or silently pair an edited body with its old key.

## Controls and truthful outcomes

Offer separately labeled Configure, Login, local Disconnect, function ID/JSON input, Invoke sync, Invoke async, Refresh status, Get result and Confirm server cancellation. No call occurs on mount/render/configuration/receipt/state change; no auto polling. Status/result/cancel use the current returned execution handle, with ID/project/function/logical-environment checks; result.execution_id must match. The server remains the authorization authority.

Sync may return accepted or completed. Accepted is a receipt, not a fabricated successful result; async is accepted. Completed still may carry a failed/timed-out/canceled/dead-letter result. Render the actual result union: success output including null/false/0/empty string, or failure error without output. GET409/410 remain actual not-ready/expired errors. A running/queued handle with cancel_requested means cancellation requested, not canceled; terminal state is shown as returned. Never add automatic result/cancel calls or invent HTTP status fields absent from the SDK envelope.

Validate UUID, finite scalar-valid JSON/depth32/256KiB input before SDK invocation; reject unsafe integers rather than silently round. Do not build another serializer or HTTP client. Show SDK-decoded JSON as escaped text, not HTML or a fabricated fallback. Typed SupersoError status/backendCode/code may accompany a static safe explanation; never render raw details/config/headers/tokens. Unknown errors are generic. Use associated labels, password fields, keyboard submits, busy fieldsets, polite live status, alerts for errors, wrapped output and stable focus.

## Later verification and release

After source release, test the real0395 SDK through mocked fetch in fresh owned React/jsdom/esbuild outputs, with one React/DOM copy shared by tests and component. Unexpected requests fail the mock, never reach the network. Disclose ordinary SDK root/Media JavaScript dependency loading in the exact future test release; no held Media fixture/addon/probe is involved. Assert zero startup/config requests, actual login/headers/five method routes, synthetic credentials, no raw logging/storage, visit/login/read/cancel races, busy/same-event fences, exact uncertain-retry keys/bodies, accepted/completed/failure/null outputs,409/410, cancellation-requested semantics, escaped text and keyboard/focus behavior. SDK service mocks cannot replace this transport check.

The frozen assembler only permits four consumer inputs. A new App makes five production files, plus finite tests; root must separately review a NEW helper/manifest variant or finite staging release. Do not mutate accepted helper/stage/SDK runs or pass the old lock as a new resolution. Follow mocked component checks with fresh profile-wrapped noEmit/listFiles and Vite module/output audits against0395, then independent actual evidence review. No npm/install/lifecycle/network fallback.

Actual browser/OS workflow, real nonproduction targets/accounts/CORS/auth/services/provider policies, Firecracker/native executions and Development/Staging acceptance remain separate owner/coordinated gates. Default empty targets is an activation restriction, not proof that these workflows passed. This document records an actionable software plan, not full SDK/platform acceptance.
