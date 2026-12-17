package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
)

// QueryRepository executes structured queries against db_documents.
type QueryRepository interface {
	Execute(ctx context.Context, projectID uuid.UUID, q *model.Query) (*model.QueryResult, error)
}

type queryRepository struct{ db *database.DB }

// NewQueryRepository constructs a PostgreSQL-backed QueryRepository.
func NewQueryRepository(db *database.DB) QueryRepository {
	return &queryRepository{db: db}
}

// Execute translates a model.Query into SQL and runs it against db_documents.
// The query engine supports:
//   - where filters (23 operators, ANDed together — no OR/NOT grouping)
//   - orderBy (multi-column)
//   - limit / offset pagination
//   - count-only mode
//   - field projection (partial reads)
func (r *queryRepository) Execute(ctx context.Context, projectID uuid.UUID, q *model.Query) (*model.QueryResult, error) {
	start := time.Now()

	if q.Collection == "" {
		return nil, dbErrors.ErrQueryInvalid
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 1000 {
		return nil, dbErrors.ErrQueryLimitExceeded
	}

	// ── Build WHERE clause ─────────────────────────────────────────────────
	args := []interface{}{projectID, q.Collection}
	argIdx := 3 // $1=projectID, $2=collection already consumed

	var whereParts []string
	for _, f := range q.Where {
		clause, extraArgs, err := buildFilter(f, &argIdx)
		if err != nil {
			return nil, err
		}
		whereParts = append(whereParts, clause)
		args = append(args, extraArgs...)
	}

	whereSQL := "project_id = $1 AND collection = $2 AND is_deleted = FALSE"
	if len(whereParts) > 0 {
		whereSQL += " AND " + strings.Join(whereParts, " AND ")
	}
	// ARCH-08: ownership filter from the list rule (OR of predicates). The
	// same clause restricts the cursor document below.
	ownerClause := ""
	if len(q.Owner) > 0 {
		clause, ownerArgs := ownerSQL(q.Owner, argIdx)
		argIdx += len(ownerArgs)
		args = append(args, ownerArgs...)
		ownerClause = clause
		whereSQL += " AND " + clause
	}

	// ── ORDER BY ──────────────────────────────────────────────────────────
	// Computed before the cursor predicate below so the cursor can be
	// expressed in terms of the exact same column list — see
	// effectiveOrderColumns for why that matters.
	orderCols := effectiveOrderColumns(q.OrderBy)
	orderParts := make([]string, 0, len(orderCols))
	for _, col := range orderCols {
		orderParts = append(orderParts, fmt.Sprintf("%s %s", col.expr, col.direction))
	}
	orderSQL := strings.Join(orderParts, ", ")

	// ── Cursor-based pagination ───────────────────────────────────────────
	// Resolved against the query's ACTUAL order columns (orderCols above).
	// Previously this always compared against `created_at` regardless of
	// `order_by`, so any query sorted by a custom field silently produced
	// wrong pages (skipped or repeated documents) — the cursor and the sort
	// order were two different, uncoordinated things. start_after excludes
	// the cursor document; start_at includes it. Sending both is rejected
	// as ambiguous.
	if q.StartAfter != nil && q.StartAfter.DocumentID != "" && q.StartAt != nil && q.StartAt.DocumentID != "" {
		return nil, dbErrors.ErrQueryInvalid
	}
	if q.StartAfter != nil && q.StartAfter.DocumentID != "" {
		predicate, extraArgs, err := r.buildCursorPredicate(ctx, projectID, q.Collection, q.StartAfter.DocumentID, false, orderCols, &argIdx, q.Owner, ownerClause)
		if err != nil {
			return nil, err
		}
		whereSQL += " AND " + predicate
		args = append(args, extraArgs...)
	} else if q.StartAt != nil && q.StartAt.DocumentID != "" {
		predicate, extraArgs, err := r.buildCursorPredicate(ctx, projectID, q.Collection, q.StartAt.DocumentID, true, orderCols, &argIdx, q.Owner, ownerClause)
		if err != nil {
			return nil, err
		}
		whereSQL += " AND " + predicate
		args = append(args, extraArgs...)
	}

	// ── COUNT (for total without limit) ──────────────────────────────────
	// whereSQL already includes the cursor predicate at this point, so
	// `total` (and therefore `has_more` below) correctly reflects the count
	// remaining from the cursor position, not the whole collection.
	var total int64
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM db_documents WHERE %s`, whereSQL)
	queryArgs := args
	if q.QualifiedFilterIndex {
		// pgx consumes this typed protocol option before SQL parameter binding.
		// Fresh Parse/Bind preserves applicability of scoped partial indexes
		// without a named generic plan, global setting, or SQL value interpolation.
		queryArgs = append([]interface{}{pgx.QueryExecModeExec}, args...)
	}
	if err := r.db.QueryRowContext(ctx, countSQL, queryArgs...).Scan(&total); err != nil {
		if mapped := mapQueryPgError(err); mapped != err {
			return nil, mapped
		}
		return nil, fmt.Errorf("queryRepository.Execute count: %w", err)
	}

	// count-only mode — return just the total
	if q.Count {
		ms := time.Since(start).Milliseconds()
		cnt := total
		return &model.QueryResult{
			Documents:   nil,
			Total:       total,
			Count:       &cnt,
			ExecutionMs: ms,
		}, nil
	}

	// ── SELECT projection ─────────────────────────────────────────────────
	selectSQL := buildSelectProjection(q.Select)

	// ── Full query ────────────────────────────────────────────────────────
	querySQL := fmt.Sprintf(`
		SELECT %s
		FROM db_documents
		WHERE %s
		ORDER BY %s
		LIMIT %d OFFSET %d`,
		selectSQL, whereSQL, orderSQL, limit, q.Offset,
	)

	queryCtx := ctx
	if useFilteredCandidates(q, total, limit) {
		// COUNT is a hint from an earlier statement, not a snapshot or a work
		// bound. Keep the outer LIMIT even if concurrent writes grow this set.
		querySQL = fmt.Sprintf(`WITH "superso_filtered" AS MATERIALIZED (
			SELECT * FROM db_documents WHERE %s
		)
		SELECT %s FROM "superso_filtered"
		ORDER BY %s LIMIT %d OFFSET %d`, whereSQL, selectSQL, orderSQL, limit, q.Offset)
		// Bound only this candidate's data fetch and optional actual Explain.
		// This cooperative driver budget does not bound rows or temporary space.
		var cancel context.CancelFunc
		queryCtx, cancel = context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
	}
	rows, err := r.db.QueryContext(queryCtx, querySQL, queryArgs...)
	if err != nil {
		if mapped := mapQueryPgError(err); mapped != err {
			return nil, mapped
		}
		return nil, fmt.Errorf("queryRepository.Execute query: %w", err)
	}
	defer rows.Close()

	var docs []*model.Document
	for rows.Next() {
		d, err := scanQueryRow(rows, q.Select)
		if err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	ms := time.Since(start).Milliseconds()
	hasMore := int64(q.Offset)+int64(len(docs)) < total

	var nextCursor *string
	if hasMore && len(docs) > 0 {
		last := docs[len(docs)-1]
		cursor := last.DocID
		nextCursor = &cursor
	}

	var explain *model.QueryExplain
	if q.Explain {
		explain, err = r.runExplain(queryCtx, querySQL, queryArgs)
		if err != nil {
			return nil, err
		}
	}

	return &model.QueryResult{
		Documents:   docs,
		Total:       total,
		HasMore:     hasMore,
		NextCursor:  nextCursor,
		ExecutionMs: ms,
		Explain:     explain,
	}, nil
}

func useFilteredCandidates(q *model.Query, total int64, limit int) bool {
	if q == nil || !q.QualifiedFilterIndex || q.Count || q.Offset != 0 || len(q.OrderBy) != 0 || len(q.Select) != 0 || q.Distinct != "" || q.StartAfter != nil || q.StartAt != nil || q.EndBefore != nil || q.EndAt != nil {
		return false
	}
	cap := limit
	if cap > 50 {
		cap = 50
	}
	if total <= 0 || total > int64(cap) {
		return false
	}
	for _, filter := range q.Where {
		switch filter.Operator {
		case model.OpGreaterThan, model.OpGreaterThanEq, model.OpLessThan, model.OpLessThanEq, model.OpBetween:
			return true
		}
	}
	return false
}

// ── Query Explain ──────────────────────────────────────────────────────────

// explainPlanNode mirrors the subset of Postgres's `EXPLAIN (FORMAT JSON)`
// node shape this repository actually reads. Field names match Postgres's
// JSON output verbatim (they use spaces, hence the struct tags).
type explainPlanNode struct {
	NodeType            string            `json:"Node Type"`
	RelationName        string            `json:"Relation Name"`
	IndexName           string            `json:"Index Name"`
	TotalCost           float64           `json:"Total Cost"`
	ActualRows          float64           `json:"Actual Rows"`
	ActualLoops         float64           `json:"Actual Loops"`
	RowsRemovedByFilter float64           `json:"Rows Removed by Filter"`
	Plans               []explainPlanNode `json:"Plans"`
}

// explainAnalyzeResult is the top-level shape `EXPLAIN (ANALYZE, FORMAT
// JSON)` returns: a JSON array with exactly one element.
type explainAnalyzeResult struct {
	Plan          explainPlanNode `json:"Plan"`
	PlanningTime  float64         `json:"Planning Time"`
	ExecutionTime float64         `json:"Execution Time"`
}

// runExplain runs a real `EXPLAIN (ANALYZE, FORMAT JSON)` against the exact
// same SQL and arguments as the query that just executed, and parses
// Postgres's own plan output into model.QueryExplain. This genuinely
// re-executes the query (EXPLAIN ANALYZE, unlike plain EXPLAIN, actually
// runs the statement to gather real timing/row-count facts) — an accepted
// doubled cost since this only runs when a caller explicitly opts in via
// Query.Explain, never on a normal request.
func (r *queryRepository) runExplain(ctx context.Context, querySQL string, args []interface{}) (*model.QueryExplain, error) {
	explainSQL := "EXPLAIN (ANALYZE, FORMAT JSON) " + querySQL

	var planJSON []byte
	if err := r.db.QueryRowContext(ctx, explainSQL, args...).Scan(&planJSON); err != nil {
		if mapped := mapQueryPgError(err); mapped != err {
			return nil, mapped
		}
		return nil, fmt.Errorf("queryRepository.runExplain: %w", err)
	}

	var results []explainAnalyzeResult
	if err := json.Unmarshal(planJSON, &results); err != nil || len(results) == 0 {
		return nil, fmt.Errorf("queryRepository.runExplain: parse plan: %w", err)
	}
	top := results[0]

	explain := &model.QueryExplain{
		PlanningMs:  top.PlanningTime,
		ExecutionMs: top.ExecutionTime,
		RawPlan:     string(planJSON),
		ScanType:    top.Plan.NodeType,
		IndexUsed:   findExplainIndexName(&top.Plan),
	}

	if relNode := findExplainRelationNode(&top.Plan, "db_documents"); relNode != nil {
		explain.ScanType = relNode.NodeType
		explain.EstimatedCost = relNode.TotalCost
		loops := relNode.ActualLoops
		if loops <= 0 {
			loops = 1
		}
		returned := relNode.ActualRows * loops
		scanned := returned
		if relNode.RowsRemovedByFilter > 0 {
			scanned += relNode.RowsRemovedByFilter * loops
		}
		explain.DocumentsReturned = int64(returned)
		explain.DocumentsScanned = int64(scanned)
	}

	return explain, nil
}

// findExplainRelationNode walks the plan tree depth-first for the node that
// scans `relation` directly (e.g. "Seq Scan" or "Index Scan" on
// db_documents). A Bitmap Heap Scan's own row/cost figures — not its child
// Bitmap Index Scan's — are what matter here, since the heap scan is the
// node that actually touches db_documents rows.
func findExplainRelationNode(n *explainPlanNode, relation string) *explainPlanNode {
	if n.RelationName == relation {
		return n
	}
	for i := range n.Plans {
		if found := findExplainRelationNode(&n.Plans[i], relation); found != nil {
			return found
		}
	}
	return nil
}

// findExplainIndexName walks the entire plan tree for the first non-empty
// "Index Name". This is separate from findExplainRelationNode because a
// Bitmap Heap Scan node (which has the Relation Name) and its child Bitmap
// Index Scan node (which has the Index Name) are different nodes — a plain
// Index Scan / Index Only Scan carries both on the same node.
func findExplainIndexName(n *explainPlanNode) *string {
	if n.IndexName != "" {
		name := n.IndexName
		return &name
	}
	for i := range n.Plans {
		if name := findExplainIndexName(&n.Plans[i]); name != nil {
			return name
		}
	}
	return nil
}

// ── ordering & cursor pagination ───────────────────────────────────────────────

// orderColumn is one column of a query's effective (total) sort order — see
// effectiveOrderColumns.
type orderColumn struct {
	expr      string // SQL expression evaluated against db_documents, e.g. "(data->>'price')", "created_at", or "doc_id"
	direction string // "ASC" or "DESC"
}

// effectiveOrderColumns returns the full, deterministic sort order actually
// used for a query: the caller's order_by columns (or the default
// "created_at DESC" when none are given), followed by a doc_id tiebreaker.
//
// The tiebreaker exists because JSONB field values are not guaranteed
// unique — without it, rows with equal sort-key values have no stable
// relative order across requests, which corrupts cursor pagination even
// once the cursor itself compares against the right column.
//
// This is deliberately the single place both the ORDER BY clause and the
// cursor predicate (buildCursorPredicate) get their column list from. The
// prior bug was these two falling out of sync: ORDER BY used whatever
// order_by the caller sent, while the cursor comparison was hardcoded to
// `created_at` — so any query sorted by a custom field paginated
// incorrectly (skipped or repeated documents across pages).
func effectiveOrderColumns(orderBy []model.QueryOrderBy) []orderColumn {
	cols := make([]orderColumn, 0, len(orderBy)+1)
	for _, ob := range orderBy {
		dir := "ASC"
		if strings.EqualFold(ob.Direction, "desc") {
			dir = "DESC"
		}
		// Matches the top-level `data->>'field'` extraction the ORDER BY
		// clause has always used; nested dot-notation ordering is not
		// supported here (unlike WHERE filters via jsonbFieldExpr) — that
		// is an existing, separate limitation, not something this fix
		// changes the scope of.
		cols = append(cols, orderColumn{expr: fmt.Sprintf("(data->>'%s')", escapeField(ob.Field)), direction: dir})
	}
	if len(cols) == 0 {
		cols = append(cols, orderColumn{expr: "created_at", direction: "DESC"})
	}
	cols = append(cols, orderColumn{expr: "doc_id", direction: "ASC"})
	return cols
}

// buildCursorPredicate builds a keyset ("seek") pagination predicate for the
// given cursor document, expressed in terms of `cols` — the query's actual
// effective sort order (effectiveOrderColumns). Each per-column value is
// resolved via a scalar subquery against the cursor document, using the
// identical expression the ORDER BY clause uses for that column, so the
// cursor is always consistent with whatever sort the caller requested.
//
// inclusive=false (start_after) excludes the cursor document itself;
// inclusive=true (start_at) includes it as the first row of the page.
//
// Returns ErrQueryInvalid if the cursor document does not exist or has
// been soft-deleted — previously an invalid or stale cursor silently
// produced an empty page instead of a clear error.
func (r *queryRepository) buildCursorPredicate(
	ctx context.Context,
	projectID uuid.UUID,
	collection string,
	cursorDocID string,
	inclusive bool,
	cols []orderColumn,
	argIdx *int,
	owner []model.OwnerPred,
	ownerClause string,
) (string, []interface{}, error) {
	// ARCH-08: a cursor document outside the caller's ownership scope is
	// treated exactly like a missing one (no oracle on other users' data).
	existsSQL := `SELECT EXISTS(SELECT 1 FROM db_documents WHERE project_id = $1 AND collection = $2 AND doc_id = $3 AND is_deleted = FALSE`
	existsArgs := []interface{}{projectID, collection, cursorDocID}
	if len(owner) > 0 {
		clause, oa := ownerSQL(owner, 4)
		existsSQL += " AND " + clause
		existsArgs = append(existsArgs, oa...)
	}
	var exists bool
	err := r.db.QueryRowContext(ctx, existsSQL+")", existsArgs...).Scan(&exists)
	if err != nil {
		return "", nil, fmt.Errorf("queryRepository.buildCursorPredicate: %w", err)
	}
	if !exists {
		return "", nil, dbErrors.ErrQueryInvalid
	}

	// Bind the cursor document's doc_id once; every per-column subquery
	// below references this same parameter rather than each appending its
	// own copy.
	cursorParam := fmt.Sprintf("$%d", *argIdx)
	args := []interface{}{cursorDocID}
	*argIdx++

	ownerAnd := ""
	if ownerClause != "" {
		ownerAnd = " AND " + ownerClause
	}
	cursorExpr := func(col orderColumn) string {
		return fmt.Sprintf(
			"(SELECT %s FROM db_documents WHERE project_id = $1 AND collection = $2 AND doc_id = %s AND is_deleted = FALSE%s)",
			col.expr, cursorParam, ownerAnd,
		)
	}

	// Standard keyset predicate: for each column i (in sort priority
	// order), match rows where columns [0, i) equal the cursor's values
	// AND column i is strictly beyond the cursor's value in that column's
	// direction. The disjunction of these across all columns (including
	// the doc_id tiebreaker) is exactly "row > cursor_row" under the
	// query's sort order.
	var terms []string
	for i, col := range cols {
		var parts []string
		for j := 0; j < i; j++ {
			parts = append(parts, fmt.Sprintf("%s = %s", cols[j].expr, cursorExpr(cols[j])))
		}
		op := ">"
		if col.direction == "DESC" {
			op = "<"
		}
		parts = append(parts, fmt.Sprintf("%s %s %s", col.expr, op, cursorExpr(col)))
		terms = append(terms, "("+strings.Join(parts, " AND ")+")")
	}

	predicate := "(" + strings.Join(terms, " OR ") + ")"
	if inclusive {
		// doc_id is unique, so "the cursor row itself" is simply doc_id
		// equality — no need to re-check every column.
		predicate = fmt.Sprintf("(%s OR doc_id = %s)", predicate, cursorParam)
	}

	return predicate, args, nil
}

// mapQueryPgError translates PostgreSQL data-exception errors — a malformed
// `matches_regex` pattern or `json_path` expression that only PostgreSQL's
// own parser can validate — into a clean 400 QUERY_PATTERN_INVALID instead
// of letting a raw driver error surface as a generic 500. SQLSTATE class
// "22" (Data Exception) covers both invalid_regular_expression and the
// invalid-jsonpath-syntax errors raised at bind time for `$N::jsonpath`.
// Every other error is returned unchanged.
func mapQueryPgError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && len(pgErr.Code) >= 2 && pgErr.Code[:2] == "22" {
		return dbErrors.ErrQueryPatternInvalid
	}
	return err
}

// safeNumericExpr wraps a JSONB text-extraction expression so comparing it
// against a numeric value never throws a runtime cast error. Postgres's
// `(expr)::numeric` raises "invalid input syntax for type numeric" and
// aborts the ENTIRE query if even one matching document has a non-numeric
// (or missing-but-present-as-other-type) value at that field — in a
// schemaless JSONB store, one heterogeneous document could take down every
// numeric range query (>, >=, <, <=, between) against the whole
// collection. The regex guard makes a non-numeric value evaluate to SQL
// NULL — naturally excluded by the comparison — the same way a genuinely
// missing field (already NULL from `->>'field'`) was already handled.
func safeNumericExpr(fieldExpr string) string { return indexengine.NumericExpression(fieldExpr) }

// ── filter builder ────────────────────────────────────────────────────────────

// buildFilter converts a single QueryFilter into a PostgreSQL WHERE clause fragment.
// It returns the SQL snippet and the parameter values to be appended to args.
func buildFilter(f model.QueryFilter, argIdx *int) (string, []interface{}, error) {
	field := escapeField(f.Field)

	// field path: simple or dot-notation
	fieldExpr := jsonbFieldExpr(f.Field)

	switch f.Operator {
	case model.OpEqual:
		s := fmt.Sprintf("%s = $%d", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpNotEqual:
		s := fmt.Sprintf("(%s IS NULL OR %s != $%d)", fieldExpr, fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpGreaterThan:
		s := fmt.Sprintf("%s > $%d::numeric", safeNumericExpr(fieldExpr), *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpGreaterThanEq:
		s := fmt.Sprintf("%s >= $%d::numeric", safeNumericExpr(fieldExpr), *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpLessThan:
		s := fmt.Sprintf("%s < $%d::numeric", safeNumericExpr(fieldExpr), *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpLessThanEq:
		s := fmt.Sprintf("%s <= $%d::numeric", safeNumericExpr(fieldExpr), *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpIn:
		vals, err := toJSONArray(f.Value)
		if err != nil {
			return "", nil, dbErrors.ErrQueryInvalid
		}
		s := fmt.Sprintf("%s = ANY(ARRAY(SELECT jsonb_array_elements_text($%d::jsonb)))", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{vals}, nil

	case model.OpNotIn:
		vals, err := toJSONArray(f.Value)
		if err != nil {
			return "", nil, dbErrors.ErrQueryInvalid
		}
		s := fmt.Sprintf("%s != ALL(ARRAY(SELECT jsonb_array_elements_text($%d::jsonb)))", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{vals}, nil

	case model.OpArrayContains:
		s := fmt.Sprintf("data->'%s' @> $%d::jsonb", field, *argIdx)
		*argIdx++
		v, _ := json.Marshal([]interface{}{f.Value})
		return s, []interface{}{string(v)}, nil

	case model.OpArrayContainsAny:
		vals, err := toJSONArray(f.Value)
		if err != nil {
			return "", nil, dbErrors.ErrQueryInvalid
		}
		// Any element of the stored array matches any element in vals
		s := fmt.Sprintf(`EXISTS (
			SELECT 1 FROM jsonb_array_elements(data->'%s') el
			WHERE el::text = ANY(ARRAY(SELECT jsonb_array_elements_text($%d::jsonb)))
		)`, field, *argIdx)
		*argIdx++
		return s, []interface{}{vals}, nil

	case model.OpStartsWith:
		s := fmt.Sprintf("%s LIKE $%d", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{fmt.Sprintf("%v%%", f.Value)}, nil

	case model.OpEndsWith:
		s := fmt.Sprintf("%s LIKE $%d", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{fmt.Sprintf("%%%v", f.Value)}, nil

	case model.OpContains:
		s := fmt.Sprintf("%s ILIKE $%d", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{fmt.Sprintf("%%%v%%", f.Value)}, nil

	case model.OpBetween:
		s := fmt.Sprintf("%s BETWEEN $%d::numeric AND $%d::numeric", safeNumericExpr(fieldExpr), *argIdx, *argIdx+1)
		*argIdx += 2
		return s, []interface{}{jsonValue(f.Value), jsonValue(f.Value2)}, nil

	// ── Existence / nullability ──────────────────────────────────────────
	// Unlike fieldExpr (`->>`, text extraction), the raw form (`->`) keeps
	// the extracted value as jsonb, so a key that's present with an
	// explicit JSON `null` value is distinguishable from a key that's
	// missing entirely: Postgres's `->` returns SQL NULL only when the key
	// itself is absent, but returns a genuine (non-NULL) jsonb 'null' value
	// when the key exists and holds a JSON null.
	case model.OpExists:
		rawExpr := jsonbFieldExprRaw(f.Field)
		return fmt.Sprintf("%s IS NOT NULL", rawExpr), nil, nil

	case model.OpNotExists:
		rawExpr := jsonbFieldExprRaw(f.Field)
		return fmt.Sprintf("%s IS NULL", rawExpr), nil, nil

	case model.OpIsNull:
		rawExpr := jsonbFieldExprRaw(f.Field)
		return fmt.Sprintf("%s = 'null'::jsonb", rawExpr), nil, nil

	case model.OpIsNotNull:
		rawExpr := jsonbFieldExprRaw(f.Field)
		return fmt.Sprintf("(%s IS NOT NULL AND %s != 'null'::jsonb)", rawExpr, rawExpr), nil, nil

	// ── Pattern matching ──────────────────────────────────────────────────
	case model.OpMatchesRegex:
		s := fmt.Sprintf("%s ~ $%d", fieldExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpTextSearch:
		// Query and GIN DDL share the exact expression and English analyzer.
		s := fmt.Sprintf("%s @@ plainto_tsquery('english', $%d)", indexengine.TextSearchExpression(fieldExpr), *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	// ── Object structure (nested objects, not arrays) ────────────────────
	case model.OpHasKey:
		rawExpr := jsonbFieldExprRaw(f.Field)
		// The `?` operator never errors on type mismatch (it simply
		// returns false for scalars it can't check), so no defensive
		// CASE-WHEN guard is needed here the way OpHasValue needs one below.
		s := fmt.Sprintf("%s ? $%d", rawExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	case model.OpHasValue:
		rawExpr := jsonbFieldExprRaw(f.Field)
		// jsonb_each_text errors if its argument isn't a JSON object — in a
		// schemaless collection some documents may hold an array, scalar,
		// or missing value at this path, so (mirroring safeNumericExpr's
		// defensive pattern) the CASE guard turns any non-object into an
		// empty object rather than letting one heterogeneous document
		// abort the whole query.
		s := fmt.Sprintf(`EXISTS (
			SELECT 1 FROM jsonb_each_text(CASE WHEN jsonb_typeof(%s) = 'object' THEN %s ELSE '{}'::jsonb END) kv
			WHERE kv.value = $%d
		)`, rawExpr, rawExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	// ── Arbitrary JSON path (PostgreSQL jsonpath syntax) ─────────────────
	case model.OpJSONPath:
		rawExpr := jsonbFieldExprRaw(f.Field)
		s := fmt.Sprintf("jsonb_path_exists(%s, $%d::jsonpath)", rawExpr, *argIdx)
		*argIdx++
		return s, []interface{}{jsonValue(f.Value)}, nil

	default:
		return "", nil, dbErrors.ErrQueryOperatorUnknown
	}
}

// jsonbFieldExpr builds a JSONB text-extraction expression for a dot-notation field.
// "name"          → data->>'name'
// "address.city"  → data->'address'->>'city'
func jsonbFieldExpr(field string) string {
	// Preserve historical quote stripping; index definitions reject such fields.
	return indexengine.TextField(escapeField(field))
}

// jsonbFieldExprRaw builds a JSONB *raw* (non-text) extraction expression for
// a dot-notation field — every level uses `->` so the result stays jsonb
// instead of being cast to text via a final `->>`. This preserves the
// distinction between "key missing" (SQL NULL) and "key present with an
// explicit JSON null value" (a non-NULL jsonb 'null'), which text extraction
// collapses into the same SQL NULL. Used by operators that test structure
// (exists, is_null, has_key, has_value) or a JSON path rather than compare a
// scalar's text form.
//
// ""  or "$"    → data (the document root)
// "meta"        → data->'meta'
// "meta.tags"   → data->'meta'->'tags'
func jsonbFieldExprRaw(field string) string {
	if field == "" || field == "$" {
		return "data"
	}
	parts := strings.Split(field, ".")
	var sb strings.Builder
	sb.WriteString("data")
	for _, p := range parts {
		sb.WriteString(fmt.Sprintf("->'%s'", escapeField(p)))
	}
	return sb.String()
}

// escapeField strips single quotes to prevent SQL injection in field names.
func escapeField(f string) string {
	return strings.ReplaceAll(f, "'", "")
}

// jsonValue converts a Go interface to a string suitable for JSONB text comparison.
func jsonValue(v interface{}) interface{} {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return fmt.Sprintf("%g", val)
	case bool:
		if val {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// toJSONArray marshals an interface{} (expected: []interface{}) to a JSON array string.
func toJSONArray(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// buildSelectProjection returns the SQL SELECT list for the query.
// If no fields are specified, all columns are returned.
func buildSelectProjection(fields []string) string {
	if len(fields) == 0 {
		return `id, project_id, collection, doc_id, path, data, version, size_bytes,
		        is_deleted, deleted_at, created_by, updated_by, created_at, updated_at`
	}
	// Build a JSONB object with only the requested fields
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		escaped := escapeField(f)
		parts = append(parts, fmt.Sprintf("'%s', data->'%s'", escaped, escaped))
	}
	return fmt.Sprintf(`id, project_id, collection, doc_id, path,
		jsonb_build_object(%s) AS data, version, size_bytes,
		is_deleted, deleted_at, created_by, updated_by, created_at, updated_at`,
		strings.Join(parts, ", "),
	)
}

// scanQueryRow scans a query result row into a model.Document.
// Handles both full and projected data columns.
func scanQueryRow(rows interface{ Scan(...interface{}) error }, _ []string) (*model.Document, error) {
	d := &model.Document{}
	var dataJSON []byte
	var deletedAt, updatedAt, createdAt interface{}
	var createdBy, updatedBy, version, sizeBytes interface{}
	var isDeleted bool

	err := rows.Scan(
		&d.ID, &d.ProjectID, &d.Collection, &d.DocID, &d.Path,
		&dataJSON, &version, &sizeBytes,
		&isDeleted, &deletedAt, &createdBy, &updatedBy,
		&createdAt, &updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("queryRepository.scanQueryRow: %w", err)
	}

	// Parse data
	if len(dataJSON) > 0 {
		if err := json.Unmarshal(dataJSON, &d.Data); err != nil {
			d.Data = map[string]interface{}{}
		}
	}

	// Type-assert optionals
	if v, ok := version.(int64); ok {
		d.Version = v
	}
	if v, ok := sizeBytes.(int64); ok {
		d.SizeBytes = int(v)
	}
	if v, ok := sizeBytes.(int32); ok {
		d.SizeBytes = int(v)
	}
	d.IsDeleted = isDeleted
	if t, ok := createdAt.(time.Time); ok {
		d.CreatedAt = t
	}
	if t, ok := updatedAt.(time.Time); ok {
		d.UpdatedAt = t
	}
	if s, ok := createdBy.(string); ok {
		d.CreatedBy = &s
	}
	if s, ok := updatedBy.(string); ok {
		d.UpdatedBy = &s
	}
	if t, ok := deletedAt.(time.Time); ok {
		d.DeletedAt = &t
	}

	return d, nil
}

// ownerSQL renders ownership predicates as one OR clause with parameters
// numbered from start: created_by = $n, or (data->>$n) = $n+1.
func ownerSQL(preds []model.OwnerPred, start int) (string, []interface{}) {
	var ors []string
	var args []interface{}
	i := start
	for _, p := range preds {
		if p.Field == "" {
			ors = append(ors, fmt.Sprintf("created_by = $%d", i))
			args = append(args, p.Value)
			i++
			continue
		}
		ors = append(ors, fmt.Sprintf("(data->>$%d) = $%d", i, i+1))
		args = append(args, p.Field, p.Value)
		i += 2
	}
	return "(" + strings.Join(ors, " OR ") + ")", args
}
