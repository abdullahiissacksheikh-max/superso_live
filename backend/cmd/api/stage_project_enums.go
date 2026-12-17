package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
)

// These are feature-level exceptions for the four canonical project columns,
// not a general custom-type allowance or whole projects-schema equivalence.
var canonicalProjectEnums = [...]struct {
	column, name string
	labels       []string
}{
	{"environment", "project_environment", []string{"development", "production"}},
	{"status", "project_status", []string{"active", "suspended", "archived"}},
	{"color", "project_color", []string{"blue", "purple", "green", "orange", "red", "pink", "gray"}},
	{"region", "project_region", []string{"us", "europe", "asia", "africa"}},
}

type preflightProjectEnum struct {
	relationOID, typeOID                                                 int64
	column, schema, name, kind, category, alignment, storage, delimiter  string
	length, typmod, dimensions, attributeTypmod, attributeDimensions     int
	byValue, defined, preferred, notNull, noDefaults, builtinIO, noHooks bool
	relationType, element, base, collation                               int64
	labels                                                               []string
}

func (value preflightProjectEnum) matches(schema string, index int) bool {
	want := canonicalProjectEnums[index]
	return value.relationOID > 0 && value.typeOID > 0 && value.column == want.column && value.schema == schema && value.name == want.name &&
		value.kind == "e" && value.category == "E" && value.length == 4 && value.byValue && value.defined && !value.preferred && value.alignment == "i" && value.storage == "p" && value.delimiter == "," &&
		value.typmod == -1 && value.dimensions == 0 && value.attributeTypmod == -1 && value.attributeDimensions == 0 && !value.notNull && value.noDefaults && value.builtinIO && value.noHooks &&
		value.relationType == 0 && value.element == 0 && value.base == 0 && value.collation == 0 && slices.Equal(value.labels, want.labels)
}

// IO checks compare exact pg_catalog procedure identities AND signatures; no
// type IO, default, user function, or function body is executed/read here.
const preflightProjectEnumsSQL = `/* preflight_project_enums */
SELECT c.oid::pg_catalog.int8,a.attname,n.nspname,t.typname,t.oid::pg_catalog.int8,
 t.typtype::pg_catalog.text,t.typcategory::pg_catalog.text,t.typlen,t.typbyval,t.typisdefined,t.typispreferred,
 t.typalign::pg_catalog.text,t.typstorage::pg_catalog.text,t.typdelim::pg_catalog.text,
 t.typtypmod,t.typndims,a.atttypmod,a.attndims,t.typnotnull,
 t.typdefault IS NULL AND t.typdefaultbin IS NULL,
 t.typinput='pg_catalog.enum_in(cstring,oid)'::pg_catalog.regprocedure
 AND t.typoutput='pg_catalog.enum_out(anyenum)'::pg_catalog.regprocedure
 AND t.typreceive='pg_catalog.enum_recv(internal,oid)'::pg_catalog.regprocedure
 AND t.typsend='pg_catalog.enum_send(anyenum)'::pg_catalog.regprocedure,
 t.typmodin=0 AND t.typmodout=0 AND t.typanalyze=0 AND t.typsubscript=0,
 t.typrelid::pg_catalog.int8,t.typelem::pg_catalog.int8,t.typbasetype::pg_catalog.int8,t.typcollation::pg_catalog.int8,
 COALESCE((SELECT pg_catalog.json_agg(e.enumlabel::pg_catalog.text ORDER BY e.enumsortorder)::pg_catalog.text FROM (SELECT enumlabel,enumsortorder FROM pg_catalog.pg_enum WHERE enumtypid=t.oid ORDER BY enumsortorder LIMIT 8) e),'[]')
FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace cn ON cn.oid=c.relnamespace
 JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped
 JOIN pg_catalog.pg_type t ON t.oid=a.atttypid JOIN pg_catalog.pg_namespace n ON n.oid=t.typnamespace
WHERE c.oid=pg_catalog.to_regclass($1) AND c.relname='projects' AND cn.nspname=$2
 AND a.attname IN ('environment','status','color','region')`

// Bind only verified exact OIDs. Other relations receive zero placeholders.
// A drifted custom column still fails the original custom-type guard.
func readPreflightProjectEnums(ctx context.Context, tx *sql.Tx, schema string) (int64, [4]int64, error) {
	var relation int64
	var approved [4]int64
	rows, err := tx.QueryContext(ctx, preflightProjectEnumsSQL, preflightQualified(schema, "projects"), schema)
	if err != nil {
		return 0, approved, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var value preflightProjectEnum
		var labels string
		if err = rows.Scan(&value.relationOID, &value.column, &value.schema, &value.name, &value.typeOID, &value.kind, &value.category, &value.length, &value.byValue, &value.defined, &value.preferred, &value.alignment, &value.storage, &value.delimiter, &value.typmod, &value.dimensions, &value.attributeTypmod, &value.attributeDimensions, &value.notNull, &value.noDefaults, &value.builtinIO, &value.noHooks, &value.relationType, &value.element, &value.base, &value.collation, &labels); err != nil {
			return 0, [4]int64{}, err
		}
		if seen[value.column] || (relation != 0 && relation != value.relationOID) {
			return 0, [4]int64{}, sql.ErrNoRows
		}
		seen[value.column] = true
		relation = value.relationOID
		if err = json.Unmarshal([]byte(labels), &value.labels); err != nil {
			return 0, [4]int64{}, err
		}
		for i := range canonicalProjectEnums {
			if value.matches(schema, i) {
				approved[i] = value.typeOID
			}
		}
	}
	if err = rows.Err(); err != nil {
		return 0, [4]int64{}, err
	}
	return relation, approved, nil
}

// All column checks remain paired to their exact field; an index type dependency
// may use only one of those verified same-table OIDs. No function/operator/
// opclass/collation dependency gets an exception.
const preflightProjectColumnAllowance = ` AND NOT (c.oid=$7 AND ((a.attname='environment' AND t.oid=$3) OR (a.attname='status' AND t.oid=$4) OR (a.attname='color' AND t.oid=$5) OR (a.attname='region' AND t.oid=$6)))`
const preflightProjectIndexTypeAllowance = ` AND NOT (c.oid=$7 AND ty.oid IN ($3,$4,$5,$6))`
