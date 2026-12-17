package model

// QueryOperator defines the supported comparison and array operators.
type QueryOperator string

const (
	// Equality
	OpEqual          QueryOperator = "=="
	OpNotEqual       QueryOperator = "!="
	// Comparison
	OpGreaterThan    QueryOperator = ">"
	OpGreaterThanEq  QueryOperator = ">="
	OpLessThan       QueryOperator = "<"
	OpLessThanEq     QueryOperator = "<="
	// Membership
	OpIn             QueryOperator = "in"
	OpNotIn          QueryOperator = "not_in"
	// Array
	OpArrayContains  QueryOperator = "array_contains"
	OpArrayContainsAny QueryOperator = "array_contains_any"
	// String
	OpStartsWith     QueryOperator = "starts_with"
	OpEndsWith       QueryOperator = "ends_with"
	OpContains       QueryOperator = "contains"
	// Range
	OpBetween        QueryOperator = "between"
	// Existence / nullability — distinct from each other in a schemaless
	// JSONB store: a key can be (a) entirely absent, (b) present with an
	// explicit JSON `null` value, or (c) present with a real value. Exists/
	// NotExists test (a) vs. not-(a); IsNull/IsNotNull test (b) vs. not-(b).
	OpExists         QueryOperator = "exists"
	OpNotExists      QueryOperator = "not_exists"
	OpIsNull         QueryOperator = "is_null"
	OpIsNotNull      QueryOperator = "is_not_null"
	// Pattern matching
	OpMatchesRegex   QueryOperator = "matches_regex"
	OpTextSearch     QueryOperator = "text_search"
	// Object structure (schemaless nested objects, not arrays — see
	// array_contains/array_contains_any above for array membership)
	OpHasKey         QueryOperator = "has_key"
	OpHasValue       QueryOperator = "has_value"
	// Arbitrary SQL/JSON path query (PostgreSQL jsonpath syntax), evaluated
	// against the sub-document at Field ("" or "$" means the document root)
	OpJSONPath       QueryOperator = "json_path"
)

// QueryFilter represents a single where clause.
type QueryFilter struct {
	Field    string        `json:"field"`     // dot-notation: "address.city"
	Operator QueryOperator `json:"op"`
	Value    interface{}   `json:"value"`
	Value2   interface{}   `json:"value2,omitempty"` // used for "between"
}

// QueryOrderBy defines ordering for the result set.
type QueryOrderBy struct {
	Field     string `json:"field"`
	Direction string `json:"direction"` // "asc" | "desc"
}

// QueryCursor defines the start/end position for cursor-based pagination.
type QueryCursor struct {
	DocumentID string                 `json:"document_id,omitempty"`
	Values     map[string]interface{} `json:"values,omitempty"`
}

// Query is the full query request parsed from the SDK or REST API.
type Query struct {
	Collection string         `json:"collection"`
	Where      []QueryFilter  `json:"where,omitempty"`
	OrderBy    []QueryOrderBy `json:"order_by,omitempty"`
	Limit      int            `json:"limit,omitempty"`
	Offset     int            `json:"offset,omitempty"`
	StartAfter *QueryCursor   `json:"start_after,omitempty"`
	StartAt    *QueryCursor   `json:"start_at,omitempty"`
	EndBefore  *QueryCursor   `json:"end_before,omitempty"`
	EndAt      *QueryCursor   `json:"end_at,omitempty"`
	// Projection: if non-empty, only these fields are returned
	Select     []string       `json:"select,omitempty"`
	// Aggregation
	Count      bool           `json:"count,omitempty"`
	Distinct   string         `json:"distinct,omitempty"`
	// Explain, when true, runs a real `EXPLAIN (ANALYZE, FORMAT JSON)` against
	// the same query and returns diagnostics (QueryExplain) alongside the
	// normal results — see docs/database.md §11's "Query Explain" section.
	// Adds one extra round trip to Postgres; only set this when actually
	// diagnosing a query, not on every request.
	Explain    bool           `json:"explain,omitempty"`
	// Owner (ARCH-08) is the server-side ownership filter derived from the
	// collection's list rule: matching documents satisfy at least one
	// predicate. Never read from client JSON.
	Owner []OwnerPred `json:"-"`
	// QualifiedFilterIndex is set only by QueryService after scoped managed
	// metadata qualifies the filter expression. It is a planning hint, not an
	// authorization decision or a guarantee of the planner's chosen scan.
	QualifiedFilterIndex bool `json:"-"`
}

// OwnerPred is one ownership condition: Field "" means created_by,
// otherwise data->>Field (top level), compared with Value.
type OwnerPred struct {
	Field string
	Value string
}

// QueryResult is the standardised response from the query engine.
type QueryResult struct {
	Documents   []*Document    `json:"documents"`
	Total       int64          `json:"total"`       // total matching docs (without limit/offset)
	Count       *int64         `json:"count,omitempty"`
	HasMore     bool           `json:"has_more"`
	NextCursor  *string        `json:"next_cursor,omitempty"`
	ExecutionMs int64          `json:"execution_ms"`
	IndexUsed   *string        `json:"index_used,omitempty"`
	// Explain is populated only when the request set Explain: true. It is
	// built from a real `EXPLAIN (ANALYZE, FORMAT JSON)` run against the same
	// query — never fabricated or estimated client-side.
	Explain     *QueryExplain  `json:"explain,omitempty"`
}

// QueryExplain carries real Postgres query-plan diagnostics for a single
// query execution. Every field here (except RecommendedIndex/Warnings,
// which are derived by the service layer by correlating the plan against
// the index catalog) is read directly off Postgres's own
// `EXPLAIN (ANALYZE, FORMAT JSON)` output — see query_repository.go's
// `runExplain()`.
type QueryExplain struct {
	// ScanType is the Postgres node type touching db_documents, e.g.
	// "Seq Scan", "Index Scan", "Bitmap Heap Scan", "Index Only Scan".
	ScanType          string   `json:"scan_type"`
	// IndexUsed is the Postgres index name actually used by the planner, if
	// any (nil for a Seq Scan).
	IndexUsed         *string  `json:"index_used,omitempty"`
	EstimatedCost     float64  `json:"estimated_cost"`
	DocumentsScanned  int64    `json:"documents_scanned"`
	DocumentsReturned int64    `json:"documents_returned"`
	PlanningMs        float64  `json:"planning_ms"`
	ExecutionMs       float64  `json:"execution_ms"`
	// RawPlan is the full `EXPLAIN (ANALYZE, FORMAT JSON)` output, verbatim,
	// for developers who want the complete plan tree.
	RawPlan           string   `json:"raw_plan"`
	// RecommendedIndex, when non-nil, is a ready-to-submit index-creation
	// JSON body (same shape as errors.NewIndexRequiredError's suggestion),
	// populated by query_service.go when a Seq Scan is detected on a
	// collection large enough that an index would help.
	RecommendedIndex  *string  `json:"recommended_index,omitempty"`
	Warnings          []string `json:"warnings,omitempty"`
}
