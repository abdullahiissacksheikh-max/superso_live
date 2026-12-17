package custody

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	aierrors "superso.io/core/internal/modules/ai/errors"
	aimodel "superso.io/core/internal/modules/ai/model"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	aidto "superso.io/core/internal/modules/ai/dto"
	ai "superso.io/core/internal/modules/ai/migrations"
	airepository "superso.io/core/internal/modules/ai/repository"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/workerengine"
)

// The function's ai.chat call goes through the project's AI Gateway: native
// grant, capability, operation ledger and response custody, with a local stub
// standing in for the provider.
func CheckProjectGateway(t *testing.T, fingerprint string, connect func(*workerengine.Store, *broker.Runtime, workerengine.Lease, int64) func(broker.Call) (broker.Result, error)) {
	f := setupBrokerWorker(t, "service", 4096, "owner", fingerprint)
	db := f.base.s.DB
	wrapped := &database.DB{DB: db}
	if err := core.NewRunner(wrapped).Run(context.Background(), ai.All); err != nil {
		t.Fatal(err)
	}
	project := f.base.scope.Principal.ProjectID

	challenge := "fixture-" + f.base.execution.ID.String()
	calls, auth, answer := 0, "", "bounded answer "+challenge
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, e := io.ReadAll(r.Body)
		if e != nil || !strings.Contains(string(payload), challenge) {
			t.Error("unrelated invocation")
		}
		calls++
		auth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]any{"model": "stub", "usage": map[string]int{"prompt_tokens": 3, "completion_tokens": 4, "total_tokens": 7},
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": answer}}}})
	}))
	t.Cleanup(stub.Close)
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")
	gateway := aiservice.New(airepository.New(wrapped), "fixture-secret")
	if _, err := gateway.SaveProvider(context.Background(), project, aidto.SaveProviderRequest{
		ProviderName: "deepseek", APIKey: "project-key", Enabled: true, BaseURL: stub.URL}); err != nil {
		t.Fatal(err)
	}

	cfg := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{
		// Grants are hashed in canonical (service) order.
		{Service: "ai", Actions: []string{"ai.chat"}, Resources: []string{"ai/chat"}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
		{Service: "database", Actions: []string{"database.document.create", "database.document.delete", "database.document.get", "database.document.update"}, Resources: []string{"database/collections/items"}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
	}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "broker_idempotent"}}
	raw, _ := json.Marshal(cfg)
	actions, _ := json.Marshal(cfg.Grants[0].Actions)
	resources, _ := json.Marshal(cfg.Grants[0].Resources)
	if _, err := db.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'ai',$3,$4,'service','{"max_calls":100,"max_bytes":4096}')`, project, f.base.configuration, actions, resources); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE functions_configurations SET content_hash=$2 WHERE id=$1`, f.base.configuration, digest(raw)); err != nil {
		t.Fatal(err)
	}
	f.runtime.AI = gateway
	capability, err := f.runtime.Issue(context.Background(), f.base.peer, f.base.lease.JobID, workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken})
	if err != nil {
		t.Fatal(err)
	}
	f.token = capability.Token
	request := func() broker.Call {
		return broker.Call{ExecutionID: f.base.execution.ID, AttemptID: *f.base.lease.ExecutionAttemptID, Generation: f.base.lease.Generation,
			OperationID: uuid.New(), Service: "ai", Action: "ai.chat", Resource: "ai/chat", Input: json.RawMessage(`{"messages":[{"role":"user","content":"` + challenge + `"}]}`)}
	}

	call := f.call
	if connect != nil {
		call = connect(f.base.engine, f.runtime, *f.base.lease, capability.PolicyEpoch)
	}
	first := request()
	out, err := call(first)
	if err != nil || !strings.Contains(string(out.Output), answer) {
		t.Fatalf("ai.chat: %v %s", err, out.Output)
	}
	if auth != "Bearer project-key" || strings.Contains(string(out.Output), "project-key") {
		t.Fatal("provider key not taken from the project, or returned to the guest")
	}
	// A replay returns the recorded answer without spending again.
	if _, err := call(first); err != nil || calls != 1 {
		t.Fatalf("replay: %v, %d provider calls", err, calls)
	}
	var count, tokens int
	if err := db.QueryRow("SELECT count(*),sum(total_tokens) FROM ai_usage_logs WHERE project_id=$1 AND success", project).Scan(&count, &tokens); err != nil || count != 1 || tokens != 7 {
		t.Fatal("gateway accounting mismatch")
	}
	for _, limit := range []aidto.SaveLimitsRequest{{DailyTokenLimit: 7}, {WeeklyTokenLimit: 7}, {MonthlyTokenLimit: 7}, {RequestLimit: 1}} {
		if _, err := gateway.SaveLimits(context.Background(), project, limit); err != nil {
			t.Fatal(err)
		}
		if _, err := call(request()); err == nil || calls != 1 {
			t.Fatal("quota must refuse before provider dispatch")
		}
	}
	if _, err := gateway.SaveLimits(context.Background(), project, aidto.SaveLimitsRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := gateway.UpdateProviderStatus(context.Background(), project, "deepseek", false); err != nil {
		t.Fatal(err)
	}
	if _, err := call(request()); err == nil || calls != 1 {
		t.Fatal("disabled provider was used")
	}
	if err := gateway.UpdateProviderStatus(context.Background(), project, "deepseek", true); err != nil {
		t.Fatal(err)
	}
	answer = strings.Repeat("x", 8192)
	if out, err := call(request()); err == nil || len(out.Output) != 0 {
		t.Fatal("answer above the grant limit was released")
	}
	// Without a gateway the action is unavailable.
	f.runtime.AI = nil
	if _, err := call(request()); err == nil || calls != 2 {
		t.Fatalf("ai.chat without a gateway: %v, %d calls", err, calls)
	}
}

func TestAIPipelineUsesProjectGateway(t *testing.T) { CheckProjectGateway(t, "", nil) }

func TestConcurrentGatewayAdmission(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	db := &database.DB{DB: f.s.DB}
	if err := core.NewRunner(db).Run(ctx, ai.All); err != nil {
		t.Fatal(err)
	}
	project := f.scope.Principal.ProjectID
	repo := airepository.New(db)
	set := func(requests, day int64) {
		t.Helper()
		if err := repo.UpsertLimits(ctx, project, &aimodel.AIUsageLimits{ID: uuid.New(), RequestLimit: requests, DailyTokenLimit: day}); err != nil {
			t.Fatal(err)
		}
	}
	set(1, 0)
	var wg sync.WaitGroup
	accepted := make(chan *aimodel.AIUsageLog, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			entry := &aimodel.AIUsageLog{ID: uuid.New(), ProjectID: project, Provider: "deepseek", Model: "fixture"}
			if err := repo.ReserveUsage(ctx, entry); err == nil {
				accepted <- entry
			} else if !errors.Is(err, aierrors.ErrDailyRequestLimitExceeded) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	close(accepted)
	if len(accepted) != 1 {
		t.Fatalf("want one admitted, got %d", len(accepted))
	}
	l := <-accepted
	set(0, 7)
	next := *l
	next.ID = uuid.New()
	if !errors.Is(repo.ReserveUsage(ctx, &next), aierrors.ErrDailyTokenLimitExceeded) {
		t.Fatal("unsettled spend ignored")
	}
	other := *l
	other.ProjectID = uuid.New()
	if repo.FinishUsage(ctx, &other) == nil {
		t.Fatal("cross-project finish")
	}
	l.TotalTokens = -1
	if repo.FinishUsage(ctx, l) == nil {
		t.Fatal("negative token refund")
	}
	l.Success = true
	l.TotalTokens = 6
	if err := repo.FinishUsage(ctx, l); err != nil {
		t.Fatal(err)
	}
	if repo.FinishUsage(ctx, l) == nil {
		t.Fatal("double settlement")
	}
	if err := repo.ReserveUsage(ctx, &next); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("ALTER TABLE ai_usage_limits RENAME TO unavailable_limits"); err != nil {
		t.Fatal(err)
	}
	next.ID = uuid.New()
	if repo.ReserveUsage(ctx, &next) == nil {
		t.Fatal("failed lookup must stop admission")
	}
}

func TestConcurrentGatewayAdmissionCancellation(t *testing.T) {
	f := setup(t)
	db := &database.DB{DB: f.s.DB}
	ctx := context.Background()
	if err := core.NewRunner(db).Run(ctx, ai.All); err != nil {
		t.Fatal(err)
	}
	project := f.scope.Principal.ProjectID
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		cancel()
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("cancellation timeout")
		}
	}))
	defer stub.Close()
	gateway := aiservice.New(airepository.New(db), "fixture-secret")
	if _, err := gateway.SaveProvider(ctx, project, aidto.SaveProviderRequest{ProviderName: "deepseek", APIKey: "project-key", Enabled: true, BaseURL: stub.URL}); err != nil {
		t.Fatal(err)
	}
	if _, err := gateway.SaveLimits(ctx, project, aidto.SaveLimitsRequest{RequestLimit: 1}); err != nil {
		t.Fatal(err)
	}
	req := aidto.ChatRequest{Messages: []aidto.ChatMessage{{Role: "user", Content: "hello"}}}
	if _, err := gateway.Chat(reqCtx, project, req, "", ""); err == nil || !errors.Is(reqCtx.Err(), context.Canceled) {
		t.Fatal("provider cancellation lost")
	}
	var failed int
	if err := db.QueryRow("SELECT count(*) FROM ai_usage_logs WHERE project_id=$1 AND NOT success AND error_message='gateway token usage unconfirmed'", project).Scan(&failed); err != nil || failed != 1 {
		t.Fatal("canceled request was not accounted for")
	}
	if _, err := gateway.Chat(ctx, project, req, "", ""); !errors.Is(err, aierrors.ErrDailyRequestLimitExceeded) {
		t.Fatal("canceled request spent twice")
	}
	if _, err := gateway.SaveLimits(ctx, project, aidto.SaveLimitsRequest{DailyTokenLimit: 100}); err != nil {
		t.Fatal(err)
	}
	if _, err := gateway.Chat(ctx, project, req, "", ""); !errors.Is(err, aierrors.ErrDailyTokenLimitExceeded) {
		t.Fatal("unconfirmed usage must retain token hold")
	}
}
