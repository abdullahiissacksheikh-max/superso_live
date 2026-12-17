package indexengine

import (
	"encoding/json"
	"strings"
	"testing"

	"superso.io/core/internal/modules/database/model"
)

func testDefinition(fields ...model.IndexField) *model.Index {
	return &model.Index{Name: "fixture", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: fields}
}
func TestPROG14CoverageUsesWholeQueryExpressionsAndDirection(t *testing.T) {
	numeric := testDefinition(model.IndexField{Field: "n", Type: "number", Order: "asc"})
	compound := testDefinition(model.IndexField{Field: "kind", Type: "string", Order: "asc"}, model.IndexField{Field: "title", Type: "string", Order: "desc"})
	compound.IndexType = model.IndexTypeComposite
	unique := *compound
	unique.IndexType = model.IndexTypeUnique
	text := testDefinition(model.IndexField{Field: "body", Type: "string"})
	text.IndexType = model.IndexTypeText
	fixtures := []struct {
		name  string
		index *model.Index
		query model.Query
		want  bool
	}{
		{"numeric range", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}}, true},
		{"numeric range cannot cover lexical numeric order", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}}, false},
		{"numeric legacy companion", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 1}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}}, true},
		{"mixed field directions", compound, model.Query{Collection: "items", OrderBy: []model.QueryOrderBy{{Field: "kind", Direction: "asc"}, {Field: "title", Direction: "desc"}}}, true},
		{"equal prefix sorted trailing", compound, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "kind", Operator: model.OpEqual, Value: "x"}}, OrderBy: []model.QueryOrderBy{{Field: "title", Direction: "desc"}}}, true},
		{"in is not one fixed prefix", compound, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "kind", Operator: model.OpIn, Value: []string{"a", "b"}}}, OrderBy: []model.QueryOrderBy{{Field: "title", Direction: "desc"}}}, false},
		{"trailing-only filter", compound, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "title", Operator: model.OpEqual, Value: "x"}}}, false},
		{"varying trailing key breaks docid order", compound, model.Query{Collection: "items", OrderBy: []model.QueryOrderBy{{Field: "kind", Direction: "asc"}}}, false},
		{"reverse direction needs tie sort", compound, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "kind", Operator: model.OpEqual, Value: "x"}}, OrderBy: []model.QueryOrderBy{{Field: "title", Direction: "asc"}}}, false},
		{"partial unique cannot cover prefix-null tuples", &unique, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "kind", Operator: model.OpEqual, Value: "x"}}}, false},
		{"full unique tuple", &unique, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "kind", Operator: model.OpEqual, Value: "x"}, {Field: "title", Operator: model.OpEqual, Value: "y"}}}, true},
		{"English full text", text, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpTextSearch, Value: "needle"}}}, true},
		{"GIN is not regex index", text, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpMatchesRegex, Value: ".*"}}}, false},
		{"owner predicates not silently covered", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}, Owner: []model.OwnerPred{{Value: "fixture-user"}}}, false},
		{"default cursor needs metadata expression", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}, StartAfter: &model.QueryCursor{DocumentID: "cursor"}}, false},
		{"explicit cursor uses same text/docid keys", numeric, model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 1}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, StartAfter: &model.QueryCursor{DocumentID: "cursor"}}, true},
		{"distinct not implemented by runtime", numeric, model.Query{Collection: "items", Distinct: "n"}, false},
		{"end cursor not implemented by runtime", numeric, model.Query{Collection: "items", EndAt: &model.QueryCursor{DocumentID: "cursor"}}, false},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			result := MatchDefinition(fixture.index, &fixture.query)
			if result.Supported != fixture.want {
				t.Fatalf("coverage %+v", result)
			}
			if !fixture.want && result.FullCoverage {
				t.Fatal("unsupported query claimed full coverage")
			}
		})
	}
	defaultOrder := MatchDefinition(numeric, &model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}})
	if !defaultOrder.Supported || defaultOrder.FullCoverage || !defaultOrder.DefaultSortRequiresSeparatePlan {
		t.Fatal("default ordering cost was hidden")
	}
	installed := MatchInstalled(numeric, &model.Query{Collection: "items", Count: true, Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 1}}})
	if installed.Supported || installed.Reason != "PHYSICAL_GENERATION_NOT_VERIFIED" {
		t.Fatal("legacy catalog flag became live proof")
	}
}
func TestPROG14QuerySignaturesAndSuggestionsExcludeValuesAndRequireUnknownTypes(t *testing.T) {
	a := &model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "x", Operator: model.OpEqual, Value: "fixture-private-A"}}}
	b := &model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "x", Operator: model.OpEqual, Value: "fixture-private-B"}}}
	if QuerySignature(a) != QuerySignature(b) {
		t.Fatal("query signature incorporates document values")
	}
	suggestion := MissingSuggestion(a, "x", "00000000-0000-0000-0000-000000000001")
	if suggestion["supported"] != false || len(suggestion["required_fields"].([]string)) != 1 {
		t.Fatal("ambiguous equality invented a JSON field type")
	}
	raw, err := json.Marshal(suggestion)
	if err != nil || strings.Contains(string(raw), "fixture-private") {
		t.Fatal("suggestion leaks query values")
	}
	numeric := MissingSuggestion(&model.Query{Collection: "items", Count: true, Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 3}}}, "n", "00000000-0000-0000-0000-000000000001")
	if numeric["supported"] != true || numeric["full_coverage"] != true || numeric["validation_required"] != true {
		t.Fatal("numeric range suggestion incomplete")
	}
	name := MissingSuggestion(&model.Query{Collection: strings.Repeat("a", 120), Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 1}}}, strings.Repeat("b", 120), "id")["suggested_index"].(map[string]interface{})["name"].(string)
	if len(name) > 128 {
		t.Fatal("generated suggestion name exceeds Core limit")
	}
}
