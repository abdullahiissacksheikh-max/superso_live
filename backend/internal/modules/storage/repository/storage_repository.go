package storagerepository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"github.com/jackc/pgx/v5/pgtype"

	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	storagemodel "superso.io/core/internal/modules/storage/model"
)

// ── pgx-compatible TEXT[] helpers ─────────────────────────────────────────────

type textArray []string

func (a *textArray) Scan(src any) error {
	if src == nil {
		*a = nil
		return nil
	}
	var data []byte
	switch v := src.(type) {
	case string:
		data = []byte(v)
	case []byte:
		data = v
	default:
		return fmt.Errorf("textArray.Scan: unsupported %T", src)
	}
	var values []string
	if err := pgtype.NewMap().Scan(pgtype.TextArrayOID, pgtype.TextFormatCode, data, &values); err != nil {
		return err
	}
	*a = values
	return nil
}
func (a textArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	raw, err := pgtype.NewMap().Encode(pgtype.TextArrayOID, pgtype.TextFormatCode, []string(a), nil)
	return string(raw), err
}

// ── StorageRepository interface ───────────────────────────────────────────────

type StorageRepository interface {
	// Buckets
	CreateBucket(ctx context.Context, b *storagemodel.Bucket) (*storagemodel.Bucket, error)
	GetBucketByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Bucket, error)
	GetBucketByName(ctx context.Context, name string, projectID uuid.UUID) (*storagemodel.Bucket, error)
	ListBuckets(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.Bucket, error)
	UpdateBucket(ctx context.Context, b *storagemodel.Bucket) (*storagemodel.Bucket, error)
	DeleteBucket(ctx context.Context, id, projectID uuid.UUID) error
	IncrementBucketUsage(ctx context.Context, bucketID uuid.UUID, bytes int64, fileDelta int64) error
	ReserveBucketUsage(ctx context.Context, bucketID uuid.UUID, bytes int64) (bool, error)
	ConsumeAccessToken(ctx context.Context, token, clientIP string) (*storagemodel.AccessToken, error)

	// Files
	CreateFile(ctx context.Context, f *storagemodel.File) (*storagemodel.File, error)
	GetFileByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.File, error)
	ListFiles(ctx context.Context, projectID, bucketID uuid.UUID, limit, offset int) ([]*storagemodel.File, int64, error)
	ListRecentFiles(ctx context.Context, projectID uuid.UUID, limit int) ([]*storagemodel.File, error)
	UpdateFile(ctx context.Context, f *storagemodel.File) (*storagemodel.File, error)
	SoftDeleteFile(ctx context.Context, id, projectID uuid.UUID) error
	CountFiles(ctx context.Context, projectID uuid.UUID) (int64, error)
	SumFileSizes(ctx context.Context, projectID uuid.UUID) (int64, error)

	// Uploads
	CreateUpload(ctx context.Context, u *storagemodel.Upload) (*storagemodel.Upload, error)
	GetUploadByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Upload, error)
	ListUploads(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]*storagemodel.Upload, int64, error)
	UpdateUploadProgress(ctx context.Context, id uuid.UUID, chunks, bytes int, status string) error
	CompleteUpload(ctx context.Context, id, fileID uuid.UUID) error
	FailUpload(ctx context.Context, id uuid.UUID, errMsg string) error

	// Provider configs
	UpsertProviderConfig(ctx context.Context, pc *storagemodel.ProviderConfig) (*storagemodel.ProviderConfig, error)
	GetProviderConfig(ctx context.Context, projectID uuid.UUID, provider string) (*storagemodel.ProviderConfig, error)
	GetDefaultProviderConfig(ctx context.Context, projectID uuid.UUID) (*storagemodel.ProviderConfig, error)
	ListProviderConfigs(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.ProviderConfig, error)

	// Access tokens
	CreateAccessToken(ctx context.Context, t *storagemodel.AccessToken) (*storagemodel.AccessToken, error)
	GetAccessTokenByToken(ctx context.Context, token string) (*storagemodel.AccessToken, error)
	ListAccessTokens(ctx context.Context, projectID, fileID uuid.UUID) ([]*storagemodel.AccessToken, error)
	RevokeAccessToken(ctx context.Context, id, projectID uuid.UUID) error
	IncrementTokenDownload(ctx context.Context, id uuid.UUID) error

	// Usage
	UpsertDailyUsage(ctx context.Context, projectID uuid.UUID, date time.Time, uploadCount, deleteCount, bytesUploaded, bytesDeleted, bandwidth, transforms int64) error
	GetUsageSummary(ctx context.Context, projectID uuid.UUID, days int) ([]*storagemodel.DailyUsage, error)

	// Activity logs
	CreateActivityLog(ctx context.Context, l *storagemodel.ActivityLog) error
	ListActivityLogs(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*storagemodel.ActivityLog, int64, error)

	// Webhooks
	CreateWebhook(ctx context.Context, w *storagemodel.Webhook) (*storagemodel.Webhook, error)
	GetWebhookByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Webhook, error)
	ListWebhooks(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.Webhook, error)
	UpdateWebhook(ctx context.Context, w *storagemodel.Webhook) (*storagemodel.Webhook, error)
	DeleteWebhook(ctx context.Context, id, projectID uuid.UUID) error
	UpdateWebhookStatus(ctx context.Context, id uuid.UUID, status string, firedAt time.Time, failureDelta int) error
}

type storageRepository struct {
	db *database.DB
}

// NewStorageRepository returns a production StorageRepository backed by PostgreSQL.
func NewStorageRepository(db *database.DB) StorageRepository {
	return &storageRepository{db: db}
}

// ── Bucket ────────────────────────────────────────────────────────────────────

const bucketCols = `id, project_id, name, description, visibility, max_file_size,
	allowed_types, quota_bytes, used_bytes, file_count, retention_days,
	provider, is_active, created_at, updated_at`

func (r *storageRepository) CreateBucket(ctx context.Context, b *storagemodel.Bucket) (*storagemodel.Bucket, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO storage_buckets
		  (project_id, name, description, visibility, max_file_size, allowed_types,
		   quota_bytes, retention_days, provider)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING `+bucketCols,
		b.ProjectID, b.Name, b.Description, b.Visibility, b.MaxFileSize,
		textArray(b.AllowedTypes), b.QuotaBytes, b.RetentionDays, b.Provider,
	)
	return r.scanBucket(row)
}

func (r *storageRepository) GetBucketByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Bucket, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+bucketCols+` FROM storage_buckets WHERE id=$1 AND project_id=$2`,
		id, projectID)
	return r.scanBucket(row)
}

func (r *storageRepository) GetBucketByName(ctx context.Context, name string, projectID uuid.UUID) (*storagemodel.Bucket, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+bucketCols+` FROM storage_buckets WHERE name=$1 AND project_id=$2`,
		name, projectID)
	return r.scanBucket(row)
}

func (r *storageRepository) ListBuckets(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.Bucket, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+bucketCols+` FROM storage_buckets WHERE project_id=$1 ORDER BY created_at DESC`,
		projectID)
	if err != nil {
		return nil, fmt.Errorf("storageRepo.ListBuckets: %w", err)
	}
	defer rows.Close()
	return r.scanBuckets(rows)
}

func (r *storageRepository) UpdateBucket(ctx context.Context, b *storagemodel.Bucket) (*storagemodel.Bucket, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE storage_buckets SET
		  description=$1, visibility=$2, max_file_size=$3, allowed_types=$4,
		  quota_bytes=$5, retention_days=$6, is_active=$7, updated_at=NOW()
		WHERE id=$8 AND project_id=$9
		RETURNING `+bucketCols,
		b.Description, b.Visibility, b.MaxFileSize, textArray(b.AllowedTypes),
		b.QuotaBytes, b.RetentionDays, b.IsActive, b.ID, b.ProjectID,
	)
	return r.scanBucket(row)
}

func (r *storageRepository) DeleteBucket(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM storage_buckets WHERE id=$1 AND project_id=$2 AND reserved_bytes=0 AND file_count=0 AND NOT EXISTS (SELECT 1 FROM storage_files WHERE bucket_id=$1 AND NOT is_deleted)`, id, projectID)
	if err != nil {
		return fmt.Errorf("storageRepo.DeleteBucket: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ReserveBucketUsage atomically claims quota for one file of the given size.
// A negative quota_bytes means unlimited.
func (r *storageRepository) ReserveBucketUsage(ctx context.Context, bucketID uuid.UUID, bytes int64) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE storage_buckets
		SET used_bytes = used_bytes + $1, file_count = file_count + 1, updated_at = NOW()
		WHERE id = $2 AND (quota_bytes < 0 OR used_bytes + reserved_bytes + $1 <= quota_bytes)`,
		bytes, bucketID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (r *storageRepository) IncrementBucketUsage(ctx context.Context, bucketID uuid.UUID, bytes int64, fileDelta int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_buckets
		SET used_bytes = used_bytes + $1, file_count = file_count + $2, updated_at = NOW()
		WHERE id = $3`,
		bytes, fileDelta, bucketID)
	return err
}

func (r *storageRepository) scanBucket(row *sql.Row) (*storagemodel.Bucket, error) {
	b := &storagemodel.Bucket{}
	var at textArray
	err := row.Scan(
		&b.ID, &b.ProjectID, &b.Name, &b.Description, &b.Visibility, &b.MaxFileSize,
		&at, &b.QuotaBytes, &b.UsedBytes, &b.FileCount, &b.RetentionDays,
		&b.Provider, &b.IsActive, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	b.AllowedTypes = []string(at)
	return b, nil
}

func (r *storageRepository) scanBucketRow(rows *sql.Rows) (*storagemodel.Bucket, error) {
	b := &storagemodel.Bucket{}
	var at textArray
	err := rows.Scan(
		&b.ID, &b.ProjectID, &b.Name, &b.Description, &b.Visibility, &b.MaxFileSize,
		&at, &b.QuotaBytes, &b.UsedBytes, &b.FileCount, &b.RetentionDays,
		&b.Provider, &b.IsActive, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	b.AllowedTypes = []string(at)
	return b, nil
}

func (r *storageRepository) scanBuckets(rows *sql.Rows) ([]*storagemodel.Bucket, error) {
	var result []*storagemodel.Bucket
	for rows.Next() {
		b, err := r.scanBucketRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

// ── File ──────────────────────────────────────────────────────────────────────

const fileCols = `id, project_id, bucket_id, name, path, mime_type, size_bytes, checksum,
	provider, provider_id, provider_url, cdn_url, thumbnail_url,
	width, height, duration_secs, format, tags, metadata,
	uploaded_by, sdk_user_id, is_public, is_deleted, deleted_at, created_at, updated_at`

func (r *storageRepository) CreateFile(ctx context.Context, f *storagemodel.File) (*storagemodel.File, error) {
	return createFile(ctx, r.db, f)
}

func CreateFileTx(ctx context.Context, tx *sql.Tx, f *storagemodel.File) (*storagemodel.File, error) {
	return createFile(ctx, tx, f)
}

func createFile(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, f *storagemodel.File) (*storagemodel.File, error) {
	meta := f.Metadata
	if meta == nil {
		meta = []byte("{}")
	}
	row := q.QueryRowContext(ctx, `
		INSERT INTO storage_files
		  (project_id, bucket_id, name, path, mime_type, size_bytes, checksum,
		   provider, provider_id, provider_url, cdn_url, thumbnail_url,
		   width, height, duration_secs, format, tags, metadata,
		   uploaded_by, sdk_user_id, is_public)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)
		RETURNING `+fileCols,
		f.ProjectID, f.BucketID, f.Name, f.Path, f.MimeType, f.SizeBytes, f.Checksum,
		f.Provider, f.ProviderID, f.ProviderURL, f.CDNURL, f.ThumbnailURL,
		f.Width, f.Height, f.DurationSecs, f.Format, textArray(f.Tags), meta,
		f.UploadedBy, f.SDKUserID, f.IsPublic,
	)
	return (&storageRepository{}).scanFile(row)
}

func (r *storageRepository) GetFileByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.File, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+fileCols+` FROM storage_files WHERE id=$1 AND project_id=$2 AND is_deleted=FALSE`,
		id, projectID)
	return r.scanFile(row)
}

func (r *storageRepository) ListFiles(ctx context.Context, projectID, bucketID uuid.UUID, limit, offset int) ([]*storagemodel.File, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM storage_files WHERE project_id=$1 AND bucket_id=$2 AND is_deleted=FALSE`,
		projectID, bucketID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("storageRepo.ListFiles count: %w", err)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+fileCols+` FROM storage_files
		 WHERE project_id=$1 AND bucket_id=$2 AND is_deleted=FALSE
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		projectID, bucketID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("storageRepo.ListFiles: %w", err)
	}
	defer rows.Close()
	files, err := r.scanFiles(rows)
	return files, total, err
}

func (r *storageRepository) ListRecentFiles(ctx context.Context, projectID uuid.UUID, limit int) ([]*storagemodel.File, error) {
	if limit <= 0 {
		limit = 10
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+fileCols+` FROM storage_files
		 WHERE project_id=$1 AND is_deleted=FALSE
		 ORDER BY created_at DESC LIMIT $2`,
		projectID, limit)
	if err != nil {
		return nil, fmt.Errorf("storageRepo.ListRecentFiles: %w", err)
	}
	defer rows.Close()
	return r.scanFiles(rows)
}

func (r *storageRepository) UpdateFile(ctx context.Context, f *storagemodel.File) (*storagemodel.File, error) {
	meta := f.Metadata
	if meta == nil {
		meta = []byte("{}")
	}
	row := r.db.QueryRowContext(ctx, `
		UPDATE storage_files SET
		  name=$1, path=$2, tags=$3, metadata=$4, is_public=$5, updated_at=NOW()
		WHERE id=$6 AND project_id=$7 AND is_deleted=FALSE
		RETURNING `+fileCols,
		f.Name, f.Path, textArray(f.Tags), meta, f.IsPublic, f.ID, f.ProjectID,
	)
	return r.scanFile(row)
}

func (r *storageRepository) SoftDeleteFile(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		WITH removed AS (
 UPDATE storage_files SET is_deleted=TRUE, deleted_at=NOW(), updated_at=NOW()
 WHERE id=$1 AND project_id=$2 AND is_deleted=FALSE
 RETURNING bucket_id,size_bytes)
 UPDATE storage_buckets b SET used_bytes=GREATEST(0,b.used_bytes-r.size_bytes),
 file_count=GREATEST(0,b.file_count-1),updated_at=now()
 FROM removed r WHERE b.id=r.bucket_id AND b.project_id=$2`,
		id, projectID)
	if err != nil {
		return fmt.Errorf("storageRepo.SoftDeleteFile: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *storageRepository) CountFiles(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM storage_files WHERE project_id=$1 AND is_deleted=FALSE`, projectID).Scan(&n)
	return n, err
}

func (r *storageRepository) SumFileSizes(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size_bytes),0) FROM storage_files WHERE project_id=$1 AND is_deleted=FALSE`, projectID).Scan(&n)
	return n, err
}

func (r *storageRepository) scanFile(row *sql.Row) (*storagemodel.File, error) {
	f := &storagemodel.File{}
	var tags textArray
	err := row.Scan(
		&f.ID, &f.ProjectID, &f.BucketID, &f.Name, &f.Path, &f.MimeType, &f.SizeBytes, &f.Checksum,
		&f.Provider, &f.ProviderID, &f.ProviderURL, &f.CDNURL, &f.ThumbnailURL,
		&f.Width, &f.Height, &f.DurationSecs, &f.Format, &tags, &f.Metadata,
		&f.UploadedBy, &f.SDKUserID, &f.IsPublic, &f.IsDeleted, &f.DeletedAt,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	f.Tags = []string(tags)
	return f, nil
}

func (r *storageRepository) scanFileRow(rows *sql.Rows) (*storagemodel.File, error) {
	f := &storagemodel.File{}
	var tags textArray
	err := rows.Scan(
		&f.ID, &f.ProjectID, &f.BucketID, &f.Name, &f.Path, &f.MimeType, &f.SizeBytes, &f.Checksum,
		&f.Provider, &f.ProviderID, &f.ProviderURL, &f.CDNURL, &f.ThumbnailURL,
		&f.Width, &f.Height, &f.DurationSecs, &f.Format, &tags, &f.Metadata,
		&f.UploadedBy, &f.SDKUserID, &f.IsPublic, &f.IsDeleted, &f.DeletedAt,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	f.Tags = []string(tags)
	return f, nil
}

func (r *storageRepository) scanFiles(rows *sql.Rows) ([]*storagemodel.File, error) {
	var result []*storagemodel.File
	for rows.Next() {
		f, err := r.scanFileRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, f)
	}
	return result, rows.Err()
}

// ── Upload ────────────────────────────────────────────────────────────────────

const uploadCols = `id, project_id, bucket_id, file_name, mime_type, total_size, chunk_size,
	total_chunks, uploaded_chunks, received_bytes, status, provider, upload_id, file_id,
	path, tags, metadata, sdk_user_id, error_message, expires_at, created_at, updated_at`

func (r *storageRepository) CreateUpload(ctx context.Context, u *storagemodel.Upload) (*storagemodel.Upload, error) {
	return createUpload(ctx, r.db, u)
}

func CreateUploadTx(ctx context.Context, tx *sql.Tx, u *storagemodel.Upload) (*storagemodel.Upload, error) {
	return createUpload(ctx, tx, u)
}

func createUpload(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, u *storagemodel.Upload) (*storagemodel.Upload, error) {
	meta := u.Metadata
	if meta == nil {
		meta = []byte("{}")
	}
	row := q.QueryRowContext(ctx, `
		INSERT INTO storage_uploads
		  (project_id, bucket_id, file_name, mime_type, total_size, chunk_size,
		   total_chunks, provider, path, tags, metadata, sdk_user_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING `+uploadCols,
		u.ProjectID, u.BucketID, u.FileName, u.MimeType, u.TotalSize, u.ChunkSize,
		u.TotalChunks, u.Provider, u.Path, textArray(u.Tags), meta, u.SDKUserID,
	)
	return (&storageRepository{}).scanUpload(row)
}

func (r *storageRepository) GetUploadByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Upload, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+uploadCols+` FROM storage_uploads WHERE id=$1 AND project_id=$2`, id, projectID)
	return r.scanUpload(row)
}

func (r *storageRepository) ListUploads(ctx context.Context, projectID uuid.UUID, status string, limit, offset int) ([]*storagemodel.Upload, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var (
		total int64
		rows  *sql.Rows
		err   error
	)
	if status != "" {
		if scanErr := r.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM storage_uploads WHERE project_id=$1 AND status=$2`,
			projectID, status).Scan(&total); scanErr != nil {
			return nil, 0, scanErr
		}
		rows, err = r.db.QueryContext(ctx,
			`SELECT `+uploadCols+` FROM storage_uploads WHERE project_id=$1 AND status=$2
			 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
			projectID, status, limit, offset)
	} else {
		if scanErr := r.db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM storage_uploads WHERE project_id=$1`, projectID).Scan(&total); scanErr != nil {
			return nil, 0, scanErr
		}
		rows, err = r.db.QueryContext(ctx,
			`SELECT `+uploadCols+` FROM storage_uploads WHERE project_id=$1
			 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
			projectID, limit, offset)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("storageRepo.ListUploads: %w", err)
	}
	defer rows.Close()
	var result []*storagemodel.Upload
	for rows.Next() {
		u, err := r.scanUploadRow(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, u)
	}
	return result, total, rows.Err()
}

func (r *storageRepository) UpdateUploadProgress(ctx context.Context, id uuid.UUID, chunks, bytes int, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_uploads
		SET uploaded_chunks=$1, received_bytes=$2, status=$3, updated_at=NOW()
		WHERE id=$4`,
		chunks, bytes, status, id)
	return err
}

func (r *storageRepository) CompleteUpload(ctx context.Context, id, fileID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_uploads SET status='complete', file_id=$1, updated_at=NOW() WHERE id=$2`,
		fileID, id)
	return err
}

func (r *storageRepository) FailUpload(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_uploads SET status='failed', error_message=$1, updated_at=NOW() WHERE id=$2`,
		errMsg, id)
	return err
}

func (r *storageRepository) scanUpload(row *sql.Row) (*storagemodel.Upload, error) {
	u := &storagemodel.Upload{}
	var tags textArray
	err := row.Scan(
		&u.ID, &u.ProjectID, &u.BucketID, &u.FileName, &u.MimeType, &u.TotalSize, &u.ChunkSize,
		&u.TotalChunks, &u.UploadedChunks, &u.ReceivedBytes, &u.Status, &u.Provider, &u.UploadID, &u.FileID,
		&u.Path, &tags, &u.Metadata, &u.SDKUserID, &u.ErrorMessage, &u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.Tags = []string(tags)
	return u, nil
}

func (r *storageRepository) scanUploadRow(rows *sql.Rows) (*storagemodel.Upload, error) {
	u := &storagemodel.Upload{}
	var tags textArray
	err := rows.Scan(
		&u.ID, &u.ProjectID, &u.BucketID, &u.FileName, &u.MimeType, &u.TotalSize, &u.ChunkSize,
		&u.TotalChunks, &u.UploadedChunks, &u.ReceivedBytes, &u.Status, &u.Provider, &u.UploadID, &u.FileID,
		&u.Path, &tags, &u.Metadata, &u.SDKUserID, &u.ErrorMessage, &u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.Tags = []string(tags)
	return u, nil
}

// ── Provider Config ───────────────────────────────────────────────────────────

func (r *storageRepository) UpsertProviderConfig(ctx context.Context, pc *storagemodel.ProviderConfig) (*storagemodel.ProviderConfig, error) {
	cfg := pc.Config
	if cfg == nil {
		cfg = []byte("{}")
	}
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO storage_provider_configs (project_id, provider, is_enabled, is_default, config)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (project_id, provider) DO UPDATE SET
		  is_enabled=EXCLUDED.is_enabled, is_default=EXCLUDED.is_default,
		  config=EXCLUDED.config, updated_at=NOW()
		RETURNING id, project_id, provider, is_enabled, is_default, config, created_at, updated_at`,
		pc.ProjectID, pc.Provider, pc.IsEnabled, pc.IsDefault, cfg,
	)
	out := &storagemodel.ProviderConfig{}
	err := row.Scan(&out.ID, &out.ProjectID, &out.Provider, &out.IsEnabled, &out.IsDefault,
		&out.Config, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *storageRepository) GetProviderConfig(ctx context.Context, projectID uuid.UUID, provider string) (*storagemodel.ProviderConfig, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, provider, is_enabled, is_default, config, created_at, updated_at
		FROM storage_provider_configs WHERE project_id=$1 AND provider=$2`,
		projectID, provider)
	out := &storagemodel.ProviderConfig{}
	err := row.Scan(&out.ID, &out.ProjectID, &out.Provider, &out.IsEnabled, &out.IsDefault,
		&out.Config, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

// GetDefaultProviderConfig returns the project's designated default storage
// provider — the row with is_default=TRUE — but only if it is also enabled.
// A default provider that has been disabled is not a usable fallback target,
// so this deliberately filters on both flags rather than is_default alone.
//
// This is the query that backs the runtime's "fall back to the project's
// default provider" resolution step (see StorageServices.loadProvider):
// a bucket's own `provider` column is fixed at creation time and never
// updated afterward, so when that provider has no config row (or has been
// disabled) the upload path falls back to whatever the admin has marked as
// default in the Providers dashboard — read fresh from the database on
// every call, so a Save Configuration change takes effect on the very next
// upload with no server restart or cache invalidation required.
func (r *storageRepository) GetDefaultProviderConfig(ctx context.Context, projectID uuid.UUID) (*storagemodel.ProviderConfig, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, project_id, provider, is_enabled, is_default, config, created_at, updated_at
		FROM storage_provider_configs
		WHERE project_id=$1 AND is_default=TRUE AND is_enabled=TRUE
		LIMIT 1`,
		projectID)
	out := &storagemodel.ProviderConfig{}
	err := row.Scan(&out.ID, &out.ProjectID, &out.Provider, &out.IsEnabled, &out.IsDefault,
		&out.Config, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *storageRepository) ListProviderConfigs(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.ProviderConfig, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, provider, is_enabled, is_default, config, created_at, updated_at
		FROM storage_provider_configs WHERE project_id=$1 ORDER BY provider`,
		projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*storagemodel.ProviderConfig
	for rows.Next() {
		out := &storagemodel.ProviderConfig{}
		if err := rows.Scan(&out.ID, &out.ProjectID, &out.Provider, &out.IsEnabled, &out.IsDefault,
			&out.Config, &out.CreatedAt, &out.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, out)
	}
	return result, rows.Err()
}

// ── Access Tokens ─────────────────────────────────────────────────────────────

// #nosec G101 -- column list, not a credential
const tokenCols = `id, project_id, file_id, token, max_downloads, download_count,
	ip_whitelist, expires_at, created_by, sdk_user_id, is_revoked, last_used_at, created_at`

func (r *storageRepository) CreateAccessToken(ctx context.Context, t *storagemodel.AccessToken) (*storagemodel.AccessToken, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO storage_access_tokens
		  (project_id, file_id, token, max_downloads, ip_whitelist, expires_at, created_by, sdk_user_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+tokenCols,
		t.ProjectID, t.FileID, t.Token, t.MaxDownloads,
		textArray(t.IPWhitelist), t.ExpiresAt, t.CreatedBy, t.SDKUserID,
	)
	return r.scanToken(row)
}

func (r *storageRepository) GetAccessTokenByToken(ctx context.Context, token string) (*storagemodel.AccessToken, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+tokenCols+` FROM storage_access_tokens WHERE token=$1`, token)
	return r.scanToken(row)
}

func (r *storageRepository) ListAccessTokens(ctx context.Context, projectID, fileID uuid.UUID) ([]*storagemodel.AccessToken, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+tokenCols+` FROM storage_access_tokens WHERE project_id=$1 AND file_id=$2 ORDER BY created_at DESC`,
		projectID, fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*storagemodel.AccessToken
	for rows.Next() {
		t, err := r.scanTokenRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, t)
	}
	return result, rows.Err()
}

func (r *storageRepository) RevokeAccessToken(ctx context.Context, id, projectID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE storage_access_tokens SET is_revoked=TRUE WHERE id=$1 AND project_id=$2`, id, projectID)
	return err
}

// ConsumeAccessToken atomically counts one download against a token that is
// still valid for this client. It returns sql.ErrNoRows otherwise.
func (r *storageRepository) ConsumeAccessToken(ctx context.Context, token, clientIP string) (*storagemodel.AccessToken, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE storage_access_tokens
		SET download_count=download_count+1, last_used_at=NOW()
		WHERE token=$1 AND NOT is_revoked AND expires_at > NOW()
		  AND (max_downloads IS NULL OR download_count < max_downloads)
		  AND (cardinality(ip_whitelist)=0 OR $2 = ANY(ip_whitelist))
		RETURNING `+tokenCols, token, clientIP)
	return r.scanToken(row)
}

func (r *storageRepository) IncrementTokenDownload(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_access_tokens
		SET download_count=download_count+1, last_used_at=NOW()
		WHERE id=$1`,
		id)
	return err
}

func (r *storageRepository) scanToken(row *sql.Row) (*storagemodel.AccessToken, error) {
	t := &storagemodel.AccessToken{}
	var ipl textArray
	err := row.Scan(&t.ID, &t.ProjectID, &t.FileID, &t.Token, &t.MaxDownloads, &t.DownloadCount,
		&ipl, &t.ExpiresAt, &t.CreatedBy, &t.SDKUserID, &t.IsRevoked, &t.LastUsedAt, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.IPWhitelist = []string(ipl)
	return t, nil
}

func (r *storageRepository) scanTokenRow(rows *sql.Rows) (*storagemodel.AccessToken, error) {
	t := &storagemodel.AccessToken{}
	var ipl textArray
	err := rows.Scan(&t.ID, &t.ProjectID, &t.FileID, &t.Token, &t.MaxDownloads, &t.DownloadCount,
		&ipl, &t.ExpiresAt, &t.CreatedBy, &t.SDKUserID, &t.IsRevoked, &t.LastUsedAt, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.IPWhitelist = []string(ipl)
	return t, nil
}

// ── Usage ─────────────────────────────────────────────────────────────────────

func (r *storageRepository) UpsertDailyUsage(ctx context.Context, projectID uuid.UUID, date time.Time,
	uploadCount, deleteCount, bytesUploaded, bytesDeleted, bandwidth, transforms int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO storage_usage (project_id, date, uploads_count, deletes_count, bytes_uploaded, bytes_deleted, bandwidth_bytes, transformations)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (project_id, date) DO UPDATE SET
		  uploads_count    = storage_usage.uploads_count    + EXCLUDED.uploads_count,
		  deletes_count    = storage_usage.deletes_count    + EXCLUDED.deletes_count,
		  bytes_uploaded   = storage_usage.bytes_uploaded   + EXCLUDED.bytes_uploaded,
		  bytes_deleted    = storage_usage.bytes_deleted    + EXCLUDED.bytes_deleted,
		  bandwidth_bytes  = storage_usage.bandwidth_bytes  + EXCLUDED.bandwidth_bytes,
		  transformations  = storage_usage.transformations  + EXCLUDED.transformations,
		  updated_at       = NOW()`,
		projectID, date, uploadCount, deleteCount, bytesUploaded, bytesDeleted, bandwidth, transforms,
	)
	return err
}

func (r *storageRepository) GetUsageSummary(ctx context.Context, projectID uuid.UUID, days int) ([]*storagemodel.DailyUsage, error) {
	if days <= 0 {
		days = 30
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, date, uploads_count, deletes_count, bytes_uploaded, bytes_deleted,
		       bandwidth_bytes, transformations, created_at, updated_at
		FROM storage_usage
		WHERE project_id=$1 AND date >= CURRENT_DATE - ($2::int || ' days')::interval
		ORDER BY date DESC`,
		projectID, days)
	if err != nil {
		return nil, fmt.Errorf("storageRepo.GetUsageSummary: %w", err)
	}
	defer rows.Close()
	var result []*storagemodel.DailyUsage
	for rows.Next() {
		u := &storagemodel.DailyUsage{}
		if err := rows.Scan(&u.ID, &u.ProjectID, &u.Date, &u.UploadsCount, &u.DeletesCount,
			&u.BytesUploaded, &u.BytesDeleted, &u.BandwidthBytes, &u.Transformations,
			&u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, u)
	}
	return result, rows.Err()
}

// ── Activity Logs ─────────────────────────────────────────────────────────────

func (r *storageRepository) CreateActivityLog(ctx context.Context, l *storagemodel.ActivityLog) error {
	oldState := l.OldState
	if oldState == nil {
		oldState = []byte("null")
	}
	newState := l.NewState
	if newState == nil {
		newState = []byte("null")
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO storage_activity_logs
		  (project_id, bucket_id, file_id, actor_type, actor_id, action,
		   resource_type, resource_id, old_state, new_state, ip_address, user_agent, status, error_message)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`,
		l.ProjectID, l.BucketID, l.FileID, l.ActorType, l.ActorID, l.Action,
		l.ResourceType, l.ResourceID, oldState, newState, l.IPAddress, l.UserAgent,
		l.Status, l.ErrorMessage,
	)
	return err
}

func (r *storageRepository) ListActivityLogs(ctx context.Context, projectID uuid.UUID, limit, offset int) ([]*storagemodel.ActivityLog, int64, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var total int64
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM storage_activity_logs WHERE project_id=$1`, projectID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, project_id, bucket_id, file_id, actor_type, actor_id, action,
		       resource_type, resource_id, old_state, new_state, ip_address, user_agent, status, error_message, created_at
		FROM storage_activity_logs WHERE project_id=$1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		projectID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("storageRepo.ListActivityLogs: %w", err)
	}
	defer rows.Close()
	var result []*storagemodel.ActivityLog
	for rows.Next() {
		l := &storagemodel.ActivityLog{}
		if err := rows.Scan(
			&l.ID, &l.ProjectID, &l.BucketID, &l.FileID, &l.ActorType, &l.ActorID, &l.Action,
			&l.ResourceType, &l.ResourceID, &l.OldState, &l.NewState, &l.IPAddress, &l.UserAgent,
			&l.Status, &l.ErrorMessage, &l.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		result = append(result, l)
	}
	return result, total, rows.Err()
}

// ── Webhooks ──────────────────────────────────────────────────────────────────

const webhookCols = `id, project_id, name, url, secret, events, is_active, failure_count,
	last_fired_at, last_status, created_at, updated_at`

func (r *storageRepository) CreateWebhook(ctx context.Context, w *storagemodel.Webhook) (*storagemodel.Webhook, error) {
	row := r.db.QueryRowContext(ctx, `
		INSERT INTO storage_webhooks (project_id, name, url, secret, events)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING `+webhookCols,
		w.ProjectID, w.Name, w.URL, w.Secret, textArray(w.Events),
	)
	return r.scanWebhook(row)
}

func (r *storageRepository) GetWebhookByID(ctx context.Context, id, projectID uuid.UUID) (*storagemodel.Webhook, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+webhookCols+` FROM storage_webhooks WHERE id=$1 AND project_id=$2`, id, projectID)
	return r.scanWebhook(row)
}

func (r *storageRepository) ListWebhooks(ctx context.Context, projectID uuid.UUID) ([]*storagemodel.Webhook, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+webhookCols+` FROM storage_webhooks WHERE project_id=$1 ORDER BY created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*storagemodel.Webhook
	for rows.Next() {
		w, err := r.scanWebhookRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}

func (r *storageRepository) UpdateWebhook(ctx context.Context, w *storagemodel.Webhook) (*storagemodel.Webhook, error) {
	row := r.db.QueryRowContext(ctx, `
		UPDATE storage_webhooks SET name=$1, url=$2, events=$3, is_active=$4, updated_at=NOW()
		WHERE id=$5 AND project_id=$6
		RETURNING `+webhookCols,
		w.Name, w.URL, textArray(w.Events), w.IsActive, w.ID, w.ProjectID,
	)
	return r.scanWebhook(row)
}

func (r *storageRepository) DeleteWebhook(ctx context.Context, id, projectID uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM storage_webhooks WHERE id=$1 AND project_id=$2`, id, projectID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *storageRepository) UpdateWebhookStatus(ctx context.Context, id uuid.UUID, status string, firedAt time.Time, failureDelta int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE storage_webhooks SET
		  last_status=$1, last_fired_at=$2,
		  failure_count = failure_count + $3,
		  updated_at = NOW()
		WHERE id=$4`,
		status, firedAt, failureDelta, id,
	)
	return err
}

func (r *storageRepository) scanWebhook(row *sql.Row) (*storagemodel.Webhook, error) {
	w := &storagemodel.Webhook{}
	var ev textArray
	err := row.Scan(
		&w.ID, &w.ProjectID, &w.Name, &w.URL, &w.Secret, &ev, &w.IsActive, &w.FailureCount,
		&w.LastFiredAt, &w.LastStatus, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	w.Events = []string(ev)
	return w, nil
}

func (r *storageRepository) scanWebhookRow(rows *sql.Rows) (*storagemodel.Webhook, error) {
	w := &storagemodel.Webhook{}
	var ev textArray
	err := rows.Scan(
		&w.ID, &w.ProjectID, &w.Name, &w.URL, &w.Secret, &ev, &w.IsActive, &w.FailureCount,
		&w.LastFiredAt, &w.LastStatus, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	w.Events = []string(ev)
	return w, nil
}

// LockUpload serializes mutation, including a lost completion response and replay.
func LockUpload(ctx context.Context, tx *sql.Tx, project, id uuid.UUID) (*storagemodel.Upload, error) {
	return (&storageRepository{}).scanUpload(tx.QueryRowContext(ctx, `SELECT `+uploadCols+` FROM storage_uploads WHERE project_id=$1 AND id=$2 AND resumable FOR UPDATE`, project, id))
}
func LockBucket(ctx context.Context, tx *sql.Tx, project, id uuid.UUID) (*storagemodel.Bucket, error) {
	return (&storageRepository{}).scanBucket(tx.QueryRowContext(ctx, `SELECT `+bucketCols+` FROM storage_buckets WHERE project_id=$1 AND id=$2 FOR UPDATE`, project, id))
}
