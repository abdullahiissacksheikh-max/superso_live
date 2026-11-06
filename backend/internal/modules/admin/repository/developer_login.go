package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
)

const DeveloperLoginDisabledMessage = "Developer access is temporarily disabled by the platform administrator."

type DeveloperLoginPolicy struct {
	Enabled   bool       `json:"enabled"`
	UpdatedAt *time.Time `json:"updated_at"`
}

func ReadDeveloperLoginPolicy(ctx context.Context, db *database.DB) (p DeveloperLoginPolicy, err error) {
	err = db.QueryRowContext(ctx, "SELECT enabled, updated_at FROM admin_developer_login_policy WHERE singleton").Scan(&p.Enabled, &p.UpdatedAt)
	return
}

func (r *adminRepository) DeveloperLoginEnabled(ctx context.Context) (bool, error) {
	p, err := ReadDeveloperLoginPolicy(ctx, r.db)
	return p.Enabled, err
}

// Lock the singleton so concurrent toggles, session revocation and audit writes
// are serialized and commit together. Individual account statuses are untouched.
func SetDeveloperLoginPolicy(ctx context.Context, db *database.DB, actor uuid.UUID, enabled bool) (p DeveloperLoginPolicy, err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return p, err
	}
	defer tx.Rollback()
	if err = tx.QueryRowContext(ctx, "SELECT enabled, updated_at FROM admin_developer_login_policy WHERE singleton FOR UPDATE").Scan(&p.Enabled, &p.UpdatedAt); err != nil {
		return p, err
	}
	if p.Enabled == enabled {
		return p, tx.Commit()
	}
	action := "developer_login_enabled"
	if !enabled {
		action = "developer_login_disabled"
		if _, err = tx.ExecContext(ctx, "UPDATE admins SET session_version=session_version+1 WHERE role IN ('admin','developer')"); err != nil {
			return p, err
		}
	}
	if err = tx.QueryRowContext(ctx, "UPDATE admin_developer_login_policy SET enabled=$1,updated_at=now(),updated_by=$2 WHERE singleton RETURNING enabled,updated_at", enabled, actor).Scan(&p.Enabled, &p.UpdatedAt); err != nil {
		return p, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO admin_access_audit(actor_id,target_id,action) VALUES($1,$1,$2)", actor, action); err != nil {
		return p, err
	}
	return p, tx.Commit()
}
