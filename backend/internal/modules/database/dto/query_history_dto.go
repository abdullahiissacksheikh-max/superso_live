package dto

// QueryHistoryResponse is the API response shape for one recorded query
// execution from the admin dashboard's Query Engine screen.
type QueryHistoryResponse struct {
	ID          string        `json:"id"`
	Collection  string        `json:"collection"`
	Where       []WhereClause `json:"where,omitempty"`
	OrderBy     []OrderClause `json:"order_by,omitempty"`
	Limit       int           `json:"limit,omitempty"`
	Select      []string      `json:"select,omitempty"`
	Distinct    string        `json:"distinct,omitempty"`
	ResultCount int           `json:"result_count"`
	ExecutionMs int64         `json:"execution_ms"`
	ExecutedBy  *string       `json:"executed_by,omitempty"`
	CreatedAt   string        `json:"created_at"`
}
