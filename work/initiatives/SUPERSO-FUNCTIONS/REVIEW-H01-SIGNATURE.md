# Independent H01 raw signature primitive review

Status: scoped passed, 2026-12-12. Author: root. Reviewer: independent
recovery QA. Scope: three frozen httpingress source/doc files only; all hashes
match IMPLEMENTATION_EVIDENCE. Saved24authorracecases/vet are historical proof.
Reviewer owns only signature_recovery_review_test.go plus this report/manifest.

Acceptance: approved chapter09/OpenAPI raw timestamp.event-id.body HMAC-SHA256,
exact case-insensitive header uniqueness, bounded input/header/key, inclusive
300second nanosecond-accurate skew, constant-time MAC and detached metadata.
No endpoint/secret retrieval/event persistence/dedupe/admission/runtime scope.
Unknown terminal restriction "This content can't be shown" remains UNRESOLVED;
no reproduction/bypass/hidden-content reconstruction. Pure trusted bytes only.

## Independent verification

`.run/functions/httpingress-signature-independent-recovery.jsonl` passed26race
cases, zero failures/skips; package vet passed. All three frozen author hashes
match before/after; source unchanged. New reviewer file adds an independently
Python-stdlib-calculated uppercase raw UUID/binary body HMAC and digest vector,
proves UUID case normalization cannot substitute signed header bytes, verifies
caller body/key buffers stay unchanged, and denies missing/oversized keys with
zero authentication metadata. Existing tests cover exact Python known vector,
both300second boundaries and±1nanosecond, body256KiB/oversize, duplicate/case-mixed
headers, exact body whitespace/newline, invalid timestamp/signature/key and output
detachment. No implementation finding in this pure scope.

Static comparison against canonical chapter09 and local proposed OpenAPI H01
confirms exact three header names, UUID trigger/event IDs, nonnegative Unix
seconds, lowercase64hex HMAC-SHA256 over raw timestamp + dot + raw event text +
dot + exact body. Constant-time hmac.Equal compares signatures; body/key/header
bounds precede MAC work. Return is detached IDs/time/body digest only. A supplied
trigger UUID and secret are not independently proven related by this primitive;
trusted Core must resolve current trigger-bound secret/clock before using it.

Exact frozen source/reviewer hashes:
[H01_SIGNATURE_RECOVERY_SOURCE.json](H01_SIGNATURE_RECOVERY_SOURCE.json).

No endpoint/listener/DB/provider/secret lookup/admission/tenant code was installed
or executed. Arbitrary signed bytes authenticate here; SignedEvent JSON/schema
and compressed/raw HTTP read bounds must be enforced by future ingestion. Durable
trigger+event+body replay binding, current policy/secret recheck on every replay,
outbox/quotas/recursive limits and qualified trigger execution are still open.
This does not pass full H01 or any stage/runtime/platform/release gate. Unknown
terminal-restricted verification remains UNRESOLVED without bypass.
