// Package authz is the project policy evaluator (ARCH-08, workstream C).
//
// Core knows mechanisms, applications own meaning: an expression names
// collections, fields and role values chosen by the developer; Core never
// names a business role. The same expressions authorize database
// operations (db_rules), user administration (users.*), notifications,
// storage, AI and payments (project_policies).
//
// Grammar (JSON):
//
//	true | false | "public" | "auth" | "owner"
//	{"owner_field": "<field>"}
//	{"role": {"collection": "<c>", "field": "<f>", "in": ["<v>", ...]}}
//	{"any": [e, ...]} | {"all": [e, ...]}
//
// Unknown forms evaluate to deny (fail closed) and are rejected by Validate.
package authz

import (
	"errors"
	"fmt"
	"strings"
)

// Limits on expression size and work per evaluation.
const (
	MaxDepth       = 3
	MaxLeaves      = 8
	MaxRoleLookups = 4
	maxRoleValues  = 32
	maxNameLen     = 128
)

// ErrInvalid reports an expression that is not in the grammar.
var ErrInvalid = errors.New("invalid policy expression")

// Kind is the type of an expression node.
type Kind int

const (
	KindDeny Kind = iota
	KindAllow
	KindAuth
	KindOwner
	KindOwnerField
	KindRole
	KindAny
	KindAll
)

// Expr is a parsed expression.
type Expr struct {
	Kind       Kind
	Field      string   // owner_field / role field
	Collection string   // role source collection
	In         []string // role values
	Children   []*Expr  // any / all
}

// Parse converts a decoded JSON value into an expression. Errors wrap
// ErrInvalid and name the problem without echoing data.
func Parse(v interface{}) (*Expr, error) {
	leaves := 0
	e, err := parse(v, 1, &leaves)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// MustParseOrDeny parses v; an invalid expression becomes deny (fail closed).
func MustParseOrDeny(v interface{}) *Expr {
	e, err := Parse(v)
	if err != nil {
		return &Expr{Kind: KindDeny}
	}
	return e
}

// Validate reports whether v is a valid expression.
func Validate(v interface{}) error {
	_, err := Parse(v)
	return err
}

func invalid(format string, a ...interface{}) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, a...))
}

func validName(s string) bool {
	if s == "" || len(s) > maxNameLen {
		return false
	}
	return strings.TrimSpace(s) == s && !strings.ContainsAny(s, "/\\")
}

func parse(v interface{}, depth int, leaves *int) (*Expr, error) {
	if depth > MaxDepth+1 {
		return nil, invalid("nested deeper than %d levels", MaxDepth)
	}
	leaf := func(k Kind) (*Expr, error) {
		*leaves++
		if *leaves > MaxLeaves {
			return nil, invalid("more than %d conditions", MaxLeaves)
		}
		return &Expr{Kind: k}, nil
	}
	switch x := v.(type) {
	case nil:
		return leaf(KindDeny)
	case bool:
		if x {
			return leaf(KindAllow)
		}
		return leaf(KindDeny)
	case string:
		switch x {
		case "public", "true":
			return leaf(KindAllow)
		case "false", "deny":
			return leaf(KindDeny)
		case "auth", "authenticated":
			return leaf(KindAuth)
		case "owner":
			return leaf(KindOwner)
		}
		return nil, invalid("unknown expression %q", truncate(x))
	case map[string]interface{}:
		if len(x) != 1 {
			return nil, invalid("an object expression must have exactly one key")
		}
		for k, val := range x {
			switch k {
			case "owner_field":
				f, ok := val.(string)
				if !ok || !validName(f) {
					return nil, invalid("owner_field needs a field name")
				}
				e, err := leaf(KindOwnerField)
				if err != nil {
					return nil, err
				}
				e.Field = f
				return e, nil
			case "role":
				m, ok := val.(map[string]interface{})
				if !ok {
					return nil, invalid("role needs {collection, field, in}")
				}
				c, _ := m["collection"].(string)
				f, _ := m["field"].(string)
				if !validName(c) || !validName(f) {
					return nil, invalid("role needs a collection and a field")
				}
				for key := range m {
					if key != "collection" && key != "field" && key != "in" {
						return nil, invalid("role has an unknown key %q", truncate(key))
					}
				}
				raw, ok := m["in"].([]interface{})
				if !ok || len(raw) == 0 || len(raw) > maxRoleValues {
					return nil, invalid("role needs 1-%d values in \"in\"", maxRoleValues)
				}
				in := make([]string, 0, len(raw))
				for _, r := range raw {
					s, ok := r.(string)
					if !ok || !validName(s) {
						return nil, invalid("role values must be non-empty strings")
					}
					in = append(in, s)
				}
				e, err := leaf(KindRole)
				if err != nil {
					return nil, err
				}
				e.Collection, e.Field, e.In = c, f, in
				return e, nil
			case "any", "all":
				list, ok := val.([]interface{})
				if !ok || len(list) == 0 {
					return nil, invalid("%s needs a non-empty list", k)
				}
				if depth > MaxDepth-1 {
					return nil, invalid("nested deeper than %d levels", MaxDepth)
				}
				e := &Expr{Kind: KindAny}
				if k == "all" {
					e.Kind = KindAll
				}
				for _, c := range list {
					child, err := parse(c, depth+1, leaves)
					if err != nil {
						return nil, err
					}
					e.Children = append(e.Children, child)
				}
				return e, nil
			default:
				return nil, invalid("unknown expression key %q", truncate(k))
			}
		}
	}
	return nil, invalid("unsupported expression type")
}

func truncate(s string) string {
	if len(s) > 40 {
		return s[:40] + "…"
	}
	return s
}

// RoleCollections returns the role-source collections an expression reads.
func (e *Expr) RoleCollections() []string {
	seen := map[string]bool{}
	var out []string
	var walk func(*Expr)
	walk = func(x *Expr) {
		if x == nil {
			return
		}
		if x.Kind == KindRole && !seen[x.Collection] {
			seen[x.Collection] = true
			out = append(out, x.Collection)
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(e)
	return out
}

// RoleOnly reports whether an expression can only be satisfied through role
// checks (or never): the requirement for writes to a role-source collection.
// true/public/auth anywhere that could grant access make it unsafe, and so
// does owner/owner_field anywhere (a "members edit their own profile" rule
// would let a member rewrite their own role — review C F1). Note: every
// role listed in such a rule can grant any role in that collection.
func (e *Expr) RoleOnly() bool {
	if e.UsesOwnership() {
		return false
	}
	switch e.Kind {
	case KindDeny, KindRole:
		return true
	case KindAny:
		for _, c := range e.Children {
			if !c.RoleOnly() {
				return false
			}
		}
		return true
	case KindAll:
		// all(...) is safe when at least one conjunct is role-only.
		for _, c := range e.Children {
			if c.RoleOnly() {
				return true
			}
		}
		return false
	}
	return false
}

// UsesOwnership reports whether the expression depends on the resource
// (owner / owner_field).
func (e *Expr) UsesOwnership() bool {
	if e.Kind == KindOwner || e.Kind == KindOwnerField {
		return true
	}
	for _, c := range e.Children {
		if c.UsesOwnership() {
			return true
		}
	}
	return false
}
