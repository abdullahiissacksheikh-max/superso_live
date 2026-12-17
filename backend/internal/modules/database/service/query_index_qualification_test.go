package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

type qualificationCollections struct {
	repository.CollectionRepository
	collection *model.Collection
	err        error
	calls      int
}

func (c *qualificationCollections) Get(context.Context, uuid.UUID, string) (*model.Collection, error) {
	c.calls++
	return c.collection, c.err
}

type qualificationIndexes struct {
	repository.IndexRepository
	indexes []*model.Index
	err     error
	calls   int
}

func (i *qualificationIndexes) List(context.Context, uuid.UUID, string) ([]*model.Index, error) {
	i.calls++
	return i.indexes, i.err
}
func TestQueryIndexQualification(t *testing.T) {
	project := uuid.New()
	fresh := func() (*queryService, *qualificationCollections, *qualificationIndexes, *model.Query) {
		collections := &qualificationCollections{collection: &model.Collection{ID: uuid.New(), ProjectID: project, Path: "items", DocumentCount: 40000}}
		indexes := &qualificationIndexes{indexes: []*model.Index{{ID: uuid.New(), ProjectID: project, Collection: "items", Name: "qualified", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}, Status: model.IndexStatusReady, State: "ready", ImplementationState: "managed", PhysicalVerified: true}}}
		s := &queryService{collRepo: collections, indexRepo: indexes}
		q := &model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 99}}, QualifiedFilterIndex: true}
		return s, collections, indexes, q
	}
	for name, change := range map[string]func(*qualificationCollections, *qualificationIndexes, *model.Query){
		"range":      func(*qualificationCollections, *qualificationIndexes, *model.Query) {},
		"count-only": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) { q.Count = true },
		"projection": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) { q.Select = []string{"n"} },
		"offset":     func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) { q.Offset = 10 },
		"custom-order": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) {
			q.OrderBy = []model.QueryOrderBy{{Field: "n", Direction: "asc"}}
		},
		"explicit-cursor": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) {
			q.OrderBy = []model.QueryOrderBy{{Field: "n", Direction: "asc"}}
			q.StartAfter = &model.QueryCursor{DocumentID: "cursor"}
		},
		"owner": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) {
			q.Owner = []model.OwnerPred{{Value: "synthetic"}}
		},
		"legacy-text-equality": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) {
			q.Where[0].Operator = model.OpEqual
		},
		"english-text": func(_ *qualificationCollections, i *qualificationIndexes, q *model.Query) {
			i.indexes[0].IndexType = model.IndexTypeText
			i.indexes[0].Fields = []model.IndexField{{Field: "n", Type: "string"}}
			q.Where[0].Operator = model.OpTextSearch
			q.Where[0].Value = "needle"
		},
	} {
		t.Run(name, func(t *testing.T) {
			s, c, i, q := fresh()
			change(c, i, q)
			if err := s.checkIndexRequired(context.Background(), project, q); err != nil || !q.QualifiedFilterIndex {
				t.Fatal("installed scoped filter not qualified", err)
			}
			if c.calls != 1 || i.calls != 1 {
				t.Fatal("qualification introduced extra metadata lookup")
			}
		})
	}
	for name, change := range map[string]func(*qualificationCollections, *qualificationIndexes, *model.Query){
		"collection-error": func(c *qualificationCollections, _ *qualificationIndexes, _ *model.Query) {
			c.err = errors.New("synthetic lookup")
		},
		"missing-collection": func(c *qualificationCollections, _ *qualificationIndexes, _ *model.Query) { c.collection = nil },
		"small": func(c *qualificationCollections, _ *qualificationIndexes, _ *model.Query) {
			c.collection.DocumentCount = 1000
		},
		"index-error": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.err = errors.New("synthetic lookup")
		},
		"legacy": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].ImplementationState = "legacy"
		},
		"unverified": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].PhysicalVerified = false
		},
		"not-ready": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].State = "building"
		},
		"other-project": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].ProjectID = uuid.New()
		},
		"other-collection": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].Collection = "other_items"
		},
		"wrong-expression": func(_ *qualificationCollections, i *qualificationIndexes, _ *model.Query) {
			i.indexes[0].Fields[0].Type = "string"
		},
		"default-cursor-uncovered": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) {
			q.StartAt = &model.QueryCursor{DocumentID: "cursor"}
		},
		"no-fields": func(_ *qualificationCollections, _ *qualificationIndexes, q *model.Query) { q.Where = nil },
	} {
		t.Run(name, func(t *testing.T) {
			s, c, i, q := fresh()
			change(c, i, q)
			if err := s.checkIndexRequired(context.Background(), project, q); err != nil {
				t.Fatal("legacy guard/fail-open behavior changed", err)
			}
			if q.QualifiedFilterIndex {
				t.Fatal("stale or unqualified hint survived")
			}
			if i.calls > 1 || c.calls > 1 {
				t.Fatal("extra metadata lookup")
			}
			if name == "small" && i.calls != 0 {
				t.Fatal("small-collection bypass introduced lookup")
			}
		})
	}
	t.Run("order-only-with-unrelated-managed-index", func(t *testing.T) {
		s, c, i, q := fresh()
		q.Where = nil
		q.OrderBy = []model.QueryOrderBy{{Field: "n", Direction: "asc"}}
		legacy := *i.indexes[0]
		legacy.ImplementationState = "legacy"
		legacy.PhysicalVerified = false
		unrelated := *i.indexes[0]
		unrelated.Fields = []model.IndexField{{Field: "other", Type: "number", Order: "asc"}}
		i.indexes = []*model.Index{&legacy, &unrelated}
		if err := s.checkIndexRequired(context.Background(), project, q); err != nil || q.QualifiedFilterIndex {
			t.Fatal("order-only legacy behavior or default mode changed", err)
		}
		if c.calls != 1 || i.calls != 1 {
			t.Fatal("order-only guard lookup count changed")
		}
	})
	t.Run("order-only-missing-leading-field-still-rejected", func(t *testing.T) {
		s, c, i, q := fresh()
		q.Where = nil
		q.OrderBy = []model.QueryOrderBy{{Field: "n", Direction: "asc"}}
		i.indexes[0].Fields[0].Field = "other"
		if err := s.checkIndexRequired(context.Background(), project, q); err == nil || q.QualifiedFilterIndex {
			t.Fatal("missing required order index was accepted")
		}
		if c.calls != 1 || i.calls != 1 {
			t.Fatal("required-order guard lookup count changed")
		}
	})
	t.Run("missing-leading-field-still-rejected", func(t *testing.T) {
		s, _, i, q := fresh()
		i.indexes[0].Fields[0].Field = "other"
		if err := s.checkIndexRequired(context.Background(), project, q); err == nil || q.QualifiedFilterIndex {
			t.Fatal("legacy required-index rejection changed")
		}
	})
}
func TestQueryIndexQualificationIsNotJSONInput(t *testing.T) {
	var q model.Query
	if err := json.Unmarshal([]byte(`{"collection":"items","QualifiedFilterIndex":true,"qualified_filter_index":true}`), &q); err != nil || q.QualifiedFilterIndex {
		t.Fatal("private planning hint accepted from JSON", err)
	}
	q.QualifiedFilterIndex = true
	raw, err := json.Marshal(q)
	if err != nil || strings.Contains(string(raw), "QualifiedFilterIndex") || strings.Contains(string(raw), "qualified_filter_index") {
		t.Fatal("private planning hint leaked to JSON", err)
	}
}
