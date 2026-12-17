package control

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/nativeauth"
	pkgauth "superso.io/core/pkg/auth"
)

// Explicit simulated input/worker qualification, actual Core owner JWT and SQL
// admission/reservation/cancellation. No cipher or function execution is claimed.
type ownerInputFixture struct{ db *sql.DB }

func (o ownerInputFixture) Database() *sql.DB { return o.db }
func ownerFixtureSHA(b []byte) string         { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func (o ownerInputFixture) Fingerprint(_ context.Context, _ *sql.Tx, _ execution.InputScope, key string, b json.RawMessage) (execution.InputFingerprint, error) {
	if key != "" && key != "fixture-v1" {
		return execution.InputFingerprint{}, execution.ErrUnavailable
	}
	return execution.InputFingerprint{KeyID: "fixture-v1", MAC: ownerFixtureSHA(b), PlaintextBytes: len(b)}, nil
}
func (o ownerInputFixture) Plan(ctx context.Context, tx *sql.Tx, s execution.InputScope, sha string, n int64) (execution.InputPlan, error) {
	var id uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='input' AND sha256=$3`, s.Principal.ProjectID, s.Principal.Environment, sha).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		return execution.InputPlan{ObjectID: uuid.New(), NewBytes: n}, nil
	}
	return execution.InputPlan{ObjectID: id}, e
}
func (o ownerInputFixture) Publish(ctx context.Context, tx *sql.Tx, a execution.AuthorizedInput, b json.RawMessage) (execution.PublishedInput, error) {
	l := accounting.Ledger{}
	sc := accounting.Scope{ProjectID: a.Scope.Principal.ProjectID, Environment: a.Scope.Principal.Environment}
	if a.NewBytes > 0 {
		hold, e := l.ReserveDirect(ctx, tx, sc, a.NewBytes)
		if e != nil {
			return execution.PublishedInput{}, e
		}
		if e = l.InsertUncharged(ctx, tx, sc, accounting.Object{ID: a.ObjectID, Kind: "input", SHA256: ownerFixtureSHA(b), StorageKey: "simulated-input-" + a.ObjectID.String(), SizeBytes: int64(len(b)), State: "verified"}); e != nil {
			return execution.PublishedInput{}, e
		}
		if e = l.ChargeDirect(ctx, tx, hold, a.ObjectID); e != nil {
			return execution.PublishedInput{}, e
		}
	}
	return execution.PublishedInput{ObjectID: a.ObjectID}, nil
}
func (o ownerInputFixture) VerifyInputAtKey(ctx context.Context, tx *sql.Tx, s execution.InputScope, id uuid.UUID, _ string) (execution.VerifiedInput, error) {
	var v execution.VerifiedInput
	e := tx.QueryRowContext(ctx, `SELECT sha256,size_bytes FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 AND kind='input'`, id, s.Principal.ProjectID, s.Principal.Environment).Scan(&v.RequestFingerprint, &v.PlaintextBytes)
	return v, e
}

type ownerQualifierFixture struct{}

func (ownerQualifierFixture) Qualify(context.Context, *sql.Tx, execution.Principal, execution.DeploymentAuthority) error {
	return nil
}

func ownerHTTPFixture(t *testing.T) (*Store, Principal, uuid.UUID, *fiber.App, string) {
	t.Helper()
	s, p, fid, dep, _ := activationFixture(t)
	if _, e := s.DB.Exec(`UPDATE functions_deployments SET state='active',activation_generation=1 WHERE id=$1`, dep); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2,generation=1 WHERE id=$1`, fid, dep); e != nil {
		t.Fatal(e)
	}
	if _, e := s.DB.Exec(`UPDATE functions_configurations SET limits='{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}',invocation_policy='{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}' WHERE id=(SELECT configuration_id FROM functions_deployments WHERE id=$1)`, dep); e != nil {
		t.Fatal(e)
	}
	engine := &execution.Store{DB: s.DB, Authority: nativeauth.Authority{Qualifier: ownerQualifierFixture{}}, InputPublisher: ownerInputFixture{s.DB}}
	s.ExecutionPlane = &OwnerExecutionPlane{DB: s.DB, Service: engine}
	middleware.ConfigureAccountLookup(func(ctx context.Context, id uuid.UUID) (middleware.AccountState, error) {
		var st middleware.AccountState
		e := s.DB.QueryRowContext(ctx, `SELECT email,role::text,status::text FROM admins WHERE id=$1`, id).Scan(&st.Email, &st.Role, &st.Status)
		return st, e
	})
	t.Cleanup(func() { middleware.ConfigureAccountLookup(nil) })
	secret := strings.Repeat("owner-execution-fixture-", 2)
	token, e := pkgauth.GenerateToken(p.DeveloperID, "retention@example.invalid", "admin", secret)
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New(fiber.Config{BodyLimit: 1 << 20})
	RegisterOwner(app.Group("/api/v1"), Handler{s}, ManagementHandler{&management.Store{DB: s.DB}}, secret)
	return s, p, fid, app, token
}
func ownerRequest(t *testing.T, app *fiber.App, token, method, path, body, key, origin string) (int, []byte) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if method == "POST" {
		r.Header.Set("Content-Type", "application/json")
	}
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	resp, e := app.Test(r, 3000)
	if e != nil {
		t.Fatal(e)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("missing no-store")
	}
	return resp.StatusCode, b
}
func TestNativeOwnerInvocationAndCancellationShareDurableEngine(t *testing.T) {
	s, p, fid, app, token := ownerHTTPFixture(t)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String()
	key := uuid.NewString()
	body := `{"input":{"v":9007199254740993},"mode":"async"}`
	var original application.Outcome
	for i := 0; i < 2; i++ {
		status, b := ownerRequest(t, app, token, "POST", base+"/invoke", body, key, "")
		var reply struct {
			Data application.Outcome `json:"data"`
		}
		if status != 202 || json.Unmarshal(b, &reply) != nil || reply.Data.Kind != "accepted" || reply.Data.Result != nil {
			t.Fatalf("%d %s", status, b)
		}
		if i == 0 {
			original = reply.Data
		} else if original.Execution.ID != reply.Data.Execution.ID {
			t.Fatal("replay readmitted")
		}
	}
	var count int
	if e := s.DB.QueryRow(`SELECT count(*) FROM functions_executions WHERE project_id=$1 AND actor_type='owner' AND actor_key_id IS NULL AND subject_id IS NULL`, p.ProjectID).Scan(&count); e != nil || count != 1 {
		t.Fatal("owner actor not native", e, count)
	}
	resultPath := base + "/executions/" + original.Execution.ID.String() + "/result"
	status, b := ownerRequest(t, app, token, "GET", resultPath, "", "", "")
	if status != 409 {
		t.Fatalf("pending result %d %s", status, b)
	}
	cancel := base + "/executions/" + original.Execution.ID.String() + "/cancel"
	cancelKey := uuid.NewString()
	for i := 0; i < 2; i++ {
		status, b = ownerRequest(t, app, token, "POST", cancel, `{"reason":"stop"}`, cancelKey, "")
		var reply struct {
			Data execution.Execution `json:"data"`
		}
		if status != 202 || json.Unmarshal(b, &reply) != nil || reply.Data.State != "canceled" || !reply.Data.CancelRequested {
			t.Fatalf("cancel%d %s", status, b)
		}
	}
	var exact bool
	if e := s.DB.QueryRow(`SELECT queued=0 AND reserved_storage_bytes=0 AND EXISTS(SELECT 1 FROM functions_reservations WHERE execution_id=$2 AND settled_at IS NOT NULL) AND EXISTS(SELECT 1 FROM functions_jobs WHERE execution_id=$2 AND state='terminal') FROM functions_quotas WHERE project_id=$1`, p.ProjectID, original.Execution.ID).Scan(&exact); e != nil || !exact {
		t.Fatal("cancel did not persist settlement", e)
	}
	status, b = ownerRequest(t, app, token, "GET", resultPath, "", "", "")
	if status != 503 {
		t.Fatalf("missing custody fabricated terminal result %d %s", status, b)
	}
	status, b = ownerRequest(t, app, token, "POST", cancel, `{"reason":"different"}`, cancelKey, "")
	if status != 409 {
		t.Fatalf("conflicting cancel replay %d %s", status, b)
	}
}
func TestNativeOwnerExecutionBoundaries(t *testing.T) {
	_, p, fid, app, token := ownerHTTPFixture(t)
	base := "/api/v1/projects/" + p.ProjectID.String() + "/functions/" + fid.String()
	eid := uuid.NewString()
	for _, tt := range []struct {
		name, method, path, body, auth, origin string
		key                                    bool
		want                                   int
	}{
		{"no-owner", "POST", base + "/invoke", `{"input":null,"mode":"async"}`, "", "", true, 401},
		{"sync-no-result-provider", "POST", base + "/invoke", `{"input":null,"mode":"sync"}`, token, "", true, 503},
		{"foreign-origin", "POST", base + "/invoke", `{"input":null,"mode":"async"}`, token, "https://foreign.invalid", true, 403},
		{"foreign-project", "POST", strings.Replace(base, p.ProjectID.String(), uuid.NewString(), 1) + "/invoke", `{"input":null,"mode":"async"}`, token, "", true, 404},
		{"query", "POST", base + "/invoke?force=1", `{"input":null,"mode":"async"}`, token, "", true, 400},
		{"no-key", "POST", base + "/invoke", `{"input":null,"mode":"async"}`, token, "", false, 400},
		{"unknown-field", "POST", base + "/invoke", `{"input":null,"mode":"async","owner":true}`, token, "", true, 400},
		{"duplicate", "POST", base + "/invoke", `{"input":null,"mode":"async","mode":"async"}`, token, "", true, 400},
		{"null-mode", "POST", base + "/invoke", `{"input":null,"mode":null}`, token, "", true, 400},
		{"large-input", "POST", base + "/invoke", `{"input":"` + strings.Repeat("x", 256<<10) + `","mode":"async"}`, token, "", true, 413},
		{"result-query", "GET", base + "/executions/" + eid + "/result?token=x", "", token, "", false, 400},
		{"result-body", "GET", base + "/executions/" + eid + "/result", "{}", token, "", false, 400},
		{"null-cancel", "POST", base + "/executions/" + eid + "/cancel", `{"reason":null}`, token, "", true, 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			key := ""
			if tt.key {
				key = uuid.NewString()
			}
			status, b := ownerRequest(t, app, tt.auth, tt.method, tt.path, tt.body, key, tt.origin)
			if status != tt.want {
				t.Fatalf("%d want%d %s", status, tt.want, b)
			}
		})
	}
}
