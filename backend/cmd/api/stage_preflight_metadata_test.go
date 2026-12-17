package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func metadataMissingRows() [][]driver.Value {
	rows := make([][]driver.Value, 0, len(stagePreflightTables))
	for _, name := range stagePreflightTables {
		rows = append(rows, []driver.Value{name, nil, nil, nil, nil})
	}
	return rows
}

func readPureMetadata(t *testing.T, state *ruleBaselineDriverState, schema string) (map[string]preflightTable, error) {
	t.Helper()
	db := fakeRuleBaselineDB(t, state)
	tx, err := db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	return readPreflightTables(context.Background(), tx, schema)
}

func TestPreflightMetadataMissingAndPresentSemantics(t *testing.T) {
	for _, kind := range []string{"r", "p", "v", "m", "f", "S"} {
		t.Run(kind, func(t *testing.T) {
			rows := metadataMissingRows()
			rows[0] = []driver.Value{"schema_migrations", kind, "name", "text", int64(123)}
			rows[1] = []driver.Value{"db_rules", kind, nil, nil, int64(124)}
			rows = append(rows, []driver.Value{"schema_migrations", kind, "custom", "private_type", int64(123)})
			got, err := readPureMetadata(t, &ruleBaselineDriverState{metadataRows: rows}, "pure")
			if err != nil {
				t.Fatal(err)
			}
			wantSupported := kind == "r" || kind == "p"
			if len(got) != 11 || !got["schema_migrations"].present || got["schema_migrations"].supported != wantSupported || got["schema_migrations"].oid != 123 || !reflect.DeepEqual(got["schema_migrations"].columns, map[string]string{"name": "text", "custom": "private_type"}) {
				t.Fatal("column/kind/OID semantics changed")
			}
			if !got["db_rules"].present || got["db_rules"].supported != wantSupported || len(got["db_rules"].columns) != 0 || got["db_rules"].oid != 124 {
				t.Fatal("zero-column relation classification changed")
			}
			missing := got["projects"]
			if missing.present || missing.supported || missing.safe || missing.oid != 0 || missing.columns == nil || len(missing.columns) != 0 {
				t.Fatal("absent relation classification changed")
			}
		})
	}
}

func TestPreflightMetadataRejectsMalformedRows(t *testing.T) {
	for name, mutate := range map[string]func([][]driver.Value) [][]driver.Value{
		"missing result":   func(r [][]driver.Value) [][]driver.Value { return r[1:] },
		"unknown name":     func(r [][]driver.Value) [][]driver.Value { r[0][0] = "SENSITIVE_CANARY"; return r },
		"duplicate absent": func(r [][]driver.Value) [][]driver.Value { return append(r, r[0]) },
		"absent then present": func(r [][]driver.Value) [][]driver.Value {
			return append(r, []driver.Value{"schema_migrations", "r", "name", "text", int64(101)})
		},
		"absent column": func(r [][]driver.Value) [][]driver.Value { r[0][2] = "name"; r[0][3] = "text"; return r },
		"missing oid":   func(r [][]driver.Value) [][]driver.Value { r[0][1] = "r"; return r },
		"missing kind":  func(r [][]driver.Value) [][]driver.Value { r[0][4] = int64(101); return r },
		"missing type": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", nil, int64(101)}
			return r
		},
		"missing column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", nil, "text", int64(101)}
			return r
		},
		"zero oid": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", int64(0)}
			return r
		},
		"empty kind": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "", "name", "text", int64(101)}
			return r
		},
		"empty column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "", "text", int64(101)}
			return r
		},
		"empty type": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "", int64(101)}
			return r
		},
		"duplicate column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", int64(101)}
			return append(r, r[0])
		},
		"changed oid": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", int64(101)}
			return append(r, []driver.Value{"schema_migrations", "r", "other", "text", int64(102)})
		},
		"changed kind": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", int64(101)}
			return append(r, []driver.Value{"schema_migrations", "p", "other", "text", int64(101)})
		},
		"duplicate zero-column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", nil, nil, int64(101)}
			return append(r, r[0])
		},
		"zero-column then column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", nil, nil, int64(101)}
			return append(r, []driver.Value{"schema_migrations", "r", "name", "text", int64(101)})
		},
		"column then zero-column": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", int64(101)}
			return append(r, []driver.Value{"schema_migrations", "r", nil, nil, int64(101)})
		},
		"scan error": func(r [][]driver.Value) [][]driver.Value {
			r[0] = []driver.Value{"schema_migrations", "r", "name", "text", "not-an-oid"}
			return r
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := readPureMetadata(t, &ruleBaselineDriverState{metadataRows: mutate(metadataMissingRows())}, "pure")
			if err == nil || got != nil {
				t.Fatal("malformed batch returned partial metadata")
			}
		})
	}
}

func TestPreflightMetadataCallCountAndQualifiedBindings(t *testing.T) {
	const schema = `schema";SELECT SENSITIVE_CANARY;--`
	state := &ruleBaselineDriverState{metadataRows: metadataMissingRows()}
	got, err := readPureMetadata(t, state, schema)
	if err != nil || len(got) != 11 || len(state.queries) != 1 || len(state.metadataArgs) != 22 || !state.readonly {
		t.Fatal("fixed metadata must be one read-only query instead of eleven")
	}
	q := state.queries[0]
	if strings.Contains(q, "SENSITIVE_CANARY") {
		t.Fatal("schema interpolated into SQL")
	}
	for _, anchor := range []string{"pg_catalog.pg_class", "pg_catalog.pg_attribute", "pg_catalog.pg_type", "pg_catalog.to_regclass(requested.qualified)", "a.attnum OPERATOR(pg_catalog.>) 0", "NOT a.attisdropped", "::pg_catalog.text", "::pg_catalog.int8"} {
		if !strings.Contains(q, anchor) {
			t.Fatal("fixed catalog guard lost", anchor)
		}
	}
	if strings.Count(q, "OPERATOR(pg_catalog.=)") != 3 {
		t.Fatal("catalog joins not qualified")
	}
	for i, name := range stagePreflightTables {
		if state.metadataArgs[2*i].Value != name || state.metadataArgs[2*i+1].Value != preflightQualified(schema, name) {
			t.Fatal("fixed binding changed")
		}
	}
}

func TestPreflightMetadataErrorsSuppressEntireReport(t *testing.T) {
	for name, state := range map[string]*ruleBaselineDriverState{
		"query":       {metadataError: errors.New("SENSITIVE_CANARY")},
		"iteration":   {metadataRows: metadataMissingRows(), metadataRowsError: errors.New("SENSITIVE_CANARY")},
		"close":       {metadataRows: metadataMissingRows(), metadataCloseError: errors.New("SENSITIVE_CANARY")},
		"missing row": {metadataRows: metadataMissingRows()[1:]},
	} {
		t.Run(name, func(t *testing.T) {
			report, err := runStagePreflight(context.Background(), fakeRuleBaselineDB(t, state), "development", preflightCatalog())
			var failure *stagePreflightStepError
			if err == nil || !errors.As(err, &failure) || failure.diagnostic.Step != "table_metadata" || failure.diagnostic.Relation != "none" || strings.Contains(err.Error(), "SENSITIVE_CANARY") || state.ledgerRead || state.committed || report.Counts != nil {
				t.Fatal("failed catalog batch escaped into report/counts")
			}
		})
	}
}

// SOURCE ONLY: strict fresh owned P10 schema; all DDL precedes RR. Compares
// against the exact former per-relation query within the same leased snapshot.
func TestStagePreflightMetadataPostgresEquivalence(t *testing.T) {
	db := ruleBaselineProjectPG(t, false)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var schema string
	if err = conn.QueryRowContext(ctx, `SELECT pg_catalog.current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	for _, ddl := range []string{`CREATE TABLE ` + preflightQualified(schema, "management_operations") + `()`, `CREATE VIEW ` + preflightQualified(schema, "db_index_jobs") + ` AS SELECT 1 AS fixture`, `CREATE TABLE ` + preflightQualified(schema, "live_sessions") + `(status TEXT,obsolete INT)`, `ALTER TABLE ` + preflightQualified(schema, "live_sessions") + ` DROP COLUMN obsolete`} {
		if _, err = conn.ExecContext(ctx, ddl); err != nil {
			t.Fatal("owned metadata fixture setup failed", err)
		}
	}
	ordinary, err := preprobePreflightRelations(ctx, conn, schema)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, setting := range []string{`SET LOCAL statement_timeout='5s'`, `SET LOCAL lock_timeout='1s'`, `SET LOCAL search_path=pg_catalog,` + strings.TrimSuffix(preflightQualified(schema, ""), `.""`) + `,pg_temp`} {
		if _, err = tx.ExecContext(ctx, setting); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = lockPreflightRelations(ctx, tx, schema, ordinary); err != nil {
		t.Fatal(err)
	}
	got, err := readPreflightTables(ctx, tx, schema)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range stagePreflightTables {
		want := preflightTable{columns: map[string]string{}}
		rows, err := tx.QueryContext(ctx, `SELECT c.relkind::pg_catalog.text,a.attname,t.typname,c.oid::pg_catalog.int8 FROM pg_catalog.pg_class c LEFT JOIN pg_catalog.pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped LEFT JOIN pg_catalog.pg_type t ON t.oid=a.atttypid WHERE c.oid=pg_catalog.to_regclass($1)`, preflightQualified(schema, name))
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var kind string
			var column, typ sql.NullString
			if err = rows.Scan(&kind, &column, &typ, &want.oid); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			want.present = true
			want.supported = kind == "r" || kind == "p"
			if column.Valid && typ.Valid {
				want.columns[column.String] = typ.String
			}
		}
		if err = rows.Err(); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		if err = rows.Close(); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got[name], want) {
			t.Fatal("actual batch differs from original catalog reader", name)
		}
	}
	if !got["management_operations"].present || len(got["management_operations"].columns) != 0 || got["db_index_jobs"].supported || got["notification_schedules"].present || len(got["live_sessions"].columns) != 1 {
		t.Fatal("edge-case fixture observations missing")
	}
	for name, oid := range ordinary {
		if revalidatePreflightOID(ctx, tx, schema, name, oid) != nil {
			t.Fatal("fixture OID changed")
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
