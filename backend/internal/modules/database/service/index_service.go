package service

import (
	"context"
	"database/sql"
	"superso.io/core/internal/modules/database/indexengine"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// IndexService manages index lifecycle.
type IndexService interface {
	Create(ctx context.Context, projectID uuid.UUID, idx *model.Index) (*model.Index, error)
	Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error)
	List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error)
	ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error)
	Enable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	Disable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
	// Rename updates only an index's name (see IndexRepository.Rename for why
	// fields/index_type/collection aren't changeable through this method).
	Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error)
	Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error
}

type indexService struct {
	prepareAuthorize repository.IndexPreparationAuthorizer
	ttlDelete        repository.DeleteExpiredTx
	repo             repository.IndexRepository
}

func NewIndexService(repo repository.IndexRepository) IndexService {
	return &indexService{repo: repo}
}

func (s *indexService) Create(ctx context.Context, projectID uuid.UUID, idx *model.Index) (*model.Index, error) {
	if err := validator.ValidateIndexName(idx.Name); err != nil {
		return nil, err
	}
	if err := validator.ValidateCollectionPath(idx.Collection); err != nil {
		return nil, err
	}
	if len(idx.Fields) == 0 {
		return nil, dbErrors.ErrIndexInvalid
	}
	// Validate index type
	switch idx.IndexType {
	case model.IndexTypeSingleField, model.IndexTypeComposite, model.IndexTypeUnique,
		model.IndexTypeText, model.IndexTypeTTL:
		// valid
	default:
		return nil, dbErrors.ErrIndexTypeUnknown
	}

	idx.ProjectID = projectID
	idx.Status = model.IndexStatusBuilding // Declared catalog state; no physical readiness claim.

	return s.repo.Create(ctx, idx)
}

func (s *indexService) Get(ctx context.Context, projectID uuid.UUID, id uuid.UUID) (*model.Index, error) {
	return s.repo.Get(ctx, projectID, id)
}

func (s *indexService) List(ctx context.Context, projectID uuid.UUID, collection string) ([]*model.Index, error) {
	return s.repo.List(ctx, projectID, collection)
}

func (s *indexService) ListAll(ctx context.Context, projectID uuid.UUID) ([]*model.Index, error) {
	return s.repo.ListAll(ctx, projectID)
}

func (s *indexService) Enable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, projectID, id, model.IndexStatusReady, nil)
}

func (s *indexService) Disable(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.UpdateStatus(ctx, projectID, id, model.IndexStatusDisabled, nil)
}

func (s *indexService) Rename(ctx context.Context, projectID uuid.UUID, id uuid.UUID, name string) (*model.Index, error) {
	if err := validator.ValidateIndexName(name); err != nil {
		return nil, err
	}
	return s.repo.Rename(ctx, projectID, id, name)
}

func (s *indexService) Delete(ctx context.Context, projectID uuid.UUID, id uuid.UUID) error {
	return s.repo.Delete(ctx, projectID, id)
}

// ManagedIndexService separates durable preparation from metadata activation.
// No managed DDL runs inside a management coordinator transaction.
type ManagedIndexService interface {
	Status(context.Context, uuid.UUID, uuid.UUID) (*model.Index, error)
	IndexService
	Validate(*model.Index) error
	EnqueueTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, *model.Index, *int64, string) (*model.IndexJob, error)
	Prepare(context.Context, uuid.UUID, uuid.UUID) error
	ActivateTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID) error
	Retire(context.Context, uuid.UUID, uuid.UUID) error
	Abort(context.Context, uuid.UUID, uuid.UUID) error
	Jobs(context.Context, uuid.UUID, uuid.UUID) ([]model.IndexJob, error)
	SetPreparationAuthorizer(repository.IndexPreparationAuthorizer)
	SetTTLDeleter(repository.DeleteExpiredTx)
	UpdateTTLTx(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, uuid.UUID, int64, model.IndexTTL) error
	RunTTLBatch(context.Context, uuid.UUID, uuid.UUID, int) (int, error)
}

func (s *indexService) Validate(idx *model.Index) error { return indexengine.Validate(idx) }
func (s *indexService) managedRepo() (repository.ManagedIndexRepository, error) {
	r, ok := s.repo.(repository.ManagedIndexRepository)
	if !ok {
		return nil, model.ErrIndexPreparationRequired
	}
	return r, nil
}
func (s *indexService) SetPreparationAuthorizer(a repository.IndexPreparationAuthorizer) {
	s.prepareAuthorize = a
}
func (s *indexService) SetTTLDeleter(d repository.DeleteExpiredTx) { s.ttlDelete = d }
func (s *indexService) EnqueueTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID, idx *model.Index, expected *int64, action string) (*model.IndexJob, error) {
	r, e := s.managedRepo()
	if e != nil {
		return nil, e
	}
	return r.EnqueueTx(ctx, tx, p, op, idx, expected, action)
}
func (s *indexService) Prepare(ctx context.Context, p, op uuid.UUID) error {
	r, e := s.managedRepo()
	if e != nil {
		return e
	}
	return r.Prepare(ctx, p, op, s.prepareAuthorize)
}
func (s *indexService) ActivateTx(ctx context.Context, tx *sql.Tx, p, op uuid.UUID) error {
	r, e := s.managedRepo()
	if e != nil {
		return e
	}
	return r.ActivateTx(ctx, tx, p, op, s.prepareAuthorize)
}
func (s *indexService) Retire(ctx context.Context, p, op uuid.UUID) error {
	r, e := s.managedRepo()
	if e != nil {
		return e
	}
	return r.Retire(ctx, p, op)
}
func (s *indexService) Abort(ctx context.Context, p, op uuid.UUID) error {
	r, e := s.managedRepo()
	if e != nil {
		return e
	}
	return r.Abort(ctx, p, op)
}
func (s *indexService) Jobs(ctx context.Context, p, op uuid.UUID) ([]model.IndexJob, error) {
	r, e := s.managedRepo()
	if e != nil {
		return nil, e
	}
	return r.Jobs(ctx, p, op)
}
func (s *indexService) UpdateTTLTx(ctx context.Context, tx *sql.Tx, p, op, id uuid.UUID, expected int64, settings model.IndexTTL) error {
	r, e := s.managedRepo()
	if e != nil {
		return e
	}
	return r.UpdateTTLTx(ctx, tx, p, op, id, expected, settings, s.prepareAuthorize, s.ttlDelete)
}
func (s *indexService) RunTTLBatch(ctx context.Context, p, id uuid.UUID, limit int) (int, error) {
	r, e := s.managedRepo()
	if e != nil {
		return 0, e
	}
	return r.RunTTLBatch(ctx, p, id, limit, s.ttlDelete)
}

func (s *indexService) Status(ctx context.Context, p, id uuid.UUID) (*model.Index, error) {
	r, e := s.managedRepo()
	if e != nil {
		return nil, e
	}
	return r.Status(ctx, p, id)
}

// LegacyIndexService installs the shared around-mutation recorder for dashboard
// metadata writes. Native managed lifecycle transactions bypass this hook.
type LegacyIndexService interface {
	IndexService
	SetMutationRecorder(repository.IndexMutationRecorder)
}

func (s *indexService) SetMutationRecorder(record repository.IndexMutationRecorder) {
	if r, ok := s.repo.(repository.LegacyIndexRepository); ok {
		r.SetMutationRecorder(record)
	}
}
