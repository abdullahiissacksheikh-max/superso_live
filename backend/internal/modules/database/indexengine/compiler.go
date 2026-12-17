// Package indexengine is the shared expression compiler for supported query
// shapes and server-generated physical indexes. It never accepts SQL fragments.
package indexengine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/validator"
)

const CompilerVersion = "superso-index-v1"

var ErrDefinition = errors.New("INDEX_VALUE_INVALID")

// QuoteLiteral/QuoteIdentifier are deliberately separate: field/collection text
// is never interpolated as an identifier, and identifiers are server-derived.
func QuoteLiteral(s string) string    { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func QuoteIdentifier(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
func TextField(field string) string {
	parts := strings.Split(field, ".")
	expr := "data"
	for i, part := range parts {
		if i == len(parts)-1 {
			expr += "->>"
		} else {
			expr += "->"
		}
		expr += QuoteLiteral(part)
	}
	return expr
}

// NumericExpression matches Core's existing guarded decimal range semantics.
// It does not imply that numeric ordering equals legacy lexicographic ordering.
func NumericExpression(expr string) string {
	return fmt.Sprintf("(CASE WHEN %s ~ '^-?[0-9]+(\\.[0-9]+)?$' THEN (%s)::numeric ELSE NULL END)", expr, expr)
}
func TextSearchExpression(expr string) string {
	return "to_tsvector('english', COALESCE(" + expr + ", ''))"
}
func TypedExpression(field model.IndexField, schema string) string {
	expr := TextField(field.Field)
	switch field.Type {
	case "number":
		return NumericExpression(expr)
	case "boolean":
		return "(CASE WHEN " + expr + " IN ('true','false') THEN (" + expr + ")::boolean ELSE NULL END)"
	case "timestamp":
		return QuoteIdentifier(schema) + ".superso_index_timestamp(" + expr + ")"
	default:
		return expr
	}
}
func Validate(index *model.Index) error {
	if index == nil {
		return ErrDefinition
	}
	if err := validator.ValidateIndexName(index.Name); err != nil {
		return err
	}
	if err := validator.ValidateCollectionPath(index.Collection); err != nil {
		return err
	}
	count := len(index.Fields)
	switch index.IndexType {
	case model.IndexTypeSingleField, model.IndexTypeText, model.IndexTypeTTL:
		if count != 1 {
			return ErrDefinition
		}
	case model.IndexTypeComposite:
		if count < 2 || count > 8 {
			return ErrDefinition
		}
	case model.IndexTypeUnique:
		if count < 1 || count > 8 {
			return ErrDefinition
		}
	default:
		return ErrDefinition
	}
	seen := map[string]bool{}
	for _, f := range index.Fields {
		if err := validator.ValidateFieldPath(f.Field); err != nil {
			return err
		}
		if len(f.Field) > 512 || strings.ContainsAny(f.Field, "\x00'\\") || seen[f.Field] {
			return ErrDefinition
		}
		seen[f.Field] = true
		switch f.Type {
		case "string", "number", "boolean", "timestamp":
		default:
			return ErrDefinition
		}
		if f.Order != "asc" && f.Order != "desc" && !(f.Order == "" && (index.IndexType == model.IndexTypeText || index.IndexType == model.IndexTypeTTL)) {
			return ErrDefinition
		}
	}
	if index.IndexType == model.IndexTypeText && (index.Fields[0].Type != "string" || index.Fields[0].Order == "desc") {
		return ErrDefinition
	}
	if index.IndexType == model.IndexTypeTTL {
		if index.Fields[0].Type != "timestamp" || index.ExpireAfterSeconds == nil || *index.ExpireAfterSeconds < 0 || *index.ExpireAfterSeconds > 31536000 || index.TTL == nil || index.TTL.State != "paused" || index.TTL.GraceSeconds < 86400 || index.TTL.CatchUpThrough != nil {
			return ErrDefinition
		}
	} else if index.TTL != nil || index.ExpireAfterSeconds != nil {
		return ErrDefinition
	}
	return nil
}
func Fingerprint(index *model.Index) (string, error) {
	normalized := struct {
		Version, Collection string
		Type                model.IndexType
		Fields              []model.IndexField
		Expiry              *int64
	}{CompilerVersion, index.Collection, index.IndexType, index.Fields, index.ExpireAfterSeconds}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(raw)
	return hex.EncodeToString(hash[:]), nil
}

type Physical struct {
	Name      string `json:"name"`
	SQL       string `json:"sql"`
	Unique    bool   `json:"unique"`
	Method    string `json:"method"`
	Signature string `json:"signature"`
}

func PhysicalNames(id uuid.UUID, generation int, count int) []string {
	out := make([]string, count)
	for i := range out {
		out[i] = fmt.Sprintf("sxi_%s_g%d_p%d", strings.ReplaceAll(id.String(), "-", ""), generation, i)
	}
	return out
}
func Compile(index *model.Index, generation int, schema string) ([]Physical, error) {
	if err := ValidateForBuild(index); err != nil {
		return nil, err
	}
	if index.ID == uuid.Nil || index.ProjectID == uuid.Nil || generation < 1 {
		return nil, ErrDefinition
	}
	predicate := "project_id = " + QuoteLiteral(index.ProjectID.String()) + "::uuid AND collection = " + QuoteLiteral(index.Collection) + " AND is_deleted = FALSE"
	typed := []string{}
	legacy := []string{}
	different := false
	for _, f := range index.Fields {
		direction := strings.ToUpper(f.Order)
		if direction == "" {
			direction = "ASC"
		}
		typed = append(typed, "("+TypedExpression(f, schema)+") "+direction)
		legacy = append(legacy, "("+TextField(f.Field)+") "+direction)
		different = different || f.Type != "string"
	}
	if index.IndexType != model.IndexTypeUnique && index.IndexType != model.IndexTypeText {
		// Runtime keyset pagination always adds doc_id ASC as its final tie-breaker.
		typed = append(typed, "doc_id ASC")
		legacy = append(legacy, "doc_id ASC")
	}
	method := "btree"
	unique := index.IndexType == model.IndexTypeUnique
	signature := "typed_btree"
	if index.IndexType == model.IndexTypeText {
		typed = []string{"(" + TextSearchExpression(TextField(index.Fields[0].Field)) + ")"}
		method = "gin"
		different = false
		signature = "english_text_search"
	}
	if index.IndexType == model.IndexTypeTTL {
		different = false
		signature = "ttl_timestamp_scan"
	}
	if unique {
		for _, f := range index.Fields {
			predicate += " AND (" + TypedExpression(f, schema) + ") IS NOT NULL"
		}
	}
	count := 1
	if different && !unique {
		count = 2
	}
	names := PhysicalNames(index.ID, generation, count)
	makePhysical := func(name string, fields []string, method, signature string, unique bool) Physical {
		prefix := "CREATE "
		if unique {
			prefix += "UNIQUE "
		}
		prefix += "INDEX CONCURRENTLY " + QuoteIdentifier(name) + " ON " + QuoteIdentifier(schema) + ".db_documents USING " + method
		return Physical{name, prefix + " (" + strings.Join(fields, ",") + ") WHERE " + predicate, unique, method, signature}
	}
	out := []Physical{makePhysical(names[0], typed, method, signature, unique)}
	if count == 2 {
		out = append(out, makePhysical(names[1], legacy, "btree", "legacy_text_equality_order", false))
	}
	return out, nil
}

// ValidateForBuild allows installed TTL state while retaining the creation
// contract's paused-only requirement for new definitions.
func ValidateForBuild(index *model.Index) error {
	if index == nil {
		return ErrDefinition
	}
	copy := *index
	if copy.TTL != nil {
		ttl := *copy.TTL
		ttl.State = "paused"
		ttl.CatchUpThrough = nil
		ttl.ActivationCutoff = nil
		copy.TTL = &ttl
	}
	return Validate(&copy)
}
