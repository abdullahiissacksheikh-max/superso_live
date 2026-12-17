# Independent native broker runtime and HTTP review

Reviewer: root. Author: result_delivery. Status: scoped PASSED after BR02/BR03 corrections; root009/private registration remains a separate integration review.

The current scoped capture `.run/functions/native-broker-runtime-independent-corrected.jsonl` passed66 race cases with no failures/skips, including unchanged independent actual PostgreSQL/AES reproductions below. Three-package vet passed. Counts overlap response-hold review and must not be added to produce a full-platform test count. Exact corrected author source inventory is `.run/functions/native-broker-corrections-source-capture.json`.

BR02: a real operation MAC callback changed canonical configuration while leaving the stored hash unchanged; a later failure still committed corrupt configuration and a pending intent. Original failure: `.run/functions/native-broker-runtime-config-fingerprint-review.jsonl`. Current full canonical configuration, policy, actor and limits are revalidated after fingerprinting before intent commit. Unchanged independent regression now passes.

BR03: a valid cipher Open callback changed actual configuration during cached-result replay. Plaintext and corrupt configuration previously escaped. Original failure: `.run/functions/native-broker-runtime-cached-config-review.jsonl`. Cached reads now revalidate full current canonical authority after the IO before returning/committing. Unchanged regression now passes. This review did not author production corrections.

Reviewed dedicated capability and MAC trust separation, fixed database-only dispatch, native current actor/rules/resource ancestry, original attempt/capability binding, layered grants and byte/call/outstanding quotas, durable effect intent before domain IO, exact encrypted known replay, uncertain/no-blind-resend behavior, current policy/actor checks after callbacks and strict bounded private HTTP DTOs. Original engine capability/effect-fence review and009/accounting/custody response-hold review are separately recorded. Missing/unknown qualified providers deny; trigger actors remain denied until a real native delivery authority is integrated.

Actual host/key/provider qualification remains simulated in fixtures; no function/guest/compiler/VM execution occurred. No claim covers later service adapters, true runtime isolation, private network/firewall qualification, shared stages, Production, full platform acceptance or publication. Unknown earlier restricted verification remains UNRESOLVED and was not reproduced or bypassed.
