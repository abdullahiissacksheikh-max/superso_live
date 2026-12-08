package dto

import "superso.io/core/internal/modules/database/model"

// CreateDocumentRequest creates a new document. DocID is optional — omit for auto-generation.
type CreateDocumentRequest struct {
	DocID string                 `json:"doc_id,omitempty"`
	Data  map[string]interface{} `json:"data"`
}

// UpdateDocumentRequest performs a full replacement of document data.
type UpdateDocumentRequest struct {
	Data map[string]interface{} `json:"data"`
}

// PatchDocumentRequest performs a partial merge update.
// Only provided top-level fields are replaced; others are preserved.
type PatchDocumentRequest struct {
	Data map[string]interface{} `json:"data"`
}

// BulkWriteOperation is a single operation in a batch write.
type BulkWriteOperation struct {
	Operation  string                 `json:"operation"` // "create" | "update" | "patch" | "delete"
	Collection string                 `json:"collection"`
	DocID      string                 `json:"doc_id,omitempty"`
	Data       map[string]interface{} `json:"data,omitempty"`
}

// BulkWriteRequest is a batch of up to 500 write operations.
type BulkWriteRequest struct {
	Operations []BulkWriteOperation `json:"operations"`
}

// BulkWriteResult summarises the batch outcome.
type BulkWriteResult struct {
	Succeeded int      `json:"succeeded"`
	Failed    int      `json:"failed"`
	Errors    []string `json:"errors,omitempty"`
}

// BulkUpsertItem is a single document entry in a bulk upsert request.
type BulkUpsertItem struct {
	DocID string                 `json:"doc_id,omitempty"` // optional; auto-generated if absent
	Data  map[string]interface{} `json:"data"`
}

// BulkUpsertRequest is the request body for POST /v1/database/bulk.
// All documents are inserted into the same collection.
type BulkUpsertRequest struct {
	Collection string           `json:"collection"`
	Documents  []BulkUpsertItem `json:"documents"`
}

// DocumentResponse is the standard API response for a single document.
type DocumentResponse struct {
	ID         string                 `json:"id"`
	DocID      string                 `json:"doc_id"`
	Collection string                 `json:"collection"`
	Path       string                 `json:"path"`
	Data       map[string]interface{} `json:"data"`
	Version    int64                  `json:"version"`
	SizeBytes  int                    `json:"size_bytes"`
	CreatedBy  *string                `json:"created_by,omitempty"`
	UpdatedBy  *string                `json:"updated_by,omitempty"`
	CreatedAt  string                 `json:"created_at"`
	UpdatedAt  string                 `json:"updated_at"`
}

// DocumentListResponse is the API response for a paginated list of documents.
type DocumentListResponse struct {
	Documents  []DocumentResponse `json:"documents"`
	Total      int64              `json:"total"`
	HasMore    bool               `json:"has_more"`
	NextCursor *string            `json:"next_cursor,omitempty"`
}

// QueryRequest is sent by SDK/REST clients to execute a query.
type QueryRequest struct {
	Collection string        `json:"collection"`
	Where      []WhereClause `json:"where,omitempty"`
	OrderBy    []OrderClause `json:"order_by,omitempty"`
	Limit      int           `json:"limit,omitempty"`
	Offset     int           `json:"offset,omitempty"`
	Select     []string      `json:"select,omitempty"`
	Count      bool          `json:"count,omitempty"`
	Distinct   string        `json:"distinct,omitempty"`
	StartAfter *string       `json:"start_after,omitempty"` // document ID cursor
	StartAt    *string       `json:"start_at,omitempty"`
	// Explain requests a real Postgres EXPLAIN (ANALYZE, FORMAT JSON) run
	// against this same query, returned as QueryExplainResponse. Adds one
	// extra round trip to the database — only set this when diagnosing a
	// query, not on every request. See docs/database.md's Query Explain
	// section.
	Explain    bool          `json:"explain,omitempty"`
	// Owner (ARCH-08): server-side ownership filter; never from JSON.
	Owner []model.OwnerPred `json:"-"`
}

// WhereClause is a single filter condition in a query.
type WhereClause struct {
	Field    string      `json:"field"`
	Operator string      `json:"op"`
	Value    interface{} `json:"value"`
	Value2   interface{} `json:"value2,omitempty"` // for "between"
}

// OrderClause specifies a field sort direction.
type OrderClause struct {
	Field     string `json:"field"`
	Direction string `json:"direction"` // "asc" | "desc"
}

// QueryResponse wraps query results with execution metadata.
type QueryResponse struct {
	Documents   []DocumentResponse     `json:"documents"`
	Total       int64                  `json:"total"`
	Count       *int64                 `json:"count,omitempty"`
	HasMore     bool                   `json:"has_more"`
	NextCursor  *string                `json:"next_cursor,omitempty"`
	ExecutionMs int64                  `json:"execution_ms"`
	IndexUsed   *string                `json:"index_used,omitempty"`
	Explain     *QueryExplainResponse  `json:"explain,omitempty"`
}

// QueryExplainResponse mirrors model.QueryExplain for the API layer — see
// docs/database.md's Query Explain section for field-by-field semantics.
// Every field here comes from a real Postgres EXPLAIN (ANALYZE, FORMAT
// JSON) run (RecommendedIndex/Warnings are the one exception — those are
// derived server-side by correlating the real plan against the index
// catalog, never fabricated plan data).
type QueryExplainResponse struct {
	ScanType          string   `json:"scan_type"`
	IndexUsed         *string  `json:"index_used,omitempty"`
	EstimatedCost     float64  `json:"estimated_cost"`
	DocumentsScanned  int64    `json:"documents_scanned"`
	DocumentsReturned int64    `json:"documents_returned"`
	PlanningMs        float64  `json:"planning_ms"`
	ExecutionMs       float64  `json:"execution_ms"`
	RawPlan           string   `json:"raw_plan"`
	RecommendedIndex  *string  `json:"recommended_index,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}
