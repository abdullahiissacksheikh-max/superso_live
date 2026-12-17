# Flutter SP01 independent review

2026-12-14 · feature/superso-functions · pending → in-progress → passed within the frozen static scope. Reviewer owns this report only.

FLUTTER_SP01_TASK.json and .run/functions/flutter-sp01-author/frozen-source.json matched SHA-256 2e2d7e237b52439aed133764b0915b446e2326bc4ef4097dfc5d86f01195847b at review. All four current files, frozen copies and respective before copies match the recorded digests.

## Findings

No blocking issue against the registered requirements.

* The normal request path passes the original relative path and method into the private response handler. Only POST invoke/cancel and GET execution/result with anchored UUID segments activate validation. The guard checks the effective response after interceptors and after shared non-2xx mapping. It requires true success, string message and object data. Accepted A01 and A04 require 202, completed A01 and A02/A03 require 200. The async module additionally rejects completed outcomes.
* Both invocation methods correlate the requested function. Read, cancel and result paths correlate the requested execution. Returned IDs require UUID syntax. Completed results match the execution ID case-insensitively and raw state exactly before the user decoder runs. The result parser checks expiration and mutually exclusive success/failure payloads. Metadata retains unknown states and extra fields, constrains environment and attempt count, checks calendar, clock and offset bounds, and converts dates to UTC.
* No public signature change. Only private transport signatures and helpers changed. The prior five-method fixture now uses canonical 202 responses for accepted and cancel, with reads still 200. Existing assertions and prior error, timeout, cancellation and retry fixtures are retained. Nine additional tests are present.

## Boundaries

Malformed 2xx envelope errors carry no status and therefore use the existing retry policy on retryable reads. The mutation retry opt-out is preserved. The unrelated-route mock covers a different path. A future negative fixture for the wrong method on a matching path would strengthen coverage. Code rejects whitespace-only failure codes, a stricter rule than the proposed schema's one-character minimum.

No formatter, analyzer, compiler, SDK, fixture or test execution. No external widget or package review. Historical archives do not establish provenance for these changed files. Full compatibility, refreshed artifact, release and shared-stage gates remain separate.
