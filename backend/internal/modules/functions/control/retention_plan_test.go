package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	fmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	project "superso.io/core/internal/modules/project/migrations"
)

type retentionPlanFixtureState struct {
	store                                               *Store
	principal                                           Principal
	function, operation, runtime, source, configuration uuid.UUID
}

// These are first-party metadata fixtures only. SQL verified/qualified flags,
// legacy {} manifests and absent bytes never qualify an artifact or a host.
func newRetentionPlanFixture(t *testing.T, policy Retention) retentionPlanFixtureState {
	t.Helper()
	db, _ := testutil.NewWithLedger(t, os.Getenv("FUNCTIONS_TEST_CLUSTER_LEDGER_DIR"))
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), fmigrations.All...)
	if err := core.NewRunner(db).Run(ctx, all); err != nil {
		t.Fatal(err)
	}
	id := func(query string, args ...any) uuid.UUID {
		t.Helper()
		var value uuid.UUID
		if err := db.QueryRow(query, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('retention-plan@example.invalid','fixture','Retention Plan','retention-plan') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Retention Plan','retention-plan') RETURNING id`, owner)
	rid := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-v1','javascript','synthetic',repeat('a',64),repeat('b',64),'linux','amd64','superso.functions/1','[]','qualified','node') RETURNING id`)
	s := &Store{DB: db.DB}
	p := Principal{pid, owner}
	function, err := s.CreateDraft(ctx, p, uuid.New(), Create{Name: "retention-plan", RuntimeID: "node-v1"})
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','retention-plan-source',repeat('1',64),0,'verified') RETURNING id`, pid)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, pid, function.ID, sourceObject)
	cfg := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('3',64)) RETURNING id`, pid, function.ID)
	if _, err = s.PutRetention(ctx, p, function.ID, uuid.New(), policy); err != nil {
		t.Fatal(err)
	}
	var operation uuid.UUID
	if err = s.DB.QueryRow(`SELECT id FROM functions_operations WHERE project_id=$1 AND environment='development' AND kind='retention_cleanup' AND resource_id=$2`, pid, function.ID).Scan(&operation); err != nil {
		t.Fatal(err)
	}
	return retentionPlanFixtureState{s, p, function.ID, operation, rid, source, cfg}
}

func (f retentionPlanFixtureState) version(t *testing.T, number int64, successful, unreferenced bool) uuid.UUID {
	t.Helper()
	state := "succeeded"
	if !successful {
		state = "failed"
	}
	var build, object, version uuid.UUID
	if err := f.store.DB.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,$5,clock_timestamp()+interval '5 minutes') RETURNING id`, f.principal.ProjectID, f.function, f.source, f.runtime, state).Scan(&build); err != nil {
		t.Fatal(err)
	}
	if err := f.store.DB.QueryRow(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,unreferenced_at) VALUES($1,'development','artifact',$2,$3,0,'verified',CASE WHEN $4 THEN clock_timestamp()-interval '100 days' ELSE NULL END) RETURNING id`, f.principal.ProjectID, fmt.Sprintf("retention-plan-%d", number), fmt.Sprintf("%064x", number), unreferenced).Scan(&object); err != nil {
		t.Fatal(err)
	}
	// Reverse creation times deliberately: page/window ordering must use number.
	if err := f.store.DB.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,created_at) VALUES($1,'development',$2,$3,$4,$5,$6::bigint,'{}',clock_timestamp()-(($6::bigint)::text||' days')::interval) RETURNING id`, f.principal.ProjectID, f.function, build, f.runtime, object, number).Scan(&version); err != nil {
		t.Fatal(err)
	}
	return version
}

func (f retentionPlanFixtureState) deployment(t *testing.T, version uuid.UUID, state string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := f.store.DB.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,expected_generation,activation_generation) VALUES($1,'development',$2,$3,$4,$5,0,CASE WHEN $5='active' THEN 1 WHEN $5='superseded' THEN 0 ELSE NULL END) RETURNING id`, f.principal.ProjectID, f.function, version, f.configuration, state).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f retentionPlanFixtureState) snapshot(t *testing.T) string {
	t.Helper()
	var value string
	query := `SELECT jsonb_build_array(
 (SELECT jsonb_build_array(generation,policy_epoch,retention_policy,active_deployment_id,enabled,state,updated_at) FROM functions_functions WHERE id=$1),
 (SELECT jsonb_build_array(state,error_code,updated_at) FROM functions_operations WHERE id=$2),
 (SELECT count(*) FROM functions_audit WHERE project_id=$3),
 (SELECT coalesce(jsonb_agg(jsonb_build_array(id,number,build_id,object_id) ORDER BY id),'[]'::jsonb) FROM functions_versions WHERE function_id=$1),
 (SELECT coalesce(jsonb_agg(jsonb_build_array(id,state,unreferenced_at,storage_charge_state,storage_charged_bytes) ORDER BY id),'[]'::jsonb) FROM functions_objects WHERE project_id=$3),
 (SELECT coalesce(jsonb_agg(jsonb_build_array(project_id,environment,storage_bytes,reserved_storage_bytes) ORDER BY environment),'[]'::jsonb) FROM functions_quotas WHERE project_id=$3))::text`
	if err := f.store.DB.QueryRow(query, f.function, f.operation, f.principal.ProjectID).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestRetentionPlanRejectsUnavailableAndMalformedOptions(t *testing.T) {
	var nilStore *Store
	if _, err := nilStore.PlanRetentionCleanup(context.Background(), Principal{}, uuid.New(), RetentionPlanOptions{Limit: 1}); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	valid := RetentionPlanStamp{ProjectID: uuid.New(), FunctionID: uuid.New(), OperationID: uuid.New(), Environment: "development", EffectivePolicySHA256: fmt.Sprintf("%064x", 1), SuccessfulWindowSHA256: fmt.Sprintf("%064x", 2), VersionHeadNumber: 10}
	cases := []RetentionPlanOptions{{Limit: 0}, {Limit: 101}, {Limit: 1, BeforeVersionNumber: -1}, {Limit: 1, BeforeVersionNumber: 1}, {Limit: 1, ExpectedStamp: &valid}, {Limit: 1, BeforeVersionNumber: 11, ExpectedStamp: &valid}}
	for _, o := range cases {
		if validRetentionPlanOptions(o) {
			t.Fatal("malformed options accepted", o)
		}
	}
	if !validRetentionPlanOptions(RetentionPlanOptions{Limit: 100}) || !validRetentionPlanOptions(RetentionPlanOptions{Limit: 1, BeforeVersionNumber: 10, ExpectedStamp: &valid}) {
		t.Fatal("valid bounded options denied")
	}
	valid.EffectivePolicySHA256 = "NOT_A_DIGEST"
	if validRetentionPlanOptions(RetentionPlanOptions{Limit: 1, BeforeVersionNumber: 1, ExpectedStamp: &valid}) {
		t.Fatal("invalid stamp accepted")
	}
}

func TestRetentionPlanNumbersWindowAndUnknownDoNotMutate(t *testing.T) {
	f := newRetentionPlanFixture(t, Retention{7, 2})
	ids := map[int64]uuid.UUID{}
	for _, n := range []int64{1, 3, 5, 8, 10} {
		ids[n] = f.version(t, n, true, true)
	}
	before := f.snapshot(t)
	first, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if first.OperationState != "pending" || first.ReferenceEvaluation != "partial" || first.AgeEvaluation != "not_evaluated" || !first.HasMore || first.NextBeforeVersionNumber == nil || *first.NextBeforeVersionNumber != 8 {
		t.Fatal("page contract", first)
	}
	if !reflect.DeepEqual(first.ProtectedSuccessfulVersionIDs, []uuid.UUID{ids[10], ids[8]}) {
		t.Fatal("success window", first.ProtectedSuccessfulVersionIDs)
	}
	if first.Versions[0].Number != 10 || first.Versions[1].Number != 8 {
		t.Fatal("used creation time order")
	}
	second, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 2, BeforeVersionNumber: *first.NextBeforeVersionNumber, ExpectedStamp: &first.Stamp})
	if err != nil {
		t.Fatal(err)
	}
	if second.Versions[0].Number != 5 || second.Versions[1].Number != 3 || !second.HasMore {
		t.Fatal("keyset page", second)
	}
	for _, row := range second.Versions {
		if row.Protection != RetentionUnknown || len(row.KnownReasons) != 0 || len(row.UnknownChecks) != 3 || row.StoredUnreferencedAt == nil {
			t.Fatal("old unreference timestamp became eligibility", row)
		}
	}
	encoded, err := json.Marshal(second)
	if err != nil || len(encoded) > retentionPlanMaxBytes {
		t.Fatal("unbounded result", err)
	}
	if before != f.snapshot(t) {
		t.Fatal("read-only plan changed business rows")
	}
}

func TestRetentionPlanKnownProtectionReasonsAndUnknownReferences(t *testing.T) {
	f := newRetentionPlanFixture(t, Retention{30, 2})
	ids := map[int64]uuid.UUID{}
	for n := int64(1); n <= 7; n++ {
		ids[n] = f.version(t, n, true, true)
	}
	active := f.deployment(t, ids[1], "active")
	if _, err := f.store.DB.Exec(`UPDATE functions_functions SET active_deployment_id=$2,enabled=false,state='disabled',generation=1 WHERE id=$1`, f.function, active); err != nil {
		t.Fatal(err)
	}
	f.deployment(t, ids[2], "ready")
	f.deployment(t, ids[3], "preparing")
	inflight := f.deployment(t, ids[4], "superseded")
	if _, err := f.store.DB.Exec(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','running',clock_timestamp()+interval '5 minutes')`, f.principal.ProjectID, f.function, inflight); err != nil {
		t.Fatal(err)
	}
	plan, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]RetentionKnownReason{1: RetentionActiveDeployment, 2: RetentionPendingDeployment, 3: RetentionPendingDeployment, 4: RetentionNonterminalExecution, 6: RetentionSuccessfulWindow, 7: RetentionSuccessfulWindow}
	for _, row := range plan.Versions {
		if reason, ok := want[row.Number]; ok {
			if row.Protection != RetentionProtected || !reflect.DeepEqual(row.KnownReasons, []RetentionKnownReason{reason}) {
				t.Fatal("known positive protection", row)
			}
		} else if row.Protection != RetentionUnknown {
			t.Fatal("no negative graph authority", row)
		}
		if !reflect.DeepEqual(row.UnknownChecks, []RetentionUnknownCheck{RetentionReferencePartial, RetentionEpochUnverified, RetentionSettlementUnchecked}) {
			t.Fatal("partial graph hidden", row)
		}
	}
}

func TestRetentionPlanFreshCurrentPolicyAndContinuationFence(t *testing.T) {
	for _, change := range []string{"policy", "generation", "epoch", "version_head", "successful_window", "expected_scope"} {
		t.Run(change, func(t *testing.T) {
			f := newRetentionPlanFixture(t, Retention{30, 2})
			ids := map[int64]uuid.UUID{}
			for n := int64(1); n <= 5; n++ {
				ids[n] = f.version(t, n, true, false)
			}
			first, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1})
			if err != nil {
				t.Fatal(err)
			}
			expected := first.Stamp
			switch change {
			case "policy":
				if _, err = f.store.PutRetention(context.Background(), f.principal, f.function, uuid.New(), Retention{90, 3}); err != nil {
					t.Fatal(err)
				}
			case "generation":
				_, err = f.store.DB.Exec(`UPDATE functions_functions SET generation=generation+1 WHERE id=$1`, f.function)
			case "epoch":
				_, err = f.store.DB.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function)
			case "version_head":
				f.version(t, 6, true, false)
			case "successful_window":
				_, err = f.store.DB.Exec(`UPDATE functions_builds SET state='failed' WHERE id=(SELECT build_id FROM functions_versions WHERE id=$1)`, ids[5])
			case "expected_scope":
				expected.OperationID = uuid.New()
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1, BeforeVersionNumber: *first.NextBeforeVersionNumber, ExpectedStamp: &expected}); !errors.Is(err, ErrConflict) {
				t.Fatal("stale continuation accepted", err)
			}
			fresh, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1})
			if err != nil {
				t.Fatal(err)
			}
			if change == "policy" && fresh.EffectivePolicy != (Retention{90, 3}) {
				t.Fatal("older operation reapplied old policy", fresh.EffectivePolicy)
			}
		})
	}
}

func TestRetentionPlanOwnerOperationAndLifecycleIsolation(t *testing.T) {
	for _, change := range []string{"foreign_owner", "foreign_project", "foreign_operation", "foreign_resource", "wrong_kind", "not_pending", "archived", "relabelled", "deleted_function", "delete_fence"} {
		t.Run(change, func(t *testing.T) {
			f := newRetentionPlanFixture(t, Retention{30, 2})
			f.version(t, 1, true, false)
			p, op := f.principal, f.operation
			var err error
			switch change {
			case "foreign_owner":
				p.DeveloperID = uuid.New()
			case "foreign_project":
				p.ProjectID = uuid.New()
			case "foreign_operation":
				op = uuid.New()
			case "foreign_resource":
				_, err = f.store.DB.Exec(`UPDATE functions_operations SET resource_id=$2 WHERE id=$1`, op, uuid.New())
			case "wrong_kind":
				_, err = f.store.DB.Exec(`UPDATE functions_operations SET kind='function_delete' WHERE id=$1`, op)
			case "not_pending":
				_, err = f.store.DB.Exec(`UPDATE functions_operations SET state='succeeded' WHERE id=$1`, op)
			case "archived":
				_, err = f.store.DB.Exec(`UPDATE projects SET is_archived=true WHERE id=$1`, p.ProjectID)
			case "relabelled":
				_, err = f.store.DB.Exec(`UPDATE projects SET environment='production' WHERE id=$1`, p.ProjectID)
			case "deleted_function":
				_, err = f.store.DB.Exec(`UPDATE functions_functions SET state='deleted' WHERE id=$1`, f.function)
			case "delete_fence":
				_, err = f.store.DB.Exec(`INSERT INTO functions_operations(project_id,environment,kind,resource_id,state) VALUES($1,'development','internal_project_delete',$1,'pending')`, p.ProjectID)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.store.PlanRetentionCleanup(context.Background(), p, op, RetentionPlanOptions{Limit: 1}); err == nil {
				t.Fatal("scope/lifecycle bypass", change)
			}
		})
	}
}

func TestRetentionPlanTimestampAndPolicyCorruptionDeny(t *testing.T) {
	for _, change := range []string{"future_unreference", "infinite_unreference", "unknown_policy", "oversize_policy"} {
		t.Run(change, func(t *testing.T) {
			f := newRetentionPlanFixture(t, Retention{30, 2})
			version := f.version(t, 1, true, false)
			var query string
			var args []any
			switch change {
			case "future_unreference":
				query = `UPDATE functions_objects SET unreferenced_at=clock_timestamp()+interval '1 day' WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`
				args = []any{version}
			case "infinite_unreference":
				query = `UPDATE functions_objects SET unreferenced_at='infinity' WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`
				args = []any{version}
			case "unknown_policy":
				query = `UPDATE functions_functions SET retention_policy='{"unreferenced_days":30,"successful_versions":2,"extra":true}' WHERE id=$1`
				args = []any{f.function}
			case "oversize_policy":
				query = `UPDATE functions_functions SET retention_policy=jsonb_build_object('extra',repeat('x',1024)) WHERE id=$1`
				args = []any{f.function}
			}
			if _, err := f.store.DB.Exec(query, args...); err != nil {
				t.Fatal(err)
			}
			before := f.snapshot(t)
			if _, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1}); !errors.Is(err, ErrUnavailable) {
				t.Fatal("corrupt metadata accepted", change, err)
			}
			if before != f.snapshot(t) {
				t.Fatal("failure changed metadata")
			}
		})
	}
}

func TestRetentionPlanBoundsDefaultAndRevokedRuntimeHistory(t *testing.T) {
	f := newRetentionPlanFixture(t, Retention{90, 20})
	for n := int64(1); n <= 105; n++ {
		f.version(t, n, true, false)
	}
	if _, err := f.store.DB.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); err != nil {
		t.Fatal(err)
	}
	plan, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 100})
	if err != nil || len(plan.Versions) != 100 || len(plan.ProtectedSuccessfulVersionIDs) != 20 || !plan.HasMore || plan.NextBeforeVersionNumber == nil || *plan.NextBeforeVersionNumber != 6 {
		t.Fatal("max window/revoked history", plan, err)
	}
	last, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 100, BeforeVersionNumber: *plan.NextBeforeVersionNumber, ExpectedStamp: &plan.Stamp})
	if err != nil || len(last.Versions) != 5 || last.HasMore || last.NextBeforeVersionNumber != nil || len(last.ProtectedSuccessfulVersionIDs) != 20 {
		t.Fatal("100-row keyset boundary", last, err)
	}
	if _, err = f.store.DB.Exec(`UPDATE functions_functions SET retention_policy='{}' WHERE id=$1`, f.function); err != nil {
		t.Fatal(err)
	}
	before := f.snapshot(t)
	defaults, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1})
	if err != nil || defaults.EffectivePolicy != (Retention{30, 5}) || len(defaults.ProtectedSuccessfulVersionIDs) != 5 || len(defaults.Versions) != 1 {
		t.Fatal("stored default", defaults, err)
	}
	if before != f.snapshot(t) {
		t.Fatal("default inspection wrote policy")
	}
}

func TestRetentionPlanCanceledContextLeavesRowsUnchanged(t *testing.T) {
	f := newRetentionPlanFixture(t, Retention{30, 2})
	f.version(t, 1, true, false)
	before := f.snapshot(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.store.PlanRetentionCleanup(ctx, f.principal, f.operation, RetentionPlanOptions{Limit: 1}); err == nil {
		t.Fatal("canceled planning succeeded")
	}
	if before != f.snapshot(t) {
		t.Fatal("canceled planning wrote metadata")
	}
}

// The malformed newest row is outside the requested keyset. A continuation
// cannot rely on only the returned page's LEFT JOIN ancestry validation.
func TestRetentionPlanLaterPageRejectsHiddenInvalidAncestry(t *testing.T) {
	for _, change := range []string{"build_runtime", "artifact_kind"} {
		t.Run(change, func(t *testing.T) {
			f := newRetentionPlanFixture(t, Retention{30, 2})
			var newest uuid.UUID
			for n := int64(1); n <= 5; n++ {
				newest = f.version(t, n, true, false)
			}
			first, err := f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1})
			if err != nil || first.NextBeforeVersionNumber == nil {
				t.Fatal("initial valid page", first, err)
			}
			switch change {
			case "build_runtime":
				var otherRuntime uuid.UUID
				err = f.store.DB.QueryRow(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('node-other','javascript','synthetic',repeat('c',64),repeat('d',64),'linux','amd64','superso.functions/1','[]','qualified','node') RETURNING id`).Scan(&otherRuntime)
				if err == nil {
					_, err = f.store.DB.Exec(`UPDATE functions_builds SET runtime_id=$2 WHERE id=(SELECT build_id FROM functions_versions WHERE id=$1)`, newest, otherRuntime)
				}
			case "artifact_kind":
				_, err = f.store.DB.Exec(`UPDATE functions_objects SET kind='source' WHERE id=(SELECT object_id FROM functions_versions WHERE id=$1)`, newest)
			}
			if err != nil {
				t.Fatal(err)
			}
			before := f.snapshot(t)
			_, err = f.store.PlanRetentionCleanup(context.Background(), f.principal, f.operation, RetentionPlanOptions{Limit: 1, BeforeVersionNumber: *first.NextBeforeVersionNumber, ExpectedStamp: &first.Stamp})
			if !errors.Is(err, ErrUnavailable) {
				t.Fatal("hidden invalid ancestry accepted or disguised as stale cursor", err)
			}
			if before != f.snapshot(t) {
				t.Fatal("invalid ancestry denial changed business rows")
			}
		})
	}
}
