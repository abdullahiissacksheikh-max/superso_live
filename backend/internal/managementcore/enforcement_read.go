package managementcore

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type modeState struct {
	modes     map[string]string
	revisions map[string]string
	updatedAt map[string]*time.Time
}

func readModeState(ctx context.Context, tx *sql.Tx, project uuid.UUID) (modeState, error) {
	state := modeState{
		modes: make(map[string]string, 3), revisions: make(map[string]string, 3),
		updatedAt: make(map[string]*time.Time, 3),
	}
	rows, err := tx.QueryContext(ctx, `SELECT names.service, COALESCE(settings.mode,'enforced'),
		COALESCE(revisions.revision,0)::text, settings.updated_at
		FROM (VALUES ('notifications'), ('storage'), ('ai')) AS names(service)
		LEFT JOIN project_security_settings settings ON settings.project_id=$1 AND settings.service=names.service
		LEFT JOIN project_security_revisions revisions ON revisions.project_id=$1 AND revisions.kind='mode' AND revisions.name=names.service`, project)
	if err != nil {
		return state, err
	}
	defer rows.Close()
	for rows.Next() {
		var service, mode, revision string
		var updated sql.NullTime
		if err := rows.Scan(&service, &mode, &revision, &updated); err != nil {
			return state, err
		}
		state.modes[service], state.revisions[service] = mode, revision
		state.updatedAt[service] = nil
		if updated.Valid {
			stamp := updated.Time.UTC()
			state.updatedAt[service] = &stamp
		}
	}
	return state, rows.Err()
}
