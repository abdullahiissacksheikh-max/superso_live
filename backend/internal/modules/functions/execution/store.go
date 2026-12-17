package execution

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"reflect"
	"strings"
	"superso.io/core/internal/modules/functions/security"
	"time"
	"unicode/utf8"
)

func missingExecutionCapability(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		return r.IsNil()
	}
	return false
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(v string) bool {
	b, e := hex.DecodeString(v)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == v
}
func actor(p Principal) string {
	return digest([]byte(p.ProjectID.String() + ":" + p.KeyID.String() + ":" + p.OwnerID.String() + ":" + p.SubjectID))
}
func owner(p Principal) bool {
	return p.OwnerID != uuid.Nil && p.KeyID == uuid.Nil && p.SubjectID == ""
}
func (s *Store) authorize(ctx context.Context, tx *sql.Tx, p Principal, operation string, write bool) error {
	if p.ProjectID == uuid.Nil || p.Environment != "development" && p.Environment != "production" || !utf8.ValidString(p.SubjectID) || len(p.SubjectID) > 200 || strings.ContainsRune(p.SubjectID, 0) {
		return ErrDenied
	}
	var env, status string
	var archived bool
	var developer uuid.UUID
	err := tx.QueryRowContext(ctx, `SELECT environment::text,status::text,is_archived,developer_id FROM projects WHERE id=$1 FOR UPDATE`, p.ProjectID).Scan(&env, &status, &archived, &developer)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if env != p.Environment {
		return ErrDenied
	}
	if owner(p) {
		if developer != p.OwnerID {
			return ErrNotFound
		}
		var active bool
		if err = tx.QueryRowContext(ctx, `SELECT status='active' FROM admins WHERE id=$1 FOR SHARE`, p.OwnerID).Scan(&active); err != nil || !active {
			return ErrDenied
		}
	} else {
		if p.OwnerID != uuid.Nil || p.KeyID == uuid.Nil || archived || status != "active" {
			return ErrDenied
		}
		var permissions []byte
		var trusted bool
		err = tx.QueryRowContext(ctx, `SELECT permissions,trusted_server FROM api_keys WHERE id=$1 AND project_id=$2 AND is_active AND (expires_at IS NULL OR expires_at>clock_timestamp()) FOR SHARE`, p.KeyID, p.ProjectID).Scan(&permissions, &trusted)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		var scopes []string
		if json.Unmarshal(permissions, &scopes) != nil || !security.ApplicationScope(scopes, write) || p.SubjectID == "" && !trusted {
			return ErrDenied
		}
	}
	if operation == "admit" {
		var deleting bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&deleting); err != nil {
			return err
		}
		if archived || status != "active" || deleting {
			return ErrDenied
		}
	}
	if missingExecutionCapability(s.Authority) {
		return ErrUnavailable
	}
	if err = s.Authority.Authorize(ctx, tx, p, operation); err != nil {
		if errors.Is(err, ErrUnavailable) {
			return ErrUnavailable
		}
		return ErrDenied
	}
	return nil
}

const columns = `id,project_id,environment,created_at,function_id,deployment_id,state,attempt_count,deadline_at,cancel_requested_at IS NOT NULL,error_code,logs_incomplete`

type scanner interface{ Scan(...any) error }

func scan(row scanner) (Execution, error) {
	var out Execution
	err := row.Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.FunctionID, &out.DeploymentID, &out.State, &out.AttemptCount, &out.DeadlineAt, &out.CancelRequested, &out.ErrorCode, &out.LogsIncomplete)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}
func visible(ctx context.Context, tx *sql.Tx, p Principal, id uuid.UUID, lock bool) (Execution, error) {
	q := `SELECT ` + columns + ` FROM functions_executions WHERE id=$1 AND project_id=$2 AND environment=$3`
	args := []any{id, p.ProjectID, p.Environment}
	if !owner(p) {
		q += ` AND actor_type='application' AND actor_key_id=$4 AND subject_id IS NOT DISTINCT FROM nullif($5,'')`
		args = append(args, p.KeyID, p.SubjectID)
	}
	if lock {
		q += ` FOR UPDATE`
	}
	return scan(tx.QueryRowContext(ctx, q, args...))
}
func (s *Store) Status(ctx context.Context, p Principal, id uuid.UUID) (Execution, error) {
	return s.readStatus(ctx, p, id, "status", false)
}

// InvocationStatus is private application invocation authority, not an A02/A03
// read-scope bypass. It rechecks the original current key/subject with write+invoke.
func (s *Store) InvocationStatus(ctx context.Context, p Principal, id uuid.UUID) (Execution, error) {
	return s.readStatus(ctx, p, id, "invoke-status", true)
}
func (s *Store) readStatus(ctx context.Context, p Principal, id uuid.UUID, operation string, write bool) (Execution, error) {
	var out Execution
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	if err = s.authorize(ctx, tx, p, operation, write); err != nil {
		return out, err
	}
	out, err = visible(ctx, tx, p, id, false)
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}
func replay(ctx context.Context, tx *sql.Tx, p Principal, operation string, key uuid.UUID, hash string) (json.RawMessage, bool, error) {
	_, err := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, p.Environment, actor(p), operation, key)
	if err != nil {
		return nil, false, err
	}
	var stored string
	var reply json.RawMessage
	err = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, p.ProjectID, p.Environment, actor(p), operation, key).Scan(&stored, &reply)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if stored != hash {
		return nil, false, ErrConflict
	}
	return reply, true, nil
}
func record(ctx context.Context, tx *sql.Tx, p Principal, operation string, key, function, resource uuid.UUID, hash string, status int, reply any) error {
	b, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, p.Environment, actor(p), operation, function, key, hash, status, b)
	if err != nil {
		return err
	}
	kind, id := "application", p.KeyID.String()
	if owner(p) {
		kind, id = "owner", p.OwnerID.String()
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,'succeeded','{}',clock_timestamp(),clock_timestamp())`, p.ProjectID, p.Environment, id, kind, operation, resource, uuid.New())
	return err
}
