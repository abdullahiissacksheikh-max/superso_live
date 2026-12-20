package errors

import "errors"

// Domain errors for the apikey module.
// Handlers map these to the appropriate HTTP status codes.
var (
	ErrKeyEditConflict   = errors.New("api key changed while editing; reload and retry")
	ErrSecretUnavailable = errors.New("API key secret storage is unavailable")
	ErrLegacySecret      = errors.New("This API key was created before secure secret storage. Rotate it once to enable repeatable copying.")
	ErrAPIKeyNotFound    = errors.New("api key not found")
	ErrNotKeyOwner       = errors.New("api key does not belong to this project")
	ErrProjectNotFound   = errors.New("project not found")
	ErrNotProjectOwner   = errors.New("project does not belong to this developer")
	ErrKeyHashConflict   = errors.New("key hash collision — please retry")
	ErrInvalidExpiration = errors.New("custom expiration date must be in the future")
	ErrInvalidExpiresIn  = errors.New("expires_in must be one of: never, 30d, 90d, custom")
)
