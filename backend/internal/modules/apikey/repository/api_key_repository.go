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
	apiKeyErrors "superso.io/core/internal/modules/apikey/errors"
	"superso.io/core/internal/modules/apikey/model"
)

// ListParams carries optional filters and sort order for FindAllByProject.
type ListParams struct {
	Search string // matches name, description, key_prefix
	Env    string // "development" | "production" | ""
	Status string // "active" | "disabled" | "expired" | ""
	Sort   string // "newest" | "oldest" | "recently_used"
}

// APIKeyRepository defines all persistence operations for the apikey domain.
type APIKeyRepository interface {
	FindSecret(ctx context.Context, id, projectID uuid.UUID) (keyHash string, encryptedSecret []byte, err error)
	Create(ctx context.Context, key *model.APIKey) (*model.APIKey, error)
	FindByID(ctx context.Context, id, projectID uuid.UUID) (*model.APIKey, error)
	FindByKeyHash(ctx context.Context, keyHash string) (*model.APIKey, error)
	FindAllByProject(ctx context.Context, projectID uuid.UUID, params ListParams) ([]*model.APIKey, error)
	Update(ctx context.Context, id, projectID uuid.UUID, name, description string, permissions, allowedDomains, allowedIPs []string, expiresAt *time.Time) (*model.APIKey, error)
	Rotate(ctx context.Context, id, projectID uuid.UUID, keyPrefix, keyHash string, encryptedSecret ...[]byte) (*model.APIKey, error)
	SetActive(ctx context.Context, id, projectID uuid.UUID, isActive bool) (*model.APIKey, error)
	Delete(ctx context.Context, id, projectID uuid.UUID) error
	UpdateLastUsed(ctx context.Context, id uuid.UUID) error
}

type apiKeyRepository struct {
	db *database.DB
}

// NewAPIKeyRepository constructs a PostgreSQL-backed APIKeyRepository.
func NewAPIKeyRepository(db *database.DB) APIKeyRepository {
	return &apiKeyRepository{db: db}
}

// selectColumns is used in plain SELECT queries (with ak/a table aliases).
const selectColumns = `
	ak.id, ak.project_id, ak.name, ak.description, ak.created_by,
	ak.key_prefix, ak.key_hash,
	ak.permissions, ak.allowed_domains, ak.allowed_ips,
	ak.last_used_at, ak.expires_at, ak.is_active,
	ak.created_at, ak.updated_at,
	COALESCE(a.full_name, '') AS created_by_name,
	ak.trusted_server
`

// fromJoin is the FROM + JOIN clause used in SELECT queries.
const fromJoin = `
	FROM api_keys ak
	LEFT JOIN admins a ON a.id = ak.created_by
`

// returningCols are the bare column names for use in RETURNING clauses of
// INSERT / UPDATE statements (no table alias — PostgreSQL doesn't allow aliases
// in RETURNING). The result is fed into a CTE which then joins admins.
const returningCols = `
	id, project_id, name, description, created_by, key_prefix, key_hash,
	permissions, allowed_domains, allowed_ips,
	last_used_at, expires_at, is_active,
	created_at, updated_at, trusted_server
`

// cteSelect is the SELECT list used inside CTEs after a mutation, joining with
// admins to fetch the creator's full_name.
const cteSelect = `
	r.id, r.project_id, r.name, r.description, r.created_by,
	r.key_prefix, r.key_hash,
	r.permissions, r.allowed_domains, r.allowed_ips,
	r.last_used_at, r.expires_at, r.is_active,
	r.created_at, r.updated_at,
	COALESCE(a.full_name, '') AS created_by_name,
	r.trusted_server
`

// scanWithExtra appends extra destinations after the 16 standard columns.
type scanWithExtra struct {
	row   interface{ Scan(...interface{}) error }
	extra *bool
}

func (s scanWithExtra) Scan(dest ...interface{}) error {
	return s.row.Scan(append(dest, s.extra)...)
}

// scanAPIKey scans a result row into a model.APIKey.
// It expects exactly 16 columns in this order:
// id, project_id, name, description, created_by, key_prefix, key_hash,
// permissions, allowed_domains, allowed_ips, last_used_at, expires_at,
// is_active, created_at, updated_at, created_by_name
func scanAPIKey(row interface{ Scan(...interface{}) error }) (*model.APIKey, error) {
	k := &model.APIKey{}
	var (
		permJSON    []byte
		domainsJSON []byte
		ipsJSON     []byte
	)
	err := row.Scan(
		&k.ID, &k.ProjectID, &k.Name, &k.Description, &k.CreatedBy,
		&k.KeyPrefix, &k.KeyHash,
		&permJSON, &domainsJSON, &ipsJSON,
		&k.LastUsedAt, &k.ExpiresAt, &k.IsActive,
		&k.CreatedAt, &k.UpdatedAt,
		&k.CreatedByName,
		&k.TrustedServer,
	)
	if err != nil {
		return nil, err
	}

	// Unmarshal JSONB arrays — default to empty slice on null / empty bytes.
	if len(permJSON) > 0 {
		_ = json.Unmarshal(permJSON, &k.Permissions)
	}
	// Allowlists fail closed: a corrupt stored list must never be read as
	// "empty = unrestricted".
	if len(domainsJSON) > 0 {
		if err := json.Unmarshal(domainsJSON, &k.AllowedDomains); err != nil {
			return nil, fmt.Errorf("api key %s: corrupt allowed_domains: %w", k.ID, err)
		}
	}
	if len(ipsJSON) > 0 {
		if err := json.Unmarshal(ipsJSON, &k.AllowedIPs); err != nil {
			return nil, fmt.Errorf("api key %s: corrupt allowed_ips: %w", k.ID, err)
		}
	}
	if k.Permissions == nil {
		k.Permissions = []string{}
	}
	if k.AllowedDomains == nil {
		k.AllowedDomains = []string{}
	}
	if k.AllowedIPs == nil {
		k.AllowedIPs = []string{}
	}
	return k, nil
}

// marshalJSON marshals a string slice to a JSON string suitable for JSONB.
func marshalJSON(v []string) string {
	if v == nil {
		return "[]"
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// mapPgError converts PostgreSQL constraint errors to domain errors.
func mapPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.ConstraintName {
		case "api_keys_key_hash_unique":
			return apiKeyErrors.ErrKeyHashConflict
		}
	}
	return err
}

// ── CRUD ──────────────────────────────────────────────────────────────────────

// Create inserts a new API key and returns the full record including creator name.
// Uses a CTE so that the RETURNING row can be joined with admins.
func (r *apiKeyRepository) Create(ctx context.Context, k *model.APIKey) (*model.APIKey, error) {
	query := `
		WITH result AS (
			INSERT INTO api_keys (
				id, project_id, name, description, created_by,
				key_prefix, key_hash,
				permissions, allowed_domains, allowed_ips,
				last_used_at, expires_at, is_active,
				created_at, updated_at, encrypted_secret, trusted_server
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8::jsonb,$9::jsonb,$10::jsonb,$11,$12,$13,$14,$15,$16,$17)
			RETURNING ` + returningCols + `
		)
		SELECT ` + cteSelect + `
		FROM result r
		LEFT JOIN admins a ON a.id = r.created_by
	`

	row := r.db.QueryRowContext(ctx, query,
		k.ID, k.ProjectID, k.Name, k.Description, k.CreatedBy,
		k.KeyPrefix, k.KeyHash,
		marshalJSON(k.Permissions), marshalJSON(k.AllowedDomains), marshalJSON(k.AllowedIPs),
		k.LastUsedAt, k.ExpiresAt, k.IsActive,
		k.CreatedAt, k.UpdatedAt, k.EncryptedSecret, k.TrustedServer,
	)

	created, err := scanAPIKey(row)
	if err != nil {
		return nil, fmt.Errorf("repository.Create: %w", mapPgError(err))
	}
	return created, nil
}

// FindByID retrieves a single API key scoped to a project.
func (r *apiKeyRepository) FindByID(ctx context.Context, id, projectID uuid.UUID) (*model.APIKey, error) {
	query := `SELECT ` + selectColumns + fromJoin + `WHERE ak.id = $1 AND ak.project_id = $2`
	k, err := scanAPIKey(r.db.QueryRowContext(ctx, query, id, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("repository.FindByID: %w", err)
	}
	return k, nil
}

// FindAllByProject returns all API keys for a project with optional filtering.
func (r *apiKeyRepository) FindAllByProject(ctx context.Context, projectID uuid.UUID, params ListParams) ([]*model.APIKey, error) {
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, fmt.Sprintf("ak.project_id = $%d", argIdx))
	args = append(args, projectID)
	argIdx++

	// Environment filter via key_prefix. Keys issued before the superso_ prefix
	// keep their stored sp_ prefix and stay filterable.
	var prefixes []string
	switch params.Env {
	case "development":
		prefixes = []string{"superso_dev_", "sp_test_"}
	case "production":
		prefixes = []string{"superso_live_", "sp_live_"}
	}
	if len(prefixes) == 2 {
		conditions = append(conditions, fmt.Sprintf("ak.key_prefix IN ($%d, $%d)", argIdx, argIdx+1))
		args = append(args, prefixes[0], prefixes[1])
		argIdx += 2
	}

	// Status filter
	switch params.Status {
	case "active":
		conditions = append(conditions, "ak.is_active = TRUE AND (ak.expires_at IS NULL OR ak.expires_at > NOW())")
	case "disabled":
		conditions = append(conditions, "ak.is_active = FALSE")
	case "expired":
		conditions = append(conditions, "ak.expires_at IS NOT NULL AND ak.expires_at <= NOW()")
	}

	// Search: name, description, key_prefix
	if q := strings.TrimSpace(params.Search); q != "" {
		pattern := "%" + strings.ToLower(q) + "%"
		conditions = append(conditions,
			fmt.Sprintf("(LOWER(ak.name) LIKE $%d OR LOWER(ak.description) LIKE $%d OR LOWER(ak.key_prefix) LIKE $%d)",
				argIdx, argIdx, argIdx))
		args = append(args, pattern)
		argIdx++
	}

	where := "WHERE " + strings.Join(conditions, " AND ")

	// Sort
	var orderBy string
	switch params.Sort {
	case "oldest":
		orderBy = "ORDER BY ak.created_at ASC"
	case "recently_used":
		orderBy = "ORDER BY ak.last_used_at DESC NULLS LAST, ak.created_at DESC"
	default: // "newest"
		orderBy = "ORDER BY ak.created_at DESC"
	}

	query := `SELECT ` + selectColumns + fromJoin + where + " " + orderBy

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject: %w", err)
	}
	defer rows.Close()

	var keys []*model.APIKey
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, fmt.Errorf("repository.FindAllByProject scan: %w", err)
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository.FindAllByProject rows: %w", err)
	}
	return keys, nil
}

// Update modifies editable fields of an API key and returns the updated record.
func (r *apiKeyRepository) Update(
	ctx context.Context,
	id, projectID uuid.UUID,
	name, description string,
	permissions, allowedDomains, allowedIPs []string,
	expiresAt *time.Time,
) (*model.APIKey, error) {
	query := `
		WITH result AS (
			UPDATE api_keys
			SET name            = $1,
			    description     = $2,
			    permissions     = $3::jsonb,
			    allowed_domains = $4::jsonb,
			    allowed_ips     = $5::jsonb,
			    expires_at      = $6,
			    updated_at      = $7
			WHERE id = $8 AND project_id = $9 AND NOT trusted_server
			RETURNING ` + returningCols + `
		)
		SELECT ` + cteSelect + `
		FROM result r
		LEFT JOIN admins a ON a.id = r.created_by
	`

	row := r.db.QueryRowContext(ctx, query,
		name, description,
		marshalJSON(permissions), marshalJSON(allowedDomains), marshalJSON(allowedIPs),
		expiresAt, time.Now().UTC(),
		id, projectID,
	)

	k, err := scanAPIKey(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("repository.Update: %w", err)
	}
	return k, nil
}

// TrustedServerUpdater is the legacy extension for non-PostgreSQL adapters.
// PostgreSQL uses ConditionalUpdater even for ordinary edits.
type TrustedServerUpdater interface {
	UpdateWithTrusted(ctx context.Context, id, projectID uuid.UUID, name, description string,
		permissions, allowedDomains, allowedIPs []string, expiresAt *time.Time, trustedServer bool) (*model.APIKey, error)
}

// ConditionalUpdater binds edits to the observed state. An untrusted metadata
// edit must never remove IP restrictions from a concurrently promoted key.
type ConditionalUpdater interface {
	CompareAndUpdate(ctx context.Context, observed model.APIKey, edited model.APIKey) (*model.APIKey, error)
}

var _ ConditionalUpdater = (*apiKeyRepository)(nil)

func (r *apiKeyRepository) CompareAndUpdate(ctx context.Context, observed model.APIKey, edited model.APIKey) (*model.APIKey, error) {
	query := `
		WITH result AS (
			UPDATE api_keys
			SET name            = $1,
			    description     = $2,
			    permissions     = $3::jsonb,
			    allowed_domains = $4::jsonb,
			    allowed_ips     = $5::jsonb,
			    expires_at      = $6,
			    updated_at      = $7,
			    trusted_server  = $10
			WHERE id = $8 AND project_id = $9 AND trusted_server = $11 AND updated_at = $12
			RETURNING ` + returningCols + `
		)
		SELECT ` + cteSelect + `
		FROM result r
		LEFT JOIN admins a ON a.id = r.created_by
	`

	row := r.db.QueryRowContext(ctx, query,
		edited.Name, edited.Description,
		marshalJSON(edited.Permissions), marshalJSON(edited.AllowedDomains), marshalJSON(edited.AllowedIPs),
		edited.ExpiresAt, time.Now().UTC(),
		observed.ID, observed.ProjectID, edited.TrustedServer, observed.TrustedServer, observed.UpdatedAt,
	)

	k, err := scanAPIKey(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrKeyEditConflict
		}
		return nil, fmt.Errorf("repository.CompareAndUpdate: %w", err)
	}
	return k, nil
}

// Rotate replaces the key_hash (and prefix) for an existing API key.
func (r *apiKeyRepository) Rotate(ctx context.Context, id, projectID uuid.UUID, keyPrefix, keyHash string, encryptedSecret ...[]byte) (*model.APIKey, error) {
	var encrypted []byte
	if len(encryptedSecret) > 0 {
		encrypted = encryptedSecret[0]
	}
	query := `
		WITH result AS (
			UPDATE api_keys
			SET key_prefix = $1,
			    key_hash   = $2,
			    updated_at = $3,
                encrypted_secret = $6
			WHERE id = $4 AND project_id = $5
			RETURNING ` + returningCols + `
		)
		SELECT ` + cteSelect + `
		FROM result r
		LEFT JOIN admins a ON a.id = r.created_by
	`

	row := r.db.QueryRowContext(ctx, query,
		keyPrefix, keyHash, time.Now().UTC(),
		id, projectID, encrypted,
	)

	k, err := scanAPIKey(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("repository.Rotate: %w", mapPgError(err))
	}
	return k, nil
}

// SetActive enables or disables an API key.
func (r *apiKeyRepository) SetActive(ctx context.Context, id, projectID uuid.UUID, isActive bool) (*model.APIKey, error) {
	query := `
		WITH result AS (
			UPDATE api_keys
			SET is_active  = $1,
			    updated_at = $2
			WHERE id = $3 AND project_id = $4
			RETURNING ` + returningCols + `
		)
		SELECT ` + cteSelect + `
		FROM result r
		LEFT JOIN admins a ON a.id = r.created_by
	`

	row := r.db.QueryRowContext(ctx, query,
		isActive, time.Now().UTC(),
		id, projectID,
	)

	k, err := scanAPIKey(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("repository.SetActive: %w", err)
	}
	return k, nil
}

// Delete removes an API key permanently.
func (r *apiKeyRepository) Delete(ctx context.Context, id, projectID uuid.UUID) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM api_keys WHERE id = $1 AND project_id = $2`,
		id, projectID,
	)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return apiKeyErrors.ErrAPIKeyNotFound
	}
	return nil
}

// FindByKeyHash looks up an active API key by its SHA-256 hash.
// Used by the external auth middleware to authenticate incoming requests.
// It also reports whether the owning project is active (status 'active' and
// not archived) in APIKey.ProjectActive, so request authentication can
// reject keys of archived/suspended projects (apikey/policy).
func (r *apiKeyRepository) FindByKeyHash(ctx context.Context, keyHash string) (*model.APIKey, error) {
	query := `SELECT ` + selectColumns + `,
		(p.status = 'active' AND p.is_archived = FALSE) AS project_active
		FROM api_keys ak
		JOIN projects p ON p.id = ak.project_id
		LEFT JOIN admins a ON a.id = ak.created_by
		WHERE ak.key_hash = $1 AND ak.is_active = TRUE`
	var active bool
	k, err := scanAPIKey(scanWithExtra{r.db.QueryRowContext(ctx, query, keyHash), &active})
	if err == nil {
		k.ProjectActive = active
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiKeyErrors.ErrAPIKeyNotFound
		}
		return nil, fmt.Errorf("repository.FindByKeyHash: %w", err)
	}
	return k, nil
}

// UpdateLastUsed stamps the last_used_at timestamp on an API key.
// Called by the authentication middleware after a successful key verification.
func (r *apiKeyRepository) UpdateLastUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE api_keys SET last_used_at = $1 WHERE id = $2`,
		time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("repository.UpdateLastUsed: %w", err)
	}
	return nil
}

// FindSecret is used only by the explicitly authorized Copy operation.
// Reading hash and ciphertext together gives a consistent rotation snapshot.
func (r *apiKeyRepository) FindSecret(ctx context.Context, id, projectID uuid.UUID) (string, []byte, error) {
	var hash string
	var encrypted []byte
	err := r.db.QueryRowContext(ctx, `SELECT key_hash, encrypted_secret FROM api_keys WHERE id=$1 AND project_id=$2`, id, projectID).Scan(&hash, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, apiKeyErrors.ErrAPIKeyNotFound
	}
	if err != nil {
		return "", nil, apiKeyErrors.ErrSecretUnavailable
	}
	return hash, encrypted, nil
}
