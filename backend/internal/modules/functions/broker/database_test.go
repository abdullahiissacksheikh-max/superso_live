package broker

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/functions/security"
	"testing"
)

type rules struct {
	allow           bool
	err             error
	subject         *string
	calls, defaults int
}

func (r *rules) Evaluate(_ context.Context, _ uuid.UUID, _, _ string, s *string) (bool, error) {
	r.calls++
	r.subject = s
	return r.allow, r.err
}
func (r *rules) EnsureDefault(context.Context, uuid.UUID, string, string) error {
	r.defaults++
	return r.err
}

type docs struct{ calls int }

func (d *docs) Get(_ context.Context, p uuid.UUID, c, id string) (*model.Document, error) {
	d.calls++
	return &model.Document{ID: uuid.New(), ProjectID: p, Collection: c, DocID: id, Data: map[string]interface{}{"ok": true}, CreatedBy: ptr("owner-private")}, nil
}
func ptr(s string) *string { return &s }
func (d *docs) Create(ctx context.Context, p uuid.UUID, c, id string, _ map[string]interface{}, _ *string) (*model.Document, error) {
	return d.Get(ctx, p, c, id)
}
func (d *docs) Update(ctx context.Context, p uuid.UUID, c, id string, _ map[string]interface{}, _ *string) (*model.Document, error) {
	return d.Get(ctx, p, c, id)
}
func (d *docs) Delete(context.Context, uuid.UUID, string, string, *string) error {
	d.calls++
	return nil
}

type guard struct {
	deny  bool
	calls int
}

func (g *guard) Execute(_ context.Context, _ Authority, _ Request, fn func() (json.RawMessage, error)) (json.RawMessage, error) {
	g.calls++
	if g.deny {
		return nil, security.ErrDenied
	}
	return fn()
}
func TestGuardedDatabaseDispatch(t *testing.T) {
	ctx := context.Background()
	g := security.Grant{Service: "database", Actions: []string{"database.document.get", "database.document.create", "database.document.update", "database.document.delete"}, Resources: []string{"database/collections/orders"}, Mode: "caller", MaxCalls: 100}
	a := Authority{Mode: "caller", ProjectID: uuid.New(), SubjectID: "real-user", Layers: [][]security.Grant{{g}}}
	req := Request{uuid.New(), "database.document.get", "database/collections/orders/documents/id", json.RawMessage(`{}`)}
	for _, tc := range []struct {
		name  string
		allow bool
		err   error
		deny  bool
	}{{"deny rule", false, nil, false}, {"rule lookup fails", false, errors.New("db lookup fails"), false}, {"stale authority", true, nil, true}} {
		t.Run(tc.name, func(t *testing.T) {
			r := &rules{allow: tc.allow, err: tc.err}
			d := &docs{}
			b := Database{r, d, &guard{deny: tc.deny}}
			if _, e := b.Call(ctx, a, req); e == nil || d.calls != 0 {
				t.Fatal("denied rule reached native method")
			}
		})
	}
	r := &rules{allow: true}
	d := &docs{}
	b := Database{r, d, &guard{}}
	result, e := b.Call(ctx, a, req)
	if e != nil || d.calls != 1 || r.subject == nil || *r.subject != "real-user" || r.defaults != 0 {
		t.Fatalf("caller context %s %v", result, e)
	}
	var projection map[string]any
	if json.Unmarshal(result, &projection) != nil || len(projection) != 3 || projection["created_by"] != nil {
		t.Fatalf("unsafe projection %s", result)
	}
	req.Action = "database.document.create"
	req.Input = json.RawMessage(`{"data":{"x":1}}`)
	if _, e = b.Call(ctx, a, req); e != nil || r.defaults != 1 {
		t.Fatal("create default guard", e)
	}
	before := d.calls
	req.Input = json.RawMessage(`{"data":{},"project_id":"foreign"}`)
	if _, e = b.Call(ctx, a, req); e == nil || d.calls != before {
		t.Fatal("identity injection accepted")
	}
	b.Guard = nil
	if _, e = b.Call(ctx, a, req); !errors.Is(e, security.ErrUnavailable) {
		t.Fatal("missing guard allowed")
	}
}

func TestServiceModeDoesNotInheritCaller(t *testing.T) {
	g := security.Grant{Service: "database", Actions: []string{"database.document.get"}, Resources: []string{"database/collections/orders"}, Mode: "service", MaxCalls: 100}
	a := Authority{Mode: "service", ProjectID: uuid.New(), SubjectID: "must-not-inherit", Layers: [][]security.Grant{{g}}}
	r := &rules{allow: true}
	d := &docs{}
	b := Database{r, d, &guard{}}
	req := Request{uuid.New(), "database.document.get", "database/collections/orders/documents/id", json.RawMessage(`{}`)}
	if _, e := b.Call(context.Background(), a, req); e != nil || r.subject != nil {
		t.Fatal("service inherited caller", e)
	}
	g.Mode = "caller"
	a.Layers = append(a.Layers, []security.Grant{g})
	before := d.calls
	if _, e := b.Call(context.Background(), a, req); e == nil || d.calls != before {
		t.Fatal("mixed mode intersection accepted")
	}
}
