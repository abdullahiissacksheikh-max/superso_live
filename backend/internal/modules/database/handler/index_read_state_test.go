package handler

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
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

type readIndexService struct {
	service.ManagedIndexService
	stored, verified *model.Index
	err              error
	calls            int
}

func (s *readIndexService) Get(context.Context, uuid.UUID, uuid.UUID) (*model.Index, error) {
	return s.stored, nil
}
func (s *readIndexService) ListAll(context.Context, uuid.UUID) ([]*model.Index, error) {
	return []*model.Index{s.stored}, nil
}
func (s *readIndexService) Status(_ context.Context, p, id uuid.UUID) (*model.Index, error) {
	s.calls++
	if p != s.stored.ProjectID || id != s.stored.ID {
		return nil, errors.New("incorrect resource binding")
	}
	return s.verified, s.err
}
func TestDashboardIndexReadsUseFreshPhysicalStateAndStringRevisions(t *testing.T) {
	for _, mode := range []string{"list", "get"} {
		t.Run(mode, func(t *testing.T) {
			p, id := uuid.New(), uuid.New()
			stored := &model.Index{ID: id, ProjectID: p, Collection: "notes", Name: "by_title", Status: model.IndexStatusReady, State: "ready", ImplementationState: "managed", PhysicalVerified: true, Generation: 2, Revision: 9007199254740993}
			current := *stored
			current.PhysicalVerified = false
			current.State = "failed"
			current.Status = model.IndexStatusError
			svc := &readIndexService{stored: stored, verified: &current}
			handler := NewIndexHandler(svc)
			app := fiber.New()
			url := "/projects/" + p.String() + "/indexes"
			if mode == "get" {
				app.Get("/projects/:projectId/indexes/:indexId", handler.GetIndex)
				url += "/" + id.String()
			} else {
				app.Get("/projects/:projectId/indexes", handler.ListIndexes)
			}
			response, e := app.Test(httptest.NewRequest("GET", url, nil))
			if e != nil {
				t.Fatal(e)
			}
			defer response.Body.Close()
			body, _ := io.ReadAll(response.Body)
			if response.StatusCode != 200 || svc.calls != 1 {
				t.Fatalf("state lookup failed %d %d", response.StatusCode, svc.calls)
			}
			var envelope struct {
				Data json.RawMessage `json:"data"`
			}
			json.Unmarshal(body, &envelope)
			var item map[string]any
			if mode == "list" {
				var items []map[string]any
				json.Unmarshal(envelope.Data, &items)
				item = items[0]
			} else {
				json.Unmarshal(envelope.Data, &item)
			}
			if item["physical_verified"] != false || item["state"] != "failed" || item["revision"] != "9007199254740993" || item["generation"] != "2" {
				t.Fatalf("stale readiness or numeric revision %+v", item)
			}
		})
	}
}
func TestDashboardIndexStatusFailureIsSanitizedAndLegacyIsNotPromoted(t *testing.T) {
	p, id := uuid.New(), uuid.New()
	svc := &readIndexService{stored: &model.Index{ID: id, ProjectID: p, ImplementationState: "managed", State: "ready", PhysicalVerified: true}, err: errors.New("sensitive-driver-fixture-detail")}
	h := NewIndexHandler(svc)
	app := fiber.New()
	app.Get("/projects/:projectId/indexes/:indexId", h.GetIndex)
	url := "/projects/" + p.String() + "/indexes/" + id.String()
	res, e := app.Test(httptest.NewRequest("GET", url, nil))
	if e != nil {
		t.Fatal(e)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 503 || strings.Contains(string(body), "sensitive-driver") || !strings.Contains(string(body), "INDEX_STATUS_UNAVAILABLE") {
		t.Fatalf("unsafe status failure %d", res.StatusCode)
	}
	svc.stored.ImplementationState = "legacy_definition"
	svc.stored.PhysicalVerified = false
	svc.calls = 0
	res, e = app.Test(httptest.NewRequest("GET", url, nil))
	if e != nil {
		t.Fatal(e)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 || svc.calls != 0 || !strings.Contains(string(body), `"physical_verified":false`) {
		t.Fatal("legacy declaration promoted or blocked")
	}
}
