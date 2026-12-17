package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/validator"
)

// QueryService translates SDK/REST query DTOs into model.Query and executes them.
type QueryService interface {
	Execute(ctx context.Context, projectID uuid.UUID, req *dto.QueryRequest) (*model.QueryResult, error)
}

// indexRequiredScanThreshold is the document-count above which an unindexed
// filter/sort field triggers INDEX_REQUIRED (docs/database.md §14). This is
// an internal engine default, not a per-project setting — unlike
// max_collection_size/max_document_size_kb, there is no documented knob for
// it, so a single sensible constant is used platform-wide.
const indexRequiredScanThreshold = 1000

type queryService struct {
	queryRepo repository.QueryRepository
	indexRepo repository.IndexRepository
	collRepo  repository.CollectionRepository
	audit     AuditService
	usage     UsageService
}

func NewQueryService(queryRepo repository.QueryRepository, indexRepo repository.IndexRepository, collRepo repository.CollectionRepository, audit AuditService, usage UsageService) QueryService {
	return &queryService{queryRepo: queryRepo, indexRepo: indexRepo, collRepo: collRepo, audit: audit, usage: usage}
}

func (s *queryService) Execute(ctx context.Context, projectID uuid.UUID, req *dto.QueryRequest) (*model.QueryResult, error) {
	if err := guardCollection(ctx, s.collRepo, projectID, req.Collection); err != nil {
		return nil, err
	}
	if req.Collection == "" {
		return nil, dbErrors.ErrQueryInvalid
	}
	if err := validator.ValidateCollectionPath(req.Collection); err != nil {
		return nil, err
	}

	// Validate and clamp limit
	limit, err := validator.ValidateQueryLimit(req.Limit)
	if err != nil {
		return nil, err
	}

	// Convert DTO filters to model filters
	filters, err := convertFilters(req.Where)
	if err != nil {
		return nil, err
	}

	// Convert DTO order clauses
	orderBy := make([]model.QueryOrderBy, 0, len(req.OrderBy))
	for _, o := range req.OrderBy {
		orderBy = append(orderBy, model.QueryOrderBy{Field: o.Field, Direction: o.Direction})
	}

	// Cursor — start_after (exclusive) and start_at (inclusive) are
	// mutually exclusive; the repository layer rejects sending both.
	// start_at is a documented, SDK-exposed query parameter
	// (dto.QueryRequest.StartAt / model.Query.StartAt both already existed)
	// that was never read here, so it was silently dropped on every
	// request regardless of what a caller passed. Wired up to match
	// start_after.
	var startAfter, startAt *model.QueryCursor
	if req.StartAfter != nil && *req.StartAfter != "" {
		startAfter = &model.QueryCursor{DocumentID: *req.StartAfter}
	}
	if req.StartAt != nil && *req.StartAt != "" {
		startAt = &model.QueryCursor{DocumentID: *req.StartAt}
	}

	q := &model.Query{
		Collection: req.Collection,
		Where:      filters,
		OrderBy:    orderBy,
		Limit:      limit,
		Offset:     req.Offset,
		Select:     req.Select,
		Count:      req.Count,
		Distinct:   req.Distinct,
		StartAfter: startAfter,
		StartAt:    startAt,
		Explain:    req.Explain,
		Owner:      req.Owner,
	}

	if err := s.checkIndexRequired(ctx, projectID, q); err != nil {
		return nil, err
	}

	result, err := s.queryRepo.Execute(ctx, projectID, q)
	if err != nil {
		return nil, err
	}

	s.enrichExplain(ctx, projectID, q, result)

	// Non-blocking instrumentation
	totalBytes := 0
	for _, d := range result.Documents {
		totalBytes += d.SizeBytes
	}
	// #nosec G118 -- detached on purpose: must outlive the request, whose context is pooled and cancelled
	go func() {
		bgCtx := context.Background()
		s.audit.LogQuery(bgCtx, projectID, req.Collection, len(result.Documents), totalBytes, result.ExecutionMs)
		_ = s.usage.Track(bgCtx, projectID, int64(len(result.Documents)), 0, 0, 1, int64(totalBytes), 0, result.ExecutionMs, model.ActorSDK)
	}()

	return result, nil
}

// checkIndexRequired enforces docs/database.md §14 Index Engine: once a
// collection holds more than indexRequiredScanThreshold documents, every
// field referenced in Where or OrderBy must be the *leading* field of at
// least one ready index — matching the documented compound-index semantics
// ("a compound index on [user_id, created_at] satisfies queries that filter
// on user_id, or filter on user_id and sort on created_at, but not queries
// that filter only on created_at"). Below the threshold, or for an
// unfiltered/unsorted list, no index is required — same as today.
//
// created_at/updated_at are exempt: db_documents already carries a permanent
// physical Postgres index on (project_id, collection, created_at DESC) and
// (..., updated_at DESC) (see migrations/001_database_core.sql), so those
// two fields are always fast regardless of the developer-managed db_indexes
// catalog.
//
// Fails open on any lookup error (collection/index metadata unavailable) —
// this check is a performance guard, not a correctness guarantee, so it
// should never turn an infra hiccup into a hard query failure.
func (s *queryService) checkIndexRequired(ctx context.Context, projectID uuid.UUID, q *model.Query) error {
	q.QualifiedFilterIndex = false
	fields := queryFilterAndSortFields(q)
	if len(fields) == 0 {
		return nil
	}

	coll, err := s.collRepo.Get(ctx, projectID, q.Collection)
	if err != nil || coll == nil {
		return nil
	}
	if coll.DocumentCount <= indexRequiredScanThreshold {
		return nil
	}

	indexes, err := s.indexRepo.List(ctx, projectID, q.Collection)
	if err != nil {
		return nil
	}
	covered := leadingIndexFields(indexes)

	for _, f := range fields {
		if !covered[f] {
			return dbErrors.NewIndexRequiredWithDetails(q.Collection, f, indexengine.MissingSuggestion(q, f, coll.ID.String()))
		}
	}
	if len(q.Where) > 0 {
		for _, idx := range indexes {
			if idx != nil && idx.ProjectID == projectID && idx.Collection == q.Collection && indexengine.MatchInstalled(idx, q).FilterSupported {
				q.QualifiedFilterIndex = true
				break
			}
		}
	}
	return nil
}

// queryFilterAndSortFields returns every field name referenced by a query's
// Where clauses or OrderBy columns — the same field set both
// checkIndexRequired's enforcement and enrichExplain's recommendation use,
// factored out so the two stay in sync.
func queryFilterAndSortFields(q *model.Query) []string {
	fields := make([]string, 0, len(q.Where)+len(q.OrderBy))
	for _, f := range q.Where {
		fields = append(fields, f.Field)
	}
	for _, o := range q.OrderBy {
		fields = append(fields, o.Field)
	}
	return fields
}

// coveredIndexFields returns the set of fields that are the leading field of
// at least one ready index on collection, plus the two permanently-indexed
// timestamp columns (see checkIndexRequired's doc comment). The second
// return value is false if index metadata could not be loaded, so callers
// can fail open the same way checkIndexRequired always has.
func (s *queryService) coveredIndexFields(ctx context.Context, projectID uuid.UUID, collection string) (map[string]bool, bool) {
	indexes, err := s.indexRepo.List(ctx, projectID, collection)
	if err != nil {
		return nil, false
	}
	return leadingIndexFields(indexes), true
}

func leadingIndexFields(indexes []*model.Index) map[string]bool {
	covered := map[string]bool{"created_at": true, "updated_at": true}
	for _, idx := range indexes {
		if idx.Status != model.IndexStatusReady || len(idx.Fields) == 0 {
			continue
		}
		covered[idx.Fields[0].Field] = true
	}
	return covered
}

// enrichExplain populates result.Explain.RecommendedIndex/Warnings by
// correlating the real Postgres plan (already attached by
// queryRepo.Execute when q.Explain was set) against the same index-coverage
// rule checkIndexRequired enforces. It never fabricates plan facts — those
// come only from query_repository.go's real EXPLAIN (ANALYZE, FORMAT JSON)
// run; this only adds a suggestion on top of a plan that already shows a
// sequential scan. No-op below the enforcement threshold or when the plan
// already used an index.
func (s *queryService) enrichExplain(ctx context.Context, projectID uuid.UUID, q *model.Query, result *model.QueryResult) {
	if result == nil || result.Explain == nil {
		return
	}
	if result.Explain.IndexUsed != nil {
		return
	}
	if !strings.Contains(strings.ToLower(result.Explain.ScanType), "seq scan") {
		return
	}
	fields := queryFilterAndSortFields(q)
	if len(fields) == 0 {
		return
	}
	covered, ok := s.coveredIndexFields(ctx, projectID, q.Collection)
	if !ok {
		return
	}
	for _, f := range fields {
		if !covered[f] {
			suggestion := dbErrors.SuggestIndexJSON(q.Collection, f)
			result.Explain.RecommendedIndex = &suggestion
			result.Explain.Warnings = append(result.Explain.Warnings,
				fmt.Sprintf("Sequential scan with no index covering %q — consider creating the suggested index.", f))
			return
		}
	}
}

// convertFilters converts DTO where clauses to model query filters.
func convertFilters(clauses []dto.WhereClause) ([]model.QueryFilter, error) {
	out := make([]model.QueryFilter, 0, len(clauses))
	for _, c := range clauses {
		if c.Field == "" {
			return nil, dbErrors.ErrQueryFieldInvalid
		}
		if err := validator.ValidateFieldPath(c.Field); err != nil {
			return nil, err
		}
		op := model.QueryOperator(c.Operator)
		if err := validator.ValidateOperatorValue(op, c.Value); err != nil {
			return nil, err
		}
		out = append(out, model.QueryFilter{
			Field:    c.Field,
			Operator: op,
			Value:    c.Value,
			Value2:   c.Value2,
		})
	}
	return out, nil
}

// QueryIndexCompatibility is read-only; it never provisions an index or changes
// the legacy runtime threshold guard. Management tooling can validate intended
// definition/query shapes without trusting a leading-field catalog flag.
type QueryIndexCompatibility interface {
	QueryService
	MatchIndex(*model.Index, *model.Query) indexengine.QueryCoverage
}

func (s *queryService) MatchIndex(index *model.Index, q *model.Query) indexengine.QueryCoverage {
	return indexengine.MatchDefinition(index, q)
}
