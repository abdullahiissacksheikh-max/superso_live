# Retention planner implementation freeze

This internal read-only planner observes the latest current policy for a current owner’s pending M31 operation. It takes the existing project/function/operation locks, returns a bounded descending version-number page, and distinguishes known protection from unresolved reference checks. No route, cleanup consumer, schema or operation mutation was added.

Successful-window protection uses scoped build-success metadata and retains revoked-runtime history. Active deployments, preparing/ready deployments and nonterminal executions provide additional protection. Every row still reports partial reference-graph, unverified unreference-epoch and unchecked physical-settlement checks. Stored `unreferenced_at` is metadata only; no age cutoff or deletion eligibility is calculated.

The exact frozen source hashes and eight authored test method names are in the JSON evidence. Twenty named subcases cover freshness, ancestry/lifecycle isolation and invalid timestamp/policy metadata. Fixtures use the explicit `NewWithLedger` environment bridge. They are first-party metadata fixtures, not qualified artifacts or hosts.

The exact two-file `gofmt -l` check returned 0 with no output. This is formatter/parser evidence only. Compiler, functional/SQL/race tests and vet were not run. Independent static review is requested; no full component or consumer acceptance is claimed.

The future consumer still requires authoritative reachability and writer interlocks, continuous age/physical settlement/erasure proof, durable retry/composition, and resolution of the chapter 06 thirty-day minimum against M31’s seven-to-ninety-day policy range. Existing verification holds remain unchanged.

## RP01 correction freeze

Independent static review found that the global successful-window INNER JOIN could hide malformed version ancestry outside the returned keyset. The correction checks for any scoped version missing its matching build/runtime ancestry or artifact object before accepting the window on every page. The query transfers one boolean and shares the existing transaction deadline; it does not assert complete reachability.

The original source and evidence are preserved under `.run/functions/retention-plan-author/RP01-before`. All original eight methods and twenty named subcases remain an exact byte prefix. One additive method has two later-page malformed-ancestry subcases, giving nine authored methods and twenty-two named subcases. These remain unexecuted. The exact two-file gofmt formatting/parser step succeeded; no compiler, test, PostgreSQL or vet execution occurred. The policy SQL NULL behavior was independently confirmed to deny and was not changed.
