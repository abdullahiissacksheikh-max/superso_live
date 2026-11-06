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
	"superso.io/core/internal/modules/database/model"
)

// RulesRepository manages security rules per project and collection.
type RulesRepository interface {
	Upsert(ctx context.Context, projectID uuid.UUID, collection *string, rules model.RuleSet) (*model.Rules, error)
	Get(ctx context.Context, projectID uuid.UUID, collection *string) (*model.Rules, error)
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Rules, error)
	Deploy(ctx context.Context, projectID uuid.UUID, collection *string, deployedBy string) error
	// Delete removes the rule set for a specific collection.
	// The project-level default rule (collection IS NULL) cannot be deleted.
	Delete(ctx context.Context, projectID uuid.UUID, collection string) error
}

type rulesRepository struct{ db *database.DB }

func NewRulesRepository(db *database.DB) RulesRepository {
	return &rulesRepository{db: db}
}

func (r *rulesRepository) Upsert(ctx context.Context, projectID uuid.UUID, collection *string, rules model.RuleSet) (*model.Rules, error) {
	rulesJSON, err := json.Marshal(rules)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	id := uuid.New()

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO db_rules (id, project_id, collection, rules, version, is_deployed, created_at, updated_at)
		VALUES ($1, $2, $3, $4, 1, FALSE, $5, $5)
		ON CONFLICT (project_id, collection) DO UPDATE
		  SET rules = EXCLUDED.rules,
		      version = db_rules.version + 1,
		      is_deployed = FALSE,
		      updated_at = $5`,
		id, projectID, collection, rulesJSON, now,
	)
	if err != nil {
		return nil, fmt.Errorf("rulesRepository.Upsert: %w", err)
	}
	return r.Get(ctx, projectID, collection)
}

func (r *rulesRepository) Get(ctx context.Context, projectID uuid.UUID, collection *string) (*model.Rules, error) {
	var row *sql.Row
	if collection == nil {
		row = r.db.QueryRowContext(ctx,
			`SELECT id, project_id, collection, rules, version, is_deployed, deployed_at, deployed_by, created_at, updated_at
			 FROM db_rules WHERE project_id = $1 AND collection IS NULL`,
			projectID,
		)
	} else {
		row = r.db.QueryRowContext(ctx,
			`SELECT id, project_id, collection, rules, version, is_deployed, deployed_at, deployed_by, created_at, updated_at
			 FROM db_rules WHERE project_id = $1 AND collection = $2`,
			projectID, *collection,
		)
	}
	return r.scan(row)
}

func (r *rulesRepository) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Rules, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, project_id, collection, rules, version, is_deployed, deployed_at, deployed_by, created_at, updated_at
		 FROM db_rules WHERE project_id = $1 ORDER BY collection ASC NULLS FIRST`,
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*model.Rules
	for rows.Next() {
		rule := &model.Rules{}
		var collNullable sql.NullString
		var rulesJSON []byte
		var deployedAt sql.NullTime
		var deployedBy sql.NullString

		err := rows.Scan(
			&rule.ID, &rule.ProjectID, &collNullable, &rulesJSON,
			&rule.Version, &rule.IsDeployed, &deployedAt, &deployedBy,
			&rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(rulesJSON, &rule.Rules); err != nil {
			return nil, err
		}
		if collNullable.Valid {
			rule.Collection = &collNullable.String
		}
		if deployedAt.Valid {
			t := deployedAt.Time
			rule.DeployedAt = &t
		}
		if deployedBy.Valid {
			rule.DeployedBy = &deployedBy.String
		}
		out = append(out, rule)
	}
	return out, rows.Err()
}

func (r *rulesRepository) Deploy(ctx context.Context, projectID uuid.UUID, collection *string, deployedBy string) error {
	now := time.Now().UTC()
	var err error
	if collection == nil {
		_, err = r.db.ExecContext(ctx,
			`UPDATE db_rules SET is_deployed = TRUE, deployed_at = $2, deployed_by = $3, updated_at = $2
			 WHERE project_id = $1 AND collection IS NULL`,
			projectID, now, deployedBy,
		)
	} else {
		_, err = r.db.ExecContext(ctx,
			`UPDATE db_rules SET is_deployed = TRUE, deployed_at = $2, deployed_by = $3, updated_at = $2
			 WHERE project_id = $1 AND collection = $4`,
			projectID, now, deployedBy, *collection,
		)
	}
	return err
}

func (r *rulesRepository) Delete(ctx context.Context, projectID uuid.UUID, collection string) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM db_rules WHERE project_id = $1 AND collection = $2`,
		projectID, collection,
	)
	if err != nil {
		return fmt.Errorf("rulesRepository.Delete: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("rulesRepository.Delete: rule not found for collection %q", collection)
	}
	return nil
}

func (r *rulesRepository) scan(row *sql.Row) (*model.Rules, error) {
	rule := &model.Rules{}
	var collNullable sql.NullString
	var rulesJSON []byte
	var deployedAt sql.NullTime
	var deployedBy sql.NullString

	err := row.Scan(
		&rule.ID, &rule.ProjectID, &collNullable, &rulesJSON,
		&rule.Version, &rule.IsDeployed, &deployedAt, &deployedBy,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Return default deny-all rules when none exist
			return &model.Rules{
				ProjectID: projectID(rule),
				Rules:     model.DefaultRuleSet,
				Version:   0,
			}, nil
		}
		return nil, fmt.Errorf("rulesRepository.scan: %w", err)
	}
	if err := json.Unmarshal(rulesJSON, &rule.Rules); err != nil {
		return nil, err
	}
	if collNullable.Valid {
		rule.Collection = &collNullable.String
	}
	if deployedAt.Valid {
		t := deployedAt.Time
		rule.DeployedAt = &t
	}
	if deployedBy.Valid {
		rule.DeployedBy = &deployedBy.String
	}
	return rule, nil
}

func projectID(r *model.Rules) uuid.UUID {
	return r.ProjectID
}
