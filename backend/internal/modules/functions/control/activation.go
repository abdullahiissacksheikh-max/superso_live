package control

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/persistence"
)

type Activation struct {
	ExpectedGeneration int64 `json:"expected_generation"`
}

// ActivateDeployment reuses the native transactional pointer CAS. A database
// ready flag alone grants no authority: the fresh artifact/configuration/policy
// and worker validator remains mandatory inside the locked transaction.
func (s *Store) ActivateDeployment(ctx context.Context, p Principal, fid, did, key uuid.UUID, r Activation) (persistence.Deployment, error) {
	var out persistence.Deployment
	if s == nil || s.DB == nil {
		return out, ErrUnavailable
	}
	if !p.valid() || fid == uuid.Nil || did == uuid.Nil {
		return out, ErrNotFound
	}
	if key == uuid.Nil || r.ExpectedGeneration < 0 {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// These reads normalize ancestry errors before an unavailable qualifier;
	// the service revalidates current owner/environment under its project lock.
	var env string
	e := s.DB.QueryRowContext(ctx, `SELECT p.environment::text FROM projects p JOIN functions_functions f ON f.project_id=p.id AND f.environment=p.environment::text JOIN functions_deployments d ON d.function_id=f.id AND d.project_id=f.project_id AND d.environment=f.environment WHERE p.id=$1 AND p.developer_id=$2 AND f.id=$3 AND f.state!='deleted' AND d.id=$4`, p.ProjectID, p.DeveloperID, fid, did).Scan(&env)
	if e != nil {
		return out, mapError(e)
	}
	service := persistence.NewWithActivationValidator(s.DB, s.ActivationValidator)
	out, e = service.Activate(ctx, persistence.Scope{ProjectID: p.ProjectID, OwnerID: p.DeveloperID, Environment: env}, fid, did, r.ExpectedGeneration, persistence.Audit{ActorID: p.DeveloperID.String(), ActorType: "owner", Action: "deployment.activate", RequestID: key, IdempotencyKey: key})
	switch {
	case errors.Is(e, persistence.ErrNotFound):
		e = ErrNotFound
	case errors.Is(e, persistence.ErrGenerationConflict), errors.Is(e, persistence.ErrIdempotencyConflict), errors.Is(e, persistence.ErrProjectUnavailable):
		e = ErrConflict
	case errors.Is(e, persistence.ErrNotReady):
		e = ErrUnavailable
	}
	return out, e
}
