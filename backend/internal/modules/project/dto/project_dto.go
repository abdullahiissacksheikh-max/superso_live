package dto

import (
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/project/model"
)

// ── Request DTOs ──────────────────────────────────────────────────────────────

// CreateProjectRequest is the payload for POST /api/v1/projects.
type CreateProjectRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Environment string  `json:"environment"`
	Region      string  `json:"region"`
	Timezone    string  `json:"timezone"`
	Color       string  `json:"color"`
	LogoURL     *string `json:"logo_url"`
}

// UpdateProjectRequest is the payload for PUT /api/v1/projects/:id.
// Slug is not editable — it is auto-generated at creation and stable thereafter.
type UpdateProjectRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Environment string  `json:"environment"`
	Region      string  `json:"region"`
	Timezone    string  `json:"timezone"`
	Color       string  `json:"color"`
	LogoURL     *string `json:"logo_url"`
	Status      string  `json:"status"`
}

// ── Response DTO ──────────────────────────────────────────────────────────────

// ProjectResponse is the public-facing representation of a project.
type ProjectResponse struct {
	ID             uuid.UUID                `json:"id"`
	DeveloperID    uuid.UUID                `json:"developer_id"`
	Name           string                   `json:"name"`
	Slug           string                   `json:"slug"`
	Description    string                   `json:"description"`
	Environment    model.ProjectEnvironment `json:"environment"`
	Status         model.ProjectStatus      `json:"status"`
	LogoURL        *string                  `json:"logo_url"`
	Color          model.ProjectColor       `json:"color"`
	Region         model.ProjectRegion      `json:"region"`
	Timezone       string                   `json:"timezone"`
	IsArchived     bool                     `json:"is_archived"`
	LastActivityAt *time.Time               `json:"last_activity_at"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

// ToProjectResponse maps the domain model to the public DTO.
func ToProjectResponse(p *model.Project) ProjectResponse {
	return ProjectResponse{
		ID:             p.ID,
		DeveloperID:    p.DeveloperID,
		Name:           p.Name,
		Slug:           p.Slug,
		Description:    p.Description,
		Environment:    p.Environment,
		Status:         p.Status,
		LogoURL:        p.LogoURL,
		Color:          p.Color,
		Region:         p.Region,
		Timezone:       p.Timezone,
		IsArchived:     p.IsArchived,
		LastActivityAt: p.LastActivityAt,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}
