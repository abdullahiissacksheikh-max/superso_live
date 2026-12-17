//go:build linux

package hostworker

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"

	"path/filepath"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/workerconfig"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerpool"
	"time"
)

type slot struct {
	*client
	approval workerconfig.PoolApproval
	active   *attempt
	session  *remote
}

func Run(ctx context.Context, dir string, check bool) error {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return denied
	}
	approval, tls, e := workerconfig.LoadPool(dir)
	if e != nil {
		return denied
	}
	// Type=exec can start before the listener exists. Retry only the
	// read-only startup handshake, never a launch or claim.
	startup, stop := context.WithTimeout(ctx, 12*time.Second)
	defer stop()
	for {
		probe, err := openLauncher(startup, approval)
		if err == nil {
			probe.Close()
			break
		}
		select {
		case <-startup.Done():
			return denied
		case <-time.After(150 * time.Millisecond):
		}
	}
	stop()
	if check {
		return nil
	}
	ctx, cancel := context.WithDeadline(ctx, approval.ExpiresAt)
	defer cancel()
	control, close := privateClient(approval.Control, tls)
	defer close()
	slot := &slot{client: control, approval: approval}
	return workerpool.RunLoop(ctx, orchestration.NewLocalDrain(1), workerpool.LoopOptions{Workers: 1, PollInterval: time.Second, AttemptTimeout: 6 * time.Minute, ShutdownTimeout: 12 * time.Second, MaxResultBytes: 320 << 10, Claim: slot.claim, Handoff: slot.finish})
}
func (slot *slot) claim(ctx context.Context) (workerpool.ClaimResult, error) {
	var result workerpool.ClaimResult
	var l w.Lease
	q := slot.approval
	if slot.active != nil || !time.Now().Before(q.ExpiresAt) {
		return result, denied
	}
	channel, err := openLauncher(ctx, q)
	if err != nil {
		return result, denied
	}
	transfer := false
	defer func() {
		if !transfer {
			channel.Close()
		}
	}()
	e := slot.call(ctx, "jobs/claim", w.ClaimRequest{Pool: q.Pool, RuntimeIDs: []string{q.Runtime}, ClaimRequestID: uuid.New()}, &l, nil, "")
	if e == empty {
		return workerpool.ClaimResult{Empty: true}, nil
	}
	if e != nil || l.Kind != q.Pool || l.JobID == uuid.Nil || l.LeaseID == uuid.Nil || len(l.LeaseToken) < 32 || l.Generation < 1 || l.DeadlineAt.After(q.ExpiresAt) || !l.ExpiresAt.After(time.Now()) {
		return result, denied
	}
	a := &attempt{client: slot.client, job: l.JobID, proof: w.Proof{LeaseID: l.LeaseID, Generation: l.Generation, LeaseToken: l.LeaseToken}}
	var packet launch.Packet
	if a.call(ctx, a.path("launch"), nil, &packet, &a.proof, "") != nil {
		return result, denied
	}
	b, e := packet.Verify(q.AssignmentKeys)
	if e != nil || !packet.Matches(l, b) || b.JobID != l.JobID || b.LeaseID != l.LeaseID || b.Generation != l.Generation || b.Environment != l.Environment || b.ProjectID != l.ProjectID || b.FunctionID != l.FunctionID || b.Kind != q.Pool || b.RuntimeKey != q.Runtime || !b.Deadline.Equal(l.DeadlineAt) {
		return result, denied
	}
	a.binding = b
	a.epoch = packet.Request.PolicyEpoch
	if a.heartbeat(ctx) != nil {
		return result, denied
	}
	launchCtx, cancel := context.WithDeadline(ctx, b.Deadline)
	// The parent attempt context is owned by RunLoop through durable handoff.
	context.AfterFunc(ctx, cancel)
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-launchCtx.Done():
				return
			case <-ticker.C:
				if a.heartbeat(launchCtx) != nil {
					cancel()
					return
				}
			}
		}
	}()
	vm, err := a.start(launchCtx, channel, packet)
	if err != nil {
		cancel()
		return result, denied
	}
	transfer = true
	slot.active = a
	slot.session = vm
	host := g.Host{Build: a, Binding: b, Keys: q.AssignmentKeys, Guard: a, Connector: vm, Logs: a, Stopper: vm, Source: a, Broker: a}
	return workerpool.ClaimResult{Host: workerpool.NewTransfer(host), Assignment: packet.Signed}, nil
}
func (slot *slot) finish(ctx context.Context, signed g.SignedAssignment, raw json.RawMessage) error {
	a, v := slot.active, slot.session
	b, e := g.VerifiedBinding(signed, slot.approval.AssignmentKeys)
	if e != nil || a == nil || v == nil || b.Nonce != a.binding.Nonce || a.CheckCurrent(ctx, b) != nil {
		return denied
	}
	var reply g.AdapterResult
	if json.Unmarshal(raw, &reply) != nil {
		return denied
	}
	finish := w.Finish{Proof: a.proof, Kind: b.Kind, DurationMS: v.DurationMS, ColdStartMS: v.ColdStartMS, CPUMS: v.CPUMS, PeakMemoryBytes: v.PeakMemoryBytes, Outcome: "succeeded"}
	switch {
	case reply.Error != nil:
		finish.Outcome = "failed"
		finish.ErrorCode = reply.Error.Code
	case b.Kind == "build" && a.artifactID != uuid.Nil:
		finish.ArtifactID = &a.artifactID
	case b.Kind == "execution":
		finish.Output = reply.Output
	case b.Kind == "readiness":
		ok := true
		finish.ProtocolValid = &ok
	default:
		return denied
	}
	var ack w.Ack
	if a.call(ctx, a.path("complete"), finish, &ack, nil, "") != nil || !ack.Accepted {
		return denied
	}
	slot.active = nil
	slot.session = nil
	return nil
}
