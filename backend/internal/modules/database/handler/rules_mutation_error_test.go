package handler

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"superso.io/core/internal/management"
	"superso.io/core/pkg/response"
)

func TestRulesMutationPreservesCoordinatorConflictCode(t *testing.T) {
	for _, code := range []string{"PROJECT_BUSY", "CONFIGURATION_DRIFT"} {
		app := fiber.New()
		app.Get("/", func(c *fiber.Ctx) error {
			return rulesError(c, fmt.Errorf("wrapped private diagnostic: %w", &management.Fault{Status: 409, Code: code, Message: "private diagnostic"}), "failed")
		})
		r, err := app.Test(httptest.NewRequest("GET", "/", nil))
		if err != nil {
			t.Fatal(err)
		}
		var body response.Response
		err = json.NewDecoder(r.Body).Decode(&body)
		r.Body.Close()
		if err != nil || r.StatusCode != 409 || body.Error == nil || body.Error.Code != code || body.Error.Message != "configuration mutation rejected" {
			t.Fatalf("lost safe conflict: %+v %v", body, err)
		}
	}
}
