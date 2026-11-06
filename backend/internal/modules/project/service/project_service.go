package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/project/dto"
	"superso.io/core/internal/modules/project/model"
	"superso.io/core/internal/modules/project/repository"
)

// ProjectService defines all business operations for the project domain.
type ProjectService interface {
	Create(ctx context.Context, developerID uuid.UUID, req *dto.CreateProjectRequest) (*dto.ProjectResponse, error)
	GetByID(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error)
	List(ctx context.Context, developerID uuid.UUID, search string) ([]*dto.ProjectResponse, error)
	Update(ctx context.Context, id, developerID uuid.UUID, req *dto.UpdateProjectRequest) (*dto.ProjectResponse, error)
	// Archive toggles archived state (legacy PUT /archive).
	Archive(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error)
	// ArchiveProject / RestoreProject set the state explicitly (idempotent).
	ArchiveProject(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error)
	RestoreProject(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error)
	// DeleteProject permanently deletes a project and all its data (lifecycle.go).
	DeleteProject(ctx context.Context, id, developerID uuid.UUID, opts DeleteOptions) (*DeleteResult, error)
	SetLifecycleSteps(onArchive, beforeDelete []LifecycleStep)
}

type projectService struct {
	repo         repository.ProjectRepository
	onArchive    []LifecycleStep
	beforeDelete []LifecycleStep
}

// NewProjectService constructs a ProjectService with its required dependencies.
func NewProjectService(repo repository.ProjectRepository) ProjectService {
	return &projectService{repo: repo}
}

// ── Slug helpers ──────────────────────────────────────────────────────────────

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// slugify converts a project name into a URL-safe slug.
func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = slugRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "project"
	}
	if len(s) > 60 {
		s = strings.TrimRight(s[:60], "-")
	}
	return s
}

// randomHex generates n random bytes encoded as a lowercase hex string.
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// Fallback: use timestamp nano as entropy source.
		return fmt.Sprintf("%x", time.Now().UnixNano())[:n*2]
	}
	return hex.EncodeToString(b)
}

// generateUniqueSlug returns a slug that does not already exist for this developer.
func (s *projectService) generateUniqueSlug(ctx context.Context, name string, developerID uuid.UUID) (string, error) {
	base := slugify(name)
	exists, err := s.repo.ExistsBySlugForDeveloper(ctx, base, developerID)
	if err != nil {
		return "", fmt.Errorf("service.generateUniqueSlug: %w", err)
	}
	if !exists {
		return base, nil
	}
	// Append a 6-character random hex suffix to avoid collision.
	return fmt.Sprintf("%s-%s", base, randomHex(3)), nil
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

func (s *projectService) Create(ctx context.Context, developerID uuid.UUID, req *dto.CreateProjectRequest) (*dto.ProjectResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Environment = strings.TrimSpace(req.Environment)
	req.Region = strings.TrimSpace(req.Region)
	req.Timezone = strings.TrimSpace(req.Timezone)
	req.Color = strings.TrimSpace(req.Color)

	slug, err := s.generateUniqueSlug(ctx, req.Name, developerID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	project := &model.Project{
		ID:          uuid.New(),
		DeveloperID: developerID,
		Name:        req.Name,
		Slug:        slug,
		Description: req.Description,
		Environment: model.ProjectEnvironment(req.Environment),
		Status:      model.StatusActive,
		LogoURL:     req.LogoURL,
		Color:       model.ProjectColor(req.Color),
		Region:      model.ProjectRegion(req.Region),
		Timezone:    req.Timezone,
		IsArchived:  false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	created, err := s.repo.Create(ctx, project)
	if err != nil {
		return nil, err
	}

	resp := dto.ToProjectResponse(created)
	return &resp, nil
}

func (s *projectService) GetByID(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error) {
	project, err := s.repo.FindByID(ctx, id, developerID)
	if err != nil {
		return nil, err
	}
	resp := dto.ToProjectResponse(project)
	return &resp, nil
}

func (s *projectService) List(ctx context.Context, developerID uuid.UUID, search string) ([]*dto.ProjectResponse, error) {
	projects, err := s.repo.FindAllByDeveloper(ctx, developerID, search)
	if err != nil {
		return nil, err
	}

	responses := make([]*dto.ProjectResponse, len(projects))
	for i, p := range projects {
		r := dto.ToProjectResponse(p)
		responses[i] = &r
	}
	return responses, nil
}

func (s *projectService) Update(ctx context.Context, id, developerID uuid.UUID, req *dto.UpdateProjectRequest) (*dto.ProjectResponse, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Environment = strings.TrimSpace(req.Environment)
	req.Region = strings.TrimSpace(req.Region)
	req.Timezone = strings.TrimSpace(req.Timezone)
	req.Color = strings.TrimSpace(req.Color)
	req.Status = strings.TrimSpace(req.Status)

	// Ensure the project exists and belongs to this developer before updating.
	current, err := s.repo.FindByID(ctx, id, developerID)
	if err != nil {
		return nil, err
	}

	updated, err := s.repo.Update(ctx, id, developerID, req)
	if err != nil {
		return nil, err
	}
	// Archiving through a status edit runs the same archive steps as
	// POST /archive (the repository keeps is_archived in sync with status).
	if updated.IsArchived && !current.IsArchived {
		s.runArchiveSteps(ctx, id)
	}

	resp := dto.ToProjectResponse(updated)
	return &resp, nil
}

func (s *projectService) Archive(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error) {
	project, err := s.repo.FindByID(ctx, id, developerID)
	if err != nil {
		return nil, err
	}
	// Toggle: if currently archived, restore to active; otherwise archive it.
	return s.setArchivedState(ctx, id, developerID, !project.IsArchived)
}
