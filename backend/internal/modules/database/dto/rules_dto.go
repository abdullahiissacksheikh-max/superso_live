package dto

// UpsertRulesRequest sets or updates the security rules for a collection (or the project default).
type UpsertRulesRequest struct {
	Collection *string     `json:"collection,omitempty"` // nil = project default
	Rules      RuleSetDTO  `json:"rules"`
}

// RuleSetDTO is the serialized form of a security rule set.
type RuleSetDTO struct {
	Read   interface{} `json:"read"`             // bool | string
	Write  interface{} `json:"write"`            // bool | string
	Create interface{} `json:"create,omitempty"` // overrides write.create
	Update interface{} `json:"update,omitempty"` // overrides write.update
	Delete interface{} `json:"delete,omitempty"` // overrides write.delete
	List   interface{} `json:"list,omitempty"`   // overrides read.list
}

// DeployRulesRequest deploys the current draft rules for a collection.
type DeployRulesRequest struct {
	Collection *string `json:"collection,omitempty"`
}

// RulesResponse is the API response for a rules configuration.
type RulesResponse struct {
	ID         string     `json:"id"`
	Collection *string    `json:"collection,omitempty"`
	Rules      RuleSetDTO `json:"rules"`
	Version    int        `json:"version"`
	IsDeployed bool       `json:"is_deployed"`
	DeployedAt *string    `json:"deployed_at,omitempty"`
	UpdatedAt  string     `json:"updated_at"`
}
