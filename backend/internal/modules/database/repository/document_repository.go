package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

// DocumentRepository manages document CRUD and history.
type DocumentRepository interface {
	// Create inserts a new document. Returns ErrDocumentExists if docID is already taken.
	Create(ctx context.Context, doc *model.Document) (*model.Document, error)
	// Get returns a single document by path.
	Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error)
	// GetAny returns a document by path, including a soft-deleted one.
	GetAny(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error)
	// GetByID returns a document by its internal UUID.
	GetByID(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Document, error)
	// Update performs a full data replacement, bumping the version counter.
	Update(ctx context.Context, projectID uuid.UUID, path string, data map[string]interface{}, updatedBy *string) (*model.Document, error)
	// Patch merges the given fields into the document's existing data.
	Patch(ctx context.Context, projectID uuid.UUID, path string, patch map[string]interface{}, updatedBy *string) (*model.Document, error)
	// SoftDelete marks a document as deleted without removing the row.
	SoftDelete(ctx context.Context, projectID uuid.UUID, path string, deletedBy *string) error
	// Restore un-deletes a soft-deleted document.
	Restore(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error)
	// HardDelete permanently removes a document and its history.
	HardDelete(ctx context.Context, projectID uuid.UUID, path string) error
	// List returns a page of documents in a collection (ordered by created_at DESC).
	List(ctx context.Context, projectID uuid.UUID, collection string, limit, offset int) ([]*model.Document, int64, error)
	// CountAll returns total active document count for a project.
	CountAll(ctx context.Context, projectID uuid.UUID) (int64, error)
	// SumSizeBytes returns total storage used by active documents.
	SumSizeBytes(ctx context.Context, projectID uuid.UUID) (int64, error)

	// History
	AddHistory(ctx context.Context, h *model.DocumentHistory) error
	ListHistory(ctx context.Context, projectID uuid.UUID, documentID uuid.UUID, limit int) ([]*model.DocumentHistory, error)
	GetHistoryVersion(ctx context.Context, projectID uuid.UUID, documentID uuid.UUID, version int64) (*model.DocumentHistory, error)
}

type documentRepository struct{ db *database.DB }

// NewDocumentRepository constructs a PostgreSQL-backed DocumentRepository.
func NewDocumentRepository(db *database.DB) DocumentRepository {
	return &documentRepository{db: db}
}

// TransactionalDocumentCreateRepository reuses the exact native insert/error
// mapping in a caller-owned transaction. It performs no collection provisioning.
type TransactionalDocumentCreateRepository interface {
	DocumentRepository
	CreateTx(context.Context, *sql.Tx, *model.Document) (*model.Document, error)
}

func (r *documentRepository) CreateTx(ctx context.Context, tx *sql.Tx, doc *model.Document) (*model.Document, error) {
	return r.create(ctx, tx, doc)
}
func (r *documentRepository) Create(ctx context.Context, doc *model.Document) (*model.Document, error) {
	return r.create(ctx, r.db, doc)
}
func (r *documentRepository) create(ctx context.Context, executor documentExecutor, doc *model.Document) (*model.Document, error) {
	dataJSON, err := json.Marshal(doc.Data)
	if err != nil {
		return nil, fmt.Errorf("documentRepository.Create marshal: %w", err)
	}
	sizeBytes := len(dataJSON)

	now := time.Now().UTC()
	if doc.ID == uuid.Nil {
		doc.ID = uuid.New()
	}
	doc.CreatedAt = now
	doc.UpdatedAt = now
	doc.SizeBytes = sizeBytes
	doc.Version = 1

	_, err = executor.ExecContext(ctx, `
		INSERT INTO db_documents
		  (id, project_id, collection, doc_id, path, data, version, size_bytes,
		   is_deleted, created_by, updated_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,FALSE,$9,$10,$11,$12)`,
		doc.ID, doc.ProjectID, doc.Collection, doc.DocID, doc.Path,
		dataJSON, doc.Version, sizeBytes,
		doc.CreatedBy, doc.UpdatedBy, now, now,
	)
	if err != nil {
		if mapped := NormalizeIndexWriteError(err); mapped != err {
			return nil, mapped
		}
		if isUniqueViolation(err) {
			return nil, dbErrors.ErrDocumentExists
		}
		return nil, fmt.Errorf("documentRepository.Create: %w", err)
	}
	return doc, nil
}

func (r *documentRepository) Get(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, collection, doc_id, path, data, version, size_bytes,
		       is_deleted, deleted_at, created_by, updated_by, created_at, updated_at
		FROM db_documents
		WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE`,
		projectID, path,
	)
	return r.scan(row)
}

// GetAny returns a document by path, including a soft-deleted one
// (authorization of restore, ARCH-08).
func (r *documentRepository) GetAny(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, collection, doc_id, path, data, version, size_bytes,
		       is_deleted, deleted_at, created_by, updated_by, created_at, updated_at
		FROM db_documents
		WHERE project_id = $1 AND path = $2`,
		projectID, path,
	)
	return r.scan(row)
}

func (r *documentRepository) GetByID(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Document, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, collection, doc_id, path, data, version, size_bytes,
		       is_deleted, deleted_at, created_by, updated_by, created_at, updated_at
		FROM db_documents
		WHERE project_id = $1 AND id = $2`,
		projectID, id,
	)
	return r.scan(row)
}

func (r *documentRepository) Update(ctx context.Context, projectID uuid.UUID, path string, data map[string]interface{}, updatedBy *string) (*model.Document, error) {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("documentRepository.Update marshal: %w", err)
	}
	now := time.Now().UTC()

	row := r.db.QueryRowContext(ctx, `
		UPDATE db_documents
		SET data = $3, version = version + 1, size_bytes = $4,
		    updated_by = $5, updated_at = $6
		WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE
		RETURNING id, project_id, collection, doc_id, path, data, version, size_bytes,
		          is_deleted, deleted_at, created_by, updated_by, created_at, updated_at`,
		projectID, path, dataJSON, len(dataJSON), updatedBy, now,
	)
	doc, err := r.scan(row)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (r *documentRepository) Patch(ctx context.Context, projectID uuid.UUID, path string, patch map[string]interface{}, updatedBy *string) (*model.Document, error) {
	patchJSON, err := json.Marshal(patch)
	if err != nil {
		return nil, fmt.Errorf("documentRepository.Patch marshal: %w", err)
	}
	now := time.Now().UTC()

	// PostgreSQL JSONB merge: existing data || patch (patch keys override existing)
	row := r.db.QueryRowContext(ctx, `
		UPDATE db_documents
		SET data = data || $3::jsonb,
		    version = version + 1,
		    size_bytes = length((data || $3::jsonb)::text),
		    updated_by = $4, updated_at = $5
		WHERE project_id = $1 AND path = $2 AND is_deleted = FALSE
		RETURNING id, project_id, collection, doc_id, path, data, version, size_bytes,
		          is_deleted, deleted_at, created_by, updated_by, created_at, updated_at`,
		projectID, path, patchJSON, updatedBy, now,
	)
	return r.scan(row)
}

func (r *documentRepository) SoftDelete(ctx context.Context, projectID uuid.UUID, path string, deletedBy *string) error {
	_, err := r.softDelete(ctx, r.db, projectID, path, deletedBy, nil, 0)
	return err
}
func (r *documentRepository) Restore(ctx context.Context, projectID uuid.UUID, path string) (*model.Document, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE db_documents
		SET is_deleted = FALSE, deleted_at = NULL, updated_at = NOW()
		WHERE project_id = $1 AND path = $2 AND is_deleted = TRUE
		RETURNING id, project_id, collection, doc_id, path, data, version, size_bytes,
		          is_deleted, deleted_at, created_by, updated_by, created_at, updated_at`,
		projectID, path,
	)
	return r.scan(row)
}

func (r *documentRepository) HardDelete(ctx context.Context, projectID uuid.UUID, path string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM db_documents WHERE project_id = $1 AND path = $2`,
		projectID, path,
	)
	return err
}

func (r *documentRepository) List(ctx context.Context, projectID uuid.UUID, collection string, limit, offset int) ([]*model.Document, int64, error) {
	if limit <= 0 {
		limit = 50
	}

	var total int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_documents WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE`,
		projectID, collection,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, collection, doc_id, path, data, version, size_bytes,
		       is_deleted, deleted_at, created_by, updated_by, created_at, updated_at
		FROM db_documents
		WHERE project_id = $1 AND collection = $2 AND is_deleted = FALSE
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`,
		projectID, collection, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("documentRepository.List: %w", err)
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		d, err := r.scanRows(rows)
		if err != nil {
			return nil, 0, err
		}
		docs = append(docs, d)
	}
	return docs, total, rows.Err()
}

func (r *documentRepository) CountAll(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM db_documents WHERE project_id = $1 AND is_deleted = FALSE`,
		projectID,
	).Scan(&n)
	return n, err
}

func (r *documentRepository) SumSizeBytes(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size_bytes), 0) FROM db_documents WHERE project_id = $1 AND is_deleted = FALSE`,
		projectID,
	).Scan(&n)
	return n, err
}

// ── History ───────────────────────────────────────────────────────────────────

func (r *documentRepository) AddHistory(ctx context.Context, h *model.DocumentHistory) error {
	return r.addHistory(ctx, r.db, h)
}
func (r *documentRepository) addHistory(ctx context.Context, executor documentExecutor, h *model.DocumentHistory) error {
	dataJSON, err := json.Marshal(h.Data)
	if err != nil {
		return err
	}
	h.ID = uuid.New()
	h.CreatedAt = time.Now().UTC()

	_, err = executor.ExecContext(ctx, `
		INSERT INTO db_document_history
		  (id, project_id, document_id, document_path, version, operation, data, changed_by, changed_by_type, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		h.ID, h.ProjectID, h.DocumentID, h.DocumentPath,
		h.Version, string(h.Operation), dataJSON,
		h.ChangedBy, string(h.ChangedByType), h.CreatedAt,
	)
	return err
}

func (r *documentRepository) ListHistory(ctx context.Context, projectID uuid.UUID, documentID uuid.UUID, limit int) ([]*model.DocumentHistory, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, document_id, document_path, version, operation, data, changed_by, changed_by_type, created_at
		FROM db_document_history
		WHERE project_id = $1 AND document_id = $2
		ORDER BY version DESC LIMIT $3`,
		projectID, documentID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.DocumentHistory
	for rows.Next() {
		h, err := r.scanHistory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *documentRepository) GetHistoryVersion(ctx context.Context, projectID uuid.UUID, documentID uuid.UUID, version int64) (*model.DocumentHistory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, document_id, document_path, version, operation, data, changed_by, changed_by_type, created_at
		FROM db_document_history
		WHERE project_id = $1 AND document_id = $2 AND version = $3`,
		projectID, documentID, version,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if rows.Next() {
		return r.scanHistory(rows)
	}
	return nil, dbErrors.ErrVersionNotFound
}

// ── scanners ──────────────────────────────────────────────────────────────────

func (r *documentRepository) scan(row *sql.Row) (*model.Document, error) {
	d := &model.Document{}
	var dataJSON []byte
	var deletedAt sql.NullTime
	var createdBy, updatedBy sql.NullString

	err := row.Scan(
		&d.ID, &d.ProjectID, &d.Collection, &d.DocID, &d.Path,
		&dataJSON, &d.Version, &d.SizeBytes,
		&d.IsDeleted, &deletedAt, &createdBy, &updatedBy,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, dbErrors.ErrDocumentNotFound
		}
		return nil, NormalizeIndexWriteError(fmt.Errorf("documentRepository.scan: %w", err))
	}
	if err := json.Unmarshal(dataJSON, &d.Data); err != nil {
		return nil, fmt.Errorf("documentRepository.scan unmarshal: %w", err)
	}
	if deletedAt.Valid {
		t := deletedAt.Time
		d.DeletedAt = &t
	}
	if createdBy.Valid {
		d.CreatedBy = &createdBy.String
	}
	if updatedBy.Valid {
		d.UpdatedBy = &updatedBy.String
	}
	return d, nil
}

func (r *documentRepository) scanRows(rows *sql.Rows) (*model.Document, error) {
	d := &model.Document{}
	var dataJSON []byte
	var deletedAt sql.NullTime
	var createdBy, updatedBy sql.NullString

	err := rows.Scan(
		&d.ID, &d.ProjectID, &d.Collection, &d.DocID, &d.Path,
		&dataJSON, &d.Version, &d.SizeBytes,
		&d.IsDeleted, &deletedAt, &createdBy, &updatedBy,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("documentRepository.scanRows: %w", err)
	}
	if err := json.Unmarshal(dataJSON, &d.Data); err != nil {
		return nil, fmt.Errorf("documentRepository.scanRows unmarshal: %w", err)
	}
	if deletedAt.Valid {
		t := deletedAt.Time
		d.DeletedAt = &t
	}
	if createdBy.Valid {
		d.CreatedBy = &createdBy.String
	}
	if updatedBy.Valid {
		d.UpdatedBy = &updatedBy.String
	}
	return d, nil
}

func (r *documentRepository) scanHistory(rows *sql.Rows) (*model.DocumentHistory, error) {
	h := &model.DocumentHistory{}
	var dataJSON []byte
	var changedBy sql.NullString

	err := rows.Scan(
		&h.ID, &h.ProjectID, &h.DocumentID, &h.DocumentPath,
		&h.Version, &h.Operation, &dataJSON,
		&changedBy, &h.ChangedByType, &h.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("documentRepository.scanHistory: %w", err)
	}
	if err := json.Unmarshal(dataJSON, &h.Data); err != nil {
		return nil, err
	}
	if changedBy.Valid {
		h.ChangedBy = &changedBy.String
	}
	return h, nil
}

// isUniqueViolation returns true when err signals a PostgreSQL unique-constraint error.
func isUniqueViolation(err error) bool {
	return err != nil && (containsCode(err, "23505") || containsText(err, "unique") || containsText(err, "duplicate"))
}

func containsCode(err error, code string) bool {
	type pgErr interface{ SQLState() string }
	var pe pgErr
	if errors.As(err, &pe) {
		return pe.SQLState() == code
	}
	return false
}

func containsText(err error, text string) bool {
	if err == nil {
		return false
	}
	return len(err.Error()) > 0 && (err.Error() == text ||
		len(err.Error()) >= len(text) &&
			(err.Error()[:len(text)] == text ||
				err.Error()[len(err.Error())-len(text):] == text ||
				contains(err.Error(), text)))
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsHelper(s, sub))
}

func containsHelper(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
