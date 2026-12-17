package errors

import "errors"

// Domain errors for the project module.
// Handlers map these to appropriate HTTP status codes.
var (
	ErrProjectDeletionFenced   = errors.New("project deletion is pending; retry deletion to finish cleanup")
	ErrFunctionsPreventRelabel = errors.New("project environment cannot change while nondeleted functions exist")
	ErrProjectNotFound         = errors.New("project not found")
	ErrSlugAlreadyExists       = errors.New("a project with this slug already exists")
	ErrNotProjectOwner         = errors.New("project does not belong to this developer")
)
