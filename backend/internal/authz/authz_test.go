package authz

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type fakeRoles struct {
	docs  map[string]map[string]interface{} // collection/uid → data
	calls int
}

func (f *fakeRoles) RoleDocument(_ context.Context, _ uuid.UUID, collection, userID string) (map[string]interface{}, error) {
	f.calls++
	return f.docs[collection+"/"+userID], nil
}

func j(t *testing.T, s string) interface{} {
	t.Helper()
	var v interface{}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestParseValidatesGrammarAndLimits(t *testing.T) {
	ok := []string{`true`, `false`, `"public"`, `"auth"`, `"owner"`, `{"owner_field":"user_id"}`,
		`{"role":{"collection":"members","field":"role","in":["admin"]}}`,
		`{"any":["owner",{"role":{"collection":"members","field":"role","in":["teacher"]}}]}`,
		`{"all":["auth",{"any":["owner",{"owner_field":"x"}]}]}`}
	for _, s := range ok {
		if _, err := Parse(j(t, s)); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	bad := []string{`"admin"`, `{"owner_field":""}`, `{"role":{"collection":"m","field":"r","in":[]}}`,
		`{"role":{"collection":"m","field":"r","in":["a"],"x":1}}`, `{"any":[]}`, `{"a":1,"b":2}`, `3`,
		`{"any":[{"any":[{"any":[{"any":["auth"]}]}]}]}`,
		`{"any":["auth","auth","auth","auth","auth","auth","auth","auth","auth"]}`}
	for _, s := range bad {
		if _, err := Parse(j(t, s)); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: want ErrInvalid, got %v", s, err)
		}
	}
}

func TestAllowOwnershipRolesAndCombinators(t *testing.T) {
	ctx := context.Background()
	roles := &fakeRoles{docs: map[string]map[string]interface{}{
		"members/alice": {"role": "admin"},
		"members/bob":   {"role": []interface{}{"teacher", "x"}},
	}}
	pid := uuid.New()
	alice, bob, anon := Subject{UserID: "alice"}, Subject{UserID: "bob"}, Subject{}
	adm := `{"role":{"collection":"members","field":"role","in":["admin"]}}`
	cases := []struct {
		expr string
		s    Subject
		r    *Resource
		want bool
	}{
		{`"auth"`, anon, nil, false},
		{`"auth"`, bob, nil, true},
		{`"owner"`, alice, &Resource{CreatedBy: "alice"}, true},
		{`"owner"`, bob, &Resource{CreatedBy: "alice"}, false},
		{`"owner"`, bob, &Resource{Creating: true}, true},
		{`"owner"`, anon, &Resource{Creating: true}, false},
		{`"owner"`, alice, nil, false},
		{`{"owner_field":"uid"}`, alice, &Resource{Data: map[string]interface{}{"uid": "alice"}}, true},
		{`{"owner_field":"uid"}`, alice, &Resource{Data: map[string]interface{}{"uid": "alice"}, NewData: map[string]interface{}{"uid": "bob"}}, false},
		{`{"owner_field":"uid"}`, bob, &Resource{Data: map[string]interface{}{"uid": "alice"}}, false},
		{adm, alice, nil, true},
		{adm, bob, nil, false},
		{`{"role":{"collection":"members","field":"role","in":["teacher"]}}`, bob, nil, true},
		{adm, anon, nil, false},
		{`{"any":["owner",` + adm + `]}`, alice, &Resource{CreatedBy: "carol"}, true},
		{`{"all":["owner",` + adm + `]}`, alice, &Resource{CreatedBy: "carol"}, false},
	}
	for _, c := range cases {
		got, err := NewEvaluator(roles, pid).Allow(ctx, MustParseOrDeny(j(t, c.expr)), c.s, c.r)
		if err != nil || got != c.want {
			t.Errorf("%s as %q: got %v %v, want %v", c.expr, c.s.UserID, got, err, c.want)
		}
	}
}

func TestRoleLookupsMemoizedAndBounded(t *testing.T) {
	roles := &fakeRoles{docs: map[string]map[string]interface{}{}}
	ev := NewEvaluator(roles, uuid.New())
	e := MustParseOrDeny(j(t, `{"any":[{"role":{"collection":"a","field":"r","in":["x"]}},{"role":{"collection":"a","field":"r","in":["y"]}}]}`))
	if _, err := ev.Allow(context.Background(), e, Subject{UserID: "u"}, nil); err != nil || roles.calls != 1 {
		t.Fatalf("memo: calls %d err %v", roles.calls, err)
	}
	many := MustParseOrDeny(j(t, `{"any":[{"role":{"collection":"a1","field":"r","in":["x"]}},{"role":{"collection":"a2","field":"r","in":["x"]}},{"role":{"collection":"a3","field":"r","in":["x"]}},{"role":{"collection":"a4","field":"r","in":["x"]}},{"role":{"collection":"a5","field":"r","in":["x"]}}]}`))
	ok, err := NewEvaluator(roles, uuid.New()).Allow(context.Background(), many, Subject{UserID: "u"}, nil)
	if ok || err == nil {
		t.Fatalf("lookup bound: ok=%v err=%v", ok, err)
	}
}

func TestScopeBuildsServerSideFilters(t *testing.T) {
	ctx := context.Background()
	roles := &fakeRoles{docs: map[string]map[string]interface{}{"members/admin": {"role": "admin"}}}
	adm := `{"role":{"collection":"members","field":"role","in":["admin"]}}`
	sc := func(expr, uid string) (Scope, error) {
		return NewEvaluator(roles, uuid.New()).Scope(ctx, MustParseOrDeny(j(t, expr)), Subject{UserID: uid})
	}
	if s, _ := sc(`"owner"`, "u1"); s.All || len(s.Preds) != 1 || s.Preds[0] != (Pred{Value: "u1"}) {
		t.Errorf("owner: %+v", s)
	}
	if s, _ := sc(`"owner"`, ""); !s.Deny() {
		t.Errorf("owner anonymous: %+v", s)
	}
	if s, _ := sc(`{"any":["owner",`+adm+`]}`, "admin"); !s.All {
		t.Errorf("admin any: %+v", s)
	}
	if s, _ := sc(`{"any":["owner",{"owner_field":"assignee"}]}`, "u1"); len(s.Preds) != 2 {
		t.Errorf("two preds: %+v", s)
	}
	if s, _ := sc(`{"all":["auth",{"owner_field":"assignee"}]}`, "u1"); len(s.Preds) != 1 || s.Preds[0].Field != "assignee" {
		t.Errorf("all auth+field: %+v", s)
	}
	if s, _ := sc(`{"all":[`+adm+`,"owner"]}`, "u1"); !s.Deny() {
		t.Errorf("all non-admin: %+v", s)
	}
	if _, err := sc(`{"all":["owner",{"owner_field":"x"}]}`, "u1"); !errors.Is(err, ErrUnsupportedListRule) {
		t.Errorf("two ownership conditions in all: %v", err)
	}
	if err := ValidateListRule(MustParseOrDeny(j(t, `{"all":["owner",{"owner_field":"x"}]}`))); err == nil {
		t.Error("ValidateListRule accepted two ownership conditions")
	}
}

func TestRoleSourceProtection(t *testing.T) {
	adm := MustParseOrDeny(j(t, `{"role":{"collection":"members","field":"role","in":["super"]}}`))
	rules := map[string]*Expr{
		"members/create": MustParseOrDeny(false), "members/update": adm, "members/delete": MustParseOrDeny(false),
	}
	get := func(c, op string) *Expr { return rules[c+"/"+op] }
	if v := CheckRoleSources([]*Expr{adm}, get); len(v) != 0 {
		t.Fatalf("protected collection flagged: %+v", v)
	}
	for _, unsafe := range []string{`"auth"`, `"public"`, `"owner"`, `{"owner_field":"id"}`, `{"any":["owner",{"role":{"collection":"members","field":"role","in":["super"]}}]}`} {
		rules["members/update"] = MustParseOrDeny(j(t, unsafe))
		if v := CheckRoleSources([]*Expr{adm}, get); len(v) != 1 || v[0].Operation != "update" {
			t.Errorf("%s: want one violation, got %+v", unsafe, v)
		}
	}
	rules["members/update"] = MustParseOrDeny(j(t, `{"all":["auth",{"role":{"collection":"members","field":"role","in":["super"]}}]}`))
	if v := CheckRoleSources([]*Expr{adm}, get); len(v) != 0 {
		t.Errorf("all(auth, role) is role-only: %+v", v)
	}
	if !errors.Is(ViolationError([]RoleSourceViolation{{"m", "create"}}), ErrRoleSourceNotProtected) {
		t.Error("violation error")
	}
}
