# ACT-SW01 private worker-control lifecycle

Independent source review · 2026-12-14 · pending → in-progress → corrections requested. Reviewer owns this report only. Compared the two new workerapi files against server.go, WORKER_CONTROL_LIFECYCLE_TASK.json, the compatibility boundary and ACT-SW10 local and claim drain records.

## Findings

1. **Listener ownership.** RunControl defers Close on the raw listener. Once Server.Serve hands the TLS listener to net/http, Serve also closes it on return, including during normal shutdown. A standard TCP listener tolerates a second close with an error, but the injected net.Listener need not support duplicate cleanup. Wrap the transferred listener with a single shared close guard used by both the refusal defer and Serve. Add a counting listener fixture for refusal and handoff. The inert fixture's boolean cannot detect duplicate closes.
2. **Fixed mTLS startup configuration.** controlOptionsReady rejects GetConfigForClient but still admits GetCertificate and NameToCertificate selections outside the reviewed certificate list. New checks the length of Certificates, so an entry without a chain or private key can pass startup and fail later during handshakes. For the full role, constrain selection to supplied static certificates and reject structurally empty entries before serving. Document that qualification and custody of actual credentials remain caller responsibilities. This concern affects fixed identity and startup readiness. It does not demonstrate that clients can bypass certificate verification.
3. **Coverage.** The four synthetic tests cover incomplete options, typed-nil listener, graceful cancellation, forced close on shutdown failure and unexpected serve exit. They do not exercise the full option guard, TLS refusal cases, or a blocked Serve after successful shutdown. Add targeted guard cases and a bounded wait case. No executable evidence was assessed.

## Preserved behavior and boundaries

The wrapper requires the registry, engine, logs, objects, secrets, artifacts, broker and limiter. Typed-nil injected services are rejected. A nil heartbeat backend delegates to the existing engine adapter. Presence checks do not establish operational readiness. New retains its TLS 1.3 minimum, mandatory verified client certificate, CA and limiter requirements. Server.Serve retains the private or loopback TCP address guard. Existing lower-level API consumers retain their optional routes.

The supervisor uses a buffered completion channel and an independent shutdown context with a positive timeout capped at 30 seconds. Unexpected Serve failures map to a generic stopped error. Failed shutdown or exhausted wait triggers hard close and a drain error. Forced close does not prove handler termination. Blocking listener operations must honor the underlying listener contract. No ownership of injected services or database handles is transferred. HTTP shutdown alone cannot establish ACT-SW10 claim quiescence, resource release, durable settlement or daemon integration.

## Reviewed SHA-256

| workerapi file | Digest |
|---|---|
| lifecycle.go | 7cc80e95b2741ee5edaff946c3d511b3ac6947993b70d5802ca235d356081ce4 |
| lifecycle_test.go | b308927a880ed142074c10dc02dcd5b0c2df780ae0c0a15b95d0c1ad27b3a1ac |
| server.go | 2a2e174ca50d656ecc0a8847548839d8f0abb72d588a2a012e564dd42465a94f |

No compilation, test run, service startup, database, migration, provider, credential or deployment activity. No integration or worker qualification claim.
