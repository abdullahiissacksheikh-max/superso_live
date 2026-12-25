# Restricted artifact scan receipt issuer

This one-shot Linux process accepts only development-labelled builds under
development or staging authority. It has no production mode. Invoke the
installed binary without arguments as a dedicated non-root account with no
other processes, login, DB, network or reviewer credentials. Restrict sockets
to AF_UNIX. Give the unit bounded memory, no swap, no core dump, read-only
filesystem and a runtime limit under one minute. Connect stdin and stdout to
the trusted supervisor using private pipes. Never send stdout to a journal.

The unit name is `superso-artifact-scan.service`, or the stage-scoped
`superso-artifact-scan-<stage>.service` (`staging`, `development` or
`production`) for a second instance on the same host. The credentials
directory is taken from systemd's CREDENTIALS_DIRECTORY and must be exactly
the unit's /run/credentials path; without it the staging default path is
used unchanged. A stage-scoped unit requires config.json Stage = `<stage>`;
the unscoped name and default path serve only Stage `staging`.
Supply exactly these read-only systemd credentials (0400) there.

* `config.json` is the operator-installed canonical Go JSON encoding of
  `config` in main.go. Scanner and Reviewer are distinct Ed25519 public keys.
  Pin the same ScannerID, Scanner and SHA256 of the canonical Policy JSON in
  W05 and the policy authority. Enforce separation from gateway, build,
  verifier, manifest and issuer keys at enrollment.
* `scanner.seed` contains only the dedicated 32-byte scanner seed in binary.
* `workload.json` encodes a buildplane.Signed envelope from the independently
  authenticated reviewer. Sign the ASCII schema
  `superso.functions.artifact-scan-workload/1`, one NUL byte, then the exact
  Go JSON encoding of `workload`. Use json.Marshal without a newline. Bind
  the deployed identity, full supervisorproof.ArtifactIdentity, source object
  and length, exact offline build profile, policy digest and live window of
  at most one minute. Reconstruct them from the current authenticated W05
  lease and immutable objects. Never authorize a guest-supplied identity.

The policy is a positive allowlist for a reviewed workload. Require independent
dependency and licence review of the exact source locks and SBOM before listing
the ordered package inventory, including integrity and license. Only use an
empty list for an independently confirmed dependency-free workload. Require
a dedicated local ClamAV daemon that drops privileges before binding its
protected socket. Pin its UID and exact VERSION response excluding the
terminating NUL. Qualify current definitions, scan limits and malware
denial before enrollment. Fail closed on version change or expiry.

Stream the authenticated source ZIP then artifact ZIP with no framing or
trailing bytes and close stdin. Success writes a single canonical
buildplane.Signed for ArtifactReview.Scan. Independently verify it, obtain a
separate verifier and manifest seal, and use the existing reviewed-scan and
reviewed-seal path. No receipt by itself authorizes execution. Any error,
timeout, malformed output or nonzero exit denies the operation.

Run `go test -race ./cmd/functions-artifact-scan` from backend. Tests exercise
synthetic credentials, archive reconstruction, byte coverage, rejection and
ClamAV framing. Live daemon qualification and service enrollment require
separate deployment evidence.
