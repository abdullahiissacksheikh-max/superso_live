package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/admin/dto"
	adminErrors "superso.io/core/internal/modules/admin/errors"
	"superso.io/core/internal/modules/admin/model"
)

// AdminRepository defines all persistence operations for the admin domain.
type AdminRepository interface {
	DeveloperLoginEnabled(ctx context.Context) (bool, error)
	RevokeSessions(ctx context.Context, id uuid.UUID, version int64) error
	// Auth
	Create(ctx context.Context, admin *model.Admin) (*model.Admin, error)
	FindByEmail(ctx context.Context, email string) (*model.Admin, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Admin, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	UpdateLastLogin(ctx context.Context, id uuid.UUID, loginTime time.Time) error

	// Account management
	UpdateProfile(ctx context.Context, id uuid.UUID, req *dto.UpdateProfileRequest) (*model.Admin, error)
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	UpdatePasswordIfVersion(ctx context.Context, id uuid.UUID, passwordHash string, expectedVersion int64) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type adminRepository struct {
	db *database.DB
}

// NewAdminRepository constructs a production-ready PostgreSQL-backed AdminRepository.
func NewAdminRepository(db *database.DB) AdminRepository {
	return &adminRepository{db: db}
}

// selectColumns is the canonical column list used in every SELECT query.
const selectColumns = `
	id, username, email, password_hash, full_name, phone, country,
	role, status, avatar_url, email_verified, last_login_at, created_at, updated_at, session_version, deactivated_at, must_change_password
`

// scanAdmin scans a single database row into an Admin model.
func scanAdmin(row interface {
	Scan(dest ...interface{}) error
}) (*model.Admin, error) {
	a := &model.Admin{}
	err := row.Scan(
		&a.ID,
		&a.Username,
		&a.Email,
		&a.PasswordHash,
		&a.FullName,
		&a.Phone,
		&a.Country,
		&a.Role,
		&a.Status,
		&a.AvatarURL,
		&a.EmailVerified,
		&a.LastLoginAt,
		&a.CreatedAt,
		&a.UpdatedAt,
		&a.SessionVersion,
		&a.DeactivatedAt,
		&a.MustChangePassword,
	)
	return a, err
}

// mapPgError converts known PostgreSQL constraint violations to domain errors.
func mapPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.ConstraintName {
		case "admins_email_key":
			return adminErrors.ErrEmailAlreadyExists
		case "admins_username_key":
			return adminErrors.ErrUsernameAlreadyExists
		}
	}
	return nil
}

// ── Auth ──────────────────────────────────────────────────────────────────────

func (r *adminRepository) Create(ctx context.Context, admin *model.Admin) (*model.Admin, error) {
	query := `
		INSERT INTO admins (
			id, username, email, password_hash, full_name, phone, country,
			role, status, avatar_url, email_verified, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING ` + selectColumns

	row := r.db.QueryRowContext(ctx, query,
		admin.ID, admin.Username, admin.Email, admin.PasswordHash,
		admin.FullName, admin.Phone, admin.Country,
		admin.Role, admin.Status, admin.AvatarURL,
		admin.EmailVerified, admin.CreatedAt, admin.UpdatedAt,
	)

	created, err := scanAdmin(row)
	if err != nil {
		if domainErr := mapPgError(err); domainErr != nil {
			return nil, domainErr
		}
		return nil, fmt.Errorf("repository.Create: %w", err)
	}
	return created, nil
}

func (r *adminRepository) FindByEmail(ctx context.Context, email string) (*model.Admin, error) {
	query := `SELECT ` + selectColumns + ` FROM admins WHERE email = $1`
	admin, err := scanAdmin(r.db.QueryRowContext(ctx, query, email))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, adminErrors.ErrAdminNotFound
		}
		return nil, fmt.Errorf("repository.FindByEmail: %w", err)
	}
	return admin, nil
}

func (r *adminRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Admin, error) {
	query := `SELECT ` + selectColumns + ` FROM admins WHERE id = $1`
	admin, err := scanAdmin(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, adminErrors.ErrAdminNotFound
		}
		return nil, fmt.Errorf("repository.FindByID: %w", err)
	}
	return admin, nil
}

func (r *adminRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM admins WHERE email = $1)`, email,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("repository.ExistsByEmail: %w", err)
	}
	return exists, nil
}

func (r *adminRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM admins WHERE username = $1)`, username,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("repository.ExistsByUsername: %w", err)
	}
	return exists, nil
}

func (r *adminRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, loginTime time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE admins SET last_login_at = $1, updated_at = $2 WHERE id = $3`,
		loginTime, time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateLastLogin: %w", err)
	}
	return nil
}

// ── Account Management ────────────────────────────────────────────────────────

func (r *adminRepository) UpdateProfile(ctx context.Context, id uuid.UUID, req *dto.UpdateProfileRequest) (*model.Admin, error) {
	query := `
		UPDATE admins
		SET full_name  = $1,
		    username   = $2,
		    phone      = $3,
		    country    = $4,
		    avatar_url = $5,
		    updated_at = $6
		WHERE id = $7
		RETURNING ` + selectColumns

	row := r.db.QueryRowContext(ctx, query,
		req.FullName,
		req.Username,
		req.Phone,
		req.Country,
		req.AvatarURL,
		time.Now().UTC(),
		id,
	)

	admin, err := scanAdmin(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, adminErrors.ErrAdminNotFound
		}
		if domainErr := mapPgError(err); domainErr != nil {
			return nil, domainErr
		}
		return nil, fmt.Errorf("repository.UpdateProfile: %w", err)
	}
	return admin, nil
}

func (r *adminRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE admins SET password_hash = $1, must_change_password=false, session_version=session_version+1, updated_at = $2 WHERE id = $3`,
		passwordHash, time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdatePassword: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return adminErrors.ErrAdminNotFound
	}
	return nil
}

func (r *adminRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE admins SET status='inactive', deactivated_at=NOW(), session_version=session_version+1 WHERE id = $1 AND role <> 'super_admin'`, id,
	)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return adminErrors.ErrAdminNotFound
	}
	return nil
}

// UpdatePasswordIfVersion serializes self password changes with admin revocation/reset.
func (r *adminRepository) UpdatePasswordIfVersion(ctx context.Context, id uuid.UUID, passwordHash string, expectedVersion int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE admins SET password_hash=$1,must_change_password=false,session_version=session_version+1,updated_at=NOW() WHERE id=$2 AND session_version=$3 AND status='active' AND deactivated_at IS NULL`, passwordHash, id, expectedVersion)
	if err != nil {
		return fmt.Errorf("password change failed")
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 1 {
		return adminErrors.ErrCurrentPasswordIncorrect
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO admin_access_audit(actor_id,target_id,action) VALUES($1,$1,'password_changed')`, id); err != nil {
		return fmt.Errorf("password change audit failed")
	}
	return tx.Commit()
}
