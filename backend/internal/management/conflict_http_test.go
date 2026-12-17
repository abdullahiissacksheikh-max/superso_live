package management

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestDatabaseConflictErrorsPreserveSafeHTTPContract(t *testing.T) {
	for _, scenario := range []struct {
		sqlState, code string
		status         int
	}{{"40001", "VERSION_CONFLICT", 409}, {"40P01", "VERSION_CONFLICT", 409}, {"55P03", "PROJECT_BUSY", 409}, {"XX000", "MANAGEMENT_UNAVAILABLE", 503}} {
		app := fiber.New()
		err := fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: scenario.sqlState, Message: "private database diagnostic", Detail: "private SQL parameter"})
		app.Get("/", func(c *fiber.Ctx) error { return writeFailure(c, err) })
		response, e := app.Test(httptest.NewRequest("GET", "/", nil))
		if e != nil {
			t.Fatal(e)
		}
		var body struct {
			Error struct{ Code, Message string }
		}
		e = json.NewDecoder(response.Body).Decode(&body)
		response.Body.Close()
		if e != nil || response.StatusCode != scenario.status || body.Error.Code != scenario.code || strings.Contains(body.Error.Message, "private") {
			t.Fatalf("unsafe or wrong conflict response status%d code%s", response.StatusCode, body.Error.Code)
		}
		if safeError(err) != scenario.code {
			t.Fatalf("worker error code mismatch %s", safeError(err))
		}
	}
}
