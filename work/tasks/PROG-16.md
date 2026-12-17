# PROG-16: Direct-only provider contract qualification
Hierarchy: Product → Programmable Platform → Stage B → PROG-16
- Initiative / feature: [PROGRAMMABLE-PLATFORM](../initiatives/PROGRAMMABLE-PLATFORM/STATUS.md)
- Status: in-progress
- Priority: high
- Owner: WaafiPay specialist (assignment proposed)
- Reviewer: distinct AI reviewer assigned per implementation report; full acceptance remains open
- Branch: main ceae0d3 plus preserved dirty worktree; mission changes uncommitted
- Target environment: Development then Staging; Production only separately authorized
- Credential reference/purpose: none retrieved; exact stage authority required before runtime actions
- Backend/API impact: approved Stage B additive implementation in progress; source/test/review evidence below, no release claim
- JS SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- Flutter SDK impact: prospective minor assessed independently in roadmap; no Stage A change
- JavaScript skill impact: future targeted version sync, no Stage A source change
- Flutter skill impact: future targeted version sync, no Stage A source change
- Dependencies: PROG-01 owner approval
## Objective
Direct-only provider contract qualification, following [approved design when authorized](../initiatives/PROGRAMMABLE-PLATFORM/architecture.md).
## Scope / out of scope
See [measurable acceptance and dependency graph](../initiatives/PROGRAMMABLE-PLATFORM/verification-roadmap.md). Implementation authorized by explicit owner O1–O9 approval on 2026-12-11. No secret retrieval, startup/migration, provider call, publication, push or production action without its exact scope authorization.
## Acceptance checklist
- [ ] Authoritative nonsecret provider enquiry/recovery contract and owner disposition; no invented endpoint; unknown result fail closed
- [ ] Full corresponding acceptance row and domain/common suites pass with evidence
- [ ] Independent review and applicable owner gates recorded
## Completed / current / remaining
Implementation foundation underway; exact completed/remaining work and tests are in current implementation checkpoint. No whole-task acceptance yet.
## Modified paths
None. Lead assigns disjoint file ownership before work; stop on concurrent ownership conflict.
## Decisions
Architecture/API contract snapshot approved by owner O1–O9; implementation must satisfy it. No mandatory criterion deferred to claim done.
## Test evidence
See current implementation checkpoint and linked implementation/review reports; historical empty evidence is superseded only within their measured scope.
## Blockers
Stage A O1–O9 approved 2026-12-11; remaining implementation/review/test dependencies and mandatory technical gates outstanding.
## Next action
Continue approved scope after checking current checkpoint, ownership and dependency acceptance; routine owner reconfirmation is not required.
## Verification status
Partial isolated source/runtime verification; mandatory complete Development/Staging/compatibility gates remain open.
## Deployment status
Not started; tracked independently from task state.
## Session history
- 2026-12-11: registered pending as proposed Stage B task; no implementation.

- 2026-12-11: O1–O9 approved, conditional mission release authorized. In-progress; parallel preparatory work has disjoint ownership; dependency acceptance must pass before integration/promotion.

## Recoverable current checkpoint (supersedes initial pending notes)
See [implementation checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact source paths, current hashes, independently reviewed slices, author/root test evidence and remaining acceptance. No complete task passed/done claim. Specialists stopped at quota; no active concurrent ownership.

## Current continuation evidence — 11 December 2026

Official provider dependency remains open for Direct-only recovery. Existing direct/HPP preserved; owner instructed independent tasks continue without waiting. No provider/money calls. See [current checkpoint](../initiatives/PROGRAMMABLE-PLATFORM/implementation-checkpoint.md) for exact tests, reviewer scope, active ownership and next step. Task remains **in-progress**, not passed/done. Source manifest is recovery evidence, not a release candidate.

### Direct-only recovery contract review, 12 December 2026

PROG-16 remains in-progress. The provider-documentation review used public sources only. The existing disposable Project D tests establish local payment integrity and remain unchanged. No provider requests or merchant credentials were used.

| Evidence | Consequence for recovery |
|---|---|
| The Direct purchase reference documents purchase and reversal, and identifies the merchant reference as a correlation field. [WaafiPay Purchase API](https://docs.waafipay.com/purchase-api) | Retain the original merchant reference when the synchronous result is incomplete. Reversal changes financial state and requires a previously completed transaction. |
| The transaction-information request takes a transaction or merchant reference and uses merchantUid, storeId and hppKey. [WaafiPay HPP API](https://docs.waafipay.com/hpp-api) | This documented enquiry depends on the HPP credential set. |
| WaafiPay documents signed approval and decline events for direct mobile-wallet purchases. Its documented webhook registration requires HPP credentials and a public HTTPS callback. It directs merchants with a missing authorization event to the HPP enquiry. [WaafiPay Webhooks](https://docs.waafipay.com/webhooks) | A registered callback can supply an event in an eligible integration. Delivery alone cannot settle a missing or uncertain Direct-only result. |

**Activation dependency.** Obtain a provider-issued contract for original-transaction enquiry with Direct-only authorization, or a provider-supported merchant evidence procedure. The evidence must specify how to resolve the original merchant reference when a timeout yields no provider transaction ID, bind merchant and actual amount/currency to the original charge, distinguish original purchase from later refund/reversal, and interpret pending, terminal and unavailable results. Retain a redacted representative response or operator record for independent mapping review. Until qualified, the current Core behavior holds unresolved outcomes and the existing idempotency reservation. Owner acceptance and independent provider qualification remain open.

14 December follow-up. Rechecked the linked Purchase, HPP and Webhooks references. HPP_GETTRANINFO by reference still requires storeId and hppKey. Missing timeout events cannot establish payment success. No Direct-only enquiry contract identified. Preserve the reservation, do not issue a new charge or a reversal to discover status, and keep the dependency open. No provider transactions.
