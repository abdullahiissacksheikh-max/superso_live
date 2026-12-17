package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

// IndexMutationRecorder reuses the shared around-mutation transaction contract.
// Native lifecycle Tx methods and runtime counters deliberately do not call it.
type IndexMutationRecorder = CollectionMutationRecorder
type LegacyIndexRepository interface {
	IndexRepository
	SetMutationRecorder(IndexMutationRecorder)
}

func (r *indexRepository) SetMutationRecorder(record IndexMutationRecorder) {
	r.hooksMu.Lock()
	defer r.hooksMu.Unlock()
	r.recorder = record
}
func (r *indexRepository) recordIndexMutation(ctx context.Context, tx *sql.Tx, p uuid.UUID, action, target string, apply func() error) error {
	actor := ""
	if details, ok := authz.MutationDetails(ctx); ok {
		actor = details.Actor
	}
	ctx = authz.WithMutationDetails(ctx, actor, action, target)
	r.hooksMu.RLock()
	record := r.recorder
	r.hooksMu.RUnlock()
	if record != nil {
		return record(ctx, tx, p, apply)
	}
	return apply()
}
func indexManagementRequired() error {
	return &dbErrors.DatabaseError{Code: "INDEX_MANAGEMENT_REQUIRED", Message: "use the managed index lifecycle", StatusCode: 409}
}
func indexMutationSQLResult(result sql.Result, err error) error {
	if err != nil {
		if isUniqueViolation(err) {
			return dbErrors.ErrIndexExists
		}
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return model.ErrIndexVersionConflict
	}
	return nil
}
func (r *indexRepository) indexHasActiveJob(ctx context.Context, tx *sql.Tx, p, id uuid.UUID) (bool, error) {
	var busy bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM db_index_jobs WHERE project_id=$1 AND index_id=$2 AND state IN ('queued','building','prepared','activated','recovery_required'))`, p, id).Scan(&busy)
	return busy, err
}
func (r *indexRepository) requireLegacyIndex(ctx context.Context, tx *sql.Tx, idx *model.Index) error {
	if idx.ImplementationState != "legacy_definition" || len(idx.PhysicalNames) > 0 || idx.PhysicalVerified || idx.ConstraintEnforced {
		return indexManagementRequired()
	}
	busy, err := r.indexHasActiveJob(ctx, tx, idx.ProjectID, idx.ID)
	if err != nil {
		return err
	}
	if busy {
		return indexManagementRequired()
	}
	return nil
}
func (r *indexRepository) Create(ctx context.Context, input *model.Index) (out *model.Index, err error) {
	fields, err := json.Marshal(input.Fields)
	if err != nil {
		return nil, err
	}
	idx := *input
	now := time.Now().UTC()
	idx.ID = uuid.New()
	idx.CreatedAt = now
	idx.UpdatedAt = now
	err = r.inIndexTx(ctx, idx.ProjectID, func(tx *sql.Tx) error {
		return r.recordIndexMutation(ctx, tx, idx.ProjectID, "indexes.create", idx.ID.String(), func() error {
			_, e := tx.ExecContext(ctx, `INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$8)`, idx.ID, idx.ProjectID, idx.Collection, idx.Name, idx.IndexType, fields, idx.Status, now)
			if isUniqueViolation(e) {
				return dbErrors.ErrIndexExists
			}
			if e != nil {
				return e
			}
			out, e = r.getTx(ctx, tx, idx.ProjectID, idx.ID)
			return e
		})
	})
	if err != nil {
		return nil, err
	}
	*input = *out
	return out, nil
}
func (r *indexRepository) UpdateStatus(ctx context.Context, p, id uuid.UUID, status model.IndexStatus, errMsg *string) error {
	return r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
		idx, err := r.getTx(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if err = r.requireLegacyIndex(ctx, tx, idx); err != nil {
			return err
		}
		if idx.Status == status && sameParent(idx.ErrorMessage, errMsg) {
			return nil
		}
		return r.recordIndexMutation(ctx, tx, p, "indexes.status", id.String(), func() error {
			return indexMutationSQLResult(tx.ExecContext(ctx, `UPDATE db_indexes SET status=$3,error_message=$4,revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND id=$2 AND revision=$5`, p, id, status, errMsg, idx.Revision))
		})
	})
}
func (r *indexRepository) Rename(ctx context.Context, p, id uuid.UUID, name string) (out *model.Index, err error) {
	err = r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
		idx, e := r.getTx(ctx, tx, p, id)
		if e != nil {
			return e
		}
		busy, e := r.indexHasActiveJob(ctx, tx, p, id)
		if e != nil {
			return e
		}
		if busy || (idx.ImplementationState != "legacy_definition" && (idx.State != "ready" || idx.Status != model.IndexStatusReady || !idx.PhysicalVerified)) {
			return indexManagementRequired()
		}
		if idx.Name == name {
			out = idx
			return nil
		}
		return r.recordIndexMutation(ctx, tx, p, "indexes.rename", id.String(), func() error {
			if e := indexMutationSQLResult(tx.ExecContext(ctx, `UPDATE db_indexes SET name=$3,revision=revision+1,updated_at=NOW() WHERE project_id=$1 AND id=$2 AND revision=$4`, p, id, name, idx.Revision)); e != nil {
				return e
			}
			out, e = r.getTx(ctx, tx, p, id)
			return e
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
func (r *indexRepository) Delete(ctx context.Context, p, id uuid.UUID) error {
	return r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
		idx, err := r.getTx(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if err = r.requireLegacyIndex(ctx, tx, idx); err != nil {
			return err
		}
		return r.recordIndexMutation(ctx, tx, p, "indexes.delete", id.String(), func() error {
			return indexMutationSQLResult(tx.ExecContext(ctx, `DELETE FROM db_indexes WHERE project_id=$1 AND id=$2 AND revision=$3 AND implementation_state='legacy_definition'`, p, id, idx.Revision))
		})
	})
}

var _ LegacyIndexRepository = (*indexRepository)(nil)
