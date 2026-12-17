package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/realtime/engine"
	rtm "superso.io/core/internal/modules/realtime/migrations"
	rts "superso.io/core/internal/modules/realtime/service"
)

type pipelineRealtimePublisher struct {
	*rts.FunctionsPublisher
	publications int
}

func (s *pipelineRealtimePublisher) PublishFunctions(ctx context.Context, policy rts.FunctionsPolicy, channel, event string, input json.RawMessage, max int) (engine.BroadcastAcceptance, error) {
	s.publications++
	return s.FunctionsPublisher.PublishFunctions(ctx, policy, channel, event, input, max)
}

// Actual native Hub, policy/usage/rate SQL, original Core lease/capability and AES
// custody. Host/physical/key qualification is explicitly simulated; no handler,
// compiler, guest, subscriber delivery or durable event is claimed.
func realtimePipelineFixture(t *testing.T) (brokerPipelineFixture, *pipelineRealtimePublisher, broker.Call) {
	t.Helper()
	f := setupBrokerPipeline(t, "service", 4096)
	db := f.base.s.DB
	if err := core.NewRunner(&database.DB{DB: db}).Run(context.Background(), rtm.All); err != nil {
		t.Fatal(err)
	}
	project := f.base.scope.Principal.ProjectID
	if _, err := db.Exec(`INSERT INTO rt_settings(project_id,enabled,broadcast_enabled,max_message_size_kb,rate_limit_per_sec) VALUES($1,true,true,64,10)`, project); err != nil {
		t.Fatal(err)
	}
	resource := "realtime/channels/function-events"
	cfg := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{
		{Service: "database", Actions: []string{"database.document.create", "database.document.delete", "database.document.get", "database.document.update"}, Resources: []string{"database/collections/items"}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
		{Service: "realtime", Actions: []string{"realtime.channel.publish"}, Resources: []string{resource}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
	}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "broker_idempotent"}}
	raw, _ := json.Marshal(cfg)
	actions, _ := json.Marshal(cfg.Grants[1].Actions)
	resources, _ := json.Marshal(cfg.Grants[1].Resources)
	if _, err := db.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'realtime',$3,$4,'service','{"max_calls":100,"max_bytes":4096}')`, project, f.base.configuration, actions, resources); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE functions_configurations SET content_hash=$2 WHERE id=$1`, f.base.configuration, digest(raw)); err != nil {
		t.Fatal(err)
	}
	publisher := &pipelineRealtimePublisher{FunctionsPublisher: &rts.FunctionsPublisher{DB: db, Hub: engine.NewHub(nil)}}
	f.runtime.Realtime, f.runtime.RealtimeMaxPerSecond = publisher, 10
	capability, err := f.runtime.Issue(context.Background(), f.base.peer, f.base.lease.JobID, workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken})
	if err != nil {
		t.Fatal("current Realtime capability", err)
	}
	f.token = capability.Token
	request := broker.Call{ExecutionID: f.base.execution.ID, AttemptID: *f.base.lease.ExecutionAttemptID, Generation: f.base.lease.Generation, OperationID: uuid.New(), Service: "realtime", Action: "realtime.channel.publish", Resource: resource, Input: json.RawMessage(`{"event":"ready","data":null}`)}
	return f, publisher, request
}

func TestRealtimePipelineActualNativeQueueEncryptedReplayNoRepublish(t *testing.T) {
	f, publisher, request := realtimePipelineFixture(t)
	for i := 0; i < 3; i++ {
		out, err := f.call(request)
		if err != nil || string(out.Output) != `{"accepted":true}` {
			t.Fatal("known native queue acceptance", err)
		}
		clear(out.Output)
	}
	if publisher.publications != 1 {
		t.Fatal("known replay republished")
	}
	var exact bool
	err := f.base.s.DB.QueryRow(`SELECT
	 (SELECT coalesce(sum(total_broadcasts),0)=1 FROM rt_usage_daily WHERE project_id=$1)
	 AND (SELECT count(*)=1 FROM functions_service_operations WHERE execution_id=$2 AND state='succeeded' AND response_settled_at IS NOT NULL)
	 AND (SELECT jsonb_array_length(response_metadata->'admissions')=1 FROM functions_idempotency WHERE project_id=$1 AND operation='internal_realtime_publish_rate')`, f.base.scope.Principal.ProjectID, f.base.execution.ID).Scan(&exact)
	if err != nil || !exact {
		t.Fatal("native usage/rate/settled operation mismatch", exact, err)
	}
	// A legitimate policy change between requests remains a fresh authorization
	// check, not a change to the original semantic operation fingerprint.
	if _, err = f.base.s.DB.Exec(`UPDATE rt_settings SET rate_limit_per_sec=20,updated_at=clock_timestamp() WHERE project_id=$1`, f.base.scope.Principal.ProjectID); err != nil {
		t.Fatal(err)
	}
	replayed, err := f.call(request)
	if err != nil || string(replayed.Output) != `{"accepted":true}` || publisher.publications != 1 {
		t.Fatal("allowed current policy change broke known replay", err)
	}
	clear(replayed.Output)
	if _, err = f.base.s.DB.Exec(`UPDATE rt_settings SET broadcast_enabled=false WHERE project_id=$1`, f.base.scope.Principal.ProjectID); err != nil {
		t.Fatal(err)
	}
	out, err := f.call(request)
	if err == nil || len(out.Output) != 0 || publisher.publications != 1 {
		t.Fatal("disabled native policy exposed or repeated accepted event", err)
	}
}

func TestRealtimePipelineUsageFailureAfterQueueRemainsUncertain(t *testing.T) {
	f, publisher, request := realtimePipelineFixture(t)
	// This table belongs only to this owned disposable fixture database. The
	// native enqueue succeeds, then synchronous accounting cannot complete.
	if _, err := f.base.s.DB.Exec(`DROP TABLE rt_usage_daily`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		out, err := f.call(request)
		if !errors.Is(err, broker.ErrUncertain) || len(out.Output) != 0 || publisher.publications != 1 {
			t.Fatal("unknown native acceptance was exposed or repeated", err)
		}
	}
	var honest bool
	err := f.base.s.DB.QueryRow(`SELECT
	 (SELECT count(*)=1 AND bool_and(state='uncertain' AND response_settled_at IS NULL AND result_object_id IS NULL AND response_reserved_bytes>0) FROM functions_service_operations WHERE execution_id=$1)
	 AND (SELECT jsonb_array_length(response_metadata->'admissions')=1 FROM functions_idempotency WHERE project_id=$2 AND operation='internal_realtime_publish_rate')`, f.base.execution.ID, f.base.scope.Principal.ProjectID).Scan(&honest)
	if err != nil || !honest {
		t.Fatal("unknown response hold or attempted-publish rate was fabricated/refunded", honest, err)
	}
}

func TestRealtimePipelineMissingForeignOrUnboundedProviderNeverInitiates(t *testing.T) {
	for _, mode := range []string{"nil", "typed-nil", "foreign-db", "zero-rate", "large-rate"} {
		t.Run(mode, func(t *testing.T) {
			f, publisher, request := realtimePipelineFixture(t)
			switch mode {
			case "nil":
				f.runtime.Realtime = nil
			case "typed-nil":
				var absent *rts.FunctionsPublisher
				f.runtime.Realtime = absent
			case "foreign-db":
				f.runtime.Realtime = &rts.FunctionsPublisher{DB: &sql.DB{}, Hub: publisher.Hub}
			case "zero-rate":
				f.runtime.RealtimeMaxPerSecond = 0
			case "large-rate":
				f.runtime.RealtimeMaxPerSecond = 1001
			}
			out, err := f.call(request)
			if !errors.Is(err, security.ErrUnavailable) || len(out.Output) != 0 || publisher.publications != 0 {
				t.Fatal("unqualified Realtime provider dispatched", err)
			}
			var count int
			if err = f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&count); err != nil || count != 0 {
				t.Fatal("unavailable provider initiated operation", count, err)
			}
		})
	}
}

type realtimePolicyGateway struct {
	buildplane.Gateway
	project uuid.UUID
	field   string
}

func (g realtimePolicyGateway) Open(ctx context.Context, spec buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	body, receipt, err := g.Gateway.Open(ctx, spec)
	if err != nil {
		return body, receipt, err
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		body.Close()
		return nil, receipt, ErrUnavailable
	}
	query := `UPDATE rt_settings SET broadcast_enabled=false WHERE project_id=$1`
	if g.field == "rate" {
		query = `UPDATE rt_settings SET rate_limit_per_sec=rate_limit_per_sec+1 WHERE project_id=$1`
	}
	if _, err = access.Transaction.ExecContext(ctx, query, g.project); err != nil {
		body.Close()
		return nil, receipt, err
	}
	return body, receipt, nil
}

func TestRealtimePipelineNativePolicyFencedAcrossFreshAndReplayCipherIO(t *testing.T) {
	for _, mode := range []string{"fresh-disabled", "replay-disabled", "fresh-rate", "replay-rate"} {
		t.Run(mode, func(t *testing.T) {
			f, publisher, request := realtimePipelineFixture(t)
			if mode == "replay-disabled" || mode == "replay-rate" {
				out, err := f.call(request)
				clear(out.Output)
				if err != nil {
					t.Fatal(err)
				}
			}
			field := "disabled"
			if mode == "fresh-rate" || mode == "replay-rate" {
				field = "rate"
			}
			objects := *f.base.s.Objects
			objects.Gateway = realtimePolicyGateway{objects.Gateway, f.base.scope.Principal.ProjectID, field}
			f.runtime.Results = &BrokerResults{DB: f.base.s.DB, Objects: &objects}
			out, err := f.call(request)
			if err == nil || len(out.Output) != 0 || publisher.publications != 1 {
				t.Fatal("cipher callback changed native policy or republished", err)
			}
			var original bool
			if err = f.base.s.DB.QueryRow(`SELECT broadcast_enabled AND rate_limit_per_sec=10 FROM rt_settings WHERE project_id=$1`, f.base.scope.Principal.ProjectID).Scan(&original); err != nil || !original {
				t.Fatal("native callback mutation committed", original, err)
			}
			if mode == "fresh-disabled" || mode == "fresh-rate" {
				out, err = f.call(request)
				clear(out.Output)
				if !errors.Is(err, broker.ErrUncertain) || publisher.publications != 1 {
					t.Fatal("uncertain acceptance repeated", err)
				}
			}
		})
	}
}
