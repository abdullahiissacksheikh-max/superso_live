# ACT-SW01 native control binding

Independent static review · 2026-12-14 · pending → in-progress → passed for the registered assembly and synthetic fixture source. Reviewer owns this report only.

| workerbootstrap file | Reviewed SHA-256 |
|---|---|
| control.go | 32c7671be96067f732522d1d37913a36abe20f00b5d66fa8a6aa542097a8a22c |
| control_test.go | 63165c36b5450dcd413d31f9c97a6a7270472bda80bbb676379dbc7cf4e33e16 |

## Checks

No blocking source finding for the trusted-injection scope.

* The SQL registry, request limiter, workerengine.Store, custody.NewAssignments and activation check share the supplied database handle. The private API derives heartbeat from the engine. The assignment constructor also checks for a nil or typed-nil gateway and policy. The separate object source service goes to the worker API.
* NewControl requires the listed policy, operational and API interfaces. It copies slot counts and public-key inventories, checks both lowercase policy digest shapes and requires exactly three named pools. Zero slots disable claims for the affected pool under the existing engine guard. The AES replay constructor copies the validated key inventory. Bootstrap rejects absent active keys, duplicate material, zero material and invalid sizes. TLS uses NewControlTLS.
* Construction does not activate a listener or query SQL. A valid Run attempt atomically consumes shared startup state across Control copies before calling the required authority with a five-second child context. Denial or observed cancellation prevents handoff and closes the listener. The transport owns it after handoff. Injected services and database lifetime remain with the caller.
* Three synthetic methods cover concrete binding and copy isolation, denied activation and reuse across copies, and nine incomplete-input cases. The fixture embeds interfaces as placeholders. It makes no successful operational call to them. Additional useful cases include typed-nil gateway/authority and a canceled check whose authority returns nil.

## Boundaries

The authority must honor cancellation for a bounded return. Its interface receives the DB handle and relies on the caller to bind the exact activation, adapter configuration and stage. There is no default authority or continuous revalidation here. Presence and key-length checks cannot prove that external adapters share the intended stage, public keys are enrolled, key roles are segregated or policies are approved. The synthetic fixture reuses generated key material across roles. It is unsuitable as a deployment example.

No Go tooling, tests, SQL, credential generation, TLS handshake, listener activation or deployment. No live adapter, qualified worker, executable or integrated package acceptance.
