package authz

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// RoleSource reads a role document: the document of collection whose id is
// the user id, ignoring soft-deleted documents and all rules (service
// privilege). It returns nil data when absent. Lookups are always scoped to
// the project of the request.
type RoleSource interface {
	RoleDocument(ctx context.Context, projectID uuid.UUID, collection, userID string) (map[string]interface{}, error)
}

// Subject is the caller of a request.
type Subject struct {
	UserID string // "" when no valid user token
}

// Resource is the document an operation targets.
type Resource struct {
	// CreatedBy is the user who created the document ("" if none).
	CreatedBy string
	// Data is the stored document data (for create: the new data).
	Data map[string]interface{}
	// NewData is the data after an update (nil for read/delete/create).
	NewData map[string]interface{}
	// Creating is true for a create: "owner" then means "a signed-in user
	// creates it as themselves".
	Creating bool
}

// Evaluator evaluates expressions. One Evaluator per request memoizes role
// lookups; it is not safe for concurrent use.
type Evaluator struct {
	roles     RoleSource
	projectID uuid.UUID
	memo      map[string]map[string]interface{}
	lookups   int
}

// NewEvaluator returns an evaluator for one request in one project.
func NewEvaluator(roles RoleSource, projectID uuid.UUID) *Evaluator {
	return &Evaluator{roles: roles, projectID: projectID, memo: map[string]map[string]interface{}{}}
}

// Allow evaluates e for subject on resource (nil when the operation has no
// single resource, e.g. a list). Ownership forms without a resource deny;
// list ownership is handled by Scope.
func (ev *Evaluator) Allow(ctx context.Context, e *Expr, s Subject, r *Resource) (bool, error) {
	if e == nil {
		return false, nil
	}
	switch e.Kind {
	case KindAllow:
		return true, nil
	case KindDeny:
		return false, nil
	case KindAuth:
		return s.UserID != "", nil
	case KindOwner:
		if s.UserID == "" || r == nil {
			return false, nil
		}
		if r.Creating {
			return true, nil
		}
		return r.CreatedBy != "" && r.CreatedBy == s.UserID, nil
	case KindOwnerField:
		if s.UserID == "" || r == nil {
			return false, nil
		}
		if fieldString(r.Data, e.Field) != s.UserID {
			return false, nil
		}
		if r.NewData != nil && fieldString(r.NewData, e.Field) != s.UserID {
			return false, nil
		}
		return true, nil
	case KindRole:
		return ev.hasRole(ctx, e, s)
	case KindAny:
		var firstErr error
		for _, c := range e.Children {
			ok, err := ev.Allow(ctx, c, s, r)
			if err != nil && firstErr == nil {
				firstErr = err
			}
			if ok {
				return true, nil
			}
		}
		return false, firstErr
	case KindAll:
		for _, c := range e.Children {
			ok, err := ev.Allow(ctx, c, s, r)
			if err != nil || !ok {
				return false, err
			}
		}
		return true, nil
	}
	return false, nil
}

func (ev *Evaluator) hasRole(ctx context.Context, e *Expr, s Subject) (bool, error) {
	if s.UserID == "" || ev.roles == nil {
		return false, nil
	}
	key := e.Collection + "\x00" + s.UserID
	data, seen := ev.memo[key]
	if !seen {
		if ev.lookups >= MaxRoleLookups {
			return false, fmt.Errorf("authz: more than %d role lookups in one request", MaxRoleLookups)
		}
		ev.lookups++
		d, err := ev.roles.RoleDocument(ctx, ev.projectID, e.Collection, s.UserID)
		if err != nil {
			return false, err
		}
		ev.memo[key] = d
		data = d
	}
	if data == nil {
		return false, nil
	}
	switch v := data[e.Field].(type) {
	case string:
		return contains(e.In, v), nil
	case []interface{}:
		for _, item := range v {
			if sv, ok := item.(string); ok && contains(e.In, sv) {
				return true, nil
			}
		}
	}
	return false, nil
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func fieldString(data map[string]interface{}, field string) string {
	if data == nil {
		return ""
	}
	s, _ := data[field].(string)
	return s
}

// Pred is one ownership condition for list filtering: Field "" means the
// document creator (created_by); otherwise data->>Field.
type Pred struct {
	Field string
	Value string
}

// Scope is the result of evaluating a list/query rule: everything, nothing,
// or the documents matching any of Preds (OR).
type Scope struct {
	All   bool
	Preds []Pred
}

// Deny reports a scope that matches nothing.
func (s Scope) Deny() bool { return !s.All && len(s.Preds) == 0 }

// ErrUnsupportedListRule reports a list rule that cannot be turned into a
// server-side filter (an "all" combining more than one ownership condition).
var ErrUnsupportedListRule = fmt.Errorf("%w: a list rule may combine at most one ownership condition with \"all\"", ErrInvalid)

// Scope evaluates e for a list or query: role and auth checks are
// all-or-nothing, owner/owner_field become server-side filters.
func (ev *Evaluator) Scope(ctx context.Context, e *Expr, s Subject) (Scope, error) {
	if e == nil {
		return Scope{}, nil
	}
	switch e.Kind {
	case KindOwner:
		if s.UserID == "" {
			return Scope{}, nil
		}
		return Scope{Preds: []Pred{{Value: s.UserID}}}, nil
	case KindOwnerField:
		if s.UserID == "" {
			return Scope{}, nil
		}
		return Scope{Preds: []Pred{{Field: e.Field, Value: s.UserID}}}, nil
	case KindAny:
		out := Scope{}
		for _, c := range e.Children {
			sc, err := ev.Scope(ctx, c, s)
			if err != nil {
				return Scope{}, err
			}
			if sc.All {
				return Scope{All: true}, nil
			}
			out.Preds = append(out.Preds, sc.Preds...)
		}
		return out, nil
	case KindAll:
		var filtered *Scope
		for _, c := range e.Children {
			sc, err := ev.Scope(ctx, c, s)
			if err != nil {
				return Scope{}, err
			}
			if sc.Deny() {
				return Scope{}, nil
			}
			if sc.All {
				continue
			}
			if filtered != nil {
				return Scope{}, ErrUnsupportedListRule
			}
			cp := sc
			filtered = &cp
		}
		if filtered == nil {
			return Scope{All: true}, nil
		}
		return *filtered, nil
	default:
		ok, err := ev.Allow(ctx, e, s, nil)
		if err != nil || !ok {
			return Scope{}, err
		}
		return Scope{All: true}, nil
	}
}

// ValidateListRule reports whether e can be used for lists/queries.
func ValidateListRule(e *Expr) error {
	var check func(*Expr) (int, error)
	// check returns the number of ownership-bearing branches in an "all".
	check = func(x *Expr) (int, error) {
		switch x.Kind {
		case KindOwner, KindOwnerField:
			return 1, nil
		case KindAny:
			n := 0
			for _, c := range x.Children {
				k, err := check(c)
				if err != nil {
					return 0, err
				}
				if k > 0 {
					n = 1
				}
			}
			return n, nil
		case KindAll:
			n := 0
			for _, c := range x.Children {
				k, err := check(c)
				if err != nil {
					return 0, err
				}
				n += k
			}
			if n > 1 {
				return 0, ErrUnsupportedListRule
			}
			return n, nil
		}
		return 0, nil
	}
	_, err := check(e)
	return err
}
