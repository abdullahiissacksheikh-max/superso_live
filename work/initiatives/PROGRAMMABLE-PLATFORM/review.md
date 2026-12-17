# Independent Stage A architecture and security review

Reviewer: independent AI reviewer `/root/independent_review`, 11 December 2026. Reviewer did not author the design or specialist investigation documents. Scope: static review of architecture, proposed API contract, security model, current-state inventory, roadmap, database/security-payment/SDK dossiers, plus targeted source spot checks. No API/database/provider/Production access, secret retrieval, migration, publication or application behavior change. This is not a human security review or runtime acceptance.

## Initial result: changes required

The design correctly separates runtime and management authority, reuses one Core evaluator and stores, preserves dashboard/HPP/0.7.0 compatibility, makes approvals concrete and scoped, and does not misrepresent metadata indexes or historical Production evidence as live proof. The remaining issues below concern actual implementability and contract consistency rather than approval to begin Stage B.

| ID | Priority | Finding and required correction | Initial disposition |
|---|---|---|---|
| IR-01 | high | Long-running index builds outlive the default 15-minute grant and 10-minute approval. Architecture pauses activation for fresh authorization, but grant-bound plan/approval and one active operation leave no defined resume/rebind transition. Define whether expiry terminates to recovery_required/release project lock and a freshly approved recovery plan adopts validated residual resources, or add an explicit resume protocol. Bind project, stable actor, plan digest, current revision, remaining commands and fresh scopes; expired approval cannot silently authorize activation. | Open |
| IR-02 | high | CI cannot request configuration.approve, while the approvals endpoint requires that scope and the same grant identity. Dashboard confirmation returns a receipt, so CI cannot redeem the receipt into the Approval required by apply. Specify that owner dashboard confirmation atomically creates the Approval for the named CI grant/plan and how CI obtains its nonsecret ID, or define an equally explicit controlled handoff. Preserve no CI self-approval. | Open |
| IR-03 | high | TTL activation, pause/recovery and historical catch-up are promised but no IndexSpec fields or supported planned commands expose those controls. Define activation state/default, grace/watermark, catch-up opt-in and pause/resume commands including scopes/CAS/audit. Also distinguish ongoing TTL execution under a durable approved resource revision from expiring management grants: resource scheduling cannot either stop after 15 minutes accidentally or extend an expired management credential's general authority. | Open |
| IR-04 | medium | Typed runtime query ordering via additive field_types map is introduced in architecture and roadmap but absent from an exact runtime request/response/SDK compatibility contract. Either remove it from initial scope and implement indexes matching existing query semantics, or specify every affected route/schema/SDK signature/old-client behavior and acceptance fixture. Index field types alone must not change old query meaning. | Open |
| IR-05 | medium | rules.saveDraft is described as conditional upsert in architecture, while API maps it to existing-head PUT/update and create requires absence. Choose one exact behavior. If upsert, define create preconditions and conflict semantics; otherwise state it is an update alias and requires an existing logical scope. | Open |
| IR-06 | medium | Collection deletion exposes soft_delete without fixing whether that means metadata only or document access withdrawal. Existing source explicitly shows metadata-only deletion does not necessarily stop direct document access and documents can revive metadata. Specify the target management deletion behavior, descendant effect, runtime access and revival barriers, and recovery limitations. Do not use the stronger term resource deletion without an observable defined effect. | Open |

These findings do not authorize implementation or a Production hotfix. They should be corrected in the normative architecture/contracts and propagated to specialist summaries/roadmap before the design is presented as architecturally unambiguous.

## Independent source spot checks

The reviewer directly inspected these code ranges in the preserved working tree:

- `backend/internal/modules/database/service/index_service.go:35`: creation sets catalog status ready, comment explicitly says physical PG indexes are not built. All five physical-index guarantees remain future mandatory acceptance, not current functionality.
- `backend/internal/modules/database/service/index_service.go:72` and `backend/internal/modules/database/repository/index_repository.go:112`: Enable/Disable pass only index ID to UpdateStatus; SQL WHERE has no project predicate. Confirms the static cross-project mutation precondition described in the dossier; no exploit was executed.
- `backend/internal/modules/database/repository/rules_repository.go:33` and `backend/internal/modules/database/service/rules_service.go:194`: save overwrites rule data and sets is_deployed false; runtime Expr denies undeployed rules. Confirms true draft/live separation is missing and migration cannot reconstruct overwritten history.
- `backend/internal/modules/database/repository/query_repository.go:613`: real text search uses `to_tsvector('english', COALESCE(...))` and `plainto_tsquery('english', ...)`, currently without GIN index. The selected English analyzer must remain exact.
- `backend/internal/modules/payment/service/payment_security.go:291`: reconciliation calls TransactionLookup and requires explicit correlated state rather than merely HTTP success. The provider/Direct-only qualification boundary is correctly retained; amounts/provider fields must remain correlated.

Source presence proves implementation shape only. Existing tests were not rerun; no new test result is claimed.

## Mandatory remaining gates

Owner architecture approval remains required after correction/re-review. Direct-only provider enquiry or provider-supported operator reconciliation must be qualified under PROG-16 before claiming the full payment requirement; mock success does not resolve this. All five physical index types, rule draft/live migration, management raw-HTTP authorization negatives, same-candidate Development/Staging acceptance, dual-SDK compatibility/skills, fresh-agent applications, owner release approval and separately authorized publication/Production/post-release verification remain future implementation obligations. Current skill revision 3's earlier independent release review is not automatically satisfied by this architecture review.

## Re-review checkpoint

Pending lead corrections and targeted re-read. No passed/done claim is made at this initial checkpoint.

## Re-review result — corrected design accepted for owner consideration

The reviewer re-read the normative architecture, API contract, security model and dual-SDK method matrix after lead corrections. All six findings above are **resolved in the proposed design**:

| Finding | Verified correction |
|---|---|
| IR-01 | Grant/approval expiry before activation produces recovery_required; workers are fenced and project slot released. A new same-actor/principal grant prepares a new plan with recovery_operation_id, fresh revision/residual snapshot and a new owner approval; new linked operation, no silent resume or approval extension. |
| IR-02 | Owner dashboard confirmation directly stores an Approval bound to the requesting CI grant and exact plan; scoped getApproval retrieves it without configuration.approve. CI cannot create approval. |
| IR-03 | TTL definitions start paused. indexes.updateTtl has a planned PATCH contract for paused/active, grace_seconds and catch_up_through; activation_cutoff and bounded historical catch-up are explicit. Recurring worker authority derives from the installed approved resource revision, not an expired management token, with pause/revision/project fencing. |
| IR-04 | New typed runtime sorting/field_types scope removed. Existing query semantics remain; physical compiler signatures and legacy companions must prove actual existing operator/order compatibility. |
| IR-05 | saveDraft is explicitly an existing-head update alias with If-Match; absent head requires separate create with If-None-Match:*. |
| IR-06 | Management delete is a managed tombstone with exact/descendant runtime access withdrawal (including trusted runtime and realtime) and implicit revival prevention; retains contents/history/definitions, pauses TTL. Explicit approved collections.restore clears tombstones and installs deny-live rules. Legacy metadata-only SDK deletion remains separate. |

The dual-SDK matrix now includes collections.restore, indexes.updateTtl, configuration.getPlan/getApproval, audit.list and authorization.start/complete/revoke, matching the proposed contract additions. Core still performs authorization; separate imports do not claim a mobile library can prevent deliberate credential embedding.

**Verdict: PASS for the corrected Stage A architecture/documentation scope, with external evidence and owner decisions remaining explicit.** This permits presenting the architecture for owner approval; it is not owner approval, implementation verification, provider qualification, SDK release review, Production security certification or authorization to start Stage B. No high-priority architectural blocker remains in the reviewed normative design. Mandatory future implementation/release criteria remain open as listed above.

Independent read-only documentation check at this checkpoint: `python3 local/engineering-tools/check-docs.py` exited 0; 353 documents, 2,186 relative links, 130 registry tasks, zero errors/warnings. This validates local structure only, not semantic truth or remote enforcement; the lead must rerun after final status/handover changes. Source spot checks above, not runtime tests, support this review.
