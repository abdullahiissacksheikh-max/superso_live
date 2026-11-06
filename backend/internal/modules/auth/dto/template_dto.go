package dto

import (
	"superso.io/core/internal/modules/auth/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// UpsertTemplateRequest allows creating or replacing a template.
type UpsertTemplateRequest struct {
	Subject       *string `json:"subject"`        // nil is valid for SMS templates
	Body          string  `json:"body"`
	Enabled       bool    `json:"enabled"`
	IntegrationID *string `json:"integration_id"` // which integration delivers this template
}

// ── Response DTOs ─────────────────────────────────────────────────────────────

// TemplateResponse is the public representation of a template.
type TemplateResponse struct {
	ID            string             `json:"id"`
	ProjectID     string             `json:"project_id"`
	Type          model.TemplateType `json:"type"`
	Label         string             `json:"label"`
	Channel       string             `json:"channel"` // "email" | "sms"
	Subject       *string            `json:"subject"`
	Body          string             `json:"body"`
	IsCustom      bool               `json:"is_custom"`
	Enabled       bool               `json:"enabled"`
	IntegrationID *string            `json:"integration_id"`
	CreatedAt     string             `json:"created_at"`
	UpdatedAt     string             `json:"updated_at"`
}

// ToTemplateResponse converts a domain model to the response DTO.
func ToTemplateResponse(t *model.AuthTemplate) TemplateResponse {
	r := TemplateResponse{
		ID:        t.ID.String(),
		ProjectID: t.ProjectID.String(),
		Type:      t.Type,
		Label:     model.TemplateLabel(t.Type),
		Channel:   model.TemplateChannel(t.Type),
		Subject:   t.Subject,
		Body:      t.Body,
		IsCustom:  t.IsCustom,
		Enabled:   t.Enabled,
		CreatedAt: t.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt: t.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if t.IntegrationID != nil {
		s := t.IntegrationID.String()
		r.IntegrationID = &s
	}
	return r
}
