package aiclient_test

// DeepSeek integration requires a separately authorized, isolated account.
// From backend with scoped child-only configuration and explicit approval:
// ../local/go.sh test -count=1 -timeout 60s -v ./internal/modules/ai/client -run '^TestDeepSeek(HealthCheck|MeetingSummary)$' -args -approved-deepseek-test
// Never inject provider credentials into an ordinary regression run.

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"strings"
	"superso.io/core/internal/testsupport/providercheck"
	"testing"

	aiclient "superso.io/core/internal/modules/ai/client"
)

var deepseekApproval = flag.Bool("approved-deepseek-test", false, "separately authorized DeepSeek synthetic requests")

func deepSeekProvider(t *testing.T) aiclient.Provider {
	t.Helper()
	if !*deepseekApproval {
		t.Skip("requires separate DeepSeek synthetic requests authorization and -approved-deepseek-test")
	}
	if !providercheck.ExactRun(*deepseekApproval, "^TestDeepSeek(HealthCheck|MeetingSummary)$") {
		t.Fatal("provider test requires the exact approved selector and -count=1")
	}
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		t.Fatal("authorized provider configuration missing")
	}
	model := os.Getenv("GPT_MODEL")
	if model == "" {
		t.Fatal("authorized model configuration missing")
	}
	p, err := aiclient.NewProvider(aiclient.Config{
		ProviderName: "deepseek",
		APIKey:       apiKey,
	})
	if err != nil {
		t.Fatal("NewProvider failed")
	}
	return p
}

// TestDeepSeekHealthCheck verifies the DeepSeek provider responds to a minimal ping.
func TestDeepSeekHealthCheck(t *testing.T) {
	p := deepSeekProvider(t)
	ctx := context.Background()
	result, err := p.TestConnection(ctx)
	if err != nil {
		t.Fatal("TestConnection error failed")
	}
	if !result.Healthy {
		t.Fatal("provider returned unhealthy")
	}
	t.Logf("health latency %dms", result.LatencyMs)
}

// TestDeepSeekMeetingSummary sends a synthetic transcript and verifies a structured summary.
func TestDeepSeekMeetingSummary(t *testing.T) {
	p := deepSeekProvider(t)
	model := os.Getenv("GPT_MODEL")
	ctx := context.Background()

	transcript := "Alice discussed the project roadmap. Bob agreed to deliver feature X by Friday. The team will meet again next Monday to review progress."
	prompt := `Summarise this meeting transcript and extract action items. Reply with ONLY valid JSON in this exact format: {"summary":"...","action_items":["..."],"topics":["..."]}. Transcript: ` + transcript

	resp, err := p.Chat(ctx, aiclient.ChatRequest{
		Model:       model,
		Messages:    []aiclient.Message{{Role: "user", Content: prompt}},
		Temperature: 0.2,
		MaxTokens:   150,
	})
	if err != nil {
		t.Fatal("Chat error failed")
	}
	if resp.Content == "" {
		t.Fatal("expected non-empty Content")
	}
	if resp.Model == "" {
		t.Error("expected non-empty Model")
	}
	if !summaryContract(resp.Content) {
		t.Fatal("summary must contain text, action items and topics as JSON")
	}
	t.Logf("summary tokens in=%d out=%d", resp.TokensIn, resp.TokensOut)
}

func summaryContract(content string) bool {
	var result struct {
		Summary string   `json:"summary"`
		Actions []string `json:"action_items"`
		Topics  []string `json:"topics"`
	}
	if json.Unmarshal([]byte(content), &result) != nil || strings.TrimSpace(result.Summary) == "" || len(result.Actions) == 0 || len(result.Topics) == 0 {
		return false
	}
	for _, list := range [][]string{result.Actions, result.Topics} {
		for _, item := range list {
			if strings.TrimSpace(item) == "" {
				return false
			}
		}
	}
	return true
}

func TestSummaryContract(t *testing.T) {
	if !summaryContract(`{"summary":"Plan","action_items":["Ship"],"topics":["Review"]}`) {
		t.Fatal("structured summary rejected")
	}
	for _, bad := range []string{"summary", `{"summary":"x"}`, `{"summary":"x","action_items":[null],"topics":["a"]}`, `{"summary":"x","action_items":["a"],"topics":[]}`} {
		if summaryContract(bad) {
			t.Fatal("invalid response accepted")
		}
	}
}
