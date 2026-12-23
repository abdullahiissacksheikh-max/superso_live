package supervisorproof

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"os"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	ac "superso.io/core/internal/modules/functions/artifactclosure"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// ReviewTransport pins the private receiver before any source bytes cross
// the socket. It cannot grant a review. Only the policy authority can.
type ReviewTransport struct{ UID uint32 }

const ReviewSocket = "/run/superso-artifact-review/request.sock"
const ReviewProtocol = "superso.functions.artifact-request/1"

type ReviewRequest struct {
	Schema         string
	Deployment     uuid.UUID
	Identity       ArtifactIdentity
	SourceObjectID uuid.UUID
	SourceBytes    int64
	Offline        buildpolicy.Policy
	Object         bp.Signed
}

func (r ReviewTransport) Valid(stage string) bool {
	return (stage == "staging" || stage == "development" || stage == "production") && r.UID > 0 && r.UID < 65534 && int(r.UID) != os.Geteuid()
}
func (p *Policy) RequestReview(ctx context.Context, s ac.Scope, o accounting.Object, i ac.Inspection, receipt bp.Signed, stream io.Reader, size int64) error {
	if p.ReviewTransport == nil {
		return nil
	}
	if !p.ArtifactReviews || p.Proof == nil || !p.ReviewTransport.Valid(p.Stage) || s.Lease.LeaseToken != "" || s.Job.SourceObjectID == nil || size < 1 || size > artifact.MaxSourceBytes || o.SizeBytes < 1 || o.SizeBytes > artifact.MaxArtifactBytes {
		return w.ErrUnavailable
	}
	dep, e := uuid.Parse(p.Proof.domain)
	if e != nil || dep == uuid.Nil {
		return w.ErrUnavailable
	}
	subject, e := p.artifactIdentity(s, o, i)
	if e != nil {
		return w.ErrUnavailable
	}
	header := ReviewRequest{ReviewProtocol, dep, subject, *s.Job.SourceObjectID, size, s.Job.BuildProfile.Policy.Offline, receipt}
	return dispatchReview(ctx, ReviewSocket, p.ReviewTransport.UID, header, stream)
}
func dispatchReview(ctx context.Context, path string, uid uint32, r ReviewRequest, body io.Reader) error {
	deadline := time.Now().Add(40 * time.Second)
	if r.Identity.Deadline.Before(deadline) {
		deadline = r.Identity.Deadline
	}
	if !time.Now().Before(deadline) {
		return w.ErrUnavailable
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	b, e := json.Marshal(r)
	if e != nil || len(b) > 256<<10 {
		return w.ErrUnavailable
	}
	c, e := new(net.Dialer).DialContext(ctx, "unix", path)
	if e != nil {
		return w.ErrUnavailable
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, func() { c.Close() })
	defer stop()
	u, ok := c.(*net.UnixConn)
	if !ok || !ReviewPeer(u, uid) || c.SetDeadline(deadline) != nil {
		return w.ErrUnavailable
	}
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], uint32(len(b)))
	if _, e = c.Write(prefix[:]); e != nil {
		return w.ErrUnavailable
	}
	if _, e = c.Write(b); e != nil {
		return w.ErrUnavailable
	}
	if _, e = io.CopyN(c, body, r.SourceBytes+r.Identity.SizeBytes); e != nil || u.CloseWrite() != nil {
		return w.ErrUnavailable
	}
	reply, e := io.ReadAll(io.LimitReader(c, 66))
	d, err := digest(r)
	if e != nil || err != nil || string(reply) != d+"\n" || ctx.Err() != nil {
		return w.ErrUnavailable
	}
	return nil
}
func (p *Policy) ReviewRequested() bool { return p.ReviewTransport != nil }
