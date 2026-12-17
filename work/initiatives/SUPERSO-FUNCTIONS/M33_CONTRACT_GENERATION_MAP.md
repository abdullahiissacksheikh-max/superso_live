# M33 contract generation and amendment map

2026-12-12; metadata/source audit only. No generator, validator, application, test, database or API ran. No canonical, generated or historical research artifact changed. Paths below refer exclusively to this worktree. Historical path strings in evidence were not followed. This plan awaits root approval before any amendment.

## Actual source versus derived path

| File / location | Current role and relevant behavior |
|---|---|
| `SUPERSO_FUNCTIONS_RESEARCH/openapi.functions.proposed.json`, `paths["/api/v1/projects/{projectId}/functions/{functionId}/executions"].get` | Reviewed canonical JSON input. `operationId=M33`. Two path parameters and six inline query parameters: limit, cursor, status, search, sort, environment. No deployment/time filters today. `components.parameters` is absent/empty; there is no reusable common-query component to amend. |
| `ENDPOINT_INVENTORY.json`, M33 | Canonical identity/audience/effect projection: GET, existing path, owner, no request body, Execution[] response. Query fields are not stored in this inventory. No identity change needed. |
| `research_tools.py:16–17,36–48` | `render()` loads seven canonical JSON inputs: endpoint inventory, OpenAPI, schema, constraint inventory, test-case inventory, implementation-task inventory, requirement inventory. Chapter09 is assembled from endpoint identity plus each matching OpenAPI operation. Its Parameters sentence enumerates `op.parameters`; its Authorization paragraph includes `op.description`. Parameter **descriptions/schema constraints are not individually rendered**. |
| `research_tools.py:9,65–72` | Six targets:08,09,17,18, illustrative SQL, traceability matrix. Default/check computes all six and compares bytes; explicit write writes **all six**, not just M33/chapter09. Path root is the renderer's own directory, not shell cwd. |
| `09_API_ENDPOINTS_CONTRACT.md:514–523` | Derived M33 section currently has exactly the six baseline query names. Common list semantics at line15 apply broadly; usage/metrics31-day policy is separate. Editing chapter09 alone would be lost on generation and create parity drift. |
| `GENERATED_ARTIFACTS.json` | Provenance declares09 derived from OpenAPI+endpoint inventory, and all six renderer targets. Other manual chapters/inventories remain reviewed inputs. |
| `write_contracts.py`, `reconcile_blueprint.py`, `finalize_research.py` | Current compatibility entry points delegate to `research_tools.main`; they are not active builders of OpenAPI parameters. Do not revive retired templates or edit them to add a second OpenAPI source. Other named legacy helpers were searched narrowly for parameter/build references; no new source was established there. |
| `validate_research.py` | Broader historical documentation validator, not an M33 generator. It checks operation ID/method/path parity, schema/examples and local refs; its path-parameter check does not establish query pairing/range/UUID ancestry semantics. It also follows historical SOURCE_BASELINE entries, scans Markdown links, reads source hashes/Git state, and in final mode checks historical manifest/evidence. Do not run it automatically under current held-source boundaries. |

The proposed OpenAPI is an engineering contract; neither generation nor metadata parity proves backend/UI implementation, current owner authorization or complete verification.

## Minimal candidate amendment after design approval

The newer `M33_HISTORY_FILTER_DESIGN.json` is the current **proposal**, under independent design review. Its no-max-span/future-bound decision supersedes the earlier findings document's suggested31-day cap. Neither proposal is described as already implemented here.

1. Edit **only M33's OpenAPI operation**: append optional `deployment_id`, `from`, `to` query definitions and precise descriptions; extend that operation's existing description with the normative cross-parameter semantics so chapter09 generation retains them. No common query helper, new endpoint, request body, response entity, SDK method, unrelated operation or global schema mutation.
2. Deployment description: canonical hyphenated nonzero UUID; case-insensitive input normalized lowercase; actual same-project/environment/function historical deployment ancestry; nonexistent/foreign scopes return nonrevealing404; active state is not required. String UUID schema alone does not establish these native checks.
3. Timestamp descriptions: optional paired from/to; strict representable RFC3339 with valid numeric offset and at most9 fractional digits, exact UTC normalization, from<to. Filter admission `created_at` in `[from,to)`. No default window, no new maximum span, future bounds allowed. Preserve existing insertion-time snapshot fence; it is not immutable historical status. SQL ceiling of both bounds to microseconds with overflow rejection and exact nanosecond UTC cursor binding belong in semantic prose and later implementation tests.
4. Use ordinary optional scalar query definitions (UUID string; date-time strings), with descriptions for pairing, strict validation, range and cursor semantics. Do not invent a request-body object to encode query dependencies, or claim OpenAPI `format` alone enforces exact fractional precision/paired fields. Empty/duplicate/unknown fields remain400. Keep six original query definitions unchanged. Put detailed semantics into M33 operation prose because the existing renderer does not print parameter descriptions; no renderer change is necessary for this minimal amendment.
5. Leave operationId/method/path, owner security, status/response envelope and T-API-M33 identity unchanged. Other catalogs must continue rejecting these three keys. Preserve optional-new-field omission compatibility for old no-filter cursors; this is a backend requirement, not something generated docs can prove.

## Recoverable baseline before amendment

Root must authorize an exact metadata preservation/amendment scope first. Recommended separate current-worktree `.run/functions/m33-contract-<unique>/` baseline directory, with byte-for-byte copies and hashes/lengths of the selected canonical OpenAPI, renderer, generated chapter09, GENERATED_ARTIFACTS, the seven renderer JSON inputs, and existing six generated views. Preserve exact79 `(operationId,method,path)` tuples and exact126 test-spec IDs/order, not counts alone. The present read-only inspection observed79 unique operations and126 unique spec IDs; no status was advanced.

Preserve relevant historical provenance bytes as artifacts rather than overwriting them: `ARTIFACT_MANIFEST.json`, `DOCUMENTATION_CHECKS.json`, `READ_ONLY_CHECK_EVIDENCE.json`, `INDEPENDENT_REVIEW.json`, `SOURCE_BASELINE.json`, `BASELINE_GIT_STATUS.txt`. Copy only the explicitly authorized metadata files; do not follow any referenced source/path. Do not scan archives, recover old workspaces or use destructive Git restoration. Root can review/restore only the exact amendment files from this owned baseline after checking hashes and concurrent changes; no rollback of others' work.

Observed baseline hashes (no generator executed):

| Current file | SHA-256 |
|---|---|
| OpenAPI | `33674508fd91e1fa98d1bcfa1a16c30b187b9dda285c722139318f6cf938a4de` |
| chapter09 | `d81aed6e1b233a3517bc90ac81a4c2844f861b3bbf5c9103ad3d36ff1508f86b` |
| renderer | `8c421820ea85eb6422a996328f855c6865479dce00ede73044bae0743ea9ad8e` |
| generated-artifact inventory | `5f4d3a576db135ed02ebdb8d79bdc620d4146c7675af7890ba8afc79397698fc` |
| endpoint inventory | `316882f0a4321731444bf15a350f16a0664b3a7caf7b233f67b5fcc4eaee6a84` |
| test-spec inventory | `2651364c00c13fd496e127358d85d6ffdb7989ccf7311a8d573af13ea3fff39e` |

The historical2026-12-06 ARTIFACT_MANIFEST records renderer SHA `99a73ee607a3c06f96dac0c61249d3a99bcba72da6fb6c02f49ebcc4acceb8a2`, which differs from the current renderer. Its OpenAPI/chapter09 entries match the current hashes above. This is existing metadata drift, not a generator/test failure reproduced here. Preserve it and report it; do not refresh old manifest/report hashes to manufacture a clean historical validation. Historical evidence remains evidence for its own snapshot.

## Safe generation/check sequence for a later authorized amendment

1. Establish the byte baseline and source ownership; capture the approved M33 semantic decision separately. Work only on the two canonical/derived amendment paths after root release.
2. Stage a copy of the **current** renderer plus its seven canonical JSON inputs under the unique current-worktree output directory. Apply the M33-only OpenAPI patch there first. Because renderer paths are relative to its own file, a future authorized write there affects only staged six outputs. No Python module is imported/executed as part of this present map.
3. Compare staged OpenAPI structurally against the byte baseline: exact operation tuples/IDs; only M33 parameters/description changes; original six queries, response/security/extensions unchanged; all other operations deeply equal. Compare exact test ID set/order and leave all126 acceptance statuses untouched.
4. Render in the staged directory **only after separate execution approval**. Diff all six products. Only chapter09's M33 parameter/prose section should differ for the intended patch. Any unrelated target drift is an explicit independent finding; do not silently copy six regenerated outputs or erase that drift. Transfer only reviewed OpenAPI/chapter09 changes atomically under the released ownership, retaining original bytes.
5. New narrowly scoped metadata checks can parse only the approved contract files:79 identity parity, existing six+new three M33 query definitions without duplicates, pair semantics described, no other operation change, Execution response unchanged,126 IDs/statuses unchanged, generated09 equality using staged outputs. This would be a **new contract-consistency check**, not a replacement for or rerun of any held acceptance. Root must approve its exact input list/execution before running it.
6. Do not casually execute the documented global validator/check/report commands: full validation follows historical source fingerprints and can reach held paths; report mode overwrites historical DOCUMENTATION_CHECKS. Its artifact-manifest exact-hash gate also cannot truthfully pass after an intentional amendment against the historical manifest. A new scoped amendment report/manifest belongs under work/initiative or owned run output, clearly dated and independent of old evidence. Any later global validator/source-snapshot policy requires a separate root decision consistent with all restrictions.
7. Independently review the semantic contract/diff and scoped check evidence; freeze amended source/artifact hashes. Backend new filter tests, mocked UI wiring, actual browser/stage/full acceptance and release approval remain distinct. No proposed-doc operation becomes verified merely because generation/parity succeeds.

## Exact release needed next

After independent M33 design approval: root-owned authorization for canonical `openapi.functions.proposed.json` M33-only update and derived `09_API_ENDPOINTS_CONTRACT.md` M33-only regeneration, plus isolated current-worktree baseline/staged renderer copies and a new scoped consistency report. No need to alter endpoint/spec inventories, global common-query definitions, legacy helpers, renderer, provenance history or generated targets08/17/18/SQL/traceability for this minimal patch. If unrelated generation drift prevents this exact update, stop and return a concrete delta request. This map author owns only this new document and its task/evidence; no amendment is performed now.
