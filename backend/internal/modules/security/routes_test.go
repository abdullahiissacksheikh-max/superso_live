package security

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestPolicyPrecondition(t *testing.T) {
	for _, tc := range []struct {
		header string
		valid  bool
		value  int64
	}{{"", true, -1}, {`"0"`, true, 0}, {"7", true, 7}, {`"18"`, true, 18}, {"*", false, 0}, {"-1", false, 0}, {`"x"`, false, 0}} {
		value, valid := policyPrecondition(tc.header)
		if valid != tc.valid || (tc.valid && tc.value < 0 && value != nil) || (tc.valid && tc.value >= 0 && (value == nil || *value != tc.value)) {
			t.Fatalf("header %q parsed as %v, %v", tc.header, value, valid)
		}
	}
}

func TestInvalidOwnerVersionStopsBeforeStore(t *testing.T) {
	h := new(handler)
	app := fiber.New()
	app.Put("/policies/:name", h.setPolicy)
	app.Delete("/policies/:name", h.deletePolicy)
	app.Put("/modes/:service", h.setMode)
	for _, tc := range []struct{ method, path, body string }{
		{"PUT", "/policies/users.read", `{"expression":"auth"}`},
		{"DELETE", "/policies/users.read", ""},
		{"PUT", "/modes/ai", `{"mode":"enforced"}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("If-Match", "invalid")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 400 {
			t.Fatalf("%s %s returned %d", tc.method, tc.path, res.StatusCode)
		}
	}
}
