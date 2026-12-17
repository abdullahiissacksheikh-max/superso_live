package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"regexp"
	"strings"
	"superso.io/core/internal/modules/functions/security"
	"unicode/utf8"
)

var envName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)

func validName(name string) bool {
	return envName.MatchString(name) && !strings.HasPrefix(name, "SUPERSO_")
}
func validValue(value []byte) bool { return len(value) > 0 && len(value) <= 16384 && utf8.Valid(value) }

type scanner interface{ Scan(...any) error }

// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
const secretColumns = `id,project_id,environment,created_at,name,active_version_id,revoked`
const versionColumns = `id,project_id,environment,created_at,secret_id,number,revoked,purged_at`

func scanSecret(row scanner) (Secret, error) {
	var out Secret
	err := row.Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.Name, &out.ActiveVersionID, &out.Revoked)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}
func scanVersion(row scanner) (SecretVersion, error) {
	var out SecretVersion
	err := row.Scan(&out.ID, &out.ProjectID, &out.Environment, &out.CreatedAt, &out.SecretID, &out.Number, &out.Revoked, &out.PurgedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return out, err
}
func (s *Store) insertVersion(ctx context.Context, tx *sql.Tx, p Principal, env string, secret uuid.UUID, number int64, value []byte) (SecretVersion, error) {
	if s.Custody == nil {
		return SecretVersion{}, ErrUnavailable
	}
	keyID := s.Custody.KeyID()
	if keyID == "" || len(keyID) > 120 {
		return SecretVersion{}, ErrUnavailable
	}
	ciphertext, wrapped, nonce, err := s.Custody.Seal(ctx, security.SecretBinding{ProjectID: p.ProjectID, Environment: env, SecretID: secret, Version: number, KeyID: keyID}, value)
	if err != nil {
		return SecretVersion{}, ErrUnavailable
	}
	if len(ciphertext) != len(value)+16 || len(wrapped) < 29 || len(nonce) != 12 {
		return SecretVersion{}, ErrUnavailable
	}
	return scanVersion(tx.QueryRowContext(ctx, `INSERT INTO functions_secret_versions(created_at,project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce) VALUES(clock_timestamp(),$1,$2,$3,$4,$5,$6,$7,$8) RETURNING `+versionColumns, p.ProjectID, env, secret, number, ciphertext, wrapped, keyID, nonce))
}
func (s *Store) CreateSecret(ctx context.Context, p Principal, key uuid.UUID, name string, value []byte) (Secret, error) {
	var out Secret
	if !validName(name) || !validValue(value) {
		return out, ErrInvalid
	}
	reply, err := s.mutate(ctx, p, key, "M49", uuid.Nil, struct{ Name, Value string }{name, string(value)}, true, 201, func(tx *sql.Tx, env string) (any, error) {
		secret, err := scanSecret(tx.QueryRowContext(ctx, `INSERT INTO functions_secrets(created_at,project_id,environment,name) VALUES(clock_timestamp(),$1,$2,$3) RETURNING `+secretColumns, p.ProjectID, env, name))
		if err != nil {
			return nil, err
		}
		version, err := s.insertVersion(ctx, tx, p, env, secret.ID, 1, value)
		if err != nil {
			return nil, err
		}
		secret.ActiveVersionID = &version.ID
		_, err = tx.ExecContext(ctx, `UPDATE functions_secrets SET active_version_id=$2 WHERE id=$1`, secret.ID, version.ID)
		return secret, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
func (s *Store) GetSecret(ctx context.Context, p Principal, id uuid.UUID) (Secret, error) {
	var out Secret
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	env, err := project(ctx, tx, p, false)
	if err != nil {
		return out, err
	}
	out, err = scanSecret(tx.QueryRowContext(ctx, `SELECT `+secretColumns+` FROM functions_secrets WHERE id=$1 AND project_id=$2 AND environment=$3 AND deleted_at IS NULL`, id, p.ProjectID, env))
	if err != nil {
		return out, err
	}
	return out, tx.Commit()
}
func (s *Store) RotateSecret(ctx context.Context, p Principal, key, secret uuid.UUID, value []byte) (SecretVersion, error) {
	var out SecretVersion
	if !validValue(value) || secret == uuid.Nil {
		return out, ErrInvalid
	}
	reply, err := s.mutate(ctx, p, key, "M51", secret, struct{ Value string }{string(value)}, true, 201, func(tx *sql.Tx, env string) (any, error) {
		var revoked bool
		err := tx.QueryRowContext(ctx, `SELECT revoked FROM functions_secrets WHERE id=$1 AND project_id=$2 AND environment=$3 AND deleted_at IS NULL FOR UPDATE`, secret, p.ProjectID, env).Scan(&revoked)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if revoked {
			return nil, ErrConflict
		}
		var number int64
		if err = tx.QueryRowContext(ctx, `SELECT coalesce(max(number),0)+1 FROM functions_secret_versions WHERE secret_id=$1`, secret).Scan(&number); err != nil {
			return nil, err
		}
		version, err := s.insertVersion(ctx, tx, p, env, secret, number, value)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_secrets SET active_version_id=$2,updated_at=clock_timestamp() WHERE id=$1`, secret, version.ID)
		return version, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
func (s *Store) RevokeSecretVersion(ctx context.Context, p Principal, key, secret, version uuid.UUID, reason string) (Ack, error) {
	var out Ack
	if secret == uuid.Nil || version == uuid.Nil || !utf8.ValidString(reason) || utf8.RuneCountInString(reason) > 200 {
		return out, ErrInvalid
	}
	reply, err := s.mutate(ctx, p, key, "M53", secret, struct {
		Version uuid.UUID
		Reason  string
	}{version, reason}, false, 200, func(tx *sql.Tx, env string) (any, error) {
		var found uuid.UUID
		err := tx.QueryRowContext(ctx, `SELECT id FROM functions_secrets WHERE id=$1 AND project_id=$2 AND environment=$3 AND deleted_at IS NULL FOR UPDATE`, secret, p.ProjectID, env).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		var revoked bool
		err = tx.QueryRowContext(ctx, `SELECT revoked FROM functions_secret_versions WHERE id=$1 AND secret_id=$2 AND project_id=$3 AND environment=$4 FOR UPDATE`, version, secret, p.ProjectID, env).Scan(&revoked)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if revoked {
			return Ack{Accepted: true}, nil
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_secret_versions SET revoked=true,updated_at=clock_timestamp() WHERE id=$1`, version)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_secrets SET policy_epoch=policy_epoch+1,active_version_id=CASE WHEN active_version_id=$2 THEN NULL ELSE active_version_id END,updated_at=clock_timestamp() WHERE id=$1`, secret, version)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_functions f SET policy_epoch=policy_epoch+1,updated_at=clock_timestamp() WHERE project_id=$1 AND environment=$2 AND EXISTS(SELECT 1 FROM functions_deployments d JOIN functions_secret_refs ref ON ref.configuration_id=d.configuration_id WHERE d.function_id=f.id AND ref.version_id=$3 AND (d.id=f.active_deployment_id OR EXISTS(SELECT 1 FROM functions_executions e WHERE e.deployment_id=d.id AND e.state IN ('queued','leased','running','retry_wait'))))`, p.ProjectID, env, version)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_executions e SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE e.project_id=$1 AND e.environment=$2 AND e.state IN ('queued','leased','running','retry_wait') AND EXISTS(SELECT 1 FROM functions_deployments d JOIN functions_secret_refs ref ON ref.configuration_id=d.configuration_id WHERE d.id=e.deployment_id AND ref.version_id=$3)`, p.ProjectID, env, version)
		return Ack{Accepted: true}, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
func (s *Store) DeleteSecret(ctx context.Context, p Principal, key, secret uuid.UUID) (Operation, error) {
	var out Operation
	if secret == uuid.Nil {
		return out, ErrInvalid
	}
	reply, err := s.mutate(ctx, p, key, "M54", secret, struct{}{}, false, 202, func(tx *sql.Tx, env string) (any, error) {
		var found uuid.UUID
		err := tx.QueryRowContext(ctx, `SELECT id FROM functions_secrets WHERE id=$1 AND project_id=$2 AND environment=$3 AND deleted_at IS NULL FOR UPDATE`, secret, p.ProjectID, env).Scan(&found)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		var active bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_secret_refs WHERE secret_id=$1)`, secret).Scan(&active)
		if err != nil {
			return nil, err
		}
		if active {
			return nil, ErrConflict
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_secrets SET revoked=true,active_version_id=NULL,policy_epoch=policy_epoch+1,deleted_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, secret)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx, `UPDATE functions_secret_versions SET revoked=true,updated_at=clock_timestamp() WHERE secret_id=$1`, secret)
		if err != nil {
			return nil, err
		}
		var op Operation
		err = tx.QueryRowContext(ctx, `INSERT INTO functions_operations(created_at,project_id,environment,kind,resource_id,state) VALUES(clock_timestamp(),$1,$2,'secret_delete',$3,'pending') RETURNING id,project_id,environment,created_at,kind,resource_id,state`, p.ProjectID, env, secret).Scan(&op.ID, &op.ProjectID, &op.Environment, &op.CreatedAt, &op.Kind, &op.ResourceID, &op.State)
		return op, err
	})
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(reply, &out)
	return out, err
}
