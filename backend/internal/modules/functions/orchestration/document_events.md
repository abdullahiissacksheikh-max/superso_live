# Development document events

The explicit native DocumentEvents startup profile binds externally authorized dashboard and SDK document creates, including batch and bulk creates, to the service's existing collection and document transaction. This is an internal change. JavaScript and Flutter retain their existing create methods, responses and realtime notifications. Client headers and documents cannot select the durable event or its origin.

The handler records external origin for one create call. Unknown and broker origins fail closed on a configured service. Production projects and development projects without an eligible subscription record no event. Enrolled development projects require an active project, no deletion fence and an enabled database.document.created trigger on an enabled function. Filtered subscriptions are unsupported. The producer rejects configured capacity exhaustion atomically. At most 32 subscriptions and 1,000 retained events per project are allowed with the integration profile. Published rows still count while retained. Operators must monitor retained rows. Do not purge unpublished events or referenced delivery history to clear a limit.

The outbox stores schema 1, a backend event UUID, the internal document UUID and server occurrence metadata. It stores no document data, path or caller identity. A failed append rolls back the document and any implicit collection initialization. After an uncertain commit, inspect the original document and outbox before retrying. Retry dispatch against the existing row. Never repeat a document create to replay an event.

DispatchDocumentCreated rechecks project scope, deletion fence, metadata and active subscribers and excludes late or changed subscriptions. The dispatcher commits pending deliveries and publication together. The trigger and event pair identifies the delivery. No worker or execution is authorized by a pending row. Signed execution approval, qualified function-origin ancestry, non-create mutations and other service producers are outside this profile.

From backend run the following isolated test.

```sh
../local/go.sh test -race -count=1 -run '^TestDocumentCreatedIntakeAndReplay$' ./internal/modules/functions/orchestration
```

## Guarded execution rehearsal

Only the held 013 path permits document execution. Keep the original 011 and 012 registrations and schema checks intact. The database module must precede the 013 source trigger. Validate the exact migration digests in a disposable cluster. Registering SQL, subscribing to an event, and recording metadata each confer no worker authority. Enabling this profile requires DocumentEvents, dedicated DocumentInput keys, TriggerInput, qualified worker controls and checked database registrations. A held registration or missing independent approval prevents execution.

Create a disabled event trigger first, with no filter or input template. Enable its next revision only after independent authorization. The supervisor checks three distinct signed decisions scoped to the pinned deployment. The keys and attestation issuer stay outside application and guest code.

- `document-qualify` binds the current trigger and either a null event for enablement or the exact external event at delivery. The trigger creation and event occurrence timestamps use UTC. A signed refusal is terminal. Unavailable evidence consumes the bounded retry budget.
- `document-admit` binds the schema 1 event, source and snapshot digests, trigger revision, deployment, configuration, policy epoch, input digest and key identity. The projection omits the generated execution, job, reservation, object, MAC and binding values and zeroes deadlines. The issuer must explicitly authorize a horizon covering the computed deadline.
- `document-execute` requires a second decision covering the actual immutable admission proof, MAC, graph identifiers and deadlines. The native engine independently checks delivery lineage, input ciphertext, lease, capacity and current policy.

Only stamped rows created atomically with a document can enter this consumer. A pending delivery has at most five attempts within 24 hours. Failure rolls back the admission savepoint before scheduling a retry or dead-lettering. The encrypted input exposes only event_id, occurred_at, resource_id, schema_version and type. The management delivery reader projects the logical execution ID without exposing the internal proof. No prior approval transfers to a different delivery, project, actor, or resource.

Run the producer and admission tests with the worker fixture on private disposable PostgreSQL. These use synthetic issuer or worker evidence. Physical execution, deployment authorization and shared migrations remain separate.

```sh
../local/go.sh test -race -count=1 -run '^TestDocument' ./internal/modules/functions/{triggers,orchestration,supervisorproof,custody}
```
