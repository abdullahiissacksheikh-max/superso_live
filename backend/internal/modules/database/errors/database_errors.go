// Package errors defines all machine-readable error types for the database module.
// SDK clients must switch on Code, never on Message.
package errors

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// DatabaseError carries a machine-readable code and an HTTP status suggestion.
type DatabaseError struct {
	Details    map[string]interface{}
	Code       string
	Message    string
	StatusCode int
}

func (e *DatabaseError) Error() string { return e.Message }

func newErr(code, msg string, status int) *DatabaseError {
	return &DatabaseError{Code: code, Message: msg, StatusCode: status}
}

// Sentinel errors — compare with errors.Is after wrapping.
var (
	// Collection errors
	ErrCollectionNotFound     = newErr("COLLECTION_NOT_FOUND", "collection not found", 404)
	ErrCollectionExists       = newErr("COLLECTION_EXISTS", "collection already exists", 409)
	ErrCollectionPathInvalid  = newErr("COLLECTION_PATH_INVALID", "collection path is invalid", 400)
	ErrCollectionLimitReached = newErr("COLLECTION_LIMIT_REACHED", "collection has reached its maximum allowed document count (max_collection_size)", 400)

	// Document errors
	ErrDocumentNotFound  = newErr("DOCUMENT_NOT_FOUND", "document not found", 404)
	ErrDocumentExists    = newErr("DOCUMENT_EXISTS", "document already exists", 409)
	ErrDocumentTooLarge  = newErr("DOCUMENT_TOO_LARGE", "document exceeds maximum allowed size", 413)
	ErrDocumentIDInvalid = newErr("DOCUMENT_ID_INVALID", "document ID contains invalid characters", 400)
	// RESERVED_FIELD_CONFLICT has no static sentinel here — see
	// NewReservedFieldError below, which builds a per-call instance naming
	// the specific offending field.

	// Query errors
	ErrQueryInvalid         = newErr("QUERY_INVALID", "query contains invalid operators or fields", 400)
	ErrQueryOperatorUnknown = newErr("QUERY_OPERATOR_UNKNOWN", "unknown query operator", 400)
	ErrQueryFieldInvalid    = newErr("QUERY_FIELD_INVALID", "field path is invalid", 400)
	ErrQueryLimitExceeded   = newErr("QUERY_LIMIT_EXCEEDED", "query limit exceeds maximum allowed value", 400)
	ErrQueryPatternInvalid  = newErr("QUERY_PATTERN_INVALID", "regex or JSON path pattern is invalid", 400)

	// Index errors
	ErrIndexNotFound    = newErr("INDEX_NOT_FOUND", "index not found", 404)
	ErrIndexExists      = newErr("INDEX_EXISTS", "an index with this name already exists", 409)
	ErrIndexInvalid     = newErr("INDEX_INVALID", "index definition is invalid", 400)
	ErrIndexTypeUnknown = newErr("INDEX_TYPE_UNKNOWN", "unknown index type", 400)
	// INDEX_REQUIRED has no static sentinel — see NewIndexRequiredError below,
	// which embeds a ready-to-submit index suggestion naming the specific
	// collection/field.

	// Rules errors
	ErrRulesInvalid = newErr("RULES_INVALID", "security rules definition is invalid", 400)
	ErrAccessDenied = newErr("ACCESS_DENIED", "access denied by security rules", 403)

	// Settings errors
	ErrSettingsInvalid = newErr("SETTINGS_INVALID", "database settings are invalid", 400)

	// Audit log errors
	ErrAuditFilterInvalid = newErr("AUDIT_FILTER_INVALID", "audit log filter parameters are invalid", 400)

	// History errors
	ErrVersionNotFound = newErr("VERSION_NOT_FOUND", "document version not found", 404)

	// Saved query errors
	ErrSavedQueryNotFound = newErr("SAVED_QUERY_NOT_FOUND", "saved query not found", 404)
	ErrSavedQueryExists   = newErr("SAVED_QUERY_EXISTS", "a saved query with this name already exists", 409)
	ErrSavedQueryInvalid  = newErr("SAVED_QUERY_INVALID", "saved query name or definition is invalid", 400)

	// Query history errors
	ErrQueryHistoryNotFound = newErr("QUERY_HISTORY_NOT_FOUND", "query history entry not found", 404)

	// Generic
	ErrInternalError = newErr("INTERNAL_ERROR", "an internal error occurred", 500)
)

// As unwraps to *DatabaseError for errors.As usage.
func As(err error, target **DatabaseError) bool {
	return errors.As(err, target)
}

// NewReservedFieldError returns a RESERVED_FIELD_CONFLICT naming the specific
// system identity field a caller attempted to set inside their own `data`
// payload (e.g. `{"data": {"doc_id": "..."}}`). Note `created_at`/
// `updated_at`/`deleted_at` are deliberately NOT reserved (Enterprise
// Timestamp Preservation audit) — see validator.reservedDocumentFields —
// so this error is never raised for those field names. Unlike the static
// sentinel errors above, this is constructed per-call so the message can
// name the offending key — callers should still match on .Code
// ("RESERVED_FIELD_CONFLICT"), not on message text or pointer identity.
func NewReservedFieldError(field string) *DatabaseError {
	return newErr("RESERVED_FIELD_CONFLICT",
		fmt.Sprintf("%q is a reserved system field and cannot be set inside the data payload", field),
		400)
}

// NewIndexRequiredError returns an INDEX_REQUIRED naming the field that
// triggered the scan-threshold check and embedding a ready-to-submit index
// suggestion in the platform's real index creation shape (index_type +
// fields[].field/order/type — see dto.CreateIndexRequest), not the
// generic "type": "btree" example some external references use, which
// this engine's CreateIndex endpoint does not recognise (INDEX_TYPE_UNKNOWN).
func NewIndexRequiredError(collection, field string) *DatabaseError {
	suggestion := SuggestIndexJSON(collection, field)
	return newErr("INDEX_REQUIRED",
		fmt.Sprintf("query on field %q requires an index. Create: %s", field, suggestion),
		400)
}

// SuggestIndexJSON builds a ready-to-submit index-creation JSON body (in the
// platform's real index creation shape — index_type + fields[].field/order,
// see dto.CreateIndexRequest) suggesting a single-field index on `field`.
// Extracted from NewIndexRequiredError so the same suggestion-building logic
// can be reused by query_service.go's Query Explain "recommended_index"
// field without duplicating it.
func SuggestIndexJSON(collection, field string) string {
	suggestedName := "idx_" + sanitizeForIndexName(collection) + "_" + sanitizeForIndexName(field)
	suggestion, _ := json.Marshal(map[string]interface{}{
		"collection": collection,
		"name":       suggestedName,
		"index_type": "single_field",
		"fields": []map[string]string{
			{"field": field, "order": "asc"},
		},
	})
	return string(suggestion)
}

// sanitizeForIndexName replaces characters that aren't valid in a suggested
// index name (dot-notation field paths like "address.city") with
// underscores, purely for cosmetic purposes in the suggested `name`.
func sanitizeForIndexName(s string) string {
	return strings.NewReplacer(".", "_", "/", "_").Replace(s)
}

// NewInvalidRulesError reports a rule expression outside the policy grammar
// (ARCH-08). The message names the operation, never document data.
func NewInvalidRulesError(operation string, err error) *DatabaseError {
	return newErr("INVALID_RULES", fmt.Sprintf("the %s rule is invalid: %v", operation, err), 400)
}

// NewRoleSourceError reports a role-source collection that end users could
// write (ARCH-08: prevents self-promotion).
func NewRoleSourceError(collection, operation string) *DatabaseError {
	return newErr("ROLE_SOURCE_NOT_PROTECTED",
		fmt.Sprintf("collection %q is used as a role source, so its %s rule must be false or role-only", collection, operation), 422)
}

// NewIndexRequiredWithDetails preserves the released code/status/message while
// attaching safe, versioned management planning information.
func NewIndexRequiredWithDetails(collection, field string, details map[string]interface{}) *DatabaseError {
	err := NewIndexRequiredError(collection, field)
	err.Details = details
	return err
}

// MergeSafeDetails never replaces request/project identity context. Suggestions
// are generated by Core; neither SQL nor query values belong in error details.
func MergeSafeDetails(target map[string]interface{}, source map[string]interface{}) {
	for _, key := range []string{"suggested_index", "query_signature", "capability_version", "supported", "full_coverage", "required_fields", "reason", "validation_required", "ordering_supported"} {
		if value, ok := source[key]; ok {
			if _, reserved := target[key]; !reserved {
				target[key] = value
			}
		}
	}
}
