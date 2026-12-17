package workerengine_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

type offlinePolicyObserver struct {
	t      *testing.T
	calls  int
	mutate bool
}

func (o *offlinePolicyObserver) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (o *offlinePolicyObserver) Job(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	o.calls++
	if j.BuildProfile == nil || j.BuildProfile.Policy.Offline.Schema != buildpolicy.PolicySchemaV2 || len(j.BuildProfile.Policy.Offline.Tools) == 0 || j.BuildProfile.Policy.Offline.BuildRootSHA256 == j.Runtime.ImageDigest {
		o.t.Fatal("unverified/empty/blended offline profile exposed to qualifier")
	}
	if o.mutate {
		j.BuildProfile.Receipt.Payload[0] = 'X'
		j.BuildProfile.Receipt.Signature[0] ^= 1
		j.BuildProfile.Policy.Offline.Tools["/superso/bin/npm"] = "wrong"
	}
	return nil
}
func TestNativeV3SealedReplayHydratesOnlyVerifiedPolicyAndDetachesHooks(t *testing.T) {
	f := setup(t)
	q := &offlinePolicyObserver{t: t, mutate: true}
	f.store.Qualifications = q
	ctx := context.Background()
	req := request()
	l, e := f.store.Claim(ctx, f.peer, req)
	if e != nil || l == nil {
		t.Fatal(l, e)
	}
	a, e := f.store.Assignment(ctx, f.peer, l.JobID, proof(l))
	if e != nil {
		t.Fatal(e)
	}
	var caps []string
	if json.Unmarshal(a.Runtime.Capabilities, &caps) != nil || len(caps) < 2 || !strings.HasPrefix(caps[len(caps)-2], "superso.functions.offline-build-profile/2/sha256/") {
		t.Fatal("signed profile descriptor absent")
	}
	wire, _ := json.Marshal(a)
	if strings.Contains(string(wire), `"original_job":`) || strings.Contains(string(wire), `"receipt":`) || strings.Contains(string(wire), `"Signature":`) {
		t.Fatal("internal authority leaked into W10")
	}
	if _, e = f.store.Claim(ctx, f.peer, req); e != nil {
		t.Fatal(e)
	}
	if q.calls < 3 {
		t.Fatal("replay hooks not exercised", q.calls)
	}
}
func TestNativeV3MissingKeysAndBudgetMutationsNeverClaim(t *testing.T) {
	for _, mode := range []string{"keys", "policy", "source", "oversize-capabilities", "legacy1", "legacy2"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			switch mode {
			case "keys":
				f.store.BuildPolicyKeys = nil
			case "policy":
				f.store.BuildAdmissionPolicyHash = strings.Repeat("a", 64)
			case "source":
				f.db.Exec(`UPDATE functions_reservations SET budget=jsonb_set(budget,'{source_sha256}',to_jsonb(repeat('a',64))) WHERE build_id=$1`, f.build)
			case "oversize-capabilities":
				f.db.Exec(`UPDATE functions_runtimes SET capabilities=jsonb_build_object('padding',repeat('x',3000)) WHERE id=$1`, f.runtime)
			case "legacy1":
				pinBuildReservationFixture(t, f.db, f.build, "superso.functions.build-reservation/1")
			case "legacy2":
				pinBuildReservationFixture(t, f.db, f.build, "superso.functions.build-reservation/2")
			}
			l, e := f.store.Claim(context.Background(), f.peer, request())
			if e != nil || l != nil {
				t.Fatal("unqualified job claimed", l, e)
			}
			var count int
			f.db.QueryRow(`SELECT count(*) FROM functions_job_leases`).Scan(&count)
			if count != 0 {
				t.Fatal("physical lease manufactured")
			}
		})
	}
}
func TestNativeV3CanceledSettlementUsesRetainedOriginalPolicy(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	f.store.Qualifications = nil
	f.store.BuildAdmissionPolicyHash = ""
	f.db.Exec(`UPDATE functions_builds SET cancel_requested_at=clock_timestamp() WHERE id=$1`, f.build)
	f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime)
	done := failed(l)
	done.Outcome = "canceled"
	done.ErrorCode = "CANCELED"
	if ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, done); e != nil || !ack.Accepted {
		t.Fatal("retained original profile could not settle revoked work", ack, e)
	}
	var held int64
	f.db.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held)
	if held != 0 {
		t.Fatal(held)
	}
}

func TestInstalledLegacyPhysicalOriginalCanSettleWithoutCurrentQualification(t *testing.T) {
	for _, schema := range []string{"superso.functions.build-reservation/1", "superso.functions.build-reservation/2"} {
		t.Run(schema, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			l, e := f.store.Claim(ctx, f.peer, request())
			if e != nil || l == nil {
				t.Fatal(e)
			}
			// Reconstruct an explicitly SYNTHETIC historical sealed original, using the
			// test cipher and real SQL physical identity. This is not a legacy claim,
			// running old builder, tenant execution or operational compatibility proof.
			var requestID uuid.UUID
			var keyID string
			var sealed []byte
			if e = f.db.QueryRow(`SELECT claim_request_id,claim_reply_key_id,claim_reply_sealed FROM functions_job_leases WHERE id=$1`, l.LeaseID).Scan(&requestID, &keyID, &sealed); e != nil {
				t.Fatal(e)
			}
			binding := workerengine.ClaimBinding{WorkerID: f.peer.ID, ClaimRequestID: requestID, LeaseID: l.LeaseID}
			plain, e := f.store.Cipher.Open(ctx, keyID, binding, sealed)
			if e != nil {
				t.Fatal(e)
			}
			var original struct {
				Job             workerengine.Job   `json:"original_job"`
				Lease           workerengine.Lease `json:"wire_lease"`
				PolicyEpoch     int64              `json:"original_policy_epoch"`
				RuntimeKey      string             `json:"runtime_key"`
				RequestHash     string             `json:"claim_request_hash"`
				ControlDeadline time.Time          `json:"control_context_deadline"`
			}
			if e = json.Unmarshal(plain, &original); e != nil {
				t.Fatal(e)
			}
			clear(plain)
			original.Job.BuildProfile = nil
			original.Job.BuildProfileDigest = ""
			original.Job.Runtime.Capabilities = json.RawMessage(`[]`)
			plain, _ = json.Marshal(original)
			keyID, sealed, e = f.store.Cipher.Seal(ctx, binding, plain)
			clear(plain)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.db.Exec(`UPDATE functions_job_leases SET claim_reply_key_id=$2,claim_reply_sealed=$3 WHERE id=$1`, l.LeaseID, keyID, sealed); e != nil {
				t.Fatal(e)
			}
			pinBuildReservationFixture(t, f.db, f.build, schema)
			f.store.BuildPolicyKeys = nil
			f.store.BuildAdmissionPolicyHash = ""
			f.store.Qualifications = nil
			f.store.Metering = fixtureMetering{}
			f.store.Teardown = fixtureTeardown{}
			f.db.Exec(`UPDATE functions_builds SET cancel_requested_at=clock_timestamp() WHERE id=$1`, f.build)
			f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime)
			done := failed(l)
			done.Outcome = "canceled"
			done.ErrorCode = "CANCELED"
			if ack, e := f.store.Complete(ctx, f.peer, l.JobID, done); e != nil || !ack.Accepted {
				t.Fatal("historical original could not settle", ack, e)
			}
			var held int64
			f.db.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.project).Scan(&held)
			if held != 0 {
				t.Fatal("historical hold leaked", held)
			}
		})
	}
}
