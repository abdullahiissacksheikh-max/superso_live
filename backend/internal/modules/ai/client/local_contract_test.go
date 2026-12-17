package aiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	aierrors "superso.io/core/internal/modules/ai/errors"
	"testing"
)

func TestLoopbackGatewayChatContracts(t *testing.T) {
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")
	for _, provider := range []string{"openai", "deepseek"} {
		t.Run(provider, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req ChatRequest
				if r.URL.Path != "/v1/chat/completions" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer fixture" || json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 1 {
					t.Error("invalid chat transport")
					w.WriteHeader(400)
					return
				}
				switch req.Model {
				case "rate":
					w.WriteHeader(429)
					_, _ = w.Write([]byte(`{"error":{"code":"rate_limit_exceeded"}}`))
				case "empty":
					_, _ = w.Write([]byte(`{"choices":[]}`))
				default:
					_, _ = w.Write([]byte(`{"model":"fixture","choices":[{"message":{"role":"assistant","content":"accepted"}}],"usage":{"prompt_tokens":2,"completion_tokens":3,"total_tokens":5}}`))
				}
			}))
			defer server.Close()
			api, err := NewProvider(Config{ProviderName: provider, BaseURL: server.URL, APIKey: "fixture", TimeoutSeconds: 3})
			if err != nil {
				t.Fatal(err)
			}
			call := func(model string) (*ChatResponse, error) {
				return api.Chat(context.Background(), ChatRequest{Model: model, Messages: []Message{{Role: "user", Content: "status"}}})
			}
			out, err := call("fixture")
			if err != nil || out.Content != "accepted" || out.Role != "assistant" || out.TokensIn != 2 || out.TokensOut != 3 || out.TotalTokens != 5 {
				t.Fatal("normalized response", err)
			}
			if _, err = call("empty"); !errors.Is(err, aierrors.ErrProviderAPIError) {
				t.Fatal("empty completion accepted")
			}
			if _, err = call("rate"); !errors.Is(err, aierrors.ErrProviderRateLimited) {
				t.Fatal("rate limit", err)
			}
			health, err := api.TestConnection(context.Background())
			if err != nil || !health.Healthy {
				t.Fatal("local health", err)
			}
		})
	}
}

func TestProviderDiagnosticBoundary(t *testing.T) {
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			t.Error("unexpected redirect")
		}
		var in ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		if in.Model == "redirect" {
			http.Redirect(w, r, "/next", 307)
			return
		}
		w.WriteHeader(403)
		_, _ = w.Write([]byte(`{"error":{"code":"private","message":"private"}}`))
	}))
	defer srv.Close()
	api, err := NewProvider(Config{ProviderName: "deepseek", BaseURL: srv.URL, APIKey: "fixture", TimeoutSeconds: 3})
	if err != nil {
		t.Fatal(err)
	}
	for model, want := range map[string]error{"redirect": aierrors.ErrProviderAPIError, "reject": aierrors.ErrProviderAuthFailed} {
		_, err = api.Chat(context.Background(), ChatRequest{Model: model, Messages: []Message{{Role: "user", Content: "hello"}}})
		if !errors.Is(err, want) || strings.Contains(err.Error(), "private") {
			t.Error("unsafe provider error")
		}
	}
}
