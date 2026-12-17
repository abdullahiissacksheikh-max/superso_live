package execution

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

const inputCacheSchema = "superso.functions.input-admission/1"

type inputCache struct {
	Schema           string   `json:"schema"`
	FingerprintKeyID string   `json:"fingerprint_key_id"`
	Accepted         Accepted `json:"accepted"`
}

var inputKeyID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

func exactInputJSON(raw []byte, out any, required []string, optional ...string) error {
	if fnruntime.ValidateJSON(raw, 16<<10) != nil {
		return ErrUnavailable
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return ErrUnavailable
	}
	for _, k := range required {
		v := fields[k]
		if v == nil || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			return ErrUnavailable
		}
	}
	for k := range fields {
		known := false
		for _, v := range append(append([]string{}, required...), optional...) {
			if k == v {
				known = true
			}
		}
		if !known {
			return ErrUnavailable
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrUnavailable
	}
	return nil
}
func decodeAcceptedCache(raw []byte, out *Accepted) error {
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	if fields["schema"] != nil {
		var c inputCache
		if exactInputJSON(raw, &c, []string{"schema", "fingerprint_key_id", "accepted"}) != nil || c.Schema != inputCacheSchema || !inputKeyID.MatchString(c.FingerprintKeyID) {
			return ErrUnavailable
		}
		raw = fields["accepted"]
	}
	if exactInputJSON(raw, out, []string{"kind", "execution"}) != nil {
		return ErrUnavailable
	}
	_ = json.Unmarshal(raw, &fields)
	var e Execution
	if exactInputJSON(fields["execution"], &e, []string{"id", "project_id", "environment", "created_at", "function_id", "deployment_id", "state", "attempt_count", "deadline_at", "cancel_requested", "logs_incomplete"}, "error_code") != nil {
		return ErrUnavailable
	}
	out.Execution = e
	return nil
}
func acceptedFor(a Accepted, p Principal, f uuid.UUID) bool {
	e := a.Execution
	return a.Kind == "accepted" && e.ID != uuid.Nil && e.ProjectID == p.ProjectID && e.Environment == p.Environment && e.FunctionID == f && e.DeploymentID != uuid.Nil && !e.CreatedAt.IsZero() && !e.DeadlineAt.IsZero() && e.State == "queued" && e.AttemptCount == 0 && !e.CancelRequested && e.ErrorCode == nil && !e.LogsIncomplete
}
func inputOperation(p Principal) string {
	if owner(p) {
		return "M32"
	}
	return "A01"
}
func inputCacheLookup(ctx context.Context, tx *sql.Tx, p Principal, f, key uuid.UUID) (inputCache, string, bool, error) {
	var c inputCache
	if _, e := tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at<=clock_timestamp()`, p.ProjectID, p.Environment, actor(p), inputOperation(p), key); e != nil {
		return c, "", false, e
	}
	var raw []byte
	var hash string
	var function uuid.UUID
	var status int
	e := tx.QueryRowContext(ctx, `SELECT function_id,request_hash,response_status,response_metadata FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 AND expires_at>clock_timestamp()`, p.ProjectID, p.Environment, actor(p), inputOperation(p), key).Scan(&function, &hash, &status, &raw)
	if errors.Is(e, sql.ErrNoRows) {
		return c, "", false, nil
	}
	if e != nil {
		return c, "", false, e
	}
	if function != f {
		return c, "", false, ErrConflict
	}
	if exactInputJSON(raw, &c, []string{"schema", "fingerprint_key_id", "accepted"}) != nil || c.Schema != inputCacheSchema || !inputKeyID.MatchString(c.FingerprintKeyID) || status != 202 || !validDigest(hash) || decodeAcceptedCache(raw, &c.Accepted) != nil || !acceptedFor(c.Accepted, p, f) {
		return c, "", false, ErrUnavailable
	}
	return c, hash, true, nil
}
