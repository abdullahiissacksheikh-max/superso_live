package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"

	"superso.io/core/internal/modules/project/dto"
	"superso.io/core/internal/modules/project/model"
)

// LifecycleStep is a named, idempotent action another module performs for a
// project during archive or deletion (wired in cmd/api/main.go so this
// package imports no other service). A step must be safe to run again.
type LifecycleStep struct {
	Name string
	// External marks a step that cleans up resources outside this database
	// (e.g. objects in the project's own Cloudinary account). Only external
	// failures may be overridden with DeleteOptions.ForceExternal.
	External bool
	Run      func(ctx context.Context, projectID uuid.UUID) error
}

// StepResult reports one lifecycle step.
type StepResult struct {
	Name   string `json:"name"`
	Status string `json:"status"` // ok | failed | skipped_by_request
	Detail string `json:"detail,omitempty"`
}

// DeleteOptions controls project deletion.
type DeleteOptions struct {
	// ForceExternal continues deletion when an External step fails, leaving
	// those external resources behind (reported in the result). It never
	// overrides an internal step failure.
	ForceExternal bool
}

// DeleteResult reports a completed deletion.
type DeleteResult struct {
	Steps []StepResult `json:"steps"`
}

// CleanupIncompleteError is returned when a cleanup step failed. The project
// was NOT deleted; it is left archived (so it serves no traffic) and the
// deletion can be retried — every step is idempotent.
type CleanupIncompleteError struct {
	Steps []StepResult
}

func (e *CleanupIncompleteError) Error() string {
	for _, s := range e.Steps {
		if s.Status == "failed" {
			return fmt.Sprintf("project deletion incomplete: %s: %s", s.Name, s.Detail)
		}
	}
	return "project deletion incomplete"
}

// IsCleanupIncomplete unwraps a CleanupIncompleteError.
func IsCleanupIncomplete(err error) (*CleanupIncompleteError, bool) {
	var e *CleanupIncompleteError
	ok := errors.As(err, &e)
	return e, ok
}

// ErrDeletionInProgress is returned when a deletion of the same project is
// already running in this process.
var ErrDeletionInProgress = errors.New("a deletion of this project is already in progress")

var deleting sync.Map // project id → struct{}

// SetLifecycleSteps installs the cross-module steps run after archiving
// (best-effort) and before deletion (must succeed, in order).
func (s *projectService) SetLifecycleSteps(onArchive, beforeDelete []LifecycleStep) {
	s.onArchive, s.beforeDelete = onArchive, beforeDelete
}

func (s *projectService) setArchivedState(ctx context.Context, id, developerID uuid.UUID, archived bool) (*dto.ProjectResponse, error) {
	p, err := s.repo.FindByID(ctx, id, developerID)
	if err != nil {
		return nil, err
	}
	status := string(model.StatusActive)
	if archived {
		status = string(model.StatusArchived)
	}
	if p.IsArchived != archived || string(p.Status) != status {
		if p, err = s.repo.SetArchived(ctx, id, developerID, archived, status); err != nil {
			return nil, err
		}
	}
	if archived {
		s.runArchiveSteps(ctx, id)
	}
	resp := dto.ToProjectResponse(p)
	return &resp, nil
}

// runArchiveSteps runs the best-effort archive steps (close realtime
// connections, end live media sessions). Failures are logged: the archive
// itself already blocks every API key.
func (s *projectService) runArchiveSteps(ctx context.Context, id uuid.UUID) {
	for _, st := range s.onArchive {
		if err := st.Run(ctx, id); err != nil {
			slog.Warn("project: archive step failed", "project_id", id, "step", st.Name, "error", err)
		}
	}
}

// ArchiveProject archives a project (idempotent). Data is kept; every API key
// of the project stops authenticating (apikey/policy) and open realtime
// connections are closed.
func (s *projectService) ArchiveProject(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error) {
	return s.setArchivedState(ctx, id, developerID, true)
}

// RestoreProject returns an archived project to active (idempotent). Keys
// keep their own state: disabled or expired keys stay invalid.
func (s *projectService) RestoreProject(ctx context.Context, id, developerID uuid.UUID) (*dto.ProjectResponse, error) {
	return s.setArchivedState(ctx, id, developerID, false)
}

// DeleteProject permanently deletes a project and all project-owned data:
//
//  1. Archive it first, so no API key can use it while cleanup runs.
//  2. Run the cross-module cleanup steps in order (live connections, media
//     sessions, stored objects in the project's provider account). Each is
//     idempotent; a failure stops deletion with CleanupIncompleteError and
//     the project stays archived for a safe retry.
//  3. Delete the project row and all database-owned data in one transaction.
func (s *projectService) DeleteProject(ctx context.Context, id, developerID uuid.UUID, opts DeleteOptions) (*DeleteResult, error) {
	if _, busy := deleting.LoadOrStore(id, struct{}{}); busy {
		return nil, ErrDeletionInProgress
	}
	defer deleting.Delete(id)
	if _, err := s.setArchivedState(ctx, id, developerID, true); err != nil {
		return nil, err
	}
	// Authoritative owned archive succeeded; lifecycle ports receive this actual
	// owner, never a body-supplied mutation actor.
	ctx = authz.WithMutationDetails(ctx, developerID.String(), "projects.delete", id.String())
	res := &DeleteResult{}
	failed := false
	for _, st := range s.beforeDelete {
		r := StepResult{Name: st.Name, Status: "ok"}
		if err := st.Run(ctx, id); err != nil {
			// External step messages are composed for the owner (they describe
			// the owner's own storage provider); internal errors are logged
			// but not returned verbatim.
			r.Detail = "failed; see server logs"
			if st.External {
				r.Detail = err.Error()
			}
			if st.External && opts.ForceExternal {
				r.Status = "skipped_by_request"
			} else {
				r.Status = "failed"
				failed = true
			}
			slog.Warn("project: delete step failed", "project_id", id, "step", st.Name, "error", err, "forced", r.Status == "skipped_by_request")
		}
		res.Steps = append(res.Steps, r)
		if failed {
			return nil, &CleanupIncompleteError{Steps: res.Steps}
		}
	}
	if err := s.repo.Delete(ctx, id, developerID); err != nil {
		return nil, err
	}
	res.Steps = append(res.Steps, StepResult{Name: "database records", Status: "ok"})
	return res, nil
}
