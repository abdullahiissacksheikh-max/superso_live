package dto

// CreateIndexRequest defines a new index on a collection.
type CreateIndexRequest struct {
	Name       string          `json:"name"`
	Collection string          `json:"collection"`
	IndexType  string          `json:"index_type"` // "single_field" | "composite" | "unique" | "text" | "ttl"
	Fields     []IndexFieldDTO `json:"fields"`
}

// UpdateIndexRequest renames an existing index. Fields/index_type/collection
// are not editable through this endpoint — see IndexRepository.Rename.
type UpdateIndexRequest struct {
	Name string `json:"name"`
}

// IndexFieldDTO describes one field in an index definition.
type IndexFieldDTO struct {
	Field string `json:"field"`
	Order string `json:"order"` // "asc" | "desc"
	Type  string `json:"type"`  // "string" | "number" | "boolean" | "timestamp"
}

// IndexResponse is the API response shape for an index.
type IndexResponse struct {
	Revision            string          `json:"revision"`
	State               string          `json:"state"`
	ImplementationState string          `json:"implementation_state"`
	Generation          string          `json:"generation"`
	PhysicalVerified    bool            `json:"physical_verified"`
	ConstraintEnforced  bool            `json:"constraint_enforced"`
	ID                  string          `json:"id"`
	Collection          string          `json:"collection"`
	Name                string          `json:"name"`
	IndexType           string          `json:"index_type"`
	Fields              []IndexFieldDTO `json:"fields"`
	Status              string          `json:"status"`
	QueryCount          int64           `json:"query_count"`
	LastUsedAt          *string         `json:"last_used_at,omitempty"`
	ErrorMessage        *string         `json:"error_message,omitempty"`
	CreatedAt           string          `json:"created_at"`
	UpdatedAt           string          `json:"updated_at"`
}
