# Native service composition

`New(Config)` builds one native service graph without opening a listener, running a migration, contacting providers or starting guests. It owns a new workerengine.Store on the supplied exact DB handle. Registry, request limiter, execution admission, builtin nativeauth.Authority/Resolver, waiter, ordinary application Handler and OwnerExecutionPlane use native implementations. Broker Rules/Documents are built through the existing native DatabaseServices on that same DB, not arbitrary domain/auth adapters.

Actual custody.Inputs/Results/Assigned/Artifacts/BrokerResults/Logs share one Objects gateway/trust snapshot. The same custody.TransferBudget pointer serves artifactclosure.Transfers and workerobjects.Budget; limits remain 1..4 and the existing upload/download lifecycle owns release. Keys/maps/pool slots and TLS certificate DER, CA pools and slices detach from caller configuration. TLS config replacement callbacks and key logging are rejected. Private key/signing/provider interfaces remain opaque operator-owned dependencies and must be immutable/current-qualified; composition cannot clone or qualify them. Returned stores are owned by the trusted caller and must not be mutated after concurrent publication.

SuccessesMux selects exactly one adapter by original Job.Kind after structural peer/job/lease/proof checks. Build uses actual artifactclosure.Commit, execution uses actual custody.Results.Commit; readiness is only an explicit same-DB proof-qualified adapter. The supervised profile provides a signed readiness outcome adapter. Missing readiness requires zero readiness slots and always denies success. The mux forwards the same caller transaction, performs no accounting or nested transaction, clears errors to an empty projection and rejects advisory byte charges/wrong kind/object projections. Native engine retains DB-clock/original sealed claim/current authority, output proof, charge, teardown/metering/log closure and terminal settlement ownership. The mux itself grants no authority. Its public constructor supports explicit adapter composition; only New's fixed build/execution wiring is the native graph.

Assignments is a mandatory injected interface plus Database identity. Assemble uses custody.NewAssignments with the native DB and gateway. This package does not invent input/config decryption or qualification. Inputs is wired through TransactionalInputPublisher and application/owner AdmitWithInput. Legacy object-only execution.Admit's InputVerifier is deliberately absent: fabricating original scope or retained MAC key selection would be unsafe. All normal application/owner routes already require transactional admission; older direct object-only callers fail closed.

Mandatory external providers: replay cipher; original host/runtime/pool qualification; assignments; exact teardown, metering and persisted log flush; deployment qualification; encrypted gateway/current receipt keys/physical quota; build policy/scan/manifest seal and dedicated trust; input-MAC custody/current policy; wrapping/redaction/W11 authority; broker capability signer/verifier, current policy and operation fingerprints. Providers declaring Database must match the exact handle; scanners/sealers/assignments/readiness explicitly require it. Key and policy map presence is local shape validation, never independent host/key/scanner qualification. No fake, permissive auth, host-process/container fallback or generated qualification receipt is installed.

The constructor validates TLS/private options using workerapi.New but does not call Serve. The opt-in Core process now starts Jobs.RunControl after binding the profile described below. Worker, launcher and gateway remain separate processes. Host and issuer activation remain unverified. Trigger producer/scheduler software remains a separate workstream. Follow the canonical operations runbook and root's separate candidate, independent review and promotion gates; existing 1988/110 evidence does not validate this new package.

Tests use owned disposable PostgreSQL for real transaction rollback/constructor non-migration and defensive composition tests, with explicitly denying providers (not real host/key qualification). No guest/compiler/tenant code, provider action, shared database or production access runs. Unknown earlier terminal restriction remains unresolved, without reproduction/bypass.

## ENG-047 supervised startup

Development and Staging only. Default behavior remains unchanged. An explicit native runtime request requires both FUNCTIONS_CONTROL_PLANE_ENABLED and FUNCTIONS_NATIVE_RUNTIME_ENABLED set to true, infrastructure workers enabled, FUNCTIONS_NATIVE_PROFILE_FILE pointing to an absolute restricted regular file and a separately approved FUNCTIONS_NATIVE_PROFILE_SHA256 for its exact bytes. No profile credentials may be placed in the repository. Use synthetic test material only in disposable qualification.

The Go Profile type in profile.go is the JSON schema. Use stage-specific private addresses and numeric ports, a deployment UUID, dedicated TLS 1.3 identities and trust pools for private listener and gateway, and independent purpose-specific keys. Keep historical keys until all related leases, claims, secret versions and object receipts are reconciled. Preflight checks the local profile and the normal stage database contract. Native startup obtains a signed control decision on the exact profile digest and database identity before running the migration owner, then rechecks at mount, listener start and every maintenance tick. It never falls back to database-only routes after native refusal. The private listener does not join the public Fiber app. Loss of control authority stops the service. No catalog change is implied by selecting this profile.

The deployment integration must provision two independent local Unix socket issuers. Profiles cannot enable production. The supervisor signs worker host and runtime qualifications, exact job and lease outcomes, teardown, metering, queue and physical recovery and EOF observations. A separate policy issuer checks control, invocation, grant, key, broker, deployment, scan, gateway and assignment policies. It must obtain the actual current native and operator evidence, including transactional physical quota reservations and receipts. Never sign an approval simply because it was requested. Issuers must authenticate the calling process and expose no socket to a guest, dashboard or ordinary worker. Accepted socket modes exclude world access. The native process stores no issuer private keys.

The exact protocol is supervisorproof.Request to supervisorproof.Envelope. One JSON request per Unix connection, LF terminated. Reply with canonical Go JSON without an extra LF, then close the connection. The response must fit 2 MiB within two seconds. Sign the domain prefix followed by the exact JSON encoding of Statement with Ed25519. Deployment, purpose, challenge and SHA-256 binding must match. Times are Unix seconds with a maximum validity of five minutes. Bindings hash the JSON subject in the corresponding policy method. Only the explicitly selected operations include projected metadata in the request. Other decisions require the issuer to match independently recorded evidence by binding. No bearer, guest input or log payload may be sent to the issuer. Invocation decisions bind the immutable deployment and caller while the signed through-time must cover the actual request deadline. An unknown outcome keeps the reservation protected. Physical recovery cannot manufacture success. A signed EOF is necessary for complete logs and must match the contiguous charged chunk sequence, encrypted custody and SQL ancestry. A separately approved maintenance role owns erasure.

TestNativeProfileStartsAndDrains uses a disposable database and a local signer limited to a single synthetic control tuple. It exercises rejection, re-authorization, private listener startup and revocation. TestSignedOutcomes uses ephemeral signed files to verify individual observations. Neither test supplies real physical proof. Independent issuer implementation and provisioning, real scanner evidence, end-to-end KVM execution and crash qualification remain open. Schedule registration is separate and remains held by the SQL and owner gates.

## ENG-047 private event qualification

The policy service in `cmd/functions-authority` now handles exact signed observer decisions. Provisioning independent observations, host evidence and production operation remains outside local replay. Bind the control decision to the stage, profile digest and database identity. Never share deployment UUIDs, observer keys, authority keys or socket directories across stages. Keep the API out of the observer account.

The following profile settings are optional and held. A profile without them keeps private event transport off.

* `TriggerInput` supplies an independent MAC ring with the active ID and retained keys. It requires exact 011 registration and installed schedule guards. The owner controller and schedule sweep share the native store. A schedule delivery has a deterministic occurrence ID. The `schedule-admit` and `schedule-mac` receipts bind the occurrence and must cover its actual deadline. The separately verified `schedule-execute` receipt binds the committed immutable proof.
* `HTTPInput` supplies a distinct MAC ring for signed events. It additionally requires exact 012 registration, installed graph guards and a nonzero `HTTPTransport`. Never use the tenant signing secret as an input MAC, wrapping key or service credential.
* `HTTPTransport.Socket` must be an absolute private Unix socket path with an existing mode 0700 parent. The listener uses mode 0600. `Connections` ranges from 1 to 64 and `Slots` from 1 to the connection limit. `MaxBytes` reserves 327681 to 67108864 aggregate raw body bytes. `Attempts` is a required project cap of 1 to 1000 per rolling minute. Parser copies and transport buffers require additional working memory.

The transport starts through `runNativeFunctions` and `RunWithHTTP` only on the nonproduction native profile. Startup and each request check the actual migration graph and control authority. Cancellation or authority failure closes ingress and joins the worker loop. No public Fiber registration or reverse proxy is included. Keep ingress private. Tests exercise the Unix transport and PostgreSQL graph directly with synthetic authority. The held migration registry prevents enabling the service in an ordinary API run.

### Private document admission

With only `DocumentEvents` enabled, delivery stops at metadata publication. Enable execution separately with a distinct `DocumentInput` ring and `TriggerInput`. The native store and the worker must share the same document verifier and database. Exact installed 011, 012 and 013 guards are required, even when the HTTP socket is disabled. TestDisposableTriggerProfile temporarily extends the startup catalog only inside a disposable test process. Never append these migrations to a shared ledger for rehearsal.

The supervised loop dispatches external root development document creates, selects a bounded pending batch and rechecks admission under locks. Signed observations for `document-qualify`, `document-admit` and `document-execute` have separate bindings. No body, recursive broker event, arbitrary event class or guest approval is inferred. Do not start a second consumer against another stage. Withdraw control to drain the private listeners. Keep the database and encrypted objects for reconciliation. Disabling intake does not delete pending deliveries or reverse a migration.

### ENG-047 sealed deployment identity

Execution and readiness jobs retain the deployed version's BuildID as artifact ancestry. Their success adapters receive that identity unchanged. Both require complete deployment, version, configuration, build, source and artifact identifiers, a qualified runtime and matching source and artifact IDs on the original lease. Execution ownership remains bound to the attempt, readiness to its deployment. The engine authenticates the sealed claim, rechecks current state and verifies profiles before dispatch. The readiness adapter separately requires the signed readiness-complete decision.

TestSuccessMuxUsesOneOriginalKindAndExistingSQLTransaction models the hydrated deployment fields with a disposable SQL transaction and tracked adapters. TestSuccessMuxRejectsIncompleteOrChangedDeploymentLineage covers malformed identities, lease mismatch and runtime revocation. Neither test simulates independent host qualification. No public SDK or skill contract changed.

## Build verifier enrollment

The private profile requires a nonempty `VerifierKeys` map when build slots,
build boot authority, detached build policies or artifact reviews are configured.
Use the public Ed25519 key of the independent artifact verifier under its
enrolled ID. Pin that same pair as `Artifacts.Verifier` and
`Artifacts.VerifierID` on the policy authority for detached reviews.
Keep receipt, verifier, manifest, scanner, readiness and admission signing
identities separate, including every retained key. Use `ReceiptKeys` only
for gateway custody receipts. Remove any verifier previously enrolled in
that ring. If a signing key served both purposes, enroll separate replacements
and review affected in-flight work and historical receipt dependencies before
transition. Do not reassign a key by renaming its ID.

Recompute the private profile SHA-256 and obtain fresh independent control
approval before restarting a build-enabled candidate. Profiles with build
trust and reviews disabled can still omit the verifier ring. Version
publication always fails closed without that ring. No database migration or
public JS, Flutter or skill changes are required.
