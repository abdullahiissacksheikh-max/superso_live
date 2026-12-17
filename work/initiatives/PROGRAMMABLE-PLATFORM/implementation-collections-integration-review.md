# Collections integration independent review

11 December 2026; reviewer `/root/consumer_review` (AI), distinct from root integration and collection-helper authors. Existing PROG-13 integration review pending → in-progress → corrected slice independently reviewed. **PASS for this integration/source and isolated PostgreSQL scope after one pagination correction.** Full collection/HTTP/app/Development/Staging and release gates remain open.

## Scope and ownership

Reviewed root Adapter collection Apply/Validate dispatch and impact merge/capabilities, Read/ValidateResource dispatch, main factory connection, declarative collection preview/compiler/export, deterministic new-managed identity and fixture factory. Checked author collection helper only where required for dispatch, normalization, lifecycle impact and response shape. Repository review is limited to ManagedCollectionID and its new-managed INSERT usage; unrelated existing repository lifecycle changes are not newly certified by this review.

Reviewer changed no product source. Owned files: this report and ignored `.run/programmable-sdk-review/collections/` Go-overlay probes. Owner-qualified passwordless workspace Unix-socket `/prog12_core` PostgreSQL fixture was reused; isolated generated schemas were cleaned by the existing fixture. No API process, environment/secret file, provider/shared-stage request or Production action. Root source freeze was released after all probes passed; later source changes require comparison to this manifest.

## Finding and correction

**Medium pagination compatibility, corrected by root:** original collection list used empty string for terminal next_cursor, while common page contract specifies null. An ordinary Dart `while (nextCursor != null)` consumer would keep requesting the first page because empty cursor resets parsing to the beginning. Root changed the terminal value to nil and retained signed strings for nonterminal pages; added canonical public Read assertion. Independent actual-PG probe confirms a terminal exact-path collection page returns null. No SDK workaround was added.

No remaining blocker found in the reviewed integration slice after correction. The completed slice does not certify five-index support, undeveloped API endpoints or application/runtime promotion gates.

## Integration and authority assessment

Main constructs the helper with authoritative ManagedCollectionService, ManagedCollectionRepository and coordinator cursor after creating the coordinator. Factory errors stop wiring; no helper-only route fallback is claimed. Adapter Apply retains required project-bound ActorFromContext before collection dispatch. Read and ValidateResource route collection paths to the real helper; coordinator Validate calls collectionImpact before authoritative preview Apply and merges collection_changes/confirmation names/destructive intent with existing rule/policy/enforcement impact. Capability metadata now advertises collections/new references only when the helper is available; physical_indexes and declarative indexes remain false.

Declarative compiler sorts collection specs by depth then path, rejects duplicate identities, previews authoritative provisioning under a savepoint, emits parent dependencies and resolves ref paths from project-qualified preview metadata. Canonical rule routes use exact UUIDs from this preview. ManagedCollectionID is deterministic from project UUID plus a versioned path namespace, allowing apply to create the same new IDs after preview rollback. IDs convey no authority; all lookups remain project-qualified. Existing rows retain original IDs, and ordinary runtime implicit creation is unchanged by the new-managed INSERT choice. Independent actual-PG probes verify existing legacy ID retention and foreign UUID rejection; root canonical test verifies project-dependent new identity.

The preview uses the native provisioning path, which installs explicit deny-live rules before candidate drafts. Saving an owner draft does not activate it. Deploy=true emits a separate dependent deployment command under existing plan/approval/CAS authority. Parent/child command dependency and rule-to-new-collection dependency ensure real coordinator normalization/apply sees the same graph; refs are not sent as route identifiers. Export retains explicit current display names/parents plus observed revision/state and desired draft/deploy intent. Observations do not provide authority. Export/replan converges to no commands even when a child has an owner draft and separate deny-live state.

Name conflicts, unknown refs, foreign UUIDs, duplicate declarations and tombstoned declarations reject; failed planning leaves no new resource rows. Tombstone restoration requires explicit approved restore; declaring an existing tombstoned path cannot revive it. Preview rollback prevents validation/planning from provisioning persistent metadata/rules/audit. Whole-plan results are tested through real coordinator/Adapter, not only the helper wrapper used by earlier author lifecycle tests.

## Independent actual verification

| Check | Actual result |
|---|---|
| Root canonical TestPGDeclarativeNewCollectionReferencesUseFrozenCorePlan | PASS under race, actual PostgreSQL, no skip |
| New TestIndependentDeclarativeNestedDraftLiveAndPreview | PASS under race: child-first declarations sorted parent-first with dependency; preview rows rolled back; two collection impacts merged; explicit parent live deploy; child owner draft preserves deny-live; terminal cursor null; legacy ID retained; export/replan no-op with draft/live divergence |
| New TestIndependentDeclarativeErrorsDoNotCreateOrRevive | PASS under race: existing-name conflict, duplicate path, unknown ref after preview and known foreign-project UUID reject; failed plans leave only original metadata; native tombstoned original cannot be declaratively revived |
| Targeted canonical + independent probes rerun | 3/3 PASS, package1.883s, no skip |
| Full Core package with independent overlay | 11/11 PASS under race, actual isolated PostgreSQL, no skip/fail |
| Actual cmd/api focused worker/bridge race check | PASS1.346s; verifies compiled main integration, not startup or HTTP acceptance |

Commands used backend cwd, explicit owner-qualified synthetic MGMT_CORE_TEST_DSN and absolute workspace overlay path. Full run: `go test -race -overlay=<absolute workspace collections overlay> ./internal/managementcore -count=1 -v`. Independent probe source and source manifest are in `.run/programmable-sdk-review/collections/`. All Go source output/probes remain inside the authoritative workspace.

Existing author lifecycle helper tests are part of the full package run, but their custom helper dispatcher is not by itself public dispatch proof. Public dispatch/declarative assertions above exercise actual root coordinator/Adapter integration. No real HTTP grants, SDK-to-running-Core client, application documents, realtime resource-state consistency or same-candidate shared-stage proof was obtained here.

## Impact and remaining gates

Backend additive management implementation; new identity applies only to newly managed collections, with existing-ID compatibility exercised. JS and Flutter remain independently minor SDK additions in the previously reviewed release candidate; this integration does not select a version or publish. Both skills need targeted exact-contract synchronization and archive review before release. No skill/source edits occurred here. Complete security/HTTP method/body/auth/revocation/CAS/approval/receipt/idempotency/audit failure matrix, actual JS/Dart acceptance apps, live dashboard consistency, Development then same-candidate Staging, complete index/native lifecycle scope and owner release/promotion gates remain mandatory. Do not mark PROG-13 or Stage B done from this scoped PASS.

## Exact reviewed source hashes

SHA-256 snapshot at successful probe completion; shared integration files may later change and require renewed comparison.

| Path | SHA-256 |
|---|---|
| `backend/internal/managementcore/adapter.go` | `8306065f8e630e845d7c6546b810aae4b3b9542f38d05a8d4ccccdeb644f0b12` |
| `backend/internal/managementcore/read.go` | `418d96723eb467605fc38f3f56dc5fa885db8daaf7d7ce944f739e70dcf948a5` |
| `backend/cmd/api/management.go` | `d3fb8f2b0bb4df47118ce0fa23da782423bcbd5435c641db0cb33dbfd4204f77` |
| `backend/internal/managementcore/configuration.go` | `8fe0c8c645ce45273a76e420e41f573d54224c3fc5bb5e7095e89a5898fc75a8` |
| `backend/internal/managementcore/configuration_collections.go` | `ce9bec2692a91b200368f49aa7b38df24d1a1f1f01b474fee0c7c160a23310e5` |
| `backend/internal/managementcore/configuration_collections_test.go` | `9b64244b6d488d429a5ba932c408140f9bce8f2976d829105a87f95c5b1bdf5f` |
| `backend/internal/managementcore/collections.go` | `0297ac6bef753b36f72dc7b11d974bdb4f35085f28b3b657d089cd2d10d07f0d` |
| `backend/internal/managementcore/collections_test.go` | `ae289db6f6f4ce937dfd32e0820446d9608576a876dac3acc8c761b0b2a9130f` |
| `backend/internal/modules/database/repository/collection_repository.go` | `c9818c7645ed8e6e978e80e2d448761830c4fe5dda51c9fe8d05bbd7113c947a` |
| `backend/internal/managementcore/adapter_test.go` | `62eb5ac85804e15a0bcc97caafa5951c4879e59b1b2aabfd433562f7543571e8` |
