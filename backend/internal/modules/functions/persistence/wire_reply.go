package persistence

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// These private replay records are exact successful service projections, not
// user JSON. Never let zero-valued decoding manufacture a successful response.
// Validation runs before commit under the owning project lock, including replay.
func validateMutationReply(ctx context.Context, tx *sql.Tx, s Scope, fid uuid.UUID, operation string, request, reply []byte) error {
	if len(reply) == 0 || len(reply) > 64<<10 {
		return ErrIdempotencyCorrupt
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(reply, &fields) != nil || fields == nil {
		return ErrIdempotencyCorrupt
	}
	var required []string
	switch operation {
	case "M27":
		required = []string{"id", "project_id", "environment", "created_at", "function_id", "version_id", "configuration_id", "state", "cancel_requested"}
	case "M04":
		required = []string{"id", "project_id", "environment", "name", "description", "runtime_id", "enabled", "state", "generation", "active_deployment_id", "created_at", "updated_at"}
	default:
		return ErrIdempotencyCorrupt
	}
	if len(fields) != len(required) {
		return ErrIdempotencyCorrupt
	}
	for _, key := range required {
		v, ok := fields[key]
		if !ok || (bytes.Equal(bytes.TrimSpace(v), []byte("null")) && !(operation == "M04" && key == "active_deployment_id")) {
			return ErrIdempotencyCorrupt
		}
	}
	decode := func(out any) error {
		d := json.NewDecoder(bytes.NewReader(reply))
		d.DisallowUnknownFields()
		return d.Decode(out)
	}
	if operation == "M27" {
		var bound struct {
			Function, Deployment uuid.UUID
			Expected             int64
		}
		var value Deployment
		if json.Unmarshal(request, &bound) != nil || bound.Function != fid || bound.Deployment == uuid.Nil || bound.Expected < 0 || decode(&value) != nil || value.ID != bound.Deployment || value.ProjectID != s.ProjectID || value.Environment != s.Environment || value.FunctionID != fid || value.State != "active" || value.CancelRequested || value.CreatedAt.IsZero() {
			return ErrIdempotencyCorrupt
		}
		var version, configuration uuid.UUID
		var created time.Time
		if e := tx.QueryRowContext(ctx, `SELECT version_id,configuration_id,created_at FROM functions_deployments WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4`, s.ProjectID, s.Environment, fid, bound.Deployment).Scan(&version, &configuration, &created); e != nil {
			return ErrIdempotencyCorrupt
		}
		if value.VersionID != version || value.ConfigurationID != configuration || !value.CreatedAt.Equal(created) {
			return ErrIdempotencyCorrupt
		}
		return nil
	}
	var bound struct {
		Function uuid.UUID `json:"function_id"`
		Expected int64     `json:"expected_generation"`
		Enabled  bool      `json:"enabled"`
	}
	var value Function
	if json.Unmarshal(request, &bound) != nil || bound.Function != fid || bound.Expected < 0 || bound.Enabled || decode(&value) != nil || value.ID != fid || value.ProjectID != s.ProjectID || value.Environment != s.Environment || value.Enabled || value.State != "disabled" || value.RuntimeID == "" || value.Name == "" || value.CreatedAt.IsZero() || value.UpdatedAt.Before(value.CreatedAt) || (value.Generation != bound.Expected && value.Generation != bound.Expected+1) {
		return ErrIdempotencyCorrupt
	}
	var created time.Time
	if e := tx.QueryRowContext(ctx, `SELECT created_at FROM functions_functions WHERE project_id=$1 AND environment=$2 AND id=$3`, s.ProjectID, s.Environment, fid).Scan(&created); e != nil || !created.Equal(value.CreatedAt) {
		return ErrIdempotencyCorrupt
	}
	if value.ActiveDeploymentID != nil {
		var exists bool
		if e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_deployments WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND id=$4)`, s.ProjectID, s.Environment, fid, *value.ActiveDeploymentID).Scan(&exists); e != nil || !exists {
			return ErrIdempotencyCorrupt
		}
	}
	return nil
}
