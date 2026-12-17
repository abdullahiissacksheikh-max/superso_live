package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
)

type documentExecutor interface {
	ExecContext(context.Context, string, ...interface{}) (sql.Result, error)
	QueryRowContext(context.Context, string, ...interface{}) *sql.Row
}
type DocumentRealtimeEvent struct {
	ID         uuid.UUID
	ProjectID  uuid.UUID
	Collection string
	DocID      string
	EventType  string
	Document   *model.Document
}
type DocumentRealtimePublisher func(context.Context, *DocumentRealtimeEvent) error

type TransactionalDocumentRepository interface {
	DocumentRepository
	GetTx(context.Context, *sql.Tx, uuid.UUID, string) (*model.Document, error)
	SoftDeleteTx(context.Context, *sql.Tx, uuid.UUID, string, *string, int64) (*model.Document, error)
	AddHistoryTx(context.Context, *sql.Tx, *model.DocumentHistory) error
	EnqueueRealtimeTx(context.Context, *sql.Tx, *DocumentRealtimeEvent) error
	DrainRealtimeOutbox(context.Context, int, DocumentRealtimePublisher) (int, error)
}

func (r *documentRepository) GetTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string) (*model.Document, error) {
	return r.scan(tx.QueryRowContext(ctx, `SELECT id,project_id,collection,doc_id,path,data,version,size_bytes,is_deleted,deleted_at,created_by,updated_by,created_at,updated_at FROM db_documents WHERE project_id=$1 AND path=$2 AND NOT is_deleted FOR UPDATE`, p, path))
}
func (r *documentRepository) softDelete(ctx context.Context, q documentExecutor, p uuid.UUID, path string, actor *string, expected *int64, increment int) (*model.Document, error) {
	now := time.Now().UTC()
	doc, err := r.scan(q.QueryRowContext(ctx, `UPDATE db_documents SET is_deleted=TRUE,deleted_at=$3,updated_by=$4,updated_at=$3,version=version+$5 WHERE project_id=$1 AND path=$2 AND NOT is_deleted AND ($6::bigint IS NULL OR version=$6) RETURNING id,project_id,collection,doc_id,path,data,version,size_bytes,is_deleted,deleted_at,created_by,updated_by,created_at,updated_at`, p, path, now, actor, increment, expected))
	return doc, NormalizeCollectionError(NormalizeIndexWriteError(err))
}
func (r *documentRepository) SoftDeleteTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, actor *string, expected int64) (*model.Document, error) {
	return r.softDelete(ctx, tx, p, path, actor, &expected, 1)
}
func (r *documentRepository) AddHistoryTx(ctx context.Context, tx *sql.Tx, h *model.DocumentHistory) error {
	return r.addHistory(ctx, tx, h)
}
func (r *documentRepository) EnqueueRealtimeTx(ctx context.Context, tx *sql.Tx, event *DocumentRealtimeEvent) error {
	if event == nil || event.Document == nil {
		return errors.New("document realtime event unavailable")
	}
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	payload, err := json.Marshal(event.Document)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO db_document_realtime_outbox(id,project_id,document_id,collection,doc_key,version,event_type,payload)VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, event.ID, event.ProjectID, event.Document.ID, event.Collection, event.DocID, event.Document.Version, event.EventType, payload)
	return err
}
func ComputeTTLExpiryTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, col, doc string, idx *model.Index) (time.Time, bool, error) {
	if idx == nil || len(idx.Fields) != 1 || idx.ExpireAfterSeconds == nil || idx.TTL == nil || idx.TTL.ActivationCutoff == nil {
		return time.Time{}, false, model.ErrIndexPreparationRequired
	}
	var schema string
	if err := tx.QueryRowContext(ctx, `SELECT current_schema()`).Scan(&schema); err != nil {
		return time.Time{}, false, err
	}
	stamp := indexengine.TypedExpression(idx.Fields[0], schema)
	var expiry sql.NullTime
	var eligible bool
	err := tx.QueryRowContext(ctx, `SELECT (`+stamp+`)+($4::double precision*INTERVAL '1 second'),COALESCE((`+stamp+`)<=NOW()-(($4::bigint+$5::bigint)::double precision*INTERVAL '1 second') AND updated_at<=NOW()-($5::double precision*INTERVAL '1 second') AND ((`+stamp+`)>$6::timestamptz-($4::double precision*INTERVAL '1 second') OR ($7::timestamptz IS NOT NULL AND (`+stamp+`)<=$7::timestamptz-($4::double precision*INTERVAL '1 second'))),FALSE) FROM db_documents WHERE project_id=$1 AND collection=$2 AND doc_id=$3 AND NOT is_deleted`, p, col, doc, *idx.ExpireAfterSeconds, idx.TTL.GraceSeconds, *idx.TTL.ActivationCutoff, idx.TTL.CatchUpThrough).Scan(&expiry, &eligible)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, dbErrors.ErrDocumentNotFound
	}
	if err != nil {
		return time.Time{}, false, err
	}
	if !expiry.Valid {
		return time.Time{}, false, nil
	}
	return expiry.Time, eligible, nil
}
func LogTTLDeleteTx(ctx context.Context, tx *sql.Tx, before *model.Document, idx *model.Index, actor string) error {
	metadata, err := json.Marshal(map[string]interface{}{"reason": "ttl", "index_id": idx.ID, "index_revision": idx.Revision, "index_generation": idx.Generation})
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO db_audit_logs(project_id,collection,document_id,operation,actor_id,actor_type,docs_affected,result,metadata)VALUES($1,$2,$3,'delete',$4,'system',1,'success',$5)`, before.ProjectID, before.Collection, before.DocID, actor, metadata)
	if err != nil {
		return err
	}
	// System deletes follow the existing UsageService's default SDK accounting.
	_, err = tx.ExecContext(ctx, `INSERT INTO db_usage_daily(project_id,date,deletes,requests,sdk_requests)VALUES($1,(NOW() AT TIME ZONE 'UTC')::date,1,1,1) ON CONFLICT(project_id,date)DO UPDATE SET deletes=db_usage_daily.deletes+1,requests=db_usage_daily.requests+1,sdk_requests=db_usage_daily.sdk_requests+1`, before.ProjectID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE db_collections SET document_count=GREATEST(document_count-1,0),size_bytes=GREATEST(size_bytes-$3,0) WHERE project_id=$1 AND path=$2`, before.ProjectID, before.Collection, before.SizeBytes)
	return err
}
func (r *documentRepository) DrainRealtimeOutbox(ctx context.Context, limit int, publish DocumentRealtimePublisher) (int, error) {
	if publish == nil {
		return 0, errors.New("realtime publisher unavailable")
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,project_id,collection,doc_key,event_type,payload FROM db_document_realtime_outbox WHERE delivered_at IS NULL AND (lease_until IS NULL OR lease_until<NOW()) ORDER BY created_at,id LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return 0, err
	}
	events := []*DocumentRealtimeEvent{}
	for rows.Next() {
		event := &DocumentRealtimeEvent{}
		var payload []byte
		if err = rows.Scan(&event.ID, &event.ProjectID, &event.Collection, &event.DocID, &event.EventType, &payload); err != nil {
			rows.Close()
			return 0, err
		}
		event.Document = &model.Document{}
		if err = json.Unmarshal(payload, event.Document); err != nil {
			rows.Close()
			return 0, err
		}
		events = append(events, event)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	lease := uuid.New()
	for _, event := range events {
		if _, err = tx.ExecContext(ctx, `UPDATE db_document_realtime_outbox SET lease_id=$3,lease_until=NOW()+INTERVAL '1 minute',attempts=attempts+1 WHERE project_id=$1 AND id=$2`, event.ProjectID, event.ID, lease); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	delivered := 0
	for _, event := range events {
		if err = publish(ctx, event); err != nil {
			// Release is best effort. A retained lease expires naturally; cleanup
			// must not prevent shutdown when a database lock is unavailable.
			releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_, _ = r.db.ExecContext(releaseCtx, `UPDATE db_document_realtime_outbox SET lease_id=NULL,lease_until=NULL,last_error_code='REALTIME_PUBLISH_FAILED' WHERE project_id=$1 AND id=$2 AND lease_id=$3`, event.ProjectID, event.ID, lease)
			cancel()
			return delivered, errors.New("realtime outbox publish failed")
		}
		result, e := r.db.ExecContext(ctx, `UPDATE db_document_realtime_outbox SET delivered_at=NOW(),lease_id=NULL,lease_until=NULL,last_error_code=NULL WHERE project_id=$1 AND id=$2 AND lease_id=$3 AND delivered_at IS NULL`, event.ProjectID, event.ID, lease)
		if e != nil {
			return delivered, e
		}
		n, e := result.RowsAffected()
		if e != nil {
			return delivered, e
		}
		if n != 1 {
			return delivered, errors.New("realtime outbox lease conflict")
		}
		delivered++
	}
	return delivered, nil
}
