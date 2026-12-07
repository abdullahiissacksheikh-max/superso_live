package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/auth/model"
)

type IdentityFieldRepository interface {
	List(ctx context.Context, projectID uuid.UUID) ([]model.IdentityField, error)
	Replace(ctx context.Context, projectID uuid.UUID, fields []model.IdentityField) error
}

type identityFieldRepository struct{ db *database.DB }

func NewIdentityFieldRepository(db *database.DB) IdentityFieldRepository { return &identityFieldRepository{db: db} }

func (r *identityFieldRepository) List(ctx context.Context, projectID uuid.UUID) ([]model.IdentityField, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT field_key, field_type, required, default_value,
		visible_to_user, writable_by_user, max_length FROM auth_identity_fields WHERE project_id=$1 ORDER BY field_key`, projectID)
	if err != nil { return nil, err }
	defer rows.Close()
	fields := []model.IdentityField{}
	for rows.Next() {
		var f model.IdentityField
		var raw []byte
		if err := rows.Scan(&f.Key, &f.Type, &f.Required, &raw, &f.VisibleToUser, &f.WritableByUser, &f.MaxLength); err != nil { return nil, err }
		if len(raw) != 0 { if err := json.Unmarshal(raw, &f.DefaultValue); err != nil { return nil, fmt.Errorf("decode field default: %w", err) } }
		fields = append(fields, f)
	}
	return fields, rows.Err()
}

func (r *identityFieldRepository) Replace(ctx context.Context, projectID uuid.UUID, fields []model.IdentityField) error {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil { return err }
	defer tx.Rollback() //nolint:errcheck
	// Lock the project row so concurrent field updates serialize even if the
	// field table is empty. A removed definition never deletes existing data.
	var exists uuid.UUID
	if err := tx.QueryRowContext(ctx, `SELECT id FROM projects WHERE id=$1 FOR UPDATE`, projectID).Scan(&exists); err != nil { return err }
	if _, err := tx.ExecContext(ctx, `DELETE FROM auth_identity_fields WHERE project_id=$1`, projectID); err != nil { return err }
	for _, f := range fields {
		var defaultJSON interface{}
		if f.DefaultValue != nil {
			encoded, err := json.Marshal(f.DefaultValue)
			if err != nil { return err }
			defaultJSON = string(encoded)
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO auth_identity_fields
			(project_id,field_key,field_type,required,default_value,visible_to_user,writable_by_user,max_length)
			VALUES ($1,$2,$3,$4,$5::jsonb,$6,$7,$8)`, projectID, f.Key, f.Type, f.Required, defaultJSON, f.VisibleToUser, f.WritableByUser, f.MaxLength)
		if err != nil { return err }
	}
	return tx.Commit()
}
