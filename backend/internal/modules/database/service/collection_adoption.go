package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// LegacyRuleCollectionAdoptionService is an explicit approved-create refinement.
// Callers supply the owner-approved absent collection and exact existing rule
// head. This port never infers approval, updates rules or invokes a recorder;
// the control plane owns grant/plan/receipt and project revision accounting.
type LegacyRuleCollectionAdoptionService interface {
	AdoptLegacyRuleCollectionTx(context.Context, *sql.Tx, uuid.UUID, string, string, *string, *int64, int64, string) (*model.Collection, error)
}
type legacyAdoptionRuleHeadReader interface {
	legacyRuleHeadTx(context.Context, *sql.Tx, uuid.UUID, *string) (*model.Rules, error)
}

func (s *rulesService) legacyRuleHeadTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path *string) (*model.Rules, error) {
	repo, err := s.txRepo()
	if err != nil {
		return nil, err
	}
	if path == nil {
		return nil, model.ErrRuleVersionConflict
	}
	if err = repository.LockLegacyRuleHeadTx(ctx, tx, p, *path); err != nil {
		return nil, err
	}
	return repo.GetHeadTx(ctx, tx, p, path)
}
func (s *collectionService) AdoptLegacyRuleCollectionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID, path, name string, parent *string, expectedCollection *int64, expectedRuleHead int64, actor string) (*model.Collection, error) {
	if expectedCollection == nil || *expectedCollection != 0 {
		return nil, model.ErrCollectionVersionConflict
	}
	if expectedRuleHead <= 0 {
		return nil, model.ErrRuleVersionConflict
	}
	id, err := uuid.Parse(actor)
	if err != nil || id == uuid.Nil || p == uuid.Nil {
		return nil, dbErrors.ErrAccessDenied
	}
	if tx == nil {
		return nil, errors.New("collection adoption transaction unavailable")
	}
	if err = validator.ValidateCollectionPath(path); err != nil {
		return nil, err
	}
	parts := strings.Split(path, "/")
	if name == "" {
		name = parts[len(parts)-1]
	}
	var derived *string
	if len(parts) > 1 {
		value := strings.Join(parts[:len(parts)-1], "/")
		derived = &value
	}
	if parent != nil && (derived == nil || *parent != *derived) {
		return nil, model.ErrCollectionDependency
	}
	parent = derived
	repo, _, err := s.managedRepositories()
	if err != nil {
		return nil, err
	}
	reader, ok := s.rules.(legacyAdoptionRuleHeadReader)
	if !ok {
		return nil, errors.New("collection adoption rule head unavailable")
	}
	if err = repository.LockRuleProject(ctx, tx, p); err != nil {
		return nil, err
	}
	if err = repo.GuardTx(ctx, tx, p, path); err != nil {
		return nil, err
	}
	_, err = repo.GetManagedTx(ctx, tx, p, path)
	if err == nil {
		return nil, model.ErrCollectionVersionConflict
	}
	if !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		return nil, err
	}
	head, err := reader.legacyRuleHeadTx(ctx, tx, p, &path)
	if err != nil {
		return nil, err
	}
	if head == nil || head.ID == uuid.Nil || head.Version <= 0 || head.IsDeleted || head.HeadRevision != expectedRuleHead || head.ProjectID != p || head.Collection == nil || *head.Collection != path {
		return nil, model.ErrRuleVersionConflict
	}
	// Only expression support is checked. Metadata adoption does not perform a
	// new deployment or rewrite the unchanged prospective/live policy graph.
	if err = validateRuleSet(head.Rules); err != nil {
		return nil, err
	}
	if head.LiveRules != nil {
		if err = validateRuleSet(*head.LiveRules); err != nil {
			return nil, err
		}
	}
	out, created, err := repo.ProvisionTx(ctx, tx, p, path, name, parent, expectedCollection)
	if err != nil {
		return nil, err
	}
	if !created {
		return nil, model.ErrCollectionVersionConflict
	}
	if err = repository.UpdateCollectionCountsTx(ctx, tx, p, path); err != nil {
		return nil, err
	}
	out, err = repo.GetManagedTx(ctx, tx, p, path)
	if err != nil {
		return nil, err
	}
	if err = collectionControlAudit(ctx, tx, p, path, "create", "adopt_legacy_rule", actor); err != nil {
		return nil, err
	}
	return out, nil
}

var _ LegacyRuleCollectionAdoptionService = (*collectionService)(nil)
