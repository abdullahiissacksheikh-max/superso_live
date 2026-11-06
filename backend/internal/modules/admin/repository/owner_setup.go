package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/admin/dto"
)

var ErrOwnerSetupClosed = errors.New("owner setup is closed")

// An existing owner or an audited setup closes provisioning. Checking both
// preserves closure even if an operator later changes the owner's role.
const ownerSetupClosedSQL = `SELECT EXISTS(SELECT 1 FROM admins WHERE role='super_admin')
 OR EXISTS(SELECT 1 FROM admin_access_audit WHERE action='super_admin_bootstrapped')`

func OwnerSetupClosed(ctx context.Context, db *database.DB) (closed bool, err error) {
	err = db.QueryRowContext(ctx, ownerSetupClosedSQL).Scan(&closed)
	return
}

func CreateFirstOwner(ctx context.Context, db *database.DB, profile dto.RegisterRequest, hash string) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Every API instance uses the same transaction lock in the shared database.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(729648305138)`); err != nil {
		return err
	}
	var closed bool
	if err = tx.QueryRowContext(ctx, ownerSetupClosedSQL).Scan(&closed); err != nil {
		return err
	}
	if closed {
		return ErrOwnerSetupClosed
	}
	id := uuid.New()
	_, err = tx.ExecContext(ctx, `INSERT INTO admins(id,username,email,password_hash,full_name,phone,role,status)
 VALUES($1,$2,$3,$4,$5,$6,'super_admin','active')`, id, strings.TrimSpace(profile.Username), strings.ToLower(strings.TrimSpace(profile.Email)), hash, strings.TrimSpace(profile.FullName), strings.TrimSpace(profile.Phone))
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_access_audit(actor_id,target_id,action) VALUES($1,$1,'super_admin_bootstrapped')`, id); err != nil {
		return err
	}
	return tx.Commit()
}
