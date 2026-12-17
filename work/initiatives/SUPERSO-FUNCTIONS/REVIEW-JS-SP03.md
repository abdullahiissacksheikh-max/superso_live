# IMP10 independent review of JS-SP03

2026-12-14 · SDK reviewer · feature/superso-functions · ceae0d3

Pending → in-progress → passed for bounded static review. This report is the only reviewer-owned change. The criteria are required response fields, identity, status and terminal structure against the IMP08 A01–A04 contract and SDK types.

## Decision

No blocking finding in scope. The four method/path guards preserve unrelated transport behavior. A01 binds accepted to 202 and completed to 200, requires the requested function, and restricts async to accepted. Completed IDs and terminal states must agree. A02/A03 require 200 and A04 requires 202, each matching the requested execution. Result branches distinguish explicit null output from missing output and reject contradictory output/error combinations.

JS-SP02 items 1–3 are corrected in source. The transport requires a string message. Shared A01/A03 results require a nonempty failure code. The timestamp check bounds clock and offset components and compares Gregorian calendar components to reject normalized impossible dates. Ordinary fixtures supply a message and isolated negatives cover absent/numeric messages, February 30 and 24:00. The saved suite lacks a direct empty-code negative, so that correction has static evidence only. Add otherwise valid A01 and A03 fixtures with an empty code to guard against regression.

For JS-SP02 item 4, additive metadata is intentionally tolerated for consumer compatibility. This review does not certify full closed-schema validation against openapi.functions.proposed.json.

## Retained evidence

In .run/functions/js-sp03-5uyk4b35, compile, test-compile and functions-test each record exit 0. All six saved stream digests match. Both resolution records report pinned inputs and zero unexpected paths. The author log records 12 passed, zero failed or skipped. Current and staged SHA-256 values match.

| File under supersosdk | SHA-256 |
|---|---|
| src/client/HttpClient.ts | c6a4d432ee1874e5d46b113c7d5ba065b737ed693418cffe3073a6b1cb124882 |
| src/functions/functions.ts | 817ea952db2e57e84088bd48d111f284316b562913a6c6d15ebdba25dd950190 |
| tests/functions-contract.test.ts | 9d431b7af203f61e3e3fdc1656a90d3c65591812d773c821ef7e0f98fd2654bb |

No reviewer execution. Full SDK regression, package, release and shared-stage gates remain separate.
