# Independent artifact verification and manifest signing

This one-shot Linux helper supports development-labelled builds on development
and staging authorities only. It neither authorizes deployment nor activates
a worker. Never give the build, scanner, broker or guest either signing key.

Install the same immutable executable without arguments as two different
non-root systemd services. Each gets a separate dedicated UID, private
read-only credentials, no login or other processes, no network or DB, no
writable host mounts, no swap or core dumps, and a memory limit that covers
the source, archive and inspection. Enforce a supervisor deadline shorter
than the workload lease, always under one minute. Connect both streams
through protected pipes, never logs or a guest-controlled path.

Each service requires exactly these common files in its systemd credential
directory, mode 0400. Encode JSON with Go json.Marshal without a newline.

- `config.json` is the trusted public config in main.go. The scanner config
  prefix is unchanged. Append GatewayID, VerifierID, ManifestID, Gateway,
  Verifier and Manifest in order. Keys are Ed25519 public keys. Enroll distinct
  key IDs and keys across these roles, workload reviewer, scanner, build and
  control authorities. Pin them in the corresponding W05 and policy profiles.
- `workload.json` and `scan.json` contain the original independently signed
  scanner workload and the exact functions-artifact-scan receipt respectively.
- `object.json` is the gateway's signed private-object/1 receipt from the
  authenticated encrypted W05 artifact reread. The producer checks the full
  private custody key, identity, digest, size, protocol and live window.

Pass each role the authenticated source ZIP then the artifact ZIP on stdin,
with no framing or trailing data. Close the stream. Both independently
inspect immutable bytes, build policy, provenance, ordered files and approved
dependency inventory, then match the scanner evidence to the exact workload.
The trusted requester must validate the current lease and authorize only its
own reread. Do not accept caller-selected credentials or simultaneous role
access. Discard expired results, partial output and every nonzero exit.

1. `superso-artifact-verify.service` additionally receives `verifier.seed`
   (32 binary bytes). Its stdout is a canonical buildplane.Signed verification
   receipt binding the deployment, workload, scan and gateway receipt.
2. `superso-artifact-manifest.service` additionally receives `manifest.seed`
   (32 binary bytes) and the previous stdout as `verification.json`. It checks
   the verifier signature and every bound field before signing the validated
   manifest. Submit its stdout to `functions-authority prepare artifact-review`.
   This prepares a statement for the separate policy decision. W05 still
   verifies current gateway custody, lease and the signatures independently.

The helper selects its fixed role from CREDENTIALS_DIRECTORY, which must be
exactly `/run/credentials/superso-artifact-<role>.service` (the staging
default names) or the stage-scoped
`/run/credentials/superso-artifact-<role>-<stage>.service`, where `<stage>`
is `staging`, `development` or `production`. A stage-scoped unit is refused
unless its signed config.json (or intake.json Public) Stage equals `<stage>`;
the unscoped names serve only Stage `staging`.
This lets a second instance (for example production) run on the same host. On denial it exits 78 without a receipt. Run
`go test -race ./cmd/functions-artifact-review` from backend. Tests use
ephemeral keys and synthetic archives and do not qualify hardware custody,
live malware scanning or deployment.

## W05 intake

Enable ReviewTransport.UID only with ArtifactReviews and a supervised
Linux deployment. Use a separate superso-artifact-intake.service UID,
a clean tmpfs RuntimeDirectory=superso-artifact-review on every start
and no preservation on restart. Limit socket group access to Core.
Supply only intake.json (Public configuration, CoreUID, distinct Observer
public key and optional RuntimeRoot). RuntimeRoot absent means
`/run/superso-artifact-review` (socket `request.sock`, `private/` spool,
`receipts/` view), unchanged. A second instance sets it to the matching
RuntimeDirectory, which must be `/run/superso-artifact-review-<stage>` for the
Public Stage; any other value is refused. The unscoped root (and the absent
default) serves only staging. Set the API native profile ReviewSocket to
`<RuntimeRoot>/request.sock`; it may be absent only for staging. The host
supervisor (functions-artifact-supervisor) takes an optional supervisor.json
`Stage`: absent keeps the unscoped role units; set, every transient role unit
and every reset target is `superso-artifact-<role>-<stage>.service`, and Spool
and Proofs must be `<root>/private` and `<root>/receipts` of that stage's root. Both peers authenticate the UID before transfer. No lease token
or signing seed travels over this connection.

The host supervisor takes only completed private/pending-* directories.
Run superso-artifact-workload.service with config.json, request.json and
reviewer.seed on the exact input stream. Send the authenticated bytes to
the separate scanner, verifier and manifest services above. Reject partial
or expired outputs. The trusted publisher must place the observer-signed
policy receipt in both the authority store and its read-only receipts view
before acknowledgement. The intake waits at most 38 seconds. Core still
requires the original challenge and policy verification. Without an enrolled
supervisor, observer and receipt publisher keep this profile disabled.

### Dedicated staging artifact observer

Enroll a separate restricted UID for superso-artifact-observe.service.
Its only secret is observer.seed. Provide observer.json (the independently
pinned Ed25519 public key), config.json, workload.json, scan.json,
object.json, verification.json and review.json as read-only credentials.
Stream the original source and artifact, in order, through stdin. The
observer rechecks both archives, policy, lease, gateway, scanner, verifier
and manifest before signing a short-lived artifact-review statement.
It never signs caller-provided statements.

The public key must match intake.json Observer and the policy issuer's
ArtifactObserver field. This dedicated key is valid only for artifact-review.
Keep the general Observer separate and never copy its private key into
the artifact service. Legacy profiles without ArtifactObserver retain their
original trust boundary. Do not enable new review transport with those
profiles. Install only the exact canonical envelope using the approved
receipt publisher. A failed or late review must not release a build.
