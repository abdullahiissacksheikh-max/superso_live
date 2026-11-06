// Package validator provides input validation for the database module.
package validator

import (
	"encoding/json"
	"regexp"
	"strings"

	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
)

var (
	// rePathSegment allows alphanumeric, hyphens, and underscores per segment.
	rePathSegment = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	// reDocID allows alphanumeric, hyphens, underscores, and dots in document IDs.
	reDocID = regexp.MustCompile(`^[a-zA-Z0-9_\-\.]+$`)
)

const (
	MaxDocIDLength       = 128
	MaxFieldDepth        = 20  // maximum nesting depth for field paths
	MaxQueryFilters      = 30
	MaxQueryLimit        = 1000
	DefaultQueryLimit    = 50
	MaxBatchSize         = 500
	MaxCollectionPathLen = 512
)

// ValidateCollectionPath checks that a collection path is well-formed.
// Accepts simple names ("users") and sub-collection paths ("users/abc/posts").
// Segment rules: alphanumeric, hyphens, underscores; max 128 chars per segment.
func ValidateCollectionPath(path string) error {
	if path == "" {
		return dbErrors.ErrCollectionPathInvalid
	}
	if len(path) > MaxCollectionPathLen {
		return dbErrors.ErrCollectionPathInvalid
	}

	segments := strings.Split(path, "/")
	// Collection paths have an odd number of segments (1, 3, 5 …)
	// 1 = top-level, 3 = subcollection, etc.
	// An even count would mean we are inside a document, not a collection.
	if len(segments)%2 == 0 {
		return dbErrors.ErrCollectionPathInvalid
	}
	for _, seg := range segments {
		if !rePathSegment.MatchString(seg) || len(seg) == 0 || len(seg) > 128 {
			return dbErrors.ErrCollectionPathInvalid
		}
	}
	return nil
}

// ValidateDocID ensures a document ID is safe for storage and URL embedding.
func ValidateDocID(id string) error {
	if id == "" || len(id) > MaxDocIDLength {
		return dbErrors.ErrDocumentIDInvalid
	}
	if !reDocID.MatchString(id) {
		return dbErrors.ErrDocumentIDInvalid
	}
	return nil
}

// ValidateFieldPath checks that a dot-notation field path is valid.
// e.g. "name", "address.city", "tags.0"
func ValidateFieldPath(field string) error {
	if field == "" {
		return dbErrors.ErrQueryFieldInvalid
	}
	parts := strings.Split(field, ".")
	if len(parts) > MaxFieldDepth {
		return dbErrors.ErrQueryFieldInvalid
	}
	for _, p := range parts {
		if p == "" {
			return dbErrors.ErrQueryFieldInvalid
		}
	}
	return nil
}

// ValidateQueryLimit clamps or rejects an out-of-range limit.
func ValidateQueryLimit(limit int) (int, error) {
	if limit <= 0 {
		return DefaultQueryLimit, nil
	}
	if limit > MaxQueryLimit {
		return 0, dbErrors.ErrQueryLimitExceeded
	}
	return limit, nil
}

// ValidateDocumentSize checks a document body's serialized size against the
// project's configured max_document_size_kb. maxKB <= 0 means unlimited (no
// check performed) — this matches Settings.MaxDocumentSizeKB's documented
// "0 = unlimited" convention (docs/database.md §14).
//
// This is the single place document size is enforced. Previously this check
// lived only in sdk/handler/sdk_document_handler.go's checkDocumentSize,
// which was called from exactly three SDK handler methods (Create/Update/
// Patch) — meaning the Admin dashboard's own create/update/patch handlers
// and the SDK's Bulk endpoint (which calls DocumentService.Create per item)
// all accepted documents of unlimited size regardless of the configured
// limit. Calling this from DocumentService.Create/Update/Patch instead means
// every one of those paths is covered by construction.
func ValidateDocumentSize(data map[string]interface{}, maxKB int) error {
	if maxKB <= 0 {
		return nil
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return nil // unmarshalable data will fail downstream anyway; not this validator's concern
	}
	if len(raw)/1024 > maxKB {
		return dbErrors.ErrDocumentTooLarge
	}
	return nil
}

// reservedDocumentFields are system-managed metadata field names a caller
// must not set via their own `data` payload. The real values live in
// separate SQL columns (see document_repository.go's INSERT/UPDATE column
// lists) generated exclusively by the backend — a same-named key inside
// `data` can't actually overwrite them (schemaless JSONB storage keeps
// `data` structurally separate from every other column), but silently
// storing a confusingly-named field the caller almost certainly didn't mean
// to set is worse than telling them immediately. This only checks top-level
// keys — a nested field with the same name (e.g. `data.address.doc_id`) is
// a legitimate application field and is not touched.
//
// `created_at`/`updated_at`/`deleted_at` are deliberately NOT in this list
// (Enterprise Timestamp Preservation audit): they were originally included
// on the assumption that a client sending them was attempting to override
// server metadata. In practice, external applications legitimately need to
// record their own event time — e.g. "when the user sent this message" —
// which is a different concept from "when the server inserted this row"
// (server insertion can lag client event time by seconds under normal
// network/processing latency, and by more under retry/offline-queue
// scenarios). Since `data` is a structurally separate JSONB column from the
// real `created_at`/`updated_at` SQL columns (see the comment above), a
// client-supplied `data.created_at` can never overwrite server metadata —
// it only ever coexists alongside it. Blocking these three field names bought
// no real protection, at the cost of silently discarding a value external
// applications have a legitimate reason to send. `is_deleted` remains
// reserved, since — unlike a plain timestamp — it directly gates this
// module's soft-delete/list/query behavior and setting it inside `data`
// would be actively confusing rather than merely redundant.
//
// A fixed-order slice (not a map) so that when a payload contains more than
// one reserved key, ValidateNoReservedFields always reports the same one —
// Go's map iteration order is randomized, which would otherwise make the
// error message non-deterministic across identical requests.
var reservedDocumentFields = []string{
	"id", "doc_id", "collection", "path", "project_id",
	"version", "size_bytes",
	"created_by", "updated_by",
	"is_deleted",
}

// ValidateNoReservedFields rejects a data payload that attempts to set a
// top-level key matching a system-managed metadata field name. Called from
// DocumentService.Create/Update/Patch and from the SDK batch handler's raw-
// SQL transaction path (which bypasses DocumentService and so duplicates
// this check the same way it already duplicates ValidateDocumentSize).
func ValidateNoReservedFields(data map[string]interface{}) error {
	for _, field := range reservedDocumentFields {
		if _, present := data[field]; present {
			return dbErrors.NewReservedFieldError(field)
		}
	}
	return nil
}

// ValidateOperatorValue checks that a filter's value has the shape a given
// operator requires, so a malformed request fails fast with a clear 400
// instead of either silently misbehaving or reaching the SQL layer. This
// only covers the newer structural/pattern operators (exists, not_exists,
// is_null, is_not_null, matches_regex, text_search, has_key, has_value,
// json_path) — the original 14 comparison/array operators have never needed
// this check because Postgres either coerces safely or the query engine
// already excludes mismatched types itself (see safeNumericExpr in
// query_repository.go for the numeric case); retrofitting them is out of
// scope here.
func ValidateOperatorValue(op model.QueryOperator, value interface{}) error {
	switch op {
	case model.OpExists, model.OpNotExists, model.OpIsNull, model.OpIsNotNull:
		// No value required; whatever the caller sends is ignored downstream.
		return nil

	case model.OpMatchesRegex, model.OpTextSearch, model.OpHasKey, model.OpJSONPath:
		s, ok := value.(string)
		if !ok || s == "" {
			return dbErrors.ErrQueryInvalid
		}
		return nil

	case model.OpHasValue:
		switch value.(type) {
		case string, float64, bool:
			return nil
		default:
			return dbErrors.ErrQueryInvalid
		}
	}
	return nil
}

// ValidateIndexName checks an index name for safety.
func ValidateIndexName(name string) error {
	if name == "" || len(name) > 128 {
		return dbErrors.ErrIndexInvalid
	}
	if !rePathSegment.MatchString(name) {
		return dbErrors.ErrIndexInvalid
	}
	return nil
}

// reSavedQueryName is deliberately more permissive than rePathSegment: a
// saved query's name is a human-facing display label ("Active users last 30
// days"), not a technical identifier used in a URL or SQL object name, so
// spaces and common punctuation are allowed.
var reSavedQueryName = regexp.MustCompile(`^[\p{L}\p{N} _\-.,()']+$`)

const MaxSavedQueryNameLength = 128

// ValidateSavedQueryName checks a saved query's display name for safety.
func ValidateSavedQueryName(name string) error {
	if name == "" || len(name) > MaxSavedQueryNameLength {
		return dbErrors.ErrSavedQueryInvalid
	}
	if !reSavedQueryName.MatchString(name) {
		return dbErrors.ErrSavedQueryInvalid
	}
	return nil
}
