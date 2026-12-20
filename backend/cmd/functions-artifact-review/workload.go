package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"os"
	"time"

	"superso.io/core/internal/modules/functions/artifact"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/guestbuild"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

const reviewerUnit = "/run/credentials/superso-artifact-workload.service"

// authorizeWorkload accepts only the private W05 reread, never an arbitrary
// message to sign. The review transport is distinct from this credential.
func authorizeWorkload(c config, r sp.ReviewRequest, stream io.Reader, seed []byte) ([]byte, error) {
	if !c.separate() || !validKey(seed) || r.Schema != sp.ReviewProtocol || r.Deployment != c.Deployment ||
		r.SourceBytes < 1 || r.SourceBytes > artifact.MaxSourceBytes || r.Identity.SizeBytes < 1 || r.Identity.SizeBytes > artifact.MaxArtifactBytes {
		return nil, denied
	}
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	if !bytes.Equal(key[32:], c.Reviewer) {
		return nil, denied
	}
	var obj bp.ObjectReceipt
	if !signed(r.Object, c.GatewayID, objectDomain, c.Gateway, &obj) || !matchesObject(obj, r.Identity, time.Now().UTC()) {
		return nil, denied
	}
	now := time.Now().UTC()
	end := now.Add(45 * time.Second)
	for _, limit := range []time.Time{r.Identity.Deadline, r.Offline.ExpiresAt, c.Policy.ExpiresAt, obj.ExpiresAt} {
		if limit.Before(end) {
			end = limit
		}
	}
	a := workload{workloadDomain, r.Deployment, r.Identity, r.SourceObjectID, r.SourceBytes, r.Offline, digest(c.Policy), now, end}
	if !c.validWorkload(a, now) {
		return nil, denied
	}
	source := make([]byte, a.SourceBytes)
	defer clear(source)
	raw := make([]byte, a.Identity.SizeBytes)
	defer clear(raw)
	if _, e := io.ReadFull(stream, source); e != nil {
		return nil, denied
	}
	if _, e := io.ReadFull(stream, raw); e != nil {
		return nil, denied
	}
	if n, e := io.Copy(io.Discard, io.LimitReader(stream, 1)); n != 0 || e != nil {
		return nil, denied
	}
	x, e := inspect(a, source, raw)
	var sbom struct{ Packages []guestbuild.Package }
	if e != nil || json.Unmarshal(x.SBOM, &sbom) != nil || digest(sbom.Packages) != digest(c.Policy.Packages) {
		return nil, denied
	}
	b, e := json.Marshal(a)
	if e != nil || !c.validWorkload(a, time.Now().UTC()) {
		return nil, denied
	}
	sig := ed25519.Sign(key, append([]byte(workloadDomain+"\x00"), b...))
	return json.Marshal(bp.Signed{KeyID: c.ReviewerID, Payload: b, Signature: sig})
}

func runWorkload(dir string) error {
	var c config
	var r sp.ReviewRequest
	files, e := os.ReadDir(dir)
	if e != nil || len(files) != 3 || !exact(read(dir, "config.json", 1<<20), &c) || !exact(read(dir, "request.json", 256<<10), &r) {
		return denied
	}
	seed := read(dir, "reviewer.seed", 32)
	defer clear(seed)
	b, e := authorizeWorkload(c, r, os.Stdin, seed)
	if e != nil {
		return denied
	}
	if n, e := os.Stdout.Write(b); e != nil || n != len(b) {
		return denied
	}
	return nil
}
