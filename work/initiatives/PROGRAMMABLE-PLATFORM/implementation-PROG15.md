# PROG15 policy and enforcement transactional foundation checkpoint

Status: partial implementation; root wiring, independent review and complete management endpoint acceptance remain open. This is not full PROG15 completion. Scope exclusively existing authz/store.go, security/routes.go and new authz/store_transaction_test.go. Existing unrelated source preserved. No main.go/managementauth/rules edits.

Implemented interfaces on authz.Store: SetMutationHook(func(context.Context,*sql.Tx,uuid.UUID)error), SetPolicyValidator(func(context.Context,*sql.Tx,uuid.UUID,string,any)error), SetPolicyTx(ctx,tx,pid,name,expr,actor,expected *int64), DeletePolicyTx(ctx,tx,pid,name,expected *int64), SetModeTx(ctx,tx,pid,service,mode,expected *int64). All return error. Legacy signatures preserved; CAS siblings expose optional resource-version preconditions. DeletePolicyCAS and SetModeCAS accept optional trailing actor string. MutationDetails(ctx) returns Actor/Action/Name for root's transactional dashboard audit hook. PolicyVersion/ModeVersion and Tx variants expose monotonic revisions.

Legacy setter wrappers start a transaction and acquire the exact shared `superso:project-graph:<UUID>` advisory lock, invoke injected head/audit hook before resource locks and then invoke Tx methods. Tx methods never invoke mutation hook, preventing double head updates in coordinator transactions. Validator is invoked inside graph lock/transaction on proposed expression BEFORE write; it must REPLACE this named policy in the prospective graph, not append it to the old expression. Role policy writes fail closed when validator absent. Boolean/non-role legacy writes remain usable. Service ownership expressions remain rejected; exactly eleven named policies and only notifications/storage/ai enforcement modes preserved.

Additive authz_003_configuration_revisions stores resource heads across resets, preventing reset/recreate ABA. Existing policy versions and enforcement rows are seeded. Reset restores actual named default and retains increasing revision; default metadata reports that revision. No runtime evaluator or rule language replaced.

Dashboard adapter removed nontransactional role precheck, uses injected transactional validator and CAS setters, safely handles version/validation failures and attributes actor through hook context. If-Match is optional for existing dashboard compatibility; upgraded UI must send numeric exact version to prevent its own stale overwrites. Every legacy write invalidates management plans when root installs hook. Unknown mode/service remains400; internal hook/DB errors sanitized503. Root Fault can implement HTTPStatus()/ErrorCode() to preserve safe typed PROJECT_BUSY status through adapter.

## Executed checks

`cd backend && go test ./internal/authz ./internal/modules/security` passed (security has no tests).

Actual disposable PostgreSQL test command:

```sh
AUTHZ_STORE_TEST_DSN='postgres:///prog15_authz?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable' go test -race ./internal/authz -count=1
```

PASS, race detector clean, 11 tests total: existing five evaluator tests; one new offline invalid-expression/mode test; five actual PG tests. PG fixtures create unique schemas and clean them. Verified monotonic policy CAS/default reset/recreate, stale conflict, head/audit actor attribution and rollback, no double head in Tx methods, absent role validator fail-closed, shared-lock prospective role check after concurrent state change, actual existing report-only/new enforced defaults, mode CAS and concurrent single policy winner. Disposable database prog15_authz was created in already authorized local .run/p10 cluster. No shared environment/API/provider/Production touched.

## Open and next action

Root must wire Store mutation hook to management.TouchProjectTx plus attributed durable audit, and policy validator to the existing database graph service using supplied Tx/prospective named replacement. Additive migrations must join existing startup runner (slice already exported through authz.Migrations). Complete resource management adapter uses Tx methods, versions and one root head/audit commit. Upgrade dashboard If-Match handling before claiming stale-dashboard acceptance. Full raw HTTP security/policy/enforcement endpoints, would-deny management, SDK parity, owner flow, same-candidate Staging, independent review and release gates are unverified here.

No broader application tests or vet were run for this foundation. No commit/push/release/publication. Both SDK/skills impacts remain future management additions, not implemented in this scope. No task passed/done claim. Authz/security source ownership released to root at this checkpoint; no further edits underway. Subsequent independent review assignment is lead-authored management coordinator only, avoiding self-review of this foundation/auth package.
