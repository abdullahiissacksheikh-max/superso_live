package buildplane

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"testing"
)

func TestUnknownLegacySourceBlocksNewPublicationValidationAndBuild(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	if _, e := f.s.DB.Exec(`UPDATE functions_objects SET storage_charge_state='unknown',storage_charged_bytes=NULL,storage_charge_origin=NULL,storage_charge_ref=NULL,storage_charged_at=NULL WHERE id=(SELECT object_id FROM functions_sources WHERE id=$1)`, source.ID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive)); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy source dedup bypassed accounting", e)
	}
	if _, e := f.s.ValidateSource(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy source validation bypassed accounting", e)
	}
	if _, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrUnavailable) {
		t.Fatal("legacy source admitted build", e)
	}
	var used, reserved int64
	f.s.DB.QueryRow(`SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&used, &reserved)
	if used != int64(len(f.archive)) || reserved != 0 {
		t.Fatal("legacy rejection changed quota", used, reserved)
	}
}
func TestV2BuildBudgetSupportsFullArtifactAndLogsWithExactNativeSettlement(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	build, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	var rid uuid.UUID
	if e = tx.QueryRow(`SELECT id FROM functions_reservations WHERE build_id=$1`, build.ID).Scan(&rid); e != nil {
		t.Fatal(e)
	}
	ledger := accounting.Ledger{Reservations: BuildReservationValidator{}}
	scope := accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}
	ids := []uuid.UUID{}
	// Synthetic metadata only: sixteen64KiB log chunks fill1MiB; no actual logs,
	// artifact bytes, worker or runtime is produced by this accounting test.
	for i := 0; i < 16; i++ {
		id := uuid.New()
		if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: id, Kind: "log", State: "verified", SizeBytes: 64 << 10, StorageKey: "fixture/log/" + id.String(), SHA256: digest([]byte(id.String()))}); e != nil {
			t.Fatal(e)
		}
		ids = append(ids, id)
	}
	if amount, e := ledger.ChargeReserved(ctx, tx, scope, rid, ids); e != nil || amount != buildLogReservation {
		t.Fatal(amount, e)
	}
	artifact := uuid.New()
	if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: artifact, Kind: "artifact", State: "verified", SizeBytes: artifactReservation, StorageKey: "fixture/artifact/" + artifact.String(), SHA256: digest([]byte(artifact.String()))}); e != nil {
		t.Fatal(e)
	}
	if amount, e := ledger.ChargeReserved(ctx, tx, scope, rid, []uuid.UUID{artifact}); e != nil || amount != artifactReservation {
		t.Fatal("full artifact plus logs did not fit", amount, e)
	}
	if remaining, e := ledger.SettleReservation(ctx, tx, scope, rid); e != nil || remaining != 0 {
		t.Fatal(remaining, e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	var used, reserved, charged int64
	f.s.DB.QueryRow(`SELECT q.storage_bytes,q.reserved_storage_bytes,r.charged_storage_bytes FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id WHERE r.id=$1`, rid).Scan(&used, &reserved, &charged)
	if used != int64(len(f.archive))+buildStorageReservation || reserved != 0 || charged != buildStorageReservation {
		t.Fatal(used, reserved, charged)
	}
}
func TestLegacyV1CancellationUsesExactHistoricalHoldWithoutLiveQualification(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	build, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	var raw []byte
	if e = f.s.DB.QueryRow(`SELECT budget FROM functions_reservations WHERE build_id=$1`, build.ID).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		t.Fatal("budget")
	}
	fields["schema"] = json.RawMessage(`"superso.functions.build-reservation/1"`)
	delete(fields, "offline_profile")
	delete(fields, "log_storage_bytes")
	delete(fields, "storage_bytes")
	fields["charged_artifact_bytes"] = json.RawMessage(`0`)
	legacyProfile, e := profileForBudget("javascript", "superso.functions.build-reservation/1")
	if e != nil {
		t.Fatal(e)
	}
	fields["build_profile_sha256"], _ = json.Marshal(legacyProfile)
	oldAdmission, _ := json.Marshal(struct {
		Schema                        string
		ProjectPending, GlobalPending int
		ArtifactStorageBytes          int64
	}{"superso.functions.build-admission/1", 2, 20, artifactReservation})
	fields["admission_policy_sha256"], _ = json.Marshal(digest(oldAdmission))
	old, _ := json.Marshal(fields)
	if _, e = f.s.DB.Exec(`UPDATE functions_reservations SET budget=$2 WHERE build_id=$1`, build.ID, old); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.DB.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=$2 WHERE project_id=$1`, f.p.ProjectID, artifactReservation); e != nil {
		t.Fatal(e)
	}
	f.s.Gateway = nil
	f.s.Policies = nil
	if _, e = f.s.DB.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	out, e := f.s.CancelBuild(ctx, f.p, f.function, build.ID, uuid.New(), "historical fixture cancel")
	if e != nil || out.State != "canceled" {
		t.Fatal(out, e)
	}
	var reserve int64
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserve)
	if reserve != 0 {
		t.Fatal("legacy hold rewritten or leaked", reserve)
	}
	if current, _ := ProfileSHA256("javascript"); current == legacyProfile {
		t.Fatal("new profile does not bind resource/storage version")
	}
}
func TestBuildBudgetRejectsSchemaAliasesAndMixedVersions(t *testing.T) {
	f := setup(t)
	source := f.validated(t)
	b, e := f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	var raw []byte
	f.s.DB.QueryRow(`SELECT budget FROM functions_reservations WHERE build_id=$1`, b.ID).Scan(&raw)
	var alias, mixed map[string]json.RawMessage
	_ = json.Unmarshal(raw, &alias)
	_ = json.Unmarshal(raw, &mixed)
	alias["Storage_bytes"] = alias["storage_bytes"]
	delete(alias, "storage_bytes")
	mixed["schema"] = json.RawMessage(`"superso.functions.build-reservation/1"`)
	for _, fields := range []map[string]json.RawMessage{alias, mixed} {
		bad, _ := json.Marshal(fields)
		if _, e := parseBuildBudget(bad); !errors.Is(e, ErrIntegrity) {
			t.Fatal("mixed/alias reservation accepted", e)
		}
	}
}
