# IMP10 independent review of JS-SP02

2026-12-14 · feature/superso-functions · ceae0d3 · SDK reviewer

Pending → in-progress → corrections requested for complete receipt validation. Independent static scope only. Reviewer owns this report. Dependencies are the IMP08 A01–A04 wire contract, IMP10 source and existing local evidence. No execution, package or stage approval.

## Findings

1. HttpClient.ts lines 185–198 checks success and status but accepts missing or non-string message. Every A01–A04 success schema in SUPERSO_FUNCTIONS_RESEARCH/openapi.functions.proposed.json requires a string message. The positive uppercase-ID mock already demonstrates this gap. Supply a valid message on all ordinary fixtures, including negatives testing unrelated checks, and add dedicated malformed-envelope cases.
2. functions.ts result accepts an empty failure code on both A01 and A03. ExecutionResult requires at least one character. Exercise both branches with otherwise valid metadata.
3. functions.ts timestamp checks a pattern and Date.parse. JavaScript can normalize invalid dates such as 2026-02-30T00:00:00Z and 24:00:00. Check calendar and clock ranges before accepting execution and result metadata.
4. The proposed schemas forbid additional properties on envelopes, invocation outcomes, executions, results and failure objects. The implementation accepts extra fields beyond the explicit output/error/result conflicts. Resolve strictness before claiming full schema compliance. Arbitrary user output must remain separate from these closed metadata objects.

## Checks that passed

The five public operations match the route inventory and 09/10 specifications. Method and anchored path checks apply to the four application shapes. Other services, GET on invoke and trigger event ingestion stay outside the guard. Dynamic segments allow any single nonempty segment in the transport, with UUID validation in the public module. HTTP errors still take precedence. A01 distinguishes 200 completed from 202 accepted and async requires accepted. Execution and result IDs match case-insensitively, completed states agree, A02/A03 require 200 and A04 requires 202.

## Evidence

Existing .run/functions/js-sp02-48mqnacd records compile, test-compile and functions-test exit 0. All six stream hashes match the logs. Both resolution reports record pinned inputs and no unexpected paths. The saved test output reports 12 passed, zero failures or skips. SHA-256 matches for current and staged files follow.

| File under supersosdk | SHA-256 |
|---|---|
| src/client/HttpClient.ts | fd8892a0fbaf8302aa67e7177870eda7e3903280115846ebee09cb02c8a4217b |
| src/functions/functions.ts | 681334039260c9aa73d0666c22193a65a484385bd8e5ba516b04813a30f11855 |
| tests/functions-contract.test.ts | e07ace5a223c36df0dc308cb119f0c65ca3be1b387bc3fb78e75d06d59de48e6 |

No independent rerun. SDK change-impact gates for package compatibility, broader regression, release documentation and shared stages remain outside this review.
