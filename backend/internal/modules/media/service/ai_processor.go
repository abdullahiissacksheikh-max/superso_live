package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	aidto "superso.io/core/internal/modules/ai/dto"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/media/model"
)

// mediaAIAdapter calls the AI Gateway to process meeting transcripts and
// content. It routes through the project's configured AI provider, so
// credentials, usage accounting, and limits are all managed centrally.
type mediaAIAdapter struct {
	aiSvc     aiservice.AIService
	projectID uuid.UUID
}

func newMediaAIAdapter(aiSvc aiservice.AIService, projectID uuid.UUID) *mediaAIAdapter {
	return &mediaAIAdapter{aiSvc: aiSvc, projectID: projectID}
}

// process asks the Gateway for the structured result of one purpose.
func (a *mediaAIAdapter) process(ctx context.Context, purpose model.AIPurpose, input string) (any, error) {
	if len(input) > maxTranscriptLen {
		input = input[:maxTranscriptLen]
	}
	switch purpose {
	case model.AIPurposeSummary:
		var out AIResult
		return out, a.ask(ctx, `Summarise this meeting transcript and extract action items. Reply with ONLY valid JSON in this exact format: {"summary":"...","action_items":["..."],"topics":["..."]}`, input, 0.2, 800, &out)
	case model.AIPurposeSentiment:
		var out AISentiment
		return &out, a.ask(ctx, `Judge the overall sentiment of this meeting transcript. Reply with ONLY valid JSON: {"sentiment":"positive|neutral|negative|mixed","confidence":0.0-1.0,"reason":"..."}`, input, 0.1, 300, &out)
	case model.AIPurposeModeration:
		var out AIClassification
		return &out, a.ask(ctx, `Classify the following content for a professional meeting platform. Reply with ONLY valid JSON: {"appropriate":true|false,"confidence":0.0-1.0,"reason":"..."}`, input, 0.1, 300, &out)
	}
	return nil, fmt.Errorf("unsupported AI purpose %q", purpose)
}

// ask fails when the answer is not the requested JSON: a guessed moderation
// verdict or a truncated summary must not be stored as a result.
func (a *mediaAIAdapter) ask(ctx context.Context, instruction, input string, temp float64, maxTok int, out any) error {
	resp, err := a.aiSvc.Chat(ctx, a.projectID, aidto.ChatRequest{
		// The transcript stays in the user message, apart from the instruction.
		Messages: []aidto.ChatMessage{
			{Role: "system", Content: instruction},
			{Role: "user", Content: input},
		},
		Temperature: &temp,
		MaxTokens:   &maxTok,
	}, "", "")
	if err != nil {
		return fmt.Errorf("ai gateway: %w", err)
	}
	if err := json.Unmarshal([]byte(cleanJSON(resp.Message.Content)), out); err != nil {
		return fmt.Errorf("ai gateway: answer is not the requested JSON: %w", err)
	}
	return nil
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
