package service_test

// Parsing of the structured results returned by the AI Gateway.

import (
	"encoding/json"
	"testing"

	service "superso.io/core/internal/modules/media/service"
)

// TestAIResultParsing verifies JSON unmarshalling into AIResult without any API call.
func TestAIResultParsing(t *testing.T) {
	raw := `{"summary":"The team aligned on delivery milestones.","action_items":["Alice to update roadmap","Bob to deliver feature X by Friday"],"topics":["roadmap","delivery","milestones"]}`
	var result service.AIResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if result.Summary == "" {
		t.Error("expected non-empty Summary")
	}
	if len(result.ActionItems) != 2 {
		t.Errorf("expected 2 action items, got %d", len(result.ActionItems))
	}
	if len(result.Topics) != 3 {
		t.Errorf("expected 3 topics, got %d", len(result.Topics))
	}
}

// TestAIClassificationParsing verifies JSON unmarshalling into AIClassification without API call.
func TestAIClassificationParsing(t *testing.T) {
	raw := `{"appropriate":true,"confidence":0.95,"reason":"Professional business discussion"}`
	var cls service.AIClassification
	if err := json.Unmarshal([]byte(raw), &cls); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !cls.Appropriate {
		t.Error("expected Appropriate=true")
	}
	if cls.Confidence < 0.9 {
		t.Errorf("expected confidence >= 0.9, got %f", cls.Confidence)
	}
}
