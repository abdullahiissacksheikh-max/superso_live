package supervisor

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

type privateReviewGuard func(context.Context, LaunchBinding) error

func (g privateReviewGuard) CheckCurrent(ctx context.Context, b LaunchBinding) error {
	return g(ctx, b)
}

// Host qualification and artifact trust do not establish a current Core job
// lease. Constructor-only regression: no VMM, adapter or function executes.
func TestReviewSupervisorRejectsMissingCurrentLeaseGuard(t *testing.T) {
	f := setup(t)
	_, e := New(Config{AssetRoot: f.assets, WorkRoot: f.work, UID: 1000, GID: 1000, QualificationKey: f.s.config.QualificationKey, ArtifactKeys: map[string]ed25519.PublicKey{"fixture-key": f.s.config.QualificationKey}})
	if e == nil {
		t.Fatal("qualified host configuration accepted without current Core lease authority guard")
	}
}

func TestReviewSupervisorPostStagingRevocationPreventsLaunch(t *testing.T) {
	f := setup(t)
	calls := 0
	f.s.config.CurrentLeaseGuard = privateReviewGuard(func(ctx context.Context, b LaunchBinding) error {
		calls++
		deadline, ok := ctx.Deadline()
		if !ok || deadline.After(f.r.Limits.Deadline) {
			t.Fatal("authority check lacks absolute execution deadline")
		}
		if b.JobID != f.r.JobID || b.LeaseID != f.r.LeaseID || b.Generation != f.r.Generation || b.PolicyEpoch != f.r.PolicyEpoch || b.RequestSHA256 != f.r.RequestSHA256 {
			t.Fatal("wrong physical authority binding")
		}
		if calls == 2 {
			return errors.New("synthetic policy revoked after staging")
		}
		return nil
	})
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); !errors.Is(e, ErrUnqualified) {
		t.Fatal("revoked staging result", e)
	}
	if calls != 2 || f.launches != 0 {
		t.Fatal("launched after staging revocation", calls, f.launches)
	}
	entries, e := os.ReadDir(f.work)
	if e != nil || len(entries) != 0 {
		t.Fatal("rejected staged tree retained", len(entries), e)
	}
}

func TestReviewSupervisorGuardReceivesDetachedAuthority(t *testing.T) {
	f := setup(t)
	calls := 0
	originalMemory := f.r.Limits.MemoryMiB
	originalEpoch := f.r.PolicyEpoch
	f.s.config.CurrentLeaseGuard = privateReviewGuard(func(_ context.Context, b LaunchBinding) error {
		calls++
		if b.Limits.MemoryMiB != originalMemory || b.PolicyEpoch != originalEpoch {
			t.Fatal("prior hook mutated private binding")
		}
		b.Limits.MemoryMiB = 512
		b.PolicyEpoch++
		// Even a callback retaining the caller's slice cannot alter the private
		// manifest already verified for this run.
		for i := range f.r.Application.Manifest {
			f.r.Application.Manifest[i] = 'x'
		}
		return nil
	})
	f.s.launch = func(_ context.Context, p Plan) (Observation, error) {
		var config struct {
			Machine struct {
				Memory int `json:"mem_size_mib"`
			} `json:"machine-config"`
		}
		if json.Unmarshal(p.Config, &config) != nil || config.Machine.Memory != originalMemory {
			t.Fatal("hook changed admitted physical allocation")
		}
		f.launches++
		return Observation{}, nil
	}
	if _, e := f.s.Run(context.Background(), f.receipt, f.r); e != nil {
		t.Fatal(e)
	}
	if calls != 2 || f.launches != 1 {
		t.Fatal("wrong guard/fake launch count", calls, f.launches)
	}
}
