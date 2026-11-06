// Package errors defines Analytics error codes.
package errors

import "errors"

// Error codes (response error.code).
const (
	CodeProjectNotFound = "ANALYTICS_PROJECT_NOT_FOUND"
	CodeUnauthorized    = "ANALYTICS_UNAUTHORIZED"
	CodeQueryFailed     = "ANALYTICS_QUERY_FAILED"
)

// ErrAllSourcesFailed is returned when no requested source could be read, so
// there is nothing truthful to show.
var ErrAllSourcesFailed = errors.New("analytics: every requested source failed")
