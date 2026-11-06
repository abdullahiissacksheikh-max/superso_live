package tests

import "testing"

func TestSmoke(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	r := do(t, e, req{Method: "POST", Path: "/v1/media/sessions", APIKey: a.WriteKey, Body: map[string]any{"title": "x"}})
	expect(t, r, 201, "")
	t.Logf("%s", r.Raw)
}
