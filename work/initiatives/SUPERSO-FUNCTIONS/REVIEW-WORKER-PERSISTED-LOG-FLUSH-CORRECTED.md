# ACT-SW10 persisted log flush corrections

2026-12-14 · Independent static review · pending → in-progress → passed for the corrected verifier and fixture source. Reviewer owns this report only.

| workerlogs file | SHA-256 |
|---|---|
| flush.go | e6f9dbd90e3fa4e22b0481ecfab8dcb612c8b3a1091280944865149a56667def |
| flush_test.go | 6863aa9c585b4c7e22960fecb22a7674a362e7fe373d45ac77f87fc2b71488fb |

Both prior source findings are resolved within scope.

* The verifier derives the epoch from the job, rejects negative values and retains exact receipt binding equality. The execution fixture now accepts epoch zero and separately rejects a negative epoch.
* The distinct FlushCustody interface removes the dependency on live append authority. The verifier requires both trusted collaborators and checks custody database identity against its configured handle. Receipt lookup, ordered persisted metadata reads and retained-object checks receive the caller's settlement transaction. Rows close before custody verification. Each object is cloned. No append operation is granted or invoked.
* Missing proof, incomplete reports and mismatched receipt or stored metadata cannot establish complete logs. SQL, receipt-provider and retained-custody failures remain errors. The earlier count, charge, sequence and size checks remain in place.

The trusted receipt issuer and retained-custody implementation remain dependencies. Composition must bind the transaction to the intended database and enforce read-only collaborator behavior. Expired-lease recovery, authoritative EOF and actual retained-byte verification require integration evidence. No Go tools, tests, SQL, service or runtime execution.
