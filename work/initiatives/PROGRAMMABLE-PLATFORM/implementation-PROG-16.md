# PROG-16 — Direct-only provider contract qualification

11 December 2026; SDK/payment specialist (AI). Owner approved O1–O9 architecture/implementation as communicated by the lead; this assignment permits read-only public provider documentation research, not provider API requests, credentials, payments, webhook registration or production access. This document initially owns the investigation and future SDK contract-test plan only. [Task](../../tasks/PROG-16.md), [approved architecture](architecture.md), [normative management contract](api-contract.md).

## Conclusion and exact remaining blocker

**No authoritative Direct-only enquiry/reconciliation contract has been established.** Official public documentation is accessible and describes Direct Purchase, but the documented enquiry and webhook registration use HPP credentials. This is a documented credential dependency, not proof that no alternative private provider contract exists. Do not invent `API_GETTRANSACTION`, substitute `apiUserId/apiKey` for `storeId/hppKey`, or make a financial retry to discover an uncertain outcome.

Direct-only purchase setup/execution can remain independent of HPP. Complete recovery of a charge whose response was lost remains blocked until the owner supplies authoritative nonsecret provider evidence for either a Direct-credential enquiry/notification mechanism or an accepted provider-assisted reconciliation procedure. The task's owner disposition and independent review remain open. An application-local transaction row or deterministic mock is not provider settlement evidence.

## Public official evidence

Retrieved 11 December 2026 using read-only web searches/open operations. No request was made to `api.waafipay.net/asm` or the sandbox API. The links below are documentation, not instructions to execute provider calls. Quotes are deliberately short.

| Official source | Verified documentation finding |
|---|---|
| [API introduction](https://docs.waafipay.com/api-introduction), response codes | `2001` means request processing success and expressly “does not mean the transaction has been captured/completed”; the page tells callers to inspect response state. It also documents two-decimal amount truncation, so Core must validate/compare monetary amounts before relying on completion. |
| [Purchase API](https://docs.waafipay.com/purchase-api), Purchase and Reversal | `API_PURCHASE` uses `merchantUid`, `apiUserId`, `apiKey`, payer and transaction data. Response has `state:APPROVED`, reference and transaction IDs. No Direct enquiry method is specified on this page. `API_REVERSAL` is a financial action, not a status enquiry or safe timeout-retry mechanism. |
| [HPP API](https://docs.waafipay.com/hpp-api), Retrieve Transaction Information | `HPP_GETTRANINFO` uses `merchantUid`, `storeId`, `hppKey` and a reference/transaction identifier. Response includes `status`, `tranStatusDesc`, `tranStatusId`, amount/currency and transaction/reference IDs. These are documented HPP credentials; no Direct-credential substitution is specified. No numeric status enumeration beyond the example is established. |
| [Webhooks](https://docs.waafipay.com/webhooks), registration/security/recovery sections | Explicitly supports direct mobile-wallet purchases, but registration requires HPP credentials (`merchantUid`, `storeId`, `hppKey`). Signed events require raw-body HMAC verification, timestamp checks and event-ID deduplication. Retries are finite and events can arrive out of order. Missing-event recovery refers to `HPP_GETTRANINFO`; therefore this page does not establish recovery using only Direct credentials. |
| [Preauthorization API](https://docs.waafipay.com/preauthorization-api) | Successful hold, commit and cancellation examples each have `state:APPROVED/approved`. Approved is operation-specific: approval of a hold is not proof of capture. Preserve the existing operation identifier when interpreting status. |

Bounded searches for official `API_GET`, `API_QUERY`, `API_TRANSACTION`, `TRANSACTION_QUERY` and Direct enquiry returned no additional authoritative contract. Search absence is not a provider assertion of impossibility. The HPP page was fetched again at its transaction-information section because the first web reader's text search omitted the later section; the retrieved section explicitly contains `HPP_GETTRANINFO`.

## Repository evidence and four configuration values

Existing canonical [WaafiPay guide](../../../docs/payment-gateways/waafipay.md), Credentials section, names exactly:

| Superso field | Provider mapping | Requirement |
|---|---|---|
| `merchant_uid` | `merchantUid` | Required Direct merchant identifier |
| `api_user_id` | `apiUserId` | Required Direct API user identifier |
| `api_key` | `apiKey` | Required Direct secret, encrypted server-side |
| `api_url` | Effective provider endpoint | Optional override; blank selects environment default; this is the fourth configuration value, not a fourth secret |

Environment and currency are configuration context, not invented merchant credentials. HPP adds `store_id`/`hpp_key`; do not silently make them required for a Direct purchase or conflate them with the four Direct fields. Existing direct configuration UI already omits HPP fields, according to the guide; inspect actual frontend behavior before claiming a UI change is needed.

Source-confirmed paths:

- [WaafiPay client](../../../backend/internal/modules/payment/client/waafipay_client.go), lines 491–513: the only implemented transaction lookup is `HPP_GETTRANINFO` using MerchantUID/StoreID/HPPKey, never APIUserID/APIKey.
- [Payment service](../../../backend/internal/modules/payment/service/payment_service.go), `loadGateway` and `TransactionLookup` (baseline lines 101–124 and 1140–1193): lookup requests HPP credentials and decrypts HPP key. Direct purchase separately loads Direct API credentials. Preserve existing lookup for configured HPP integrations.
- [SDK handler](../../../backend/internal/modules/payment/handler/sdk_handler.go), `GetStatus` baseline lines 354–383: checks local project/user ownership before provider lookup for untrusted callers. Keep that boundary; a status request must not become a cross-merchant lookup primitive.
- Same service baseline `waafiStatusToTxStatus`, lines 291–303: responseCode `2001` alone becomes approved. This contradicts official transaction-state guidance; PROG-17 must remove the unsupported implication while preserving successful operation semantics.
- [Payment security](../../../backend/internal/modules/payment/service/payment_security.go), `tryReconcile`: already requires explicit lookup state and checks some identity/amount consistency; complete correlation and non-charge/unknown handling need focused tests. A Direct-only merchant cannot use this HPP-dependent fallback as verified recovery.

## Safe implementation disposition for PROG-17

Persist intent before dispatch; never repeat an ambiguous charge. Explicit approved provider transaction state plus valid envelope/identity evidence may produce approved operation status. Explicit pending/unknown/malformed/conflicting outcome must remain unresolved with idempotency protection held. A successful HTTP response, `2001`, created HPP URL, or empty would-deny counter is not payment completion. Preauthorization retains its operation label; entitlement activation must require a completed purchase/commit workflow, not any operation whose status is approved.

Retain HPP status lookup and all existing HPP endpoints/SDK methods. Harden state interpretation and reconciliation locally under separately assigned PROG-17 files; this does not resolve the provider qualification blocker. No webhook/API operation is added from a guessed contract.

Required owner/provider evidence (nonsecret): supported Direct-only enquiry operation and full request/response/error/status contract, or documented provider-assisted resolution with merchant/reference/transaction/amount/currency correlation; how to recover when the transaction ID was lost; uniqueness/replay semantics; signed notification enrollment without HPP credentials if offered; sandbox qualification authority and exact limits. Owner can supply provider documentation/support confirmation without sharing any credential values. Do not contact support on the owner's behalf without explicit message authorization.

## Dual-SDK preparation — no SDK implementation yet

The [management API contract](api-contract.md) remains canonical; await lead stabilization before adding JS or Dart methods. In particular, resource mutation profile W requires an already approved command digest, `If-Match`/initial-create precondition, plan/approval IDs and idempotency key. It returns an asynchronous operation, not immediate completed infrastructure. Owner dashboard confirmation supplies the receipt; `configuration.approve` cannot manufacture approval. `collections.exists` is a derived read, not a new route. These approved details supersede earlier specialist convenience-method alternatives.

Planned common vectors, independently run in JS and Dart:

1. Separate management entrypoint/transport and explicit token provider; app runtime root retains eight services and no management credential loading.
2. Every approved method matches method/path/project encoding/body/envelope/ETag/request-ID/error vector; revisions remain strings above JavaScript integer precision; typed policy/index inputs reject unsupported values.
3. Expired/revoked/wrong-project/insufficient-scope tokens and raw HTTP denial cases; no app API-key/session/trusted-key fallback, credential URLs, redirects or logged bearer material.
4. Plan preparation, owner-confirmed receipt, exact-body preconditions, stale plan, idempotent retry/lookup, partial operation failure and cancellation semantics. No blind automatic write retry or autoapproval.
5. Runtime payment regression: pending/unknown status remains nonterminal, explicit decline/failure never activates entitlement, successful Direct purchase needs no HPP configuration, legacy HPP URL/status flows remain available.
6. Package-root/import/deep-import compatibility and secret-free browser/mobile artifacts; JS ESM/types and Dart analyzer fixtures; published/RC package install and fresh-agent acceptance after implementation/staging authorization.

## Verification record

Read-only public documentation and repository source inspection completed. No provider connectivity, sandbox, live transaction, secret retrieval or production claim. No SDK implementation started. Documentation-only evidence in this file requires root documentation validation and independent review; PROG-16 is not passed/done while owner/provider recovery disposition is unresolved.

## PROG-17 local correctness hardening — separate from provider qualification

After this investigation the lead assigned exclusive implementation ownership of `payment_service.go`, `payment_security.go` and a new focused service test file. Implemented locally, not deployed:

- Transaction approval requires a valid HTTP/envelope outcome, explicit consistent recognized provider state and nonempty/nonzero provider transaction ID. Generic accepted request, missing/conflicting states and unrecognized errors remain unknown. Known rejection/timeout mappings are retained conservatively.
- Purchase/preauthorization approval additionally matches the reserved reference and finite processed amount; a supplied currency must agree. Explicit declined/failed/cancelled states use the existing rejected-operation error path even when the request responseCode is 2001.
- HPP session creation keeps its legacy successful-session response while its stored transaction remains pending. The general transaction mapper never treats an HPP URL as payment approval. Successful hold/commit/cancel/refund operation semantics remain distinct through the existing operation field.
- Reconciliation requires explicit matching terminal state, reference, transaction identity, finite consistent amount and currency. Single-attempt safeguards remain for releasing non-charge results. Missing HPP credentials cause lookup failure with zero provider requests; no guessed fallback exists.

Changed files: [service](../../../backend/internal/modules/payment/service/payment_service.go), [security helpers](../../../backend/internal/modules/payment/service/payment_security.go), [focused regressions](../../../backend/internal/modules/payment/service/programmable_outcome_test.go). No frontend, SDK, skill or provider-client change. The existing successful-session interpretation is retained for HPP compatibility and documented explicitly; it must not be used as entitlement proof.

Evidence, 11 December 2026, repository `main` baseline ceae0d3 plus preserved dirty worktree:

- `env -u DATABASE_URL GOPROXY=off GOTOOLCHAIN=auto GOFLAGS=-mod=readonly go test ./internal/modules/payment/service -count=1` initially passed; after final additions, `go test ./internal/modules/payment/... -count=1 -race` with the same environment passed (service package 1.567s, other payment packages compile/no test files). Cached Go 1.25.0 was selected; no tool install/download, database, API startup or external provider request. In-memory repository and loopback HTTP fixtures only.
- Regressions cover 2001 without state, explicit decline/failure/pending, malformed/conflicting state, invalid HTTP/envelope, transaction identity/reference/amount/currency mismatch, nonfinite/conflicting amount fields, duplicate replay suppression, Direct purchase without HPP, Direct-only lookup refusal, HPP session compatibility and preauthorization's approved-hold representation.
- `git diff --check` passed for modified tracked service files. Read-only documentation checker passed: 359 documents / 2239 references / zero errors or warnings at this checkpoint.
- Local frozen SHA-256: service `667fa7434117c523134238dbe3a2e972ae1fab7755c4759e35356a42306926dc`; security `3d6ad313dd7187620359cab85a278b05e4bedab82cf4bf75a296dc73e78a3823`; focused tests `0ae489a32ae84f9d8c5ac074db4ce14bad1dca3e6b81e7d4c6e688f47975b706`.

Independent review, same-candidate Development/Staging acceptance, dashboard verification and release remain open. PROG-16's provider recovery blocker is unchanged; PROG-17 is a partial implementation, not done. SDK impact of this hardening independently: JS **no change required**, Flutter **no change required** for existing status/error decoding (no new fields/methods); runtime contract correction and compatibility tests must be recorded for both. Planned additive management APIs still require their independently assessed future minor SDK releases and targeted skill synchronization. Existing released skill guidance about checking payment state remains valid; future approved release notes/skills must explain this hardened handling and the unresolved Direct-only recovery boundary without advertising unavailable methods.

## Owner steering and interrupted corrections checkpoint — 11 December 2026

Owner directed continuation without waiting for provider clarification, preserving Direct-only execution and existing HPP. The unresolved Direct-only recovery is recorded as provider dependency; no invented status method. Independent review in implementation-PROG-17-review.md remains CHANGES REQUIRED for latest-code acceptance. Author correction work was interrupted at quota. Root repaired three incomplete in-memory lookup fakes and reserved-row setup, then added terminal-negative/child contradictions, public lookup foreign-response and exact-minor-unit tests. Current payment race suite PASS1.638s; scoped vet PASS. Source hashes in the initial authored report are historical and no longer match corrected source; current hashes are implementation-manifest.json. Independent re-review plus child/persistence workflow/stage/provider evidence remain open. No payment/SDK task passed/done.
