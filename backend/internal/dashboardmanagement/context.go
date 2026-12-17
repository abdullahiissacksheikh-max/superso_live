package dashboardmanagement

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
)

// Context is a bounded owner-only observation, not infrastructure authority.
// A subsequent plan still performs the canonical revision conflict checks.
type Context struct {
	ProjectRevision string `json:"project_revision"`
}

func (s *Service) Context(ctx context.Context, o OwnerSession) (*Context, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: false})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	// Lifecycle validation takes row locks. This transaction permits those locks
	// but performs no writes, creates no head and issues no grant.
	return s.contextOwner(ctx, tx, o)
}

func (s *Service) contextOwner(ctx context.Context, tx *sql.Tx, o OwnerSession) (*Context, error) {
	if e := s.auth.ValidateDashboardOwnerTx(ctx, tx, o.ProjectID, o.OwnerID, o.SessionVersion); e != nil {
		return nil, e
	}
	var revision int64
	e := tx.QueryRowContext(ctx, `SELECT revision FROM management_project_heads WHERE project_id=$1`, o.ProjectID).Scan(&revision)
	if errors.Is(e, sql.ErrNoRows) {
		revision = 0
	} else if e != nil {
		return nil, e
	}
	if revision < 0 {
		return nil, denied()
	}
	if e = tx.Commit(); e != nil {
		return nil, e
	}
	return &Context{ProjectRevision: strconv.FormatInt(revision, 10)}, nil
}

// ApprovalView exposes only the canonical receipt needed for explicit Apply.
// Possession of this metadata never substitutes for active bound authority.
type ApprovalView struct {
	ID        uuid.UUID `json:"id"`
	PlanID    uuid.UUID `json:"plan_id"`
	Digest    string    `json:"digest"`
	ExpiresAt time.Time `json:"expires_at"`
}

func safeApproval(v *management.Approval) *ApprovalView {
	if v == nil {
		return nil
	}
	return &ApprovalView{ID: v.ID, PlanID: v.PlanID, Digest: v.Digest, ExpiresAt: v.ExpiresAt}
}
