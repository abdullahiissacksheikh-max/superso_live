package repository

import (
	"context"

	"github.com/google/uuid"
)

func (r *adminRepository) RevokeSessions(ctx context.Context, id uuid.UUID, version int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE admins SET session_version=session_version+1,updated_at=NOW() WHERE id=$1 AND session_version=$2`, id, version)
	return err
}
