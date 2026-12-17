# Owner read endpoint saved-evidence packet

Updated 2026-12-12T12:16:08.784831+00:00. Root author; independent review pending. All34 owner GET operations appear exactly once. No source, test, held-output, credential or infrastructure operation was performed.

The declared review column is copied metadata, not a new approval. Historical check labels are semantic matches to operation purpose from the exact archived2223/110 capture; they do not establish every per-route assertion. Empty label cells mean no label mapped here, not that a test does not exist. No later source is verified by this packet. Every full endpoint and shared Development/Staging flag remains false.

| ID | Purpose | Saved label count | Full acceptance |
| --- | --- | ---: | --- |
| M02 | List functions | 5 | OPEN |
| M03 | Get function | 0 | OPEN |
| M06 | List qualified runtimes | 1 | OPEN |
| M07 | Get runtime capabilities | 1 | OPEN |
| M10 | List source revisions | 0 | OPEN |
| M11 | Get source metadata | 0 | OPEN |
| M14 | List builds | 0 | OPEN |
| M15 | Get build | 0 | OPEN |
| M16 | Read build logs | 0 | OPEN |
| M19 | List immutable versions | 0 | OPEN |
| M20 | Get version metadata | 0 | OPEN |
| M22 | List config revisions | 0 | OPEN |
| M23 | Get configuration | 0 | OPEN |
| M25 | List deployments | 0 | OPEN |
| M26 | Get deployment | 0 | OPEN |
| M30 | Get retention policy | 2 | OPEN |
| M33 | List owner execution history | 0 | OPEN |
| M34 | Get owner execution status | 0 | OPEN |
| M35 | Get owner result | 0 | OPEN |
| M36 | Read owner execution logs | 0 | OPEN |
| M40 | List triggers | 1 | OPEN |
| M41 | Get trigger | 1 | OPEN |
| M45 | Get schedule | 1 | OPEN |
| M47 | Inspect deliveries | 1 | OPEN |
| M48 | List secret metadata | 1 | OPEN |
| M50 | Get secret metadata | 0 | OPEN |
| M52 | List secret version metadata | 0 | OPEN |
| M55 | Get project limits | 1 | OPEN |
| M57 | Get bounded usage | 3 | OPEN |
| M58 | Get bounded metrics | 1 | OPEN |
| M59 | Read owner audit history | 2 | OPEN |
| M60 | Get purge/retention operation | 4 | OPEN |
| M61 | Read readiness/deployment logs | 0 | OPEN |
| M62 | Download owned source revision | 0 | OPEN |

The JSON retains each actual path/response/status and its declared registration/review plus existing specification evidence references. Common gaps are current per-route owner/tenant/environment/resource ancestry negatives, projection and typed errors, query/cursor/byte/retention/provider boundaries where applicable, regression and independent same-candidate shared-stage checks. Binary/log endpoints require their own bounded access and redaction evidence; static routing is not proof of data access or secret protection.

Read packets do not infer write lifecycle, source/build/deploy/execution completion, runtime qualification or exactly-once effects. Newly implemented UI inspection/operation fixes and body-budget primitives need their own current source reviews. This packet does not rerun, reassign or retrieve any held verification.
