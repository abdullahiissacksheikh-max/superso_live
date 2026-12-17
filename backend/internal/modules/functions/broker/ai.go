package broker

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	aidto "superso.io/core/internal/modules/ai/dto"
	aiservice "superso.io/core/internal/modules/ai/service"
	"superso.io/core/internal/modules/functions/security"
)

// AIBroker handles the "ai.chat" broker action, forwarding requests to the
// platform AI Gateway using the calling function's project provider config.
// Keys, provider choice, limits and usage accounting are the Gateway's; the
// function receives no credential.
type AIBroker struct {
	AI    aiservice.AIService
	Guard OperationGuard
	// MaxBytes is the effective response limit of the grant and policy.
	MaxBytes int
}

// maxAITokens caps the answer a function can ask for.
const maxAITokens = 4096

// chatInput is the validated JSON structure for the "ai.chat" broker action.
type chatInput struct {
	Messages    []aidto.ChatMessage `json:"messages"`
	Model       string              `json:"model"`
	Provider    string              `json:"provider"`
	Temperature *float64            `json:"temperature"`
	MaxTokens   *int                `json:"max_tokens"`
}

// Call dispatches the ai.chat action against the AI Gateway.
func (b AIBroker) Call(ctx context.Context, auth Authority, r Request) (json.RawMessage, error) {
	if b.AI == nil || b.Guard == nil || b.MaxBytes < 1 {
		return nil, security.ErrDenied
	}
	if auth.ProjectID == uuid.Nil {
		return nil, security.ErrDenied
	}
	if r.Action != "ai.chat" || auth.Mode != "service" {
		return nil, security.ErrDenied
	}
	if err := security.Authorize(r.Action, r.Resource, auth.SubjectID, auth.Mode, auth.PriorCalls, auth.Layers...); err != nil {
		return nil, err
	}

	var input chatInput
	if err := json.Unmarshal(r.Input, &input); err != nil || len(input.Messages) == 0 {
		return nil, security.ErrDenied
	}

	tokens := maxAITokens
	if input.MaxTokens != nil && *input.MaxTokens > 0 && *input.MaxTokens < tokens {
		tokens = *input.MaxTokens
	}
	return b.Guard.Execute(ctx, auth, r, func() (json.RawMessage, error) {
		resp, err := b.AI.Chat(ctx, auth.ProjectID, aidto.ChatRequest{
			Provider:    input.Provider,
			Model:       input.Model,
			Messages:    input.Messages,
			Temperature: input.Temperature,
			MaxTokens:   &tokens,
		}, "", "")
		if err != nil {
			// Provider errors can quote account details; the guest gets none.
			return nil, security.ErrUnavailable
		}
		out, err := json.Marshal(resp)
		if err != nil || len(out) > b.MaxBytes {
			return nil, security.ErrDenied
		}
		return out, nil
	})
}
