package model

import (
	"time"

	"github.com/google/uuid"
)

// RuleAccess represents a single access control expression for a collection.
// It can be a boolean (allow/deny all) or a string expression.
// Examples:
//   true          → allow all
//   false         → deny all
//   "auth"        → allow only authenticated users
//   "owner"       → allow only the document owner (request.auth.uid == resource.data.user_id)
//   "admin"       → allow only users with role=="admin"
type RuleAccess interface{}

// Rules defines the complete security policy for one collection (or the project default).
type Rules struct {
	ID         uuid.UUID   `json:"id"`
	ProjectID  uuid.UUID   `json:"project_id"`
	Collection *string     `json:"collection"`   // nil = project default
	Rules      RuleSet     `json:"rules"`
	Version    int         `json:"version"`
	IsDeployed bool        `json:"is_deployed"`
	DeployedAt *time.Time  `json:"deployed_at,omitempty"`
	DeployedBy *string     `json:"deployed_by,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// RuleSet is the full set of access rules for a collection.
type RuleSet struct {
	Read   interface{} `json:"read"`    // bool | string | map
	Write  interface{} `json:"write"`   // bool | string | map
	Create interface{} `json:"create,omitempty"`
	Update interface{} `json:"update,omitempty"`
	Delete interface{} `json:"delete,omitempty"`
	List   interface{} `json:"list,omitempty"`
}

// DefaultRuleSet is the project default — deny everything.
var DefaultRuleSet = RuleSet{
	Read:  false,
	Write: false,
}

// PublicRuleSet allows everyone to read and write.
var PublicRuleSet = RuleSet{
	Read:  true,
	Write: true,
}

// AuthRuleSet allows only authenticated users to read and write.
var AuthRuleSet = RuleSet{
	Read:  "auth",
	Write: "auth",
}
