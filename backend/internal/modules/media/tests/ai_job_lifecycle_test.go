package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	aidto "superso.io/core/internal/modules/ai/dto"
	aiRepository "superso.io/core/internal/modules/ai/repository"
	aiService "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/media/model"
)

// TestAIJobLifecycleCreateAndCancel: RequestAIJob → pending → CancelAIJob → cancelled → 2nd cancel returns conflict.
func TestAIJobLifecycleCreateAndCancel(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "owner")
	sess := createLiveSession(t, e, a, owner, nil)
	ctx := context.Background()

	job, err := e.svcs.RequestAIJob(ctx, sess.ID, a.ProjectID, model.AIPurposeSummary, "deepseek")
	if err != nil {
		t.Fatalf("RequestAIJob: %v", err)
	}
	if job.State != model.AIJobStatePending {
		t.Fatalf("expected pending, got %s", job.State)
	}

	// GetAIJob returns the same record.
	got, err := e.svcs.GetAIJob(ctx, job.ID, a.ProjectID)
	if err != nil {
		t.Fatalf("GetAIJob: %v", err)
	}
	if got.ID != job.ID {
		t.Fatalf("job ID mismatch")
	}

	// CancelAIJob transitions to cancelled.
	if err := e.svcs.CancelAIJob(ctx, job.ID, sess.ID, a.ProjectID); err != nil {
		t.Fatalf("CancelAIJob: %v", err)
	}
	got2, err := e.svcs.GetAIJob(ctx, job.ID, a.ProjectID)
	if err != nil {
		t.Fatalf("GetAIJob after cancel: %v", err)
	}
	if got2.State != model.AIJobStateCancelled {
		t.Fatalf("expected cancelled, got %s", got2.State)
	}

	// Second cancel must fail (not in pending state).
	if err := e.svcs.CancelAIJob(ctx, job.ID, sess.ID, a.ProjectID); err == nil {
		t.Fatal("second CancelAIJob should return error but returned nil")
	}
}

// TestAIJobLifecycleTenantIsolation: a job created for project A is not visible to project B.
func TestAIJobLifecycleTenantIsolation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)
	ownerA := newUser(t, e, a, "ownerA")
	sess := createLiveSession(t, e, a, ownerA, nil)
	ctx := context.Background()

	job, err := e.svcs.RequestAIJob(ctx, sess.ID, a.ProjectID, model.AIPurposeModeration, "deepseek")
	if err != nil {
		t.Fatalf("RequestAIJob: %v", err)
	}

	// Project B must not see project A's jobs.
	if _, err := e.svcs.GetAIJob(ctx, job.ID, b.ProjectID); err == nil {
		t.Fatal("GetAIJob with wrong projectID should return error but returned nil")
	}
}

// stubProvider stands in for an OpenAI-compatible provider. It records what the
// AI Gateway sent and answers with the content it is told to.
type stubProvider struct {
	mu            sync.Mutex
	answer        string
	auth, request string
	url           string
}

func newStubProvider(t *testing.T) *stubProvider {
	p := &stubProvider{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		defer p.mu.Unlock()
		p.auth, p.request = r.Header.Get("Authorization"), string(body)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   "stub",
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": p.answer}}},
			"usage":   map[string]any{"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2},
		})
	}))
	t.Cleanup(srv.Close)
	p.url = srv.URL
	return p
}

func (p *stubProvider) say(answer string) { p.mu.Lock(); p.answer = answer; p.mu.Unlock() }
func (p *stubProvider) seen() (string, string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.auth, p.request
}

// TestAIJobProcessThroughGateway runs jobs over HTTP through the real AI
// Gateway, using only the provider configured on the project.
func TestAIJobProcessThroughGateway(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "owner")
	ctx := context.Background()
	sess := createLiveSession(t, e, a, owner, nil)
	other := createLiveSession(t, e, a, owner, nil)
	token := mustJoin(t, e, a, sess.ID, owner, map[string]any{"role": "host"}).Token

	stub := newStubProvider(t)
	gateway := aiService.New(aiRepository.New(e.db), testJWTSecret)
	if _, err := gateway.SaveProvider(ctx, a.ProjectID, aidto.SaveProviderRequest{
		ProviderName: "deepseek", APIKey: "project-scoped-key", Enabled: true, BaseURL: stub.url,
	}); err != nil {
		t.Fatalf("SaveProvider: %v", err)
	}
	e.svcs.SetAIService(gateway)

	request := func(purpose model.AIPurpose, session uuid.UUID) uuid.UUID {
		job, err := e.svcs.RequestAIJob(ctx, session, a.ProjectID, purpose, "")
		if err != nil {
			t.Fatalf("RequestAIJob: %v", err)
		}
		return job.ID
	}
	process := func(jobID uuid.UUID, transcript string) *resp {
		return do(t, e, req{
			Method: "POST", Path: sdk("/sessions/%s/ai-jobs/%s/process", sess.ID, jobID),
			APIKey: a.WriteKey, Bearer: owner.Token, PToken: token,
			Body: map[string]any{"transcript": transcript},
		})
	}
	state := func(jobID uuid.UUID) model.AIJobState {
		job, err := e.svcs.GetAIJob(ctx, jobID, a.ProjectID)
		if err != nil {
			t.Fatalf("GetAIJob: %v", err)
		}
		return job.State
	}

	// The private address is refused until the operator allows it.
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "")
	stub.say(`{"summary":"s","action_items":[],"topics":[]}`)
	blocked := request(model.AIPurposeSummary, sess.ID)
	if r := process(blocked, "hello"); r.Status == 200 {
		t.Fatalf("private provider address was reached: %s", r.Raw)
	}
	if auth, _ := stub.seen(); auth != "" || state(blocked) != model.AIJobStateFailed {
		t.Fatalf("blocked call: auth=%q state=%s", auth, state(blocked))
	}
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")

	for purpose, c := range map[model.AIPurpose]struct{ answer, field string }{
		model.AIPurposeSummary:    {`{"summary":"Release agreed","action_items":["smoke test"],"topics":["release"]}`, "summary"},
		model.AIPurposeSentiment:  {`{"sentiment":"positive","confidence":0.9,"reason":"agreement"}`, "sentiment"},
		model.AIPurposeModeration: {"```json\n" + `{"appropriate":true,"confidence":0.9,"reason":"work"}` + "\n```", "appropriate"},
	} {
		stub.say(c.answer)
		id := request(purpose, sess.ID)
		r := process(id, "Bob reported all tasks complete.")
		if r.Status != 200 || state(id) != model.AIJobStateCompleted {
			t.Fatalf("%s: %d %s", purpose, r.Status, r.Raw)
		}
		job, _ := e.svcs.GetAIJob(ctx, id, a.ProjectID)
		var result map[string]any
		if err := json.Unmarshal(job.ResultRef, &result); err != nil || result[c.field] == nil {
			t.Fatalf("%s: result %s", purpose, job.ResultRef)
		}
		auth, sent := stub.seen()
		if auth != "Bearer project-scoped-key" || !strings.Contains(sent, "Bob reported") {
			t.Fatalf("%s: auth=%q request=%s", purpose, auth, sent)
		}
		if again := process(id, "again"); again.Status != 409 {
			t.Fatalf("%s reprocessed: %d", purpose, again.Status)
		}
	}

	// An unusable answer fails the job instead of becoming a result.
	stub.say("I cannot help with that")
	id := request(model.AIPurposeModeration, sess.ID)
	if r := process(id, "text"); r.Status == 200 || state(id) != model.AIJobStateFailed {
		t.Fatalf("unparsed verdict accepted: %d %s", r.Status, state(id))
	}

	// Transcription has no provider, and jobs stay inside their session.
	// A historical pending row must remain unreadable by the processor.
	legacy, err := e.svcs.ActiveRepository().CreateAIJob(ctx, &model.LiveAIJob{SessionID: sess.ID, ProjectID: a.ProjectID, Purpose: model.AIPurposeTranscription})
	if err != nil {
		t.Fatal(err)
	}
	id = legacy.ID
	if r := process(id, "text"); r.Status != 400 || state(id) != model.AIJobStatePending {
		t.Fatalf("transcription: %d %s", r.Status, state(id))
	}
	foreign := request(model.AIPurposeSummary, other.ID)
	if r := process(foreign, "text"); r.Status != 404 || state(foreign) != model.AIJobStatePending {
		t.Fatalf("job of another session processed: %d %s", r.Status, state(foreign))
	}
	if err := e.svcs.CancelAIJob(ctx, foreign, sess.ID, a.ProjectID); err == nil {
		t.Fatal("job of another session cancelled")
	}
}

func TestNoSpeechJobWithoutGatewaySupport(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "host")
	s := createLiveSession(t, e, a, host, nil)
	j := mustJoin(t, e, a, s.ID, host, nil)
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/ai-jobs", s.ID), APIKey: a.WriteKey, Bearer: host.Token, PToken: j.Token, Body: map[string]any{"purpose": "transcription"}})
	expect(t, r, 400, "MEDIA_INVALID_REQUEST")
	jobs, err := e.svcs.ListAIJobs(context.Background(), s.ID, nil)
	if err != nil || len(jobs) != 0 {
		t.Fatal("unsupported job reached queue", err)
	}
}

// TestAIJobHTTPInvalidPurpose: HTTP route rejects an unknown purpose.
func TestAIJobHTTPInvalidPurpose(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "owner")
	sess := createLiveSession(t, e, a, owner, nil)

	// Join as host to get participant token.
	js := mustJoin(t, e, a, sess.ID, owner, map[string]any{"role": "host"})

	r := do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/ai-jobs", sess.ID),
		APIKey: a.WriteKey,
		Bearer: owner.Token,
		PToken: js.Token,
		Body:   map[string]any{"purpose": "invalid_purpose_xyz"},
	})
	if r.Status == 201 {
		t.Fatalf("invalid purpose should not create job, got 201")
	}
	t.Logf("invalid purpose → HTTP %d (expected 4xx)", r.Status)
}

// TestAIJobHTTPTenantIsolation: a foreign API key cannot list another project's jobs.
func TestAIJobHTTPTenantIsolation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)
	ownerA := newUser(t, e, a, "ownerA")
	sess := createLiveSession(t, e, a, ownerA, nil)
	ctx := context.Background()

	// Create a job via service (avoids participant token requirement).
	job, err := e.svcs.RequestAIJob(ctx, sess.ID, a.ProjectID, model.AIPurposeSummary, "deepseek")
	if err != nil {
		t.Fatalf("RequestAIJob: %v", err)
	}
	_ = uuid.UUID(job.ID) // ensure it's real

	// Project B's API key cannot access project A's session.
	r := do(t, e, req{
		Method: "GET",
		Path:   sdk("/sessions/%s/ai-jobs", sess.ID),
		APIKey: b.ReadKey,
	})
	if r.Status == 200 {
		t.Fatalf("cross-tenant access should not return 200, got %d", r.Status)
	}
	t.Logf("cross-tenant list → HTTP %d (expected 403/404)", r.Status)
}
