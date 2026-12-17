// Package security contains fail-closed Functions authority primitives. These
// checks supplement, and never replace, existing native service authorization.
package security

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/apikey/policy"
)

var ErrDenied = errors.New("functions capability denied")
var ErrActorRequired = errors.New("functions actor context required")
var ErrUnavailable = errors.New("functions capability unavailable")

type Grant struct {
	Service   string   `json:"service"`
	Actions   []string `json:"actions"`
	Resources []string `json:"resources"`
	Mode      string   `json:"mode"`
	MaxCalls  int      `json:"max_calls"`
}
type Action struct{ Service, Operation, Resource string }

// NormalizeResource decodes each segment once and rejects all ambiguous path
// syntax. Encoded separators and double encoding cannot change grant ancestry.
func NormalizeResource(raw string) (string, error) {
	if raw == "" || len(raw) > 2048 || strings.HasPrefix(raw, "/") || strings.HasSuffix(raw, "/") {
		return "", ErrDenied
	}
	parts := strings.Split(raw, "/")
	for i, p := range parts {
		v, e := url.PathUnescape(p)
		if e != nil || v == "" || v == "." || v == ".." || !utf8.ValidString(v) || strings.ContainsAny(v, "/\\%?#*") {
			return "", ErrDenied
		}
		for _, c := range v {
			if unicode.IsControl(c) || unicode.IsSpace(c) {
				return "", ErrDenied
			}
		}
		parts[i] = v
	}
	return strings.Join(parts, "/"), nil
}
func ParseAction(action, resource string) (Action, error) {
	service, op, ok := strings.Cut(action, ".")
	if !ok {
		return Action{}, ErrUnavailable
	}
	switch action {
	case "database.document.get", "database.document.create", "database.document.update", "database.document.delete", "storage.file.metadata", "realtime.channel.publish", "ai.chat":
	default:
		return Action{}, ErrUnavailable
	}
	r, e := NormalizeResource(resource)
	if e != nil {
		return Action{}, e
	}
	p := strings.Split(r, "/")
	switch service {
	case "database":
		if len(p) != 5 || p[0] != "database" || p[1] != "collections" || p[3] != "documents" {
			return Action{}, ErrDenied
		}
	case "storage":
		if len(p) != 3 || p[0] != "storage" || p[1] != "files" {
			return Action{}, ErrDenied
		}
		if id, e := uuid.Parse(p[2]); e != nil || id == uuid.Nil {
			return Action{}, ErrDenied
		}
	case "realtime":
		if len(p) != 3 || p[0] != "realtime" || p[1] != "channels" || strings.HasPrefix(p[2], "database:") || strings.HasPrefix(p[2], "media.") {
			return Action{}, ErrDenied
		}
	case "ai":
		// ai/chat resource carries no identity reference — only the
		// bare canonical form "ai/chat" is accepted.
		if r != "ai/chat" {
			return Action{}, ErrDenied
		}
	}
	return Action{service, op, r}, nil
}
func has(xs []string, want string) bool {
	for _, s := range xs {
		if s == want {
			return true
		}
	}
	return false
}
func matches(grant, resource, service string) bool {
	g, e := NormalizeResource(grant)
	if e != nil {
		return false
	}
	if g == resource {
		return true
	}
	p := strings.Split(g, "/")
	return service == "database" && len(p) == 3 && p[0] == "database" && p[1] == "collections" && strings.HasPrefix(resource, g+"/documents/")
}

// Authorize requires one matching grant in every authority layer. Empty layers
// deny, including absent current policy/project ceilings. Calls are cumulative
// trusted ledger counts, never the guest's claimed number of prior actions.
func Authorize(action, resource, subject, mode string, calls int, layers ...[]Grant) error {
	a, e := ParseAction(action, resource)
	if e != nil {
		return e
	}
	return authorizeParsedAction(action, a, subject, mode, calls, layers...)
}

// authorizeParsedAction is shared only by the canonical public parser and the
// fixed, unregistered Auth candidate. It is not an arbitrary capability API.
func authorizeParsedAction(action string, a Action, subject, mode string, calls int, layers ...[]Grant) error {
	if calls < 0 || len(layers) == 0 || (mode != "service" && mode != "caller") {
		return ErrDenied
	}
	callerRequired := mode == "caller" && subject == ""
	for _, layer := range layers {
		allowed := false
		actorMissing := false
		for _, g := range layer {
			if g.Mode != mode || g.Service != a.Service || !has(g.Actions, action) || g.MaxCalls < 1 || g.MaxCalls > 100 || calls >= g.MaxCalls || (g.Mode != "caller" && g.Mode != "service") {
				continue
			}
			if (a.Service == "storage" || a.Service == "realtime") && g.Mode != "service" {
				continue
			}
			for _, r := range g.Resources {
				if !matches(r, a.Resource, a.Service) {
					continue
				}
				if g.Mode == "caller" && subject == "" {
					actorMissing = true
					continue
				}
				allowed = true
			}
		}
		if !allowed {
			if actorMissing {
				callerRequired = true
			} else {
				return ErrDenied
			}
		}
	}
	if callerRequired {
		return ErrActorRequired
	}
	return nil
}

// ApplicationScope deliberately requires both legacy permission and exact
// Functions scope. Neither trusted/admin markers nor hierarchy create a scope.
func ApplicationScope(perms []string, write bool) bool {
	required := "functions:read-execution"
	if write {
		required = "functions:invoke"
	}
	return policy.HasPermission(perms, required)
}
