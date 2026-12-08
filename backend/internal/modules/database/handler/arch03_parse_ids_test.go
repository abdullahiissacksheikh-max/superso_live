package handler

// ARCH-03: an invalid path id must stop the request with 400. Before the fix
// parseProjectAndID wrote the 400 and returned a nil error, so callers went
// on to call the service with uuid.Nil. The handlers below have no service
// (nil): reaching it would panic, so a clean 400 proves the request stopped.

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestARCH03InvalidIDsStopBeforeService(t *testing.T) {
	sq := &SavedQueryHandler{}
	qh := &QueryHistoryHandler{}
	app := fiber.New()
	app.Get("/sq/:projectId/:id", sq.GetSavedQuery)
	app.Patch("/sq/:projectId/:id", sq.RenameSavedQuery)
	app.Post("/sq/:projectId/:id/favorite", sq.SetFavoriteSavedQuery)
	app.Post("/sq/:projectId/:id/duplicate", sq.DuplicateSavedQuery)
	app.Delete("/sq/:projectId/:id", sq.DeleteSavedQuery)
	app.Get("/qh/:projectId/:id", qh.GetQueryHistoryEntry)
	good := "00000000-0000-4000-8000-000000000001"
	for _, tc := range []struct{ method, path string }{
		{"GET", "/sq/not-a-uuid/" + good}, {"GET", "/sq/" + good + "/bad"},
		{"PATCH", "/sq/" + good + "/bad"}, {"POST", "/sq/" + good + "/bad/favorite"},
		{"POST", "/sq/" + good + "/bad/duplicate"}, {"DELETE", "/sq/bad/" + good},
		{"GET", "/qh/" + good + "/bad"},
	} {
		resp, err := app.Test(httptest.NewRequest(tc.method, tc.path, nil))
		if err != nil {
			t.Fatalf("%s %s: %v", tc.method, tc.path, err)
		}
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Errorf("%s %s: want 400, got %d", tc.method, tc.path, resp.StatusCode)
		}
	}
}
