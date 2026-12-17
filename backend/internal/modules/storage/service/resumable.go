package storageservice

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
	dto "superso.io/core/internal/modules/storage/dto"
	fault "superso.io/core/internal/modules/storage/errors"
	model "superso.io/core/internal/modules/storage/model"
	provider "superso.io/core/internal/modules/storage/provider"
	repo "superso.io/core/internal/modules/storage/repository"
)

// JSON base64 plus envelope fits the default API body budget.
const maxPart int64 = 2 << 20

var ErrUploadConflict = errors.New("upload is incomplete, cancelled or conflicts with a stored part")
var ErrResumableProvider = errors.New("resumable uploads require a local or S3 bucket")

func validateSession(b *model.Bucket, name, mime, folder string, size int64) error {
	if !b.IsActive {
		return fault.ErrBucketInactive
	}
	if b.Provider != "local" && b.Provider != "s3" {
		return ErrResumableProvider
	}
	if size <= 0 || size > b.MaxFileSize {
		return fault.ErrFileSizeExceeded
	}
	if _, ok := cleanObjectPath(folder); !ok || strings.TrimSpace(name) == "" || name != path.Base(name) || name == "." || name == ".." || strings.ContainsAny(name, "/\\\r\n") {
		return fault.ErrInvalidPath
	}
	if mime == "" || strings.ContainsAny(mime, "\r\n") || len(b.AllowedTypes) > 0 && !mimeAllowed(mime, b.AllowedTypes) {
		return fault.ErrFileTypeNotAllowed
	}
	return nil
}

type UploadAction string

const (
	UploadStatus   UploadAction = "status"
	UploadPart     UploadAction = "part"
	UploadComplete UploadAction = "complete"
	UploadAbort    UploadAction = "abort"
	expireUpload   UploadAction = "expire"
)

// ChangeUpload keeps progress, materialization and quota transitions atomic.
// A caller can retry the last operation without duplicating a file.
func (s *StorageServices) ChangeUpload(ctx context.Context, pid, id uuid.UUID, actor *string, action UploadAction, index int, data []byte) (*dto.UploadResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	return s.changeUpload(ctx, pid, id, actor, action, index, data, false)
}

func (s *StorageServices) changeUpload(ctx context.Context, pid, id uuid.UUID, actor *string, action UploadAction, index int, data []byte, prepared bool) (*dto.UploadResponse, error) {
	tx, err := s.MetadataDatabase().BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	u, err := repo.LockUpload(ctx, tx, pid, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.ErrUploadNotFound
	}
	if err != nil {
		return nil, err
	}
	if action != expireUpload && ((actor == nil) != (u.SDKUserID == nil) || actor != nil && *actor != *u.SDKUserID) {
		return nil, fault.ErrUploadNotFound
	}
	terminal := u.Status == "complete" || u.Status == "failed" || u.Status == "expired"
	if terminal {
		if action == UploadStatus || action == expireUpload || action == UploadComplete && u.Status == "complete" || action == UploadAbort && u.Status == "failed" {
			resp := dto.UploadToResponse(u)
			return &resp, nil
		}
		if u.Status == "expired" {
			return nil, fault.ErrUploadExpired
		}
		return nil, ErrUploadConflict
	}
	var expired bool
	if err = tx.QueryRowContext(ctx, "SELECT expires_at<=clock_timestamp() FROM storage_uploads WHERE id=$1", id).Scan(&expired); err != nil {
		return nil, err
	}
	original := action
	if expired {
		action = expireUpload
	}
	var file *model.File
	switch action {
	case UploadStatus:
	case UploadPart:
		b, e := repo.LockBucket(ctx, tx, pid, u.BucketID)
		if e != nil {
			return nil, e
		}
		if e = validateSession(b, u.FileName, u.MimeType, u.Path, u.TotalSize); e != nil {
			return nil, e
		}
		if b.Provider != u.Provider {
			return nil, ErrUploadConflict
		}
		err = savePart(ctx, tx, u, index, data)
	case UploadComplete:
		if u.UploadedChunks != u.TotalChunks || u.ReceivedBytes != u.TotalSize {
			return nil, ErrUploadConflict
		}
		if !prepared {
			if _, err = uploadDestination(ctx, tx, u, true); err != nil {
				return nil, err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO storage_upload_intents(session_id,project_id,provider) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING", id, pid, u.Provider); err != nil {
				return nil, err
			}
			if err = tx.Commit(); err != nil {
				return nil, err
			}
			// Recheck identity and state after committing the intent, before provider I/O.
			return s.changeUpload(ctx, pid, id, actor, action, index, data, true)
		}
		file, err = s.materialize(ctx, tx, u)
	case UploadAbort, expireUpload:
		if action == expireUpload && !expired {
			return nil, ErrUploadConflict
		}
		status := "failed"
		if expired {
			status = "expired"
		}
		err = finishSession(ctx, tx, u, status, nil)
	default:
		return nil, ErrUploadConflict
	}
	if err != nil {
		return nil, err
	}
	u, err = repo.LockUpload(ctx, tx, pid, id)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if expired && original != UploadStatus && original != expireUpload {
		return nil, fault.ErrUploadExpired
	}
	if file != nil {
		s.logActivity(ctx, pid, &u.BucketID, &file.ID, "system", nil, "upload", "file")
		_ = s.repo.UpsertDailyUsage(ctx, pid, time.Now().UTC().Truncate(24*time.Hour), 1, 0, file.SizeBytes, 0, 0, 0)
		s.broadcast(pid, "file.uploaded", dto.FileToResponse(file))
	}
	result := dto.UploadToResponse(u)
	return &result, nil
}

func savePart(ctx context.Context, tx *sql.Tx, u *model.Upload, index int, data []byte) error {
	if index < 0 || index >= u.TotalChunks || index > u.UploadedChunks {
		return fault.ErrInvalidChunkIndex
	}
	want := min(u.ChunkSize, u.TotalSize-int64(index)*u.ChunkSize)
	if int64(len(data)) != want {
		return fault.ErrChunkSizeMismatch
	}
	if index < u.UploadedChunks {
		var same bool
		if err := tx.QueryRowContext(ctx, "SELECT payload=$3 FROM storage_upload_parts WHERE session_id=$1 AND part_index=$2", u.ID, index, data).Scan(&same); err != nil {
			return err
		}
		if !same {
			return ErrUploadConflict
		}
		return nil
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO storage_upload_parts(session_id,part_index,payload) VALUES($1,$2,$3)", u.ID, index, data); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE storage_uploads SET uploaded_chunks=uploaded_chunks+1,received_bytes=received_bytes+$2,status='in_progress',updated_at=now() WHERE id=$1", u.ID, len(data))
	return err
}

func finishSession(ctx context.Context, tx *sql.Tx, u *model.Upload, status string, file *uuid.UUID) error {
	var used, count int64
	if file != nil {
		used = u.TotalSize
		count = 1
	}
	_, err := tx.ExecContext(ctx, `UPDATE storage_buckets SET reserved_bytes=reserved_bytes-$1,used_bytes=used_bytes+$2,file_count=file_count+$3,updated_at=now() WHERE id=$4`, u.TotalSize, used, count, u.BucketID)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM storage_upload_parts WHERE session_id=$1", u.ID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE storage_uploads SET status=$2,file_id=$3,updated_at=now() WHERE id=$1", u.ID, status, file)
	return err
}

// Load exactly the assigned configuration on this transaction's connection.
func uploadDestination(ctx context.Context, tx *sql.Tx, u *model.Upload, enabled bool) (provider.Provider, error) {
	var raw []byte
	if err := tx.QueryRowContext(ctx, "SELECT config FROM storage_provider_configs WHERE project_id=$1 AND provider=$2 AND (is_enabled OR NOT $3) FOR SHARE", u.ProjectID, u.Provider, enabled).Scan(&raw); err != nil {
		return nil, fault.ErrProviderNotConfigured
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	return buildProvider(u.Provider, cfg)
}
func uploadFolder(u *model.Upload) string {
	return path.Join("projects", u.ProjectID.String(), u.BucketID.String(), "sessions", u.ID.String())
}

// Read one part at a time, even when the file exceeds process memory.
type partReader struct {
	ctx  context.Context
	tx   *sql.Tx
	u    *model.Upload
	next int
	buf  bytes.Reader
}

func (r *partReader) Read(p []byte) (int, error) {
	if r.buf.Len() == 0 {
		if r.next == r.u.TotalChunks {
			return 0, io.EOF
		}
		var data []byte
		if err := r.tx.QueryRowContext(r.ctx, "SELECT payload FROM storage_upload_parts WHERE session_id=$1 AND part_index=$2", r.u.ID, r.next).Scan(&data); err != nil {
			return 0, err
		}
		r.next++
		r.buf.Reset(data)
	}
	return r.buf.Read(p)
}
func (s *StorageServices) materialize(ctx context.Context, tx *sql.Tx, u *model.Upload) (*model.File, error) {
	b, err := repo.LockBucket(ctx, tx, u.ProjectID, u.BucketID)
	if err != nil {
		return nil, err
	}
	if err = validateSession(b, u.FileName, u.MimeType, u.Path, u.TotalSize); err != nil {
		return nil, err
	}
	if b.Provider != u.Provider {
		return nil, ErrUploadConflict
	}
	if b.QuotaBytes >= 0 && u.TotalSize > b.QuotaBytes-b.UsedBytes {
		return nil, fault.ErrBucketQuotaExceeded
	}
	dest, err := uploadDestination(ctx, tx, u, true)
	if err != nil {
		return nil, err
	}
	digest := sha256.New()
	body := io.TeeReader(&partReader{ctx: ctx, tx: tx, u: u}, digest)
	out, err := dest.Upload(ctx, provider.UploadRequest{FileName: "payload", MimeType: u.MimeType, Size: u.TotalSize, Folder: uploadFolder(u), Body: body})
	if err != nil || out.Bytes != u.TotalSize {
		return nil, fault.ErrProviderUploadFailed
	}
	f := &model.File{ProjectID: u.ProjectID, BucketID: u.BucketID, Name: u.FileName, Path: u.Path, MimeType: u.MimeType, SizeBytes: u.TotalSize, Checksum: fmt.Sprintf("%x", digest.Sum(nil)), Provider: u.Provider, ProviderID: out.ProviderID, ProviderURL: out.ProviderURL, Tags: u.Tags, Metadata: u.Metadata, SDKUserID: u.SDKUserID}
	if f.SDKUserID != nil && strings.HasPrefix(*f.SDKUserID, "key:") {
		f.SDKUserID = nil
	}
	if out.CDNURL != "" {
		f.CDNURL = &out.CDNURL
	}
	created, err := repo.CreateFileTx(ctx, tx, f)
	if err != nil {
		return nil, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM storage_upload_intents WHERE session_id=$1", u.ID); err != nil {
		return nil, err
	}
	return created, finishSession(ctx, tx, u, "complete", &created.ID)
}

func (s *StorageServices) ExpireUploads(ctx context.Context) error {
	rows, err := s.MetadataDatabase().QueryContext(ctx, `SELECT project_id,id FROM storage_uploads WHERE resumable AND expires_at<=now() AND status IN ('pending','in_progress') ORDER BY expires_at LIMIT 100`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var ids [][2]uuid.UUID
	for rows.Next() {
		var pair [2]uuid.UUID
		if err = rows.Scan(&pair[0], &pair[1]); err != nil {
			return err
		}
		ids = append(ids, pair)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	var failures error
	for _, pair := range ids {
		_, err = s.ChangeUpload(ctx, pair[0], pair[1], nil, expireUpload, 0, nil)
		failures = errors.Join(failures, err)
	}
	return errors.Join(failures, s.cleanupObjects(ctx, uuid.Nil))
}
func (s *StorageServices) RunUploadExpiry(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		if err := s.ExpireUploads(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("storage upload expiry incomplete")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Cleanup runs separately from quota release. Failed objects are deferred so
// one unavailable destination cannot starve other tenants.
func (s *StorageServices) cleanupObjects(ctx context.Context, project uuid.UUID) error {
	var failures error
	for n := 0; n < 100 || project != uuid.Nil; n++ {
		id, err := s.cleanupOne(ctx, project)
		if id == uuid.Nil {
			return errors.Join(failures, err)
		}
		if err != nil {
			failures = errors.Join(failures, err)
			if _, e := s.MetadataDatabase().ExecContext(ctx, "UPDATE storage_upload_intents SET retry_at=now()+interval '5 minutes' WHERE session_id=$1", id); e != nil {
				return errors.Join(failures, e)
			}
			if project != uuid.Nil {
				return failures
			}
		}
	}
	return failures
}

func (s *StorageServices) cleanupOne(ctx context.Context, project uuid.UUID) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tx, err := s.MetadataDatabase().BeginTx(ctx, nil)
	if err != nil {
		return uuid.Nil, err
	}
	defer tx.Rollback()
	var pid, id uuid.UUID
	err = tx.QueryRowContext(ctx, `SELECT i.project_id,i.session_id FROM storage_upload_intents i JOIN storage_uploads u ON i.session_id=u.id
 WHERE u.status IN ('expired','failed') AND (($1::uuid IS NULL AND i.retry_at<=now()) OR i.project_id=$1)
 ORDER BY i.retry_at LIMIT 1 FOR UPDATE OF i SKIP LOCKED`, uuid.NullUUID{UUID: project, Valid: project != uuid.Nil}).Scan(&pid, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, err
	}
	u, err := repo.LockUpload(ctx, tx, pid, id)
	if err != nil {
		return id, err
	}
	dest, err := uploadDestination(ctx, tx, u, false)
	if err != nil {
		return id, err
	}
	if err = dest.Delete(ctx, uploadFolder(u)+"/payload"); err != nil {
		return id, err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM storage_upload_intents WHERE session_id=$1", id); err != nil {
		return id, err
	}
	return id, tx.Commit()
}

func (s *StorageServices) drainUploads(ctx context.Context, project uuid.UUID) error {
	for {
		tx, err := s.MetadataDatabase().BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		var id uuid.UUID
		err = tx.QueryRowContext(ctx, "SELECT id FROM storage_uploads WHERE project_id=$1 AND resumable AND status IN ('pending','in_progress') LIMIT 1 FOR UPDATE", project).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			tx.Rollback()
			break
		}
		if err != nil {
			tx.Rollback()
			return err
		}
		u, err := repo.LockUpload(ctx, tx, project, id)
		if err == nil {
			err = finishSession(ctx, tx, u, "failed", nil)
		}
		if err != nil {
			tx.Rollback()
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return s.cleanupObjects(ctx, project)
}
