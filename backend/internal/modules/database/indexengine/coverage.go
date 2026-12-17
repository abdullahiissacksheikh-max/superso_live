package indexengine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"

	"superso.io/core/internal/modules/database/model"
)

// QueryCoverage describes expression compatibility, not a latency guarantee.
// An omitted explicit order makes no claim about the default created_at sort.
type QueryCoverage struct {
	FullCoverage                    bool   `json:"full_coverage"`
	DefaultSortRequiresSeparatePlan bool   `json:"default_sort_requires_separate_plan"`
	Supported                       bool   `json:"supported"`
	FilterSupported                 bool   `json:"filter_supported"`
	OrderingSupported               bool   `json:"ordering_supported"`
	Signature                       string `json:"query_signature"`
	CompilerVersion                 string `json:"compiler_version"`
	Reason                          string `json:"reason"`
}

func QuerySignature(q *model.Query) string {
	if q == nil {
		return ""
	}
	type clause struct {
		Field    string `json:"field"`
		Operator string `json:"operator"`
	}
	where := make([]clause, 0, len(q.Where))
	for _, f := range q.Where {
		where = append(where, clause{f.Field, string(f.Operator)})
	}
	sort.Slice(where, func(i, j int) bool {
		if where[i].Field == where[j].Field {
			return where[i].Operator < where[j].Operator
		}
		return where[i].Field < where[j].Field
	})
	owner := make([]string, 0, len(q.Owner))
	for _, p := range q.Owner {
		owner = append(owner, p.Field)
	}
	sort.Strings(owner)
	orders := make([]model.QueryOrderBy, len(q.OrderBy))
	copy(orders, q.OrderBy)
	for i := range orders {
		if strings.EqualFold(orders[i].Direction, "desc") {
			orders[i].Direction = "desc"
		} else {
			orders[i].Direction = "asc"
		}
	}
	raw, _ := json.Marshal(struct {
		Version, Collection string
		Where               []clause
		Order               []model.QueryOrderBy
		OwnerFields         []string
		Count               bool
		Cursor              bool
		Distinct            string
	}{CompilerVersion, q.Collection, where, orders, owner, q.Count, q.StartAfter != nil || q.StartAt != nil || q.EndBefore != nil || q.EndAt != nil, q.Distinct})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func numericOperator(op model.QueryOperator) bool {
	switch op {
	case model.OpGreaterThan, model.OpGreaterThanEq, model.OpLessThan, model.OpLessThanEq, model.OpBetween:
		return true
	}
	return false
}
func textBtreeOperator(op model.QueryOperator) bool { return op == model.OpEqual || op == model.OpIn }
func fieldHasEquality(filters []model.QueryFilter) bool {
	for _, f := range filters {
		if f.Operator == model.OpEqual {
			return true
		}
	}
	return false
}
func modeKind(field model.IndexField, legacy bool) string {
	if legacy || field.Type == "string" {
		return "text"
	}
	if field.Type == "number" {
		return "number"
	}
	return "internal"
}

// MatchDefinition can validate an intended definition before construction. The
// caller separately verifies installed physical validity before runtime claims.
func MatchDefinition(index *model.Index, q *model.Query) QueryCoverage {
	result := QueryCoverage{Signature: QuerySignature(q), CompilerVersion: CompilerVersion, Reason: "INDEX_DEFINITION_INVALID"}
	if index == nil || q == nil || ValidateForBuild(index) != nil {
		return result
	}
	if q.Distinct != "" {
		result.Reason = "DISTINCT_RUNTIME_NOT_IMPLEMENTED"
		return result
	}
	if q.EndAt != nil || q.EndBefore != nil {
		result.Reason = "END_CURSOR_RUNTIME_NOT_IMPLEMENTED"
		return result
	}
	hasCursor := q.StartAfter != nil || q.StartAt != nil
	orders := q.OrderBy
	if q.Count && !hasCursor {
		orders = nil
	}
	if hasCursor && len(orders) == 0 {
		result.Reason = "DEFAULT_CURSOR_FIELDS_REQUIRE_SEPARATE_PLAN"
		return result
	}
	result.DefaultSortRequiresSeparatePlan = len(orders) == 0 && !q.Count
	if index.Collection != q.Collection {
		result.Reason = "COLLECTION_MISMATCH"
		return result
	}
	if index.IndexType == model.IndexTypeTTL {
		result.Reason = "TTL_IS_INTERNAL_EXPIRY_SCAN"
		return result
	}
	if index.IndexType == model.IndexTypeText {
		valid := len(q.Where) > 0
		for _, f := range q.Where {
			valid = valid && f.Field == index.Fields[0].Field && f.Operator == model.OpTextSearch
		}
		result.FilterSupported = valid
		result.OrderingSupported = len(orders) == 0
		result.Supported = valid && result.OrderingSupported && len(q.Owner) == 0
		result.FullCoverage = result.Supported && !result.DefaultSortRequiresSeparatePlan
		if result.Supported {
			result.Reason = "ENGLISH_TEXT_EXPRESSION_MATCH"
		} else {
			result.Reason = "TEXT_EXPRESSION_OR_ORDER_MISMATCH"
		}
		return result
	}
	byField := map[string][]model.QueryFilter{}
	positions := map[string]int{}
	for i, f := range index.Fields {
		positions[f.Field] = i
	}
	for _, f := range q.Where {
		byField[f.Field] = append(byField[f.Field], f)
	}
	hasTypedDifference := false
	for _, f := range index.Fields {
		hasTypedDifference = hasTypedDifference || f.Type != "string"
	}
	modes := []bool{false}
	if hasTypedDifference && index.IndexType != model.IndexTypeUnique {
		modes = append(modes, true)
	}
	result.Reason = "QUERY_EXPRESSION_NOT_COVERED"
	for _, legacy := range modes {
		filtersOK := true
		maxPosition := -1
		for field, filters := range byField {
			pos, ok := positions[field]
			if !ok {
				filtersOK = false
				continue
			}
			if pos > maxPosition {
				maxPosition = pos
			}
			for _, filter := range filters {
				kind := modeKind(index.Fields[pos], legacy)
				if kind == "text" {
					filtersOK = filtersOK && textBtreeOperator(filter.Operator)
				} else if kind == "number" {
					filtersOK = filtersOK && numericOperator(filter.Operator)
				} else {
					filtersOK = false
				}
			}
		}
		// No trailing-key-only claims. A partial unique index excludes null/missing
		// tuples, so every unique key must be constrained by a non-null comparison.
		for i := 0; i <= maxPosition; i++ {
			if len(byField[index.Fields[i].Field]) == 0 {
				filtersOK = false
			}
		}
		if index.IndexType == model.IndexTypeUnique {
			for _, f := range index.Fields {
				if len(byField[f.Field]) == 0 {
					filtersOK = false
				}
			}
		}
		orderOK := len(orders) == 0
		allFixed := true
		for _, f := range index.Fields {
			allFixed = allFixed && fieldHasEquality(byField[f.Field])
		}
		if index.IndexType == model.IndexTypeUnique && allFixed && filtersOK {
			orderOK = true
			result.DefaultSortRequiresSeparatePlan = false
		}
		if len(orders) > 0 && !orderOK {
			start, found := positions[orders[0].Field]
			orderOK = found
			for i := 0; i < start; i++ {
				orderOK = orderOK && fieldHasEquality(byField[index.Fields[i].Field])
			}
			for i, order := range orders {
				pos := start + i
				if pos >= len(index.Fields) || strings.Contains(order.Field, ".") {
					orderOK = false
					continue
				}
				field := index.Fields[pos]
				direction := "asc"
				if strings.EqualFold(order.Direction, "desc") {
					direction = "desc"
				}
				orderOK = orderOK && field.Field == order.Field && modeKind(field, legacy) == "text" && direction == field.Order
			}
			// Additional varying index keys would separate equal sort values before
			// the mandatory doc_id ASC tie-breaker, requiring an explicit sort.
			for i := start + len(orders); i < len(index.Fields); i++ {
				orderOK = orderOK && fieldHasEquality(byField[index.Fields[i].Field])
			}
			if index.IndexType == model.IndexTypeUnique && !allFixed {
				orderOK = false
			}
		}
		result.FilterSupported = result.FilterSupported || filtersOK
		result.OrderingSupported = result.OrderingSupported || orderOK
		if filtersOK && orderOK && len(q.Owner) == 0 {
			result.Supported = true
			result.Reason = "CANONICAL_QUERY_EXPRESSION_MATCH"
			result.FullCoverage = !result.DefaultSortRequiresSeparatePlan
			return result
		}
	}
	if len(q.Owner) > 0 {
		result.Reason = "AUTHORIZATION_FILTER_REQUIRES_SEPARATE_PLAN"
	} else if result.FilterSupported && result.OrderingSupported {
		result.Reason = "FILTER_AND_ORDER_REQUIRE_DIFFERENT_ARTIFACTS"
	} else if result.FilterSupported {
		result.Reason = "ORDER_REQUIRES_EXPLICIT_SORT"
	}
	return result
}
func MatchInstalled(index *model.Index, q *model.Query) QueryCoverage {
	result := MatchDefinition(index, q)
	if index == nil || !index.PhysicalVerified || index.ImplementationState != "managed" || index.State != "ready" || index.Status != model.IndexStatusReady {
		result.Supported = false
		result.FullCoverage = false
		result.FilterSupported = false
		result.OrderingSupported = false
		result.Reason = "PHYSICAL_GENERATION_NOT_VERIFIED"
	}
	return result
}

// MissingSuggestion never samples application documents or embeds query values.
// Equality/text-order comparisons do not declare a field's JSON type; they must
// be completed by authorized tooling before management validation/application.
func MissingSuggestion(q *model.Query, field string, collectionID string) map[string]interface{} {
	key := q.Collection + "\x00" + field
	hash := sha256.Sum256([]byte(key))
	var readable strings.Builder
	for _, r := range q.Collection + "_" + field {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			readable.WriteRune(r)
		} else {
			readable.WriteByte('_')
		}
		if readable.Len() >= 80 {
			break
		}
	}
	name := "idx_" + readable.String() + "_" + hex.EncodeToString(hash[:4])
	indexType := "single_field"
	order := "asc"
	kind := ""
	reason := "DECLARED_FIELD_TYPE_REQUIRED"
	supported := false
	sameField := len(q.Where) > 0
	numeric, text := true, true
	for _, f := range q.Where {
		sameField = sameField && f.Field == field
		numeric = numeric && numericOperator(f.Operator)
		text = text && f.Operator == model.OpTextSearch
	}
	if sameField && len(q.OrderBy) == 0 && len(q.Owner) == 0 && q.StartAfter == nil && q.StartAt == nil && q.EndBefore == nil && q.EndAt == nil && q.Distinct == "" {
		if numeric {
			kind = "number"
			supported = true
			reason = "NUMERIC_RANGE_EXPRESSION"
		} else if text {
			kind = "string"
			indexType = "text"
			order = ""
			supported = true
			reason = "ENGLISH_TEXT_EXPRESSION"
		}
	}
	for _, o := range q.OrderBy {
		if o.Field == field && strings.EqualFold(o.Direction, "desc") {
			order = "desc"
		}
	}
	f := map[string]interface{}{"field": field}
	if order != "" {
		f["order"] = order
	}
	if kind != "" {
		f["type"] = kind
	}
	spec := map[string]interface{}{"collection_id": collectionID, "name": name, "index_type": indexType, "fields": []interface{}{f}}
	required := []string{}
	if kind == "" {
		required = append(required, "fields[0].type")
	}
	return map[string]interface{}{"suggested_index": spec, "query_signature": QuerySignature(q), "capability_version": CompilerVersion, "supported": supported, "full_coverage": supported && (q.Count || len(q.OrderBy) > 0), "ordering_supported": q.Count, "validation_required": true, "required_fields": required, "reason": reason}
}
