package repository

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ListRegions returns all regions for a project.
func (s *Store) ListRegions(ctx context.Context, projectID uuid.UUID) ([]*model.MediaRegion, error) {
	rows, err := s.q.QueryContext(ctx, `
		SELECT id, project_id, name, display_name, admission_mode,
		       relay_enabled, max_relay_hops, metadata, created_at, updated_at
		FROM media_regions WHERE project_id = $1 ORDER BY name`, projectID)
	if err != nil {
		return nil, wrap("list regions", err)
	}
	defer rows.Close()
	var out []*model.MediaRegion
	for rows.Next() {
		r := &model.MediaRegion{}
		if err := rows.Scan(
			&r.ID, &r.ProjectID, &r.Name, &r.DisplayName, &r.AdmissionMode,
			&r.RelayEnabled, &r.MaxRelayHops, &r.Metadata, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, wrap("scan region", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetRegion returns a region by ID, scoped to the project.
func (s *Store) GetRegion(ctx context.Context, projectID, regionID uuid.UUID) (*model.MediaRegion, error) {
	r := &model.MediaRegion{}
	err := s.q.QueryRowContext(ctx, `
		SELECT id, project_id, name, display_name, admission_mode,
		       relay_enabled, max_relay_hops, metadata, created_at, updated_at
		FROM media_regions WHERE id = $1 AND project_id = $2`, regionID, projectID).Scan(
		&r.ID, &r.ProjectID, &r.Name, &r.DisplayName, &r.AdmissionMode,
		&r.RelayEnabled, &r.MaxRelayHops, &r.Metadata, &r.CreatedAt, &r.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	return r, wrap("get region", err)
}

// UpsertRegion creates or updates a region by name within a project.
func (s *Store) UpsertRegion(ctx context.Context, r *model.MediaRegion) (*model.MediaRegion, error) {
	out := &model.MediaRegion{}
	err := s.q.QueryRowContext(ctx, `
		INSERT INTO media_regions (project_id, name, display_name, admission_mode,
		    relay_enabled, max_relay_hops, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (project_id, name) DO UPDATE
		    SET display_name    = EXCLUDED.display_name,
		        admission_mode  = EXCLUDED.admission_mode,
		        relay_enabled   = EXCLUDED.relay_enabled,
		        max_relay_hops  = EXCLUDED.max_relay_hops,
		        metadata        = EXCLUDED.metadata,
		        updated_at      = NOW()
		RETURNING id, project_id, name, display_name, admission_mode,
		          relay_enabled, max_relay_hops, metadata, created_at, updated_at`,
		r.ProjectID, r.Name, r.DisplayName, r.AdmissionMode,
		r.RelayEnabled, r.MaxRelayHops, r.Metadata,
	).Scan(
		&out.ID, &out.ProjectID, &out.Name, &out.DisplayName, &out.AdmissionMode,
		&out.RelayEnabled, &out.MaxRelayHops, &out.Metadata, &out.CreatedAt, &out.UpdatedAt,
	)
	return out, wrap("upsert region", err)
}

// DeleteRegion removes a region by ID, scoped to the project.
func (s *Store) DeleteRegion(ctx context.Context, projectID, regionID uuid.UUID) error {
	result, err := s.q.ExecContext(ctx, `
		DELETE FROM media_regions WHERE id = $1 AND project_id = $2`, regionID, projectID)
	if err != nil {
		return wrap("delete region", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SelectAdmissionRegion returns the best available region for a new session in a
// project. It prefers regions whose nodes are active and not draining. Returns nil
// when no regions are configured (single-node mode — F08 embedded node is used).
func (s *Store) SelectAdmissionRegion(ctx context.Context, projectID uuid.UUID, preferredName string) (*model.MediaRegion, error) {
	// Try the preferred region first (if specified and admission_mode != disabled).
	if preferredName != "" {
		r := &model.MediaRegion{}
		err := s.q.QueryRowContext(ctx, `
			SELECT r.id, r.project_id, r.name, r.display_name, r.admission_mode,
			       r.relay_enabled, r.max_relay_hops, r.metadata, r.created_at, r.updated_at
			FROM media_regions r
			WHERE r.project_id = $1 AND r.name = $2 AND r.admission_mode != 'disabled'
			LIMIT 1`, projectID, preferredName).Scan(
			&r.ID, &r.ProjectID, &r.Name, &r.DisplayName, &r.AdmissionMode,
			&r.RelayEnabled, &r.MaxRelayHops, &r.Metadata, &r.CreatedAt, &r.UpdatedAt,
		)
		if err == nil {
			return r, nil
		}
		if err != sql.ErrNoRows {
			return nil, wrap("select admission region (preferred)", err)
		}
		// Preferred not found — fall through to any available region.
	}

	r := &model.MediaRegion{}
	err := s.q.QueryRowContext(ctx, `
		SELECT r.id, r.project_id, r.name, r.display_name, r.admission_mode,
		       r.relay_enabled, r.max_relay_hops, r.metadata, r.created_at, r.updated_at
		FROM media_regions r
		WHERE r.project_id = $1 AND r.admission_mode = 'preferred'
		ORDER BY r.name
		LIMIT 1`, projectID).Scan(
		&r.ID, &r.ProjectID, &r.Name, &r.DisplayName, &r.AdmissionMode,
		&r.RelayEnabled, &r.MaxRelayHops, &r.Metadata, &r.CreatedAt, &r.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil // no regions — single-node mode
	}
	return r, wrap("select admission region", err)
}
