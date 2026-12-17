// Package repository provides PostgreSQL-backed storage for the database module.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/authz"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

// CollectionRepository manages collection metadata records.
type CollectionRepository interface {
	// Upsert creates or updates the collection metadata row for a given path.
	Upsert(ctx context.Context, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error)
	// Get returns a collection by exact path.
	Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error)
	// List returns all top-level (or child of parentPath) collections.
	List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error)
	// Delete soft-deletes a collection and all its subcollections.
	Delete(ctx context.Context, projectID uuid.UUID, path string) error
	// PurgeOwned permanently removes a collection tree after checking dashboard ownership and confirmation.
	PurgeOwned(ctx context.Context, projectID, developerID uuid.UUID, path, confirmationName string) error
	// UpdateCounts recalculates document_count and size_bytes for a collection.
	UpdateCounts(ctx context.Context, projectID uuid.UUID, path string) error
	// CountAll returns the total number of active collections for a project.
	CountAll(ctx context.Context, projectID uuid.UUID) (int64, error)
}

type CollectionMutationRecorder func(context.Context, *sql.Tx, uuid.UUID, func() error) error

// LegacyCollectionRepository is the compound legacy transaction boundary.
// Tx writes never record recursively; public wrappers use the injected recorder.
type LegacyCollectionRepository interface {
	CollectionRepository
	InProjectTx(context.Context, uuid.UUID, func(*sql.Tx) error) error
	RecordMutationTx(context.Context, *sql.Tx, uuid.UUID, string, string, func() error) error
	UpsertTx(context.Context, *sql.Tx, uuid.UUID, string, string, *string) (*model.Collection, error)
	DeleteTx(context.Context, *sql.Tx, uuid.UUID, string) error
	PurgeOwnedTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, string, string) error
	SetMutationRecorder(CollectionMutationRecorder)
}
type collectionRepository struct {
	db       *database.DB
	hooksMu  sync.RWMutex
	recorder CollectionMutationRecorder
}

func (r *collectionRepository) SetMutationRecorder(fn CollectionMutationRecorder) {
	r.hooksMu.Lock()
	defer r.hooksMu.Unlock()
	r.recorder = fn
}
func (r *collectionRepository) InProjectTx(ctx context.Context, p uuid.UUID, fn func(*sql.Tx) error) error {
	tx, e := r.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func (r *collectionRepository) RecordMutationTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, action, path string, apply func() error) error {
	actor := ""
	if details, ok := authz.MutationDetails(ctx); ok {
		actor = details.Actor
	}
	ctx = authz.WithMutationDetails(ctx, actor, action, path)
	r.hooksMu.RLock()
	record := r.recorder
	r.hooksMu.RUnlock()
	if record != nil {
		return record(ctx, tx, p, apply)
	}
	return apply()
}

// NewCollectionRepository constructs a PostgreSQL-backed CollectionRepository.
func NewCollectionRepository(db *database.DB) CollectionRepository {
	return &collectionRepository{db: db}
}

func (r *collectionRepository) Upsert(ctx context.Context, p uuid.UUID, path, name string, parent *string) (out *model.Collection, err error) {
	err = r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		// Frequent implicit document metadata upserts do not scan/configure history
		// when the identity is already identical. Runtime guards still run in Tx.
		current, e := r.GetManagedTx(ctx, tx, p, path)
		if e == nil && !current.IsDeleted && !current.ManagedTombstone && current.Name == name && sameParent(current.ParentPath, parent) {
			out, e = r.UpsertTx(ctx, tx, p, path, name, parent)
			return e
		}
		if e != nil && !errors.Is(e, dbErrors.ErrCollectionNotFound) {
			return e
		}
		return r.RecordMutationTx(ctx, tx, p, "collections.upsert", path, func() error { var e error; out, e = r.UpsertTx(ctx, tx, p, path, name, parent); return e })
	})
	return
}
func (r *collectionRepository) UpsertTx(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, path, name string, parentPath *string) (*model.Collection, error) {
	if e := LockRuleProject(ctx, tx, projectID); e != nil {
		return nil, e
	}
	if err := r.GuardTx(ctx, tx, projectID, path); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	id := uuid.New()

	_, err := tx.ExecContext(ctx, `
		INSERT INTO db_collections (id, project_id, path, name, parent_path, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (project_id, path) DO UPDATE
		  SET name = EXCLUDED.name,
		      parent_path = EXCLUDED.parent_path,
		      is_deleted = FALSE,
          managed_revision = db_collections.managed_revision + CASE WHEN db_collections.name IS DISTINCT FROM EXCLUDED.name OR db_collections.parent_path IS DISTINCT FROM EXCLUDED.parent_path OR db_collections.is_deleted THEN 1 ELSE 0 END,
		      updated_at = $7`,
		id, projectID, path, name, parentPath, now, now,
	)
	if err != nil {
		return nil, mapCollectionGuardError(fmt.Errorf("collectionRepository.Upsert: %w", err))
	}
	return r.GetManagedTx(ctx, tx, projectID, path)
}

func (r *collectionRepository) Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Collection, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at, is_managed, managed_revision, managed_tombstone, managed_delete_root
		FROM db_collections
		WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE AND NOT superso_collection_tombstoned(project_id,path)`,
		projectID, path,
	)
	return r.scan(row)
}

func (r *collectionRepository) List(ctx context.Context, projectID uuid.UUID, parentPath *string) ([]*model.Collection, error) {
	var rows *sql.Rows
	var err error

	if parentPath == nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at, is_managed, managed_revision, managed_tombstone, managed_delete_root
			FROM db_collections
			WHERE project_id = $1 AND parent_path IS NULL AND is_deleted = FALSE AND NOT superso_collection_tombstoned(project_id,path)
			ORDER BY name ASC`,
			projectID,
		)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, project_id, path, name, parent_path, document_count, size_bytes, is_deleted, created_at, updated_at, is_managed, managed_revision, managed_tombstone, managed_delete_root
			FROM db_collections
			WHERE project_id = $1 AND parent_path = $2 AND is_deleted = FALSE AND NOT superso_collection_tombstoned(project_id,path)
			ORDER BY name ASC`,
			projectID, *parentPath,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("collectionRepository.List: %w", err)
	}
	defer rows.Close()

	var out []*model.Collection
	for rows.Next() {
		c, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *collectionRepository) Delete(ctx context.Context, p uuid.UUID, path string) error {
	return r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		return r.RecordMutationTx(ctx, tx, p, "collections.delete", path, func() error { return r.DeleteTx(ctx, tx, p, path) })
	})
}
func (r *collectionRepository) DeleteTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) error {
	if e := LockRuleProject(ctx, tx, p); e != nil {
		return e
	}
	if e := r.GuardTx(ctx, tx, p, path); e != nil {
		return NormalizeCollectionError(e)
	}
	_, e := tx.ExecContext(ctx, `UPDATE db_collections SET is_deleted=TRUE,managed_revision=managed_revision+CASE WHEN NOT is_deleted THEN 1 ELSE 0 END,updated_at=NOW() WHERE project_id=$1 AND (path=$2 OR left(path,length($2)+1)=$2||'/')`, p, path)
	return NormalizeCollectionError(e)
}

func (r *collectionRepository) UpdateCounts(ctx context.Context, projectID uuid.UUID, path string) error {
	return updateCollectionCounts(ctx, r.db, projectID, path)
}

// UpdateCollectionCountsTx refreshes metadata using the same canonical aggregate
// as ordinary count refresh, without leaving the caller's adoption transaction.
func UpdateCollectionCountsTx(ctx context.Context, tx *sql.Tx, projectID uuid.UUID, path string) error {
	return updateCollectionCounts(ctx, tx, projectID, path)
}
func updateCollectionCounts(ctx context.Context, writer interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
}, projectID uuid.UUID, path string) error {
	_, err := writer.ExecContext(ctx, `
		UPDATE db_collections c
		SET document_count = (
		    SELECT COUNT(*) FROM db_documents
		    WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE
		),
		size_bytes = (
		    SELECT COALESCE(SUM(size_bytes), 0) FROM db_documents
		    WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE
		),
		updated_at = NOW()
		WHERE c.project_id = $1 AND c.path = $2`,
		projectID, path,
	)
	return err
}

func (r *collectionRepository) CountAll(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_collections WHERE project_id = $1 AND is_deleted = FALSE AND NOT superso_collection_tombstoned(project_id,path)`,
		projectID,
	).Scan(&n)
	return n, err
}

// ── scanners ──────────────────────────────────────────────────────────────────

func (r *collectionRepository) scan(row *sql.Row) (*model.Collection, error) {
	c := &model.Collection{}
	var parentPath, deleteRoot sql.NullString
	err := row.Scan(
		&c.ID, &c.ProjectID, &c.Path, &c.Name,
		&parentPath, &c.DocumentCount, &c.SizeBytes,
		&c.IsDeleted, &c.CreatedAt, &c.UpdatedAt, &c.IsManaged, &c.ManagedRevision, &c.ManagedTombstone, &deleteRoot,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrCollectionNotFound
		}
		return nil, fmt.Errorf("collectionRepository.scan: %w", err)
	}
	if parentPath.Valid {
		c.ParentPath = &parentPath.String
	}
	if deleteRoot.Valid {
		c.ManagedDeleteRoot = &deleteRoot.String
	}
	return c, nil
}

func (r *collectionRepository) scanRow(rows *sql.Rows) (*model.Collection, error) {
	c := &model.Collection{}
	var parentPath, deleteRoot sql.NullString
	err := rows.Scan(
		&c.ID, &c.ProjectID, &c.Path, &c.Name,
		&parentPath, &c.DocumentCount, &c.SizeBytes,
		&c.IsDeleted, &c.CreatedAt, &c.UpdatedAt, &c.IsManaged, &c.ManagedRevision, &c.ManagedTombstone, &deleteRoot,
	)
	if err != nil {
		return nil, fmt.Errorf("collectionRepository.scanRow: %w", err)
	}
	if parentPath.Valid {
		c.ParentPath = &parentPath.String
	}
	if deleteRoot.Valid {
		c.ManagedDeleteRoot = &deleteRoot.String
	}
	return c, nil
}

// ManagedCollectionRepository is the authoritative storage/guard boundary for
// approved management transactions. Ordinary metadata soft-delete stays separate.
type ManagedCollectionRepository interface {
	CollectionRepository
	Guard(context.Context, uuid.UUID, string) error
	GuardTx(context.Context, *sql.Tx, uuid.UUID, string) error
	GetManagedTx(context.Context, *sql.Tx, uuid.UUID, string) (*model.Collection, error)
	ProvisionTx(context.Context, *sql.Tx, uuid.UUID, string, string, *string, *int64) (*model.Collection, bool, error)
	MarkTombstoneTx(context.Context, *sql.Tx, uuid.UUID, string, int64, string) (*model.Collection, error)
	RestoreManagedTx(context.Context, *sql.Tx, uuid.UUID, string, int64) ([]*model.Collection, error)
}

func (r *collectionRepository) Guard(ctx context.Context, p uuid.UUID, path string) error {
	_, err := r.db.ExecContext(ctx, `SELECT superso_assert_collection_active($1,$2)`, p, path)
	return NormalizeCollectionError(err)
}

// GuardCollectionTx rechecks managed state inside the caller's graph
// transaction. Rule initialization uses this same authoritative fence.
func GuardCollectionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) error {
	_, err := tx.ExecContext(ctx, `SELECT superso_assert_collection_active($1,$2)`, p, path)
	return NormalizeCollectionError(err)
}
func (r *collectionRepository) GuardTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) error {
	return GuardCollectionTx(ctx, tx, p, path)
}
func bumpCollectionFenceTx(ctx context.Context, tx *sql.Tx, p uuid.UUID) error {
	result, err := tx.ExecContext(ctx, `UPDATE db_collection_project_fences SET version=version+1 WHERE project_id=$1`, p)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("collection state fence unavailable")
	}
	return nil
}
func (r *collectionRepository) GetManagedTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) (*model.Collection, error) {
	return r.scan(tx.QueryRowContext(ctx, `SELECT id,project_id,path,name,parent_path,document_count,size_bytes,is_deleted,created_at,updated_at,is_managed,managed_revision,managed_tombstone,managed_delete_root FROM db_collections WHERE project_id=$1 AND path=$2`, p, path))
}
func (r *collectionRepository) ProvisionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path, name string, parent *string, expected *int64) (*model.Collection, bool, error) {
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return nil, false, err
	}
	if err := r.GuardTx(ctx, tx, p, path); err != nil {
		return nil, false, err
	}
	current, err := r.GetManagedTx(ctx, tx, p, path)
	if err == nil {
		if expected != nil && current.ManagedRevision != *expected {
			return nil, false, model.ErrCollectionVersionConflict
		}
		if current.IsDeleted || current.ManagedTombstone || current.Name != name || !sameParent(current.ParentPath, parent) {
			return nil, false, dbErrors.ErrCollectionExists
		}
		return current, false, nil
	}
	if !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		return nil, false, err
	}
	if expected != nil && *expected != 0 {
		return nil, false, model.ErrCollectionVersionConflict
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return nil, false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO db_collections(id,project_id,path,name,parent_path,is_managed) VALUES($1,$2,$3,$4,$5,TRUE)`, ManagedCollectionID(p, path), p, path, name, parent)
	if err != nil {
		return nil, false, mapCollectionGuardError(err)
	}
	out, err := r.GetManagedTx(ctx, tx, p, path)
	return out, true, err
}

// ManagedCollectionID gives approved declarative plans stable references across
// validation savepoint rollback and application. Existing rows keep their IDs;
// ordinary implicit runtime collection creation remains unchanged. IDs convey no
// authority and every resource lookup must still include the project predicate.
func ManagedCollectionID(project uuid.UUID, path string) uuid.UUID {
	return uuid.NewSHA1(project, []byte("superso:managed-collection:v1:"+path))
}
func sameParent(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
func (r *collectionRepository) MarkTombstoneTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, expected int64, confirmation string) (*model.Collection, error) {
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	current, err := r.GetManagedTx(ctx, tx, p, path)
	if err != nil {
		return nil, err
	}
	if current.ManagedRevision != expected {
		return nil, model.ErrCollectionVersionConflict
	}
	if current.IsDeleted {
		return nil, dbErrors.ErrCollectionNotFound
	}
	if current.Name != confirmation || confirmation == "" {
		return nil, &dbErrors.DatabaseError{Code: "COLLECTION_CONFIRMATION_REQUIRED", Message: "type the exact collection name", StatusCode: 400}
	}
	if current.ManagedTombstone {
		return nil, model.ErrCollectionDependency
	}
	if err = r.GuardTx(ctx, tx, p, path); err != nil {
		return nil, err
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE db_collections SET is_managed=TRUE,managed_tombstone=TRUE,managed_delete_root=$2,managed_revision=managed_revision+1,updated_at=NOW() WHERE project_id=$1 AND NOT managed_tombstone AND (path=$2 OR left(path,length($2)+1)=$2||'/')`, p, path)
	if err != nil {
		return nil, err
	}
	return r.GetManagedTx(ctx, tx, p, path)
}
func (r *collectionRepository) RestoreManagedTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, expected int64) ([]*model.Collection, error) {
	if err := LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	current, err := r.GetManagedTx(ctx, tx, p, path)
	if err != nil {
		return nil, err
	}
	if current.ManagedRevision != expected {
		return nil, model.ErrCollectionVersionConflict
	}
	if !current.ManagedTombstone || current.ManagedDeleteRoot == nil || *current.ManagedDeleteRoot != path {
		return nil, model.ErrCollectionDependency
	}
	var blocked bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_collections WHERE project_id=$1 AND managed_tombstone AND path<>$2 AND left($2,length(path)+1)=path||'/')`, p, path).Scan(&blocked)
	if err != nil {
		return nil, err
	}
	if blocked {
		return nil, model.ErrCollectionDependency
	}
	if err = bumpCollectionFenceTx(ctx, tx, p); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `UPDATE db_collections SET managed_tombstone=FALSE,managed_delete_root=NULL,managed_revision=managed_revision+1,updated_at=NOW() WHERE project_id=$1 AND managed_tombstone AND managed_delete_root=$2 RETURNING id,project_id,path,name,parent_path,document_count,size_bytes,is_deleted,created_at,updated_at,is_managed,managed_revision,managed_tombstone,managed_delete_root`, p, path)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*model.Collection{}
	for rows.Next() {
		c, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Trigger failures contain no application values and map to the same runtime
// not-found response as the preflight guard, closing write-race leakage.
func mapCollectionGuardError(err error) error { return NormalizeCollectionError(err) }

// NormalizeCollectionError preserves existing errors while translating only the
// content-free managed write fence raised by the authoritative PostgreSQL trigger.
func NormalizeCollectionError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "P0001" && pg.Message == "COLLECTION_MANAGED_TOMBSTONE" {
		return dbErrors.ErrCollectionNotFound
	}
	return err
}
