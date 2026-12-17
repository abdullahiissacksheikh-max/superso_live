package control

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

func TestFunctionsRequestIDPrecedesOwnerAuthentication(t *testing.T) {
	app := fiber.New()
	RegisterMetadata(app.Group("/api/v1"), Handler{}, "fixture-only-key")
	r, err := app.Test(httptest.NewRequest("GET", "http://fixture.invalid/api/v1/projects/11111111-2222-3333-4444-555555555555/functions", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var body response.Response
	if json.NewDecoder(r.Body).Decode(&body) != nil || r.StatusCode != 401 || body.Error == nil {
		t.Fatal("native unauthenticated contract changed")
	}
	id := r.Header.Get(response.RequestIDHeader)
	if _, err := uuid.Parse(id); err != nil || body.Error.Details["request_id"] != id || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("missing authenticated-route error correlation")
	}
}

func TestFunctionsRequestIDSurvivesRepeatedNoStoreAndNativeError(t *testing.T) {
	app := fiber.New()
	app.Get("/", NoStore, NoStore, func(c *fiber.Ctx) error { return httpError(c, ErrUnavailable) })
	r, err := app.Test(httptest.NewRequest("GET", "http://fixture.invalid/", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var body response.Response
	if json.NewDecoder(r.Body).Decode(&body) != nil || r.StatusCode != 503 || body.Error == nil || body.Error.Details["request_id"] != r.Header.Get(response.RequestIDHeader) {
		t.Fatal("native error lost request identity")
	}
}
