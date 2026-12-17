package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/errcontext"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
)

func TestPROG14StructuredIndexErrorPreservesReleasedEnvelopeAndContext(t *testing.T) {
	query := &model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 123456}}}
	details := indexengine.MissingSuggestion(query, "n", uuid.NewString())
	details["request_id"] = "untrusted_override"
	details["query_values"] = []string{"must-not-appear"}
	original := dbErrors.NewIndexRequiredError("items", "n")
	extended := dbErrors.NewIndexRequiredWithDetails("items", "n", details)
	if extended.Code != original.Code || extended.StatusCode != original.StatusCode || extended.Message != original.Message {
		t.Fatal("released missing-index error contract changed")
	}
	project := uuid.New()
	app := fiber.New()
	app.Use(errcontext.WithRequestID())
	app.Use(func(c *fiber.Ctx) error { c.Locals(extMiddleware.LocalProjectID, project); return c.Next() })
	app.Get("/query", func(c *fiber.Ctx) error { return sdkDBError(c, extended) })
	req := httptest.NewRequest("GET", "/query", nil)
	req.Header.Set("X-Request-Id", "fixture-request")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body struct {
		Success bool `json:"success"`
		Error   struct {
			Code, Message string
			Details       map[string]interface{} `json:"details"`
		} `json:"error"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 || body.Success || body.Error.Code != "INDEX_REQUIRED" || body.Error.Message != original.Message {
		t.Fatal("wrong extended envelope")
	}
	if body.Error.Details["request_id"] != "fixture-request" || body.Error.Details["project_id"] != project.String() {
		t.Fatal("suggestion overwrote authenticated context")
	}
	if _, exists := body.Error.Details["query_values"]; exists {
		t.Fatal("unsafe error details leaked")
	}
	if _, exists := body.Error.Details["suggested_index"]; !exists {
		t.Fatal("SDK error dropped official suggestion")
	}
}
