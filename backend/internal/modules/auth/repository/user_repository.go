package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/dto"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

// UserRepository defines persistence operations for auth end users.
type UserRepository interface {
	Create(ctx context.Context, u *model.AuthUser) (*model.AuthUser, error)
	FindAllByProject(ctx context.Context, projectID uuid.UUID, params dto.ListUsersParams) ([]*model.AuthUser, int, error)
	FindByID(ctx context.Context, id, projectID uuid.UUID) (*model.AuthUser, error)
	// FindByIDs returns every non-deleted user in the given project whose ID is
	// in ids, as a map keyed by user ID. Missing/deleted IDs are simply absent
	// from the result — this is a bulk projection, not a lookup that fails.
	// Added for cross-module identity enrichment (the Media module resolves
	// participant profiles by user_id at response time and must not issue one
	// query per participant); safe for any caller needing a batch profile read.
	FindByIDs(ctx context.Context, ids []uuid.UUID, projectID uuid.UUID) (map[uuid.UUID]*model.AuthUser, error)
	SetDisabled(ctx context.Context, id, projectID uuid.UUID, disabled bool) (*model.AuthUser, error)
	ResetPassword(ctx context.Context, id, projectID uuid.UUID, passwordHash string) error
	Delete(ctx context.Context, id, projectID uuid.UUID) error
	CountByProject(ctx context.Context, projectID uuid.UUID) (int, error)

	// ── Extended methods used by the external auth API ────────────────────────

	// FindByEmail returns a user by email (without password_hash).
	FindByEmail(ctx context.Context, email string, projectID uuid.UUID) (*model.AuthUser, error)
	// FindByPhone returns a user by phone (without password_hash).
	FindByPhone(ctx context.Context, phone string, projectID uuid.UUID) (*model.AuthUser, error)
	// FindByEmailForAuth returns a user by email including password_hash (for login).
	FindByEmailForAuth(ctx context.Context, email string, projectID uuid.UUID) (*model.AuthUser, error)
	// FindByPhoneForAuth returns a user by phone including password_hash (for password-based phone login).
	FindByPhoneForAuth(ctx context.Context, phone string, projectID uuid.UUID) (*model.AuthUser, error)
	// UpdateLastLogin stamps last_login_at and last_ip for the given user.
	UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error
	// SetVerified marks a user's email as verified.
	SetVerified(ctx context.Context, id, projectID uuid.UUID) error
	// SetPhoneVerified marks a user's phone as verified.
	SetPhoneVerified(ctx context.Context, id, projectID uuid.UUID) error
	// SetPassword updates the password_hash for a user.
	SetPassword(ctx context.Context, id, projectID uuid.UUID, passwordHash string) error
	// UpdateProfile patches mutable profile fields (nil pointer = no change).
	UpdateProfile(ctx context.Context, id, projectID uuid.UUID, fullName string, username, avatarURL, country, timezone *string, metadataPatch ...map[string]interface{}) error
	// UpdateEmail changes the user's email address (used after OTP confirmation).
	UpdateEmail(ctx context.Context, id, projectID uuid.UUID, email string) error
	// UpdatePhone changes the user's phone number (used after OTP confirmation).
	UpdatePhone(ctx context.Context, id, projectID uuid.UUID, phone string) error
	SetRole(ctx context.Context, id, projectID, actorAdminID uuid.UUID, role string) (*model.AuthUser, error)
	MergeMetadata(ctx context.Context, id, projectID uuid.UUID, patch map[string]interface{}) (*model.AuthUser, error)
	// AdminUpdateProfile applies an owner edit atomically and audits the
	// changed field names. It returns the changed field names.
	AdminUpdateProfile(ctx context.Context, id, projectID, actorAdminID uuid.UUID, edit model.ProfileEdit) (*model.AuthUser, []string, error)
}

type userRepository struct {
	db *database.DB
}

// NewUserRepository constructs a PostgreSQL-backed UserRepository.
func NewUserRepository(db *database.DB) UserRepository {
	return &userRepository{db: db}
}

const userColumns = `
	id, COALESCE(public_id, '') AS public_id, project_id, email, phone,
	provider, provider_uid, full_name, username, avatar_url,
	country, timezone, role, metadata,
	verified, verification_sent_at, phone_verified,
	disabled, last_login_at, last_ip, deleted_at,
	created_at, updated_at
`

// userColumnsWithPassword extends userColumns to include password_hash.
// Used only by auth-critical lookups (login). The extra field is scanned
// directly into model.AuthUser.PasswordHash (json:"-", never serialized).
// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
const userColumnsWithPassword = `
	id, COALESCE(public_id, '') AS public_id, project_id, email, phone,
	provider, provider_uid, full_name, username, avatar_url,
	country, timezone, role, metadata,
	verified, verification_sent_at, phone_verified,
	disabled, last_login_at, last_ip, deleted_at,
	created_at, updated_at,
	COALESCE(password_hash, '') AS password_hash
`

func scanUser(row interface{ Scan(...interface{}) error }) (*model.AuthUser, error) {
	u := &model.AuthUser{}
	var metadataJSON []byte
	err := row.Scan(
		&u.ID, &u.PublicID, &u.ProjectID, &u.Email, &u.Phone,
		&u.Provider, &u.ProviderUID, &u.FullName, &u.Username, &u.AvatarURL,
		&u.Country, &u.Timezone, &u.Role, &metadataJSON,
		&u.Verified, &u.VerificationSentAt, &u.PhoneVerified,
		&u.Disabled, &u.LastLoginAt, &u.LastIP, &u.DeletedAt,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(metadataJSON, &u.Metadata); err != nil {
		return nil, fmt.Errorf("scan user metadata: %w", err)
	}
	if u.Metadata == nil {
		u.Metadata = map[string]interface{}{}
	}
	return u, nil
}

func scanUserWithPassword(row interface{ Scan(...interface{}) error }) (*model.AuthUser, error) {
	u := &model.AuthUser{}
	var metadataJSON []byte
	err := row.Scan(
		&u.ID, &u.PublicID, &u.ProjectID, &u.Email, &u.Phone,
		&u.Provider, &u.ProviderUID, &u.FullName, &u.Username, &u.AvatarURL,
		&u.Country, &u.Timezone, &u.Role, &metadataJSON,
		&u.Verified, &u.VerificationSentAt, &u.PhoneVerified,
		&u.Disabled, &u.LastLoginAt, &u.LastIP, &u.DeletedAt,
		&u.CreatedAt, &u.UpdatedAt,
		&u.PasswordHash,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(metadataJSON, &u.Metadata); err != nil {
		return nil, fmt.Errorf("scan user metadata: %w", err)
	}
	if u.Metadata == nil {
		u.Metadata = map[string]interface{}{}
	}
	return u, nil
}

func mapUserPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" { // unique_violation
			return authErrors.ErrUserAlreadyExists
		}
	}
	return err
}

func (r *userRepository) Create(ctx context.Context, u *model.AuthUser) (*model.AuthUser, error) {
	if u.Phone != nil {
		canonical, ok := model.CanonicalPhone(*u.Phone)
		if !ok {
			return nil, authErrors.ErrInvalidPhoneFormat
		}
		u.Phone = &canonical
	}
	now := time.Now().UTC()
	u.ID = uuid.New()
	u.CreatedAt = now
	u.UpdatedAt = now
	if u.Role == "" {
		u.Role = "user"
	}
	if u.Metadata == nil {
		u.Metadata = map[string]interface{}{}
	}
	metadataJSON, err := json.Marshal(u.Metadata)
	if err != nil {
		return nil, fmt.Errorf("repository.Create metadata: %w", err)
	}

	query := `
		INSERT INTO auth_users (
			id, public_id, project_id, email, phone,
			password_hash, provider, provider_uid, full_name, username, avatar_url,
			country, timezone, role, metadata, verified, phone_verified, disabled,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10, $11,
			$12, $13, $14, $15::jsonb, $16, $17, $18,
			$19, $20
		)
		RETURNING ` + userColumns

	row := r.db.QueryRowContext(ctx, query,
		u.ID, u.PublicID, u.ProjectID, u.Email, u.Phone,
		u.PasswordHash, u.Provider, u.ProviderUID, u.FullName, u.Username, u.AvatarURL,
		u.Country, u.Timezone, u.Role, string(metadataJSON), u.Verified, u.PhoneVerified, u.Disabled,
		u.CreatedAt, u.UpdatedAt,
	)
	saved, err := scanUser(row)
	if err != nil {
		return nil, mapUserPgError(fmt.Errorf("repository.Create: %w", err))
	}
	return saved, nil
}

func (r *userRepository) FindAllByProject(ctx context.Context, projectID uuid.UUID, params dto.ListUsersParams) ([]*model.AuthUser, int, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, fmt.Sprintf("project_id = $%d", argIdx))
	args = append(args, projectID)
	argIdx++

	// Exclude soft-deleted users
	conditions = append(conditions, "deleted_at IS NULL")

	// Provider filter
	if params.Provider != "" {
		conditions = append(conditions, fmt.Sprintf("provider = $%d", argIdx))
		args = append(args, params.Provider)
		argIdx++
	}

	// Status filter
	switch params.Status {
	case "active":
		conditions = append(conditions, "disabled = FALSE AND "+model.IdentityVerifiedSQL)
	case "disabled":
		conditions = append(conditions, "disabled = TRUE")
	case "unverified":
		conditions = append(conditions, "disabled = FALSE AND NOT "+model.IdentityVerifiedSQL)
	}

	// Search: email, phone, full_name, username
	if q := strings.TrimSpace(params.Search); q != "" {
		pattern := "%" + strings.ToLower(q) + "%"
		conditions = append(conditions,
			fmt.Sprintf("(LOWER(COALESCE(email,'')) LIKE $%d OR LOWER(COALESCE(phone,'')) LIKE $%d OR LOWER(full_name) LIKE $%d OR LOWER(COALESCE(username,'')) LIKE $%d)",
				argIdx, argIdx, argIdx, argIdx))
		args = append(args, pattern)
		argIdx++
	}

	where := "WHERE " + strings.Join(conditions, " AND ")

	// Count total
	countQuery := "SELECT COUNT(*) FROM auth_users " + where
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("repository.FindAllByProject count: %w", err)
	}

	// Sort
	var orderBy string
	switch params.Sort {
	case "oldest":
		orderBy = "ORDER BY created_at ASC"
	case "last_login":
		orderBy = "ORDER BY last_login_at DESC NULLS LAST, created_at DESC"
	default: // "newest"
		orderBy = "ORDER BY created_at DESC"
	}

	// Pagination
	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	page := params.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	paginationArgs := append(args, limit, offset)
	query := fmt.Sprintf("SELECT %s FROM auth_users %s %s LIMIT $%d OFFSET $%d",
		userColumns, where, orderBy, argIdx, argIdx+1)

	rows, err := r.db.QueryContext(ctx, query, paginationArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("repository.FindAllByProject: %w", err)
	}
	defer rows.Close()

	var users []*model.AuthUser
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("repository.FindAllByProject scan: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("repository.FindAllByProject rows: %w", err)
	}
	return users, total, nil
}

func (r *userRepository) FindByID(ctx context.Context, id, projectID uuid.UUID) (*model.AuthUser, error) {
	query := "SELECT " + userColumns + " FROM auth_users WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL"
	u, err := scanUser(r.db.QueryRowContext(ctx, query, id, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.FindByID: %w", err)
	}
	return u, nil
}

func (r *userRepository) FindByIDs(ctx context.Context, ids []uuid.UUID, projectID uuid.UUID) (map[uuid.UUID]*model.AuthUser, error) {
	out := make(map[uuid.UUID]*model.AuthUser, len(ids))
	if len(ids) == 0 {
		return out, nil
	}

	// Build an explicit placeholder list rather than using an array binding —
	// this repository deliberately avoids github.com/lib/pq (see
	// webhook_repository.go), and pgx does not expose a driver-agnostic array
	// type here.
	args := make([]interface{}, 0, len(ids)+1)
	args = append(args, projectID)
	placeholders := make([]string, 0, len(ids))
	for i, id := range ids {
		placeholders = append(placeholders, fmt.Sprintf("$%d", i+2))
		args = append(args, id)
	}

	query := "SELECT " + userColumns + " FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL AND id IN (" +
		strings.Join(placeholders, ",") + ")"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repository.FindByIDs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("repository.FindByIDs scan: %w", err)
		}
		out[u.ID] = u
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindByIDs rows: %w", err)
	}
	return out, nil
}

func (r *userRepository) SetDisabled(ctx context.Context, id, projectID uuid.UUID, disabled bool) (*model.AuthUser, error) {
	query := `
		UPDATE auth_users SET disabled = $1, updated_at = NOW()
		WHERE id = $2 AND project_id = $3 AND deleted_at IS NULL
		RETURNING ` + userColumns
	u, err := scanUser(r.db.QueryRowContext(ctx, query, disabled, id, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.SetDisabled: %w", err)
	}
	return u, nil
}

func (r *userRepository) ResetPassword(ctx context.Context, id, projectID uuid.UUID, passwordHash string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET password_hash = $1, updated_at = NOW()
		 WHERE id = $2 AND project_id = $3 AND deleted_at IS NULL`,
		passwordHash, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.ResetPassword: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET deleted_at = NOW(), updated_at = NOW()
		 WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", mapUserPgError(err))
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) CountByProject(ctx context.Context, projectID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM auth_users WHERE project_id = $1 AND deleted_at IS NULL`,
		projectID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("repository.CountByProject: %w", err)
	}
	return count, nil
}

// ── Extended methods ──────────────────────────────────────────────────────────

func (r *userRepository) FindByEmail(ctx context.Context, email string, projectID uuid.UUID) (*model.AuthUser, error) {
	query := "SELECT " + userColumns + " FROM auth_users WHERE LOWER(email) = LOWER($1) AND project_id = $2 AND deleted_at IS NULL"
	u, err := scanUser(r.db.QueryRowContext(ctx, query, email, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.FindByEmail: %w", err)
	}
	return u, nil
}

func (r *userRepository) FindByPhone(ctx context.Context, phone string, projectID uuid.UUID) (*model.AuthUser, error) {
	query := "SELECT " + userColumns + " FROM auth_users WHERE auth_phone_identity_key(phone) = auth_phone_identity_key($1) AND project_id = $2 AND deleted_at IS NULL"
	u, err := scanUser(r.db.QueryRowContext(ctx, query, phone, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.FindByPhone: %w", err)
	}
	return u, nil
}

func (r *userRepository) FindByEmailForAuth(ctx context.Context, email string, projectID uuid.UUID) (*model.AuthUser, error) {
	query := "SELECT " + userColumnsWithPassword + " FROM auth_users WHERE LOWER(email) = LOWER($1) AND project_id = $2 AND deleted_at IS NULL"
	u, err := scanUserWithPassword(r.db.QueryRowContext(ctx, query, email, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.FindByEmailForAuth: %w", err)
	}
	return u, nil
}

func (r *userRepository) FindByPhoneForAuth(ctx context.Context, phone string, projectID uuid.UUID) (*model.AuthUser, error) {
	query := "SELECT " + userColumnsWithPassword + " FROM auth_users WHERE auth_phone_identity_key(phone) = auth_phone_identity_key($1) AND project_id = $2 AND deleted_at IS NULL"
	u, err := scanUserWithPassword(r.db.QueryRowContext(ctx, query, phone, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, fmt.Errorf("repository.FindByPhoneForAuth: %w", err)
	}
	return u, nil
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error {
	var ipPtr *string
	if ip != "" {
		ipPtr = &ip
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET last_login_at = NOW(), last_ip = $1, updated_at = NOW() WHERE id = $2`,
		ipPtr, id,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateLastLogin: %w", err)
	}
	return nil
}

func (r *userRepository) SetVerified(ctx context.Context, id, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET verified = TRUE, updated_at = NOW()
		 WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.SetVerified: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) SetPhoneVerified(ctx context.Context, id, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET phone_verified = TRUE, updated_at = NOW()
		 WHERE id = $1 AND project_id = $2 AND deleted_at IS NULL`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.SetPhoneVerified: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) SetPassword(ctx context.Context, id, projectID uuid.UUID, passwordHash string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET password_hash = $1, updated_at = NOW()
		 WHERE id = $2 AND project_id = $3 AND deleted_at IS NULL`,
		passwordHash, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.SetPassword: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) UpdateProfile(ctx context.Context, id, projectID uuid.UUID, fullName string, username, avatarURL, country, timezone *string, metadataPatch ...map[string]interface{}) error {
	patch := map[string]interface{}{}
	if len(metadataPatch) != 0 && metadataPatch[0] != nil {
		patch = metadataPatch[0]
	}
	encoded, err := json.Marshal(patch)
	if err != nil {
		return fmt.Errorf("repository.UpdateProfile metadata: %w", err)
	}
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users
		 SET full_name  = $1,
		     username   = COALESCE($2, username),
		     avatar_url = COALESCE($3, avatar_url),
		     country    = COALESCE($4, country),
		     timezone   = COALESCE($5, timezone),
		     metadata   = metadata || $6::jsonb,
		     updated_at = NOW()
		 WHERE id = $7 AND project_id = $8 AND deleted_at IS NULL`,
		fullName, username, avatarURL, country, timezone,
		string(encoded), id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateProfile: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) UpdateEmail(ctx context.Context, id, projectID uuid.UUID, email string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET email = $1, verified = TRUE, updated_at = NOW()
		 WHERE id = $2 AND project_id = $3 AND deleted_at IS NULL`,
		email, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateEmail: %w", mapUserPgError(err))
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) UpdatePhone(ctx context.Context, id, projectID uuid.UUID, phone string) error {
	canonical, ok := model.CanonicalPhone(phone)
	if !ok {
		return authErrors.ErrInvalidPhoneFormat
	}
	result, err := r.db.ExecContext(ctx,
		`UPDATE auth_users SET phone = $1, phone_verified = TRUE, updated_at = NOW()
		 WHERE id = $2 AND project_id = $3 AND deleted_at IS NULL`,
		canonical, id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdatePhone: %w", mapUserPgError(err))
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return authErrors.ErrUserNotFound
	}
	return nil
}

func (r *userRepository) SetRole(ctx context.Context, id, projectID, actorAdminID uuid.UUID, role string) (*model.AuthUser, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck
	var oldRole string
	if err := tx.QueryRowContext(ctx, `SELECT role FROM auth_users WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL FOR UPDATE`, id, projectID).Scan(&oldRole); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrUserNotFound
		}
		return nil, err
	}
	if oldRole != role {
		if _, err := tx.ExecContext(ctx, `UPDATE auth_users SET role=$1, updated_at=NOW() WHERE id=$2 AND project_id=$3`, role, id, projectID); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO auth_user_role_audit (project_id,user_id,actor_admin_id,old_role,new_role) VALUES ($1,$2,$3,$4,$5)`, projectID, id, actorAdminID, oldRole, role); err != nil {
			return nil, err
		}
	}
	u, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 AND project_id=$2`, id, projectID))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return u, nil
}

func (r *userRepository) MergeMetadata(ctx context.Context, id, projectID uuid.UUID, patch map[string]interface{}) (*model.AuthUser, error) {
	encoded, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("repository.MergeMetadata: %w", err)
	}
	query := `UPDATE auth_users SET metadata=metadata || $1::jsonb, updated_at=NOW()
		WHERE id=$2 AND project_id=$3 AND deleted_at IS NULL RETURNING ` + userColumns
	u, err := scanUser(r.db.QueryRowContext(ctx, query, string(encoded), id, projectID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, authErrors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("repository.MergeMetadata: %w", err)
	}
	return u, nil
}

// AdminUpdateProfile applies an owner profile edit in one transaction:
//   - a changed email clears email verification; a changed phone clears phone
//     verification (a new contact is never verified by an edit);
//   - the account's own sign-in identity (email for email accounts, phone for
//     phone accounts) cannot be removed;
//   - uniqueness is enforced by the existing per-project indexes
//     (ErrUserAlreadyExists on conflict);
//   - an audit row records the actor and the changed field names, never values.
func (r *userRepository) AdminUpdateProfile(ctx context.Context, id, projectID, actorAdminID uuid.UUID, edit model.ProfileEdit) (*model.AuthUser, []string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback() //nolint:errcheck
	cur, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 AND project_id=$2 AND deleted_at IS NULL FOR UPDATE`, id, projectID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, authErrors.ErrUserNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("repository.AdminUpdateProfile: %w", err)
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	opt := func(v string) *string {
		if v == "" {
			return nil
		}
		return &v
	}
	next := *cur
	var changed []string
	set := func(field string, edited *string, current *string, apply func(*string)) {
		if edited == nil || *edited == str(current) {
			return
		}
		apply(opt(*edited))
		changed = append(changed, field)
	}
	if edit.FullName != nil && *edit.FullName != cur.FullName {
		next.FullName = *edit.FullName
		changed = append(changed, "full_name")
	}
	set("username", edit.Username, cur.Username, func(v *string) { next.Username = v })
	set("country", edit.Country, cur.Country, func(v *string) { next.Country = v })
	set("timezone", edit.Timezone, cur.Timezone, func(v *string) { next.Timezone = v })
	if edit.Email != nil && !strings.EqualFold(*edit.Email, str(cur.Email)) {
		next.Email, next.Verified = opt(*edit.Email), false
		changed = append(changed, "email")
	}
	// Compare phones in canonical form, so re-entering the stored number with
	// different formatting is not a change (and keeps its verification).
	if edit.Phone != nil {
		stored := str(cur.Phone)
		if canonical, ok := model.CanonicalPhone(stored); ok {
			stored = canonical
		}
		if *edit.Phone != stored {
			next.Phone, next.PhoneVerified = opt(*edit.Phone), false
			changed = append(changed, "phone")
		}
	}
	// Only an edit that removes the account's existing sign-in identity is refused.
	if (cur.Provider == "email" && cur.Email != nil && next.Email == nil) || (cur.Provider == "phone" && cur.Phone != nil && next.Phone == nil) {
		return nil, nil, authErrors.ErrSignInIdentityRequired
	}
	if len(changed) == 0 {
		return cur, nil, tx.Commit()
	}
	_, err = tx.ExecContext(ctx, `UPDATE auth_users SET full_name=$1, username=$2, country=$3, timezone=$4,
		email=$5, verified=$6, verification_token=CASE WHEN $6 THEN verification_token ELSE NULL END,
		phone=$7, phone_verified=$8, updated_at=NOW()
		WHERE id=$9 AND project_id=$10 AND deleted_at IS NULL`,
		next.FullName, next.Username, next.Country, next.Timezone, next.Email, next.Verified, next.Phone, next.PhoneVerified, id, projectID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, nil, authErrors.ErrUserAlreadyExists
	}
	if err != nil {
		return nil, nil, fmt.Errorf("repository.AdminUpdateProfile: %w", err)
	}
	detail, _ := json.Marshal(map[string]any{"actor_admin_id": actorAdminID, "fields": changed, "source": "dashboard"})
	// ip_address/user_agent are written as '' (not NULL): the activity reader
	// scans them into strings.
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_activity (user_id, project_id, event_type, ip_address, user_agent, metadata) VALUES ($1,$2,$3,'','',$4)`,
		id, projectID, string(model.EventProfileUpdatedByOwner), string(detail)); err != nil {
		return nil, nil, fmt.Errorf("repository.AdminUpdateProfile audit: %w", err)
	}
	u, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 AND project_id=$2`, id, projectID))
	if err != nil {
		return nil, nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, nil, err
	}
	return u, changed, nil
}
