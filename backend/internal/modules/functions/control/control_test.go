package control

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func TestCreateValidation(t *testing.T) {
	valid := Create{"hello", "description", "node-js-v1-linux-arm64"}
	if e := valid.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{`{"name":"hello","runtime_id":"node-v1","secret":"no"}`, `{"name":"hello","name":"other","runtime_id":"node-v1"}`, `{"name":"hello","description":null,"runtime_id":"node-v1"}`, `{"name":"../evil","runtime_id":"node-v1"}`, `{"name":"hello","runtime_id":"node-v1"} {}`, `{"name":"hello","runtime_id":"6f9e5712-9f30-43a6-bb12-0c77c3a99991"}`} {
		if _, e := decodeCreate([]byte(s)); !errors.Is(e, ErrInvalid) {
			t.Fatalf("accepted %s", s)
		}
	}
	valid.Description = strings.Repeat("😀", 500)
	if e := valid.Validate(); e != nil {
		t.Fatal(e)
	}
	valid.Description += "😀"
	if valid.Validate() == nil {
		t.Fatal("description character limit")
	}
}

type testService struct {
	calls int
	err   error
	p     Principal
}

func (s *testService) CreateDraft(_ context.Context, p Principal, _ uuid.UUID, r Create) (Function, error) {
	s.calls++
	s.p = p
	return Function{Name: r.Name}, s.err
}
func (s *testService) Get(context.Context, Principal, uuid.UUID) (Function, error) {
	s.calls++
	return Function{}, s.err
}
func (s *testService) List(context.Context, Principal, ListOptions) (FunctionPage, error) {
	s.calls++
	return FunctionPage{Items: []Function{}}, s.err
}
func (s *testService) Runtimes(context.Context, Principal, ListOptions) (RuntimePage, error) {
	s.calls++
	return RuntimePage{Items: []Runtime{}}, s.err
}
func (s *testService) Runtime(context.Context, Principal, string) (Runtime, error) {
	s.calls++
	return Runtime{}, s.err
}
func TestHTTPBoundaryRejectsBeforeService(t *testing.T) {
	pid, owner := uuid.New(), uuid.New()
	valid := `{"name":"hello","runtime_id":"node-v1"}`
	cases := []struct {
		name, body, contentType, key, origin string
		status                               int
	}{
		{"valid", valid, "application/json", uuid.NewString(), "", 201},
		{"missing idempotency", valid, "application/json", "", "", 400},
		{"foreign origin", valid, "application/json", uuid.NewString(), "https://evil.example", 403},
		{"unknown field", `{"name":"hi","runtime_id":"node-v1","project_id":"x"}`, "application/json", uuid.NewString(), "", 400},
		{"wrong MIME", valid, "text/plain", uuid.NewString(), "", 415},
		{"oversize", strings.Repeat(" ", 65537), "application/json", uuid.NewString(), "", 413},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &testService{}
			app := fiber.New()
			app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", owner); return c.Next() })
			app.Post("/:projectId", Handler{s}.create)
			req := httptest.NewRequest("POST", "/"+pid.String(), strings.NewReader(c.body))
			req.Header.Set("Content-Type", c.contentType)
			req.Header.Set("Idempotency-Key", c.key)
			req.Header.Set("Origin", c.origin)
			res, e := app.Test(req)
			if e != nil {
				t.Fatal(e)
			}
			defer res.Body.Close()
			if res.StatusCode != c.status {
				b, _ := io.ReadAll(res.Body)
				t.Fatalf("%d %s", res.StatusCode, b)
			}
			if c.status != 201 && s.calls != 0 {
				t.Fatal("rejected request reached service")
			}
			if c.status == 201 && s.p != (Principal{pid, owner}) {
				t.Fatal("identity not bound")
			}
		})
	}
}
func TestHTTPSafeErrors(t *testing.T) {
	s := &testService{err: errors.New("postgres credentials and source payload must remain private")}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	app.Get("/:projectId/:functionId", Handler{s}.get)
	res, e := app.Test(httptest.NewRequest("GET", "/"+uuid.NewString()+"/"+uuid.NewString(), nil))
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 503 || strings.Contains(string(b), "credentials") {
		t.Fatalf("unsafe error %s", b)
	}
	var doc map[string]any
	if json.Unmarshal(b, &doc) != nil {
		t.Fatal("not JSON")
	}
}
func TestListBounds(t *testing.T) {
	for _, o := range []ListOptions{{Limit: 0}, {Limit: 101}, {Limit: 20, Sort: "name; DROP TABLE"}, {Limit: 20, Environment: "staging"}, {Limit: 20, Status: "active"}, {Limit: 20, Search: strings.Repeat("x", 101)}} {
		if o.validate() == nil {
			t.Fatalf("accepted %+v", o)
		}
	}
}

func TestUnsupportedRuntimeHTTPStatus(t *testing.T) {
	s := &testService{err: ErrRuntimeUnsupported}
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error { c.Locals("admin_id", uuid.New()); return c.Next() })
	app.Post("/:projectId", Handler{s}.create)
	req := httptest.NewRequest("POST", "/"+uuid.NewString(), strings.NewReader(`{"name":"hello","runtime_id":"node-v1"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", uuid.NewString())
	res, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 422 || !strings.Contains(string(b), "RUNTIME_UNSUPPORTED") {
		t.Fatalf("%d %s", res.StatusCode, b)
	}
}

func TestTextNULAndUnicodeBounds(t *testing.T) {
	if (Create{"hello", "bad\x00text", "node-v1"}).Validate() == nil {
		t.Fatal("text NUL accepted")
	}
	if (ListOptions{Limit: 20, Search: "bad\x00text"}).validate() == nil {
		t.Fatal("search NUL accepted")
	}
	if e := (ListOptions{Limit: 20, Search: strings.Repeat("😀", 100)}).validate(); e != nil {
		t.Fatal("valid Unicode search rejected", e)
	}
}

func TestCreateRejectsCaseAliases(t *testing.T) {
	for _, b := range []string{`{"name":"hello","runtime_id":"node-v1","Name":"other"}`, `{"Name":"hello","runtime_id":"node-v1"}`, `{"name":"hello","runtime_id":"node-v1","Description":"alias"}`} {
		if _, e := decodeCreate([]byte(b)); !errors.Is(e, ErrInvalid) {
			t.Fatal("noncanonical field accepted")
		}
	}
}
