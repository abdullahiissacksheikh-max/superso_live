package triggers

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"regexp"
	"strings"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
	"unicode/utf8"
)

var eventName = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,99}$`)

func hash(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func (s *Store) begin(ctx context.Context) (*sql.Tx, error) {
	if s == nil || s.DB == nil {
		return nil, ErrUnavailable
	}
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, e
	}
	if _, e = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); e != nil {
		tx.Rollback()
		return nil, e
	}
	return tx, nil
}
func lock(ctx context.Context, tx *sql.Tx, p Principal, fid uuid.UUID, mutation bool) (string, error) {
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || fid == uuid.Nil {
		return "", ErrNotFound
	}
	mode := " FOR SHARE"
	if mutation {
		mode = " FOR UPDATE"
	}
	var env string
	var active bool
	e := tx.QueryRowContext(ctx, `SELECT environment::text,status='active' AND NOT is_archived FROM projects WHERE id=$1 AND developer_id=$2`+mode, p.ProjectID, p.DeveloperID).Scan(&env, &active)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if e != nil {
		return "", e
	}
	if env != "development" && env != "production" {
		return "", ErrConflict
	}
	if mutation {
		var fence bool
		if !active {
			return "", ErrConflict
		}
		if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete')`, p.ProjectID).Scan(&fence); e != nil {
			return "", e
		}
		if fence {
			return "", ErrConflict
		}
	}
	var state string
	e = tx.QueryRowContext(ctx, `SELECT state FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3`+mode, p.ProjectID, env, fid).Scan(&state)
	if errors.Is(e, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if e != nil {
		return "", e
	}
	if state == "deleted" || mutation && state == "deleting" {
		return "", ErrConflict
	}
	return env, nil
}

const triggerColumns = `id,project_id,environment,created_at,function_id,revision,name,type,enabled,event_type,resource_filter,input_template,http_secret_version_id`

func trigger(ctx context.Context, tx *sql.Tx, p Principal, env string, fid, tid uuid.UUID) (Trigger, error) {
	var t Trigger
	var template []byte
	e := tx.QueryRowContext(ctx, `SELECT `+triggerColumns+` FROM functions_triggers WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4 AND deleted_at IS NULL FOR UPDATE`, p.ProjectID, env, fid, tid).Scan(&t.ID, &t.ProjectID, &t.Environment, &t.CreatedAt, &t.FunctionID, &t.Revision, &t.Name, &t.Type, &t.Enabled, &t.EventType, &t.ResourceFilter, &template, &t.HTTPSecretVersionID)
	if errors.Is(e, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	t.InputTemplate = template
	return t, e
}
func validate(t Trigger) error {
	if t.Name == "" || strings.TrimSpace(t.Name) != t.Name || !utf8.ValidString(t.Name) || utf8.RuneCountInString(t.Name) > 63 || strings.ContainsRune(t.Name, 0) || (t.Type != "event" && t.Type != "schedule" && t.Type != "signed_http") {
		return ErrInvalid
	}
	if t.EventType != nil && (!eventName.MatchString(*t.EventType) || t.Type != "event") {
		return ErrInvalid
	}
	if t.Type == "event" && (t.EventType == nil || *t.EventType == "") {
		return ErrInvalid
	}
	if t.ResourceFilter != nil && (!utf8.ValidString(*t.ResourceFilter) || utf8.RuneCountInString(*t.ResourceFilter) > 200 || strings.ContainsRune(*t.ResourceFilter, 0)) {
		return ErrInvalid
	}
	if len(t.InputTemplate) > 0 && fnruntime.ValidateJSON(t.InputTemplate, 256<<10) != nil {
		return ErrInvalid
	}
	if t.HTTPSecretVersionID != nil && (t.Type != "signed_http" || *t.HTTPSecretVersionID == uuid.Nil) {
		return ErrInvalid
	}
	return nil
}
func secret(ctx context.Context, tx *sql.Tx, t Trigger) error {
	if t.HTTPSecretVersionID == nil {
		return nil
	}
	var valid bool
	e := tx.QueryRowContext(ctx, `SELECT NOT v.revoked AND v.purged_at IS NULL AND NOT s.revoked AND s.deleted_at IS NULL AND NOT EXISTS(SELECT FROM functions_secret_refs r WHERE r.secret_id=s.id) FROM functions_secret_versions v JOIN functions_secrets s ON s.id=v.secret_id WHERE v.id=$1 AND v.project_id=$2 AND v.environment=$3 FOR SHARE OF v,s`, t.HTTPSecretVersionID, t.ProjectID, t.Environment).Scan(&valid)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrNotFound
	}
	if e != nil {
		return e
	}
	if !valid {
		return ErrConflict
	}
	return nil
}
func (s *Store) qualified(ctx context.Context, tx *sql.Tx, t Trigger, schedule *Schedule, event *Event) error {
	if !t.Enabled {
		return nil
	}
	if t.Type == "event" {
		_, native := s.Admission.(*NativeAdmission)
		a := s.documentAdapter()
		if native || a != nil {
			if a == nil || s.DB == nil || a.DocumentDatabase() != s.DB || schedule != nil || !ValidDocumentTrigger(t, event) {
				return ErrUnavailable
			}
		}
	}
	if t.Type == "signed_http" || s.Qualifier == nil || s.Admission == nil {
		return ErrUnavailable
	}
	var enabled bool
	if e := tx.QueryRowContext(ctx, `SELECT enabled AND state='enabled' FROM functions_functions WHERE id=$1`, t.FunctionID).Scan(&enabled); e != nil {
		return e
	}
	if !enabled {
		return ErrConflict
	}
	if t.Type == "schedule" && schedule == nil {
		var e error
		v, e := scheduleRow(ctx, tx, t.ProjectID, t.Environment, t.ID)
		if e != nil {
			return ErrUnavailable
		}
		schedule = &v
	}
	return s.Qualifier.Check(ctx, tx, t, schedule, event)
}
func (s *Store) mutate(ctx context.Context, p Principal, fid, tid, key uuid.UUID, op string, body any, status int, apply func(context.Context, *sql.Tx, string) (any, error)) (json.RawMessage, error) {
	if key == uuid.Nil {
		return nil, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	tx, e := s.begin(ctx)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	env, e := lock(ctx, tx, p, fid, true)
	if e != nil {
		return nil, e
	}
	request, e := json.Marshal(struct {
		Function, Trigger uuid.UUID
		Body              any
	}{fid, tid, body})
	if e != nil {
		return nil, ErrInvalid
	}
	digest := hash(request)
	actor := hash([]byte("owner:" + p.DeveloperID.String()))
	if _, e = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actor, op, key); e != nil {
		return nil, e
	}
	var prior string
	var reply json.RawMessage
	e = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5`, p.ProjectID, env, actor, op, key).Scan(&prior, &reply)
	if e == nil {
		if prior != digest {
			return nil, ErrConflict
		}
		return reply, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	var before any
	if tid != uuid.Nil {
		priorTrigger, err := trigger(ctx, tx, p, env, fid, tid)
		if err != nil {
			return nil, err
		}
		before = priorTrigger
		if op == "M44" || op == "M46" {
			oldSchedule, err := scheduleRow(ctx, tx, p.ProjectID, env, tid)
			if err != nil && !errors.Is(err, ErrNotFound) {
				return nil, err
			}
			var prior any
			if err == nil {
				prior = oldSchedule
			}
			before = map[string]any{"trigger": sanitized(priorTrigger), "schedule": prior}
		}
	}
	result, e := apply(ctx, tx, env)
	if e != nil {
		return nil, e
	}
	reply, e = json.Marshal(result)
	if e != nil {
		return nil, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, actor, op, fid, key, digest, status, []byte(reply)); e != nil {
		return nil, e
	}
	// Sanitize audit snapshots: secret-version identity is metadata, never value.
	meta, _ := json.Marshal(map[string]any{"before": sanitized(before), "after": sanitized(result)})
	resource := tid
	if resource == uuid.Nil {
		resource = fid
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_audit(project_id,environment,actor_id,actor_type,action,resource_id,request_id,outcome,metadata,created_at,updated_at) VALUES($1,$2,$3,'owner',$4,$5,$6,'succeeded',$7,clock_timestamp(),clock_timestamp())`, p.ProjectID, env, p.DeveloperID.String(), op, resource, key, meta); e != nil {
		return nil, e
	}
	return reply, tx.Commit()
}
func raw(v json.RawMessage) any {
	if len(v) == 0 {
		return nil
	}
	return []byte(v)
}
func decode[T any](r json.RawMessage, e error) (T, error) {
	var out T
	if e != nil {
		return out, e
	}
	if json.Unmarshal(r, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}

func sanitized(v any) any {
	b, _ := json.Marshal(v)
	var out map[string]any
	if json.Unmarshal(b, &out) != nil {
		return v
	}
	if input, ok := out["input_template"]; ok {
		raw, _ := json.Marshal(input)
		delete(out, "input_template")
		out["input_template_sha256"] = hash(raw)
	}
	return out
}
