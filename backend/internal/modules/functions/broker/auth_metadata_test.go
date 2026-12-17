package broker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	authservice "superso.io/core/internal/modules/auth/service"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"testing"
)

// These adapter-only guards/closures are SIMULATED, not native Runtime authority.
type authGuardFixture struct {
	replay       json.RawMessage
	calls, reads int
	err          error
}

func (g *authGuardFixture) Execute(_ context.Context, _ Authority, _ Request, fn func() (json.RawMessage, error)) (json.RawMessage, error) {
	if g == nil {
		return nil, security.ErrUnavailable
	}
	g.calls++
	if g.err != nil {
		return nil, g.err
	}
	if g.replay != nil {
		return bytes.Clone(g.replay), nil
	}
	g.reads++
	return fn()
}
func authAdapterFixture() (AuthMetadata, Authority, Request, *authGuardFixture, uuid.UUID) {
	id := uuid.New()
	g := &authGuardFixture{}
	grant := []security.Grant{{Service: "auth", Actions: []string{authSubjectAction}, Resources: []string{authSubjectResource}, Mode: "caller", MaxCalls: 10}}
	a := Authority{Mode: "caller", ProjectID: uuid.New(), SubjectID: id.String(), Layers: [][]security.Grant{grant, grant, grant, grant, grant}}
	return AuthMetadata{Guard: g, MaxBytes: 512, read: func(context.Context) (authservice.FunctionsSubjectMetadata, error) {
		return authservice.FunctionsSubjectMetadata{ID: id}, nil
	}}, a, Request{OperationID: uuid.New(), Action: authSubjectAction, Resource: authSubjectResource, Input: json.RawMessage(`{}`)}, g, id
}
func TestAuthSubjectCandidateAdapterStrictProjectionAndHistoricalReplay(t *testing.T) {
	for _, alias := range []*string{nil, authAliasPointer(""), authAliasPointer("old-public"), authAliasPointer(strings.Repeat("<", 64))} {
		t.Run("projection", func(t *testing.T) {
			d, a, r, g, id := authAdapterFixture()
			d.read = func(context.Context) (authservice.FunctionsSubjectMetadata, error) {
				return authservice.FunctionsSubjectMetadata{ID: id, PublicID: alias}, nil
			}
			first, e := d.Call(context.Background(), a, r)
			if e != nil || len(first) > 512 {
				t.Fatal("fresh explicit projection", e)
			}
			var body map[string]json.RawMessage
			if json.Unmarshal(first, &body) != nil || len(body) != 2 || body["public_id"] == nil {
				t.Fatal("projection not exact nullable schema")
			}
			g.replay = bytes.Clone(first)
			d.read = func(context.Context) (authservice.FunctionsSubjectMetadata, error) {
				t.Fatal("known snapshot re-read fresh metadata")
				return authservice.FunctionsSubjectMetadata{}, nil
			}
			replay, e := d.Call(context.Background(), a, r)
			if e != nil || !bytes.Equal(first, replay) || g.reads != 1 {
				t.Fatal("historical immutable projection changed", e)
			}
		})
	}
}
func authAliasPointer(s string) *string { return &s }
func TestAuthSubjectCandidateAdapterDenyShapeActorProviderAndLeak(t *testing.T) {
	for _, branch := range []string{"nilguard", "typednilguard", "nilread", "zerobytes", "owner-mode", "missing-subject", "subject-alias", "wrong-action", "wrong-resource", "unknown-input", "duplicate-input", "null-input", "array-input", "wrong-id", "oversize-alias", "Cc", "Cf", "Zl", "Zp", "malformed-output", "extra-output", "wrong-replay-id"} {
		t.Run(branch, func(t *testing.T) {
			d, a, r, g, id := authAdapterFixture()
			switch branch {
			case "nilguard":
				d.Guard = nil
			case "typednilguard":
				d.Guard = (*authGuardFixture)(nil)
			case "nilread":
				d.read = nil
			case "zerobytes":
				d.MaxBytes = 0
			case "owner-mode":
				a.Mode = "service"
			case "missing-subject":
				a.SubjectID = ""
			case "subject-alias":
				a.SubjectID = "not-a-user"
			case "wrong-action":
				r.Action = "auth.subject.get"
			case "wrong-resource":
				r.Resource = "auth/subjects/" + id.String()
			case "unknown-input":
				r.Input = json.RawMessage(`{"subject":"other"}`)
			case "duplicate-input":
				r.Input = json.RawMessage(`{"x":1,"x":2}`)
			case "null-input":
				r.Input = json.RawMessage(`null`)
			case "array-input":
				r.Input = json.RawMessage(`[]`)
			case "wrong-id":
				d.read = func(context.Context) (authservice.FunctionsSubjectMetadata, error) {
					return authservice.FunctionsSubjectMetadata{ID: uuid.New()}, nil
				}
			case "oversize-alias", "Cc", "Cf", "Zl", "Zp":
				v := strings.Repeat("p", 65)
				switch branch {
				case "Cc":
					v = "a\x00b"
				case "Cf":
					v = "a\u200db"
				case "Zl":
					v = "a\u2028b"
				case "Zp":
					v = "a\u2029b"
				}
				d.read = func(context.Context) (authservice.FunctionsSubjectMetadata, error) {
					return authservice.FunctionsSubjectMetadata{ID: id, PublicID: &v}, nil
				}
			case "malformed-output":
				g.replay = json.RawMessage(`broken`)
			case "extra-output":
				g.replay = json.RawMessage(`{"id":"` + id.String() + `","public_id":null,"email":"PRIVATE_CONTACT_MARKER"}`)
			case "wrong-replay-id":
				g.replay = json.RawMessage(`{"id":"` + uuid.NewString() + `","public_id":null}`)
			}
			if out, e := d.Call(context.Background(), a, r); e == nil || len(out) != 0 {
				t.Fatal("invalid candidate released output", branch, e)
			}
		})
	}
}
func TestAuthSubjectCandidateAdapterEffectiveByteBoundaryAndUncertain(t *testing.T) {
	d, a, r, g, id := authAdapterFixture()
	expected, _ := json.Marshal(struct {
		ID       uuid.UUID `json:"id"`
		PublicID *string   `json:"public_id"`
	}{id, nil})
	d.MaxBytes = len(expected)
	if _, e := d.Call(context.Background(), a, r); e != nil {
		t.Fatal("exact effective bytes", e)
	}
	d.MaxBytes--
	if _, e := d.Call(context.Background(), a, r); e == nil {
		t.Fatal("one byte overflow released")
	}
	d.MaxBytes = 512
	g.err = ErrUncertain
	if out, e := d.Call(context.Background(), a, r); !errors.Is(e, ErrUncertain) || len(out) != 0 {
		t.Fatal("uncertain state retried/leaked", e)
	}
}

func TestAuthSubjectCandidateSharedByteAndCallIntersection(t *testing.T) {
	g := management.Grant{Service: "auth", Actions: []string{authSubjectAction}, Resources: []string{authSubjectResource}, Mode: "caller", MaxCalls: 3, Limits: management.GrantLimits{MaxBytes: 128}}
	a := loadedBrokerAuthority{Config: management.ConfigurationCreate{Grants: []management.Grant{g}}, Policy: PolicySnapshot{Project: []management.Grant{g}, Environment: []management.Grant{g}, Admitted: []management.Grant{g}, Current: []management.Grant{g}}}
	req := Call{Service: "auth", Action: authSubjectAction, Resource: authSubjectResource, Input: json.RawMessage(`{}`)}
	if _, max, e := a.authorizeAuthSubjectCandidate(req, "subject", 2); e != nil || max != 128 {
		t.Fatal("shared authority/byte intersection", max, e)
	}
	if _, _, e := a.authorize(req, "subject", 0); e == nil {
		t.Fatal("ordinary public authorizer registered candidate")
	}
	if _, _, e := a.authorizeWith(req, "subject", 0, nil); e == nil {
		t.Fatal("missing shared core allowed")
	}
	if _, _, e := a.authorizeAuthSubjectCandidate(req, "subject", 3); e == nil {
		t.Fatal("cumulative calls bypassed")
	}
	a.Policy.Current[0].Limits.MaxBytes = 0
	if _, _, e := a.authorizeAuthSubjectCandidate(req, "subject", 0); e == nil {
		t.Fatal("zero-byte current layer bypassed")
	}
}
