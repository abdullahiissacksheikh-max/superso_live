package nativeassembly

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"database/sql"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net"
	"net/http/httptest"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/deployments"
	g "superso.io/core/internal/modules/functions/gateway"
	"superso.io/core/internal/modules/functions/gatewayrpc"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/persistence"
	"superso.io/core/internal/modules/functions/supervisorproof"
	"superso.io/core/internal/modules/functions/triggers"
	"superso.io/core/internal/modules/functions/workerapi"
	"superso.io/core/internal/modules/functions/workerengine"
	project "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/modules/realtime/engine"
	"testing"
	"time"
)

type stageDeny struct{}

func (stageDeny) AllowAssignmentArtifact(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, string) error {
	return workerengine.ErrDenied
}
func (stageDeny) Validate(context.Context, *sql.Tx, deployments.Candidate) (deployments.Signed, error) {
	return deployments.Signed{}, workerengine.ErrDenied
}
func TestRuntimeMountAuthenticatedPlanesOnly(t *testing.T) {
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	if n, e := tick(context.Background(), db.DB, &triggers.Store{}, 1); n != 0 || e != nil {
		t.Fatal(n, e)
	}
	cfg := factoryConfig(t, db.DB)
	if BindPlatform(&cfg, &engine.Hub{}, "test-only", 1) != nil {
		t.Fatal("platform")
	}
	_, key, _ := ed25519.GenerateKey(nil)
	cur, e := cursor.New(key.Seed())
	if e != nil {
		t.Fatal(e)
	}
	vault, e := management.NewDedicatedKeys("fixture", key.Seed(), key[32:])
	if e != nil {
		t.Fatal(e)
	}
	c := RuntimeConfig{Services: cfg, AssignmentKey: key, AssignmentKeyID: "assignment", AssignmentPolicy: stageDeny{}, Cursors: cur, Secrets: vault,
		Grants: func(context.Context, *sql.Tx, management.Principal, string, []management.Grant) error {
			return workerengine.ErrDenied
		},
		Activation: func(context.Context, *sql.Tx, persistence.Scope, uuid.UUID, uuid.UUID) (bool, error) {
			return false, workerengine.ErrDenied
		},
		Deployments: &deployments.Store{DB: db.DB, Validator: stageDeny{}, ProfileKeys: cfg.ReadinessKeys, AdmissionPolicySHA256: cfg.ReadinessPolicySHA256}}
	alias := c
	alias.Services.VerifierKeys = map[string]ed25519.PublicKey{"alias": key.Public().(ed25519.PublicKey)}
	if _, e := Assemble(alias); e == nil {
		t.Fatal("assignment key accepted as artifact verifier")
	}
	independent, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	alias.Services.VerifierKeys["alias"] = independent
	if _, e := Assemble(alias); e != nil {
		t.Fatal("independent verifier rejected", e)
	}
	r, e := Assemble(c)
	if e != nil {
		t.Fatal(e)
	}
	if r.graph.Private.Launch.Engine != r.graph.Engine || r.graph.Broker.AI != cfg.AI || r.graph.Owner.Service.InputPublisher != r.graph.Inputs || r.graph.Application.Results != r.graph.Results || r.owner.LogPlane.Reader != r.graph.LogCustody || r.owner.DeploymentPlane != c.Deployments {
		t.Fatal("incomplete graph")
	}
	jobs := Jobs{Runtime: r, Physical: stageDeny{}, Queued: stageDeny{}}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	count := 0
	err = jobs.Run(ctx, time.Second, func(b Batch, e error) {
		count++
		if e != nil || b != (Batch{}) {
			t.Errorf("idle sweep %v %v", b, e)
		}
		if count == 2 {
			cancel()
		}
	})
	if err != context.Canceled || count != 2 {
		t.Fatal("drain", err, count)
	}
	for _, allowed := range []int{0, 2} {
		l, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		auth := &permit{remaining: allowed}
		observed := 0
		timeout, stop := context.WithTimeout(context.Background(), 5*time.Second)
		err := jobs.RunControl(timeout, l, auth, time.Second, func(b Batch, err error) { observed++ })
		stop()
		if !errors.Is(err, workerapi.ErrUnavailable) || auth.remaining != -1 || observed != allowed/2 {
			t.Fatal("authority expiry", err, auth.remaining, observed)
		}
		if e := l.Close(); !errors.Is(e, net.ErrClosed) {
			t.Fatal("listener not closed", e)
		}
	}
	// A temporary shadow queue records whether the held dispatch tried to mutate rows.
	db.SetMaxOpenConns(1)
	if _, e := db.Exec("CREATE TEMP TABLE functions_deliveries(state text, attempts integer); INSERT INTO functions_deliveries VALUES ('pending',2)"); e != nil {
		t.Fatal(e)
	}
	jobs.Schedules = &triggers.Store{}
	if _, e := jobs.Sweep(context.Background(), 1); !errors.Is(e, migrations.ErrTriggerHeld) {
		t.Fatal("stage hold", e)
	}
	var attempts int
	if e := db.QueryRow("SELECT attempts FROM functions_deliveries WHERE state='pending'").Scan(&attempts); e != nil || attempts != 2 {
		t.Fatal("held event changed", attempts, e)
	}
	if _, e := db.Exec("DROP TABLE pg_temp.functions_deliveries"); e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	transport := copyTLS(cfg.TLS)
	transport.RootCAs = transport.ClientCAs.Clone()
	transport.ClientAuth = tls.NoClientCert
	transport.ServerName = ""
	objectClient := gatewayrpc.Client{Address: "127.0.0.1:9443", ServerFingerprint: strings.Repeat("d", 64), TLS: transport, Policy: stageDeny{}, KeyPolicy: stageDeny{}, Quota: stageDeny{}}
	install := func(p *permit) (*Runtime, error) {
		return InstallPlatform(context.Background(), p, c, objectClient, &engine.Hub{}, 1, app.Group("/api/v1"), app.Group("/v1"), "fixture")
	}
	if _, err := install(&permit{remaining: 1}); err == nil {
		t.Fatal("revocation during assembly")
	}
	installed, err := install(&permit{remaining: 2})
	if err != nil {
		t.Fatal(err)
	}
	remote, ok := installed.graph.Buildplane.Gateway.(*gatewayrpc.Client)
	if !ok || remote.TLS == transport || !remote.Configured() || installed.graph.Broker.AI == nil || installed.graph.Broker.Realtime == nil || installed.graph.Broker.Storage == nil {
		t.Fatal("missing private platform service")
	}
	for _, tc := range []struct {
		path, method string
		want         int
	}{
		{"/v1/functions/" + uuid.NewString() + "/invoke", "POST", 401},
		{"/api/v1/projects/" + uuid.NewString() + "/functions", "GET", 401},
		{"/internal/v1/functions/jobs/claim", "POST", 404},
		{"/v1/functions/executions/" + uuid.NewString() + "?extra=true", "GET", 400},
	} {
		resp, e := app.Test(httptest.NewRequest(tc.method, tc.path, nil))
		if e != nil {
			t.Fatal(e)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("%s got %d", tc.path, resp.StatusCode)
		}
	}
	publicKey, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	receipts, err := supervisorproof.Open(t.TempDir(), uuid.New(), publicKey)
	if err != nil {
		t.Fatal(err)
	}
	defer receipts.Close()
	stage := Supervised{Config: c, Gateway: objectClient, Receipts: receipts, Authority: &permit{remaining: 5}, Interval: time.Second, Rate: 1}
	bound := fiber.New()
	supervisor, err := stage.Install(context.Background(), &engine.Hub{}, bound.Group("/api/v1"), bound.Group("/v1"), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	native := supervisor.Runtime.graph.Engine
	if native.Metering != receipts || native.Teardown != receipts || native.Qualifications != receipts || native.LogFinalization == nil || supervisor.Queued != receipts || supervisor.Physical != receipts {
		t.Fatal("independent settlement provider not bound")
	}
	c.Deployments.DB = &sql.DB{}
	if _, err := Assemble(c); err == nil {
		t.Fatal("foreign store")
	}
}

func (stageDeny) AuthorizeRecovery(context.Context, *sql.Tx, uuid.UUID) error {
	return workerengine.ErrDenied
}
func (stageDeny) Observe(context.Context, workerengine.Peer, workerengine.Job, workerengine.Lease) (workerengine.Finish, error) {
	return workerengine.Finish{}, workerengine.ErrDenied
}

type permit struct{ remaining int }

func (p *permit) CheckWorkerControl(context.Context, *sql.DB) error {
	p.remaining--
	if p.remaining < 0 {
		return workerengine.ErrDenied
	}
	return nil
}

func (stageDeny) Attest(context.Context, string, g.ObjectSpec, g.Host) (g.Signed, error) {
	return g.Signed{}, g.ErrDenied
}
func (stageDeny) Allow(context.Context, string, g.ObjectSpec, string) error { return g.ErrDenied }
func (stageDeny) Reserve(context.Context, g.ObjectSpec, int64) (string, error) {
	return "", g.ErrDenied
}
func (stageDeny) Published(context.Context, string, g.ObjectSpec) error { return g.ErrDenied }
func (stageDeny) Aborted(context.Context, string, g.ObjectSpec) error   { return g.ErrDenied }
func (stageDeny) Erased(context.Context, g.ObjectSpec) error            { return g.ErrDenied }
func (stageDeny) Reconcile(context.Context, g.ObjectSpec, bool) error   { return g.ErrDenied }
