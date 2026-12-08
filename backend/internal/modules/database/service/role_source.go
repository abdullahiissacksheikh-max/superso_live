package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/repository"
)

// RoleSource reads role documents for the policy evaluator (ARCH-08): the
// document <collection>/<userID> of the request's project, with service
// privileges (not subject to rules); soft-deleted documents are ignored
// (the repository only returns live documents).
type RoleSource struct {
	docs repository.DocumentRepository
}

// NewRoleSource returns a RoleSource over the document repository.
func NewRoleSource(docs repository.DocumentRepository) *RoleSource { return &RoleSource{docs: docs} }

// RoleDocument implements authz.RoleSource.
func (r *RoleSource) RoleDocument(ctx context.Context, projectID uuid.UUID, collection, userID string) (map[string]interface{}, error) {
	if userID == "" || strings.ContainsAny(userID, "/\\") || strings.Contains(collection, "/") {
		return nil, nil
	}
	d, err := r.docs.Get(ctx, projectID, collection+"/"+userID)
	if errors.Is(err, dbErrors.ErrDocumentNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if d == nil || d.IsDeleted {
		return nil, nil
	}
	return d.Data, nil
}
