package managementcore

import (
	"context"
	"database/sql"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
)

func pageLimit(query url.Values, allowed ...string) (int, error) {
	keys := map[string]bool{"limit": true, "cursor": true}
	for _, key := range allowed {
		keys[key] = true
	}
	for key, values := range query {
		if !keys[key] || len(values) != 1 {
			return 0, problem(400, "VALIDATION_FAILED")
		}
	}
	limit := 50
	if raw := query.Get("limit"); raw != "" {
		var err error
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			return 0, problem(400, "VALIDATION_FAILED")
		}
	}
	return limit, nil
}
func projectRevisionTx(ctx context.Context, tx *sql.Tx, p uuid.UUID) (string, error) {
	var revision int64
	err := tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, p).Scan(&revision)
	return strconv.FormatInt(revision, 10), err
}
func (a *Adapter) inventoryPage(ctx context.Context, tx *sql.Tx, p uuid.UUID, kind string, query url.Values, items []any, limit int) (any, string, error) {
	if a.Cursor == nil {
		return nil, "", problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	revision, err := projectRevisionTx(ctx, tx, p)
	if err != nil {
		return nil, "", err
	}
	hash, err := contentDigest(items)
	if err != nil {
		return nil, "", err
	}
	kind += "/" + revision + "/" + hash
	offset, err := a.Cursor.DecodeResourceCursor(p, kind, query.Get("cursor"))
	if err != nil {
		return nil, "", err
	}
	if offset > int64(len(items)) {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	end := offset + int64(limit)
	if end > int64(len(items)) {
		end = int64(len(items))
	}
	var next any
	if end < int64(len(items)) {
		next = a.Cursor.EncodeResourceCursor(p, kind, end)
	}
	return map[string]any{"items": items[offset:end], "next_cursor": next, "project_revision": revision}, hash, nil
}
func (a *Adapter) readPolicyInventory(ctx context.Context, tx *sql.Tx, p uuid.UUID, query url.Values) (any, string, error) {
	limit, err := pageLimit(query)
	if err != nil {
		return nil, "", err
	}
	names := authz.PolicyNames()
	sort.Strings(names)
	items := []any{}
	for _, name := range names {
		value, err := a.policy(ctx, tx, p, name)
		if err != nil {
			return nil, "", err
		}
		items = append(items, value)
	}
	return a.inventoryPage(ctx, tx, p, "policies", query, items, limit)
}
func (a *Adapter) readRuleInventory(ctx context.Context, tx *sql.Tx, p uuid.UUID, query url.Values) (any, string, error) {
	limit, err := pageLimit(query, "scope")
	if err != nil {
		return nil, "", err
	}
	var selected *string
	if scope := query.Get("scope"); scope != "" {
		selected, err = a.scope(ctx, tx, p, scope)
		if err != nil {
			return nil, "", err
		}
	}
	rows, err := a.RulesRepo.ListAllTx(ctx, tx, p)
	if err != nil {
		return nil, "", err
	}
	items := []any{}
	for _, rule := range rows {
		if rule.IsDeleted {
			continue
		}
		if query.Get("scope") != "" && ((selected == nil) != (rule.Collection == nil) || (selected != nil && *selected != *rule.Collection)) {
			continue
		}
		scope := "default"
		if rule.Collection != nil {
			err = tx.QueryRowContext(ctx, `SELECT id::text FROM db_collections WHERE project_id=$1 AND path=$2`, p, *rule.Collection).Scan(&scope)
			if err == sql.ErrNoRows {
				return nil, "", problem(409, "UNRESOLVED_COLLECTION_SCOPE")
			}
			if err != nil {
				return nil, "", err
			}
		}
		source := scope
		if rule.LiveRevision == nil {
			source = "deny"
		}
		items = append(items, ruleView(scope, rule, true, source))
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].(map[string]any)["scope"].(string) < items[j].(map[string]any)["scope"].(string)
	})
	return a.inventoryPage(ctx, tx, p, "rules/"+query.Get("scope"), query, items, limit)
}
func historicalRuleView(scope string, head *model.Rules, revision *model.RuleRevision) map[string]any {
	view := ruleView(scope, head, true, "history")
	view["rules"] = revision.Rules
	view["draft_revision"] = strconv.Itoa(revision.Revision)
	view["revision"] = strconv.Itoa(revision.Revision)
	view["actor_id"] = revision.ActorID
	view["source"] = revision.Source
	view["created_at"] = revision.CreatedAt
	view["digest"], _ = contentDigest(revision.Rules)
	return view
}
func (a *Adapter) readRuleHistory(ctx context.Context, tx *sql.Tx, p uuid.UUID, scope string, query url.Values) (any, string, error) {
	limit, err := pageLimit(query)
	if err != nil {
		return nil, "", err
	}
	if a.Cursor == nil {
		return nil, "", problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	path, err := a.scope(ctx, tx, p, scope)
	if err != nil {
		return nil, "", err
	}
	head, err := a.RulesRepo.GetHeadTx(ctx, tx, p, path)
	if err != nil {
		return nil, "", err
	}
	if head.Version == 0 {
		return nil, "", problem(404, "RESOURCE_NOT_FOUND")
	}
	kind := "rules-events-v1/" + scope
	before, err := a.Cursor.DecodeResourceCursor(p, kind, query.Get("cursor"))
	if err != nil {
		return nil, "", err
	}
	events, err := repository.RuleEventsTx(ctx, tx, p, path, before, limit+1)
	if err != nil {
		return nil, "", err
	}
	var next any
	if len(events) > limit {
		events = events[:limit]
		next = a.Cursor.EncodeResourceCursor(p, kind, events[len(events)-1].HeadRevision)
	}
	items := []any{}
	for _, event := range events {
		item := map[string]any{"id": event.ID, "scope": scope, "event": event.Event, "head_revision": strconv.FormatInt(event.HeadRevision, 10), "revision": nil, "actor_id": event.ActorID, "created_at": event.CreatedAt}
		if event.Revision != nil {
			revision, err := a.RulesRepo.RevisionTx(ctx, tx, p, path, *event.Revision)
			if err != nil {
				return nil, "", mapped(err)
			}
			item["revision"] = strconv.Itoa(*event.Revision)
			item["content"] = historicalRuleView(scope, head, revision)
		}
		items = append(items, item)
	}
	projectRevision, err := projectRevisionTx(ctx, tx, p)
	if err != nil {
		return nil, "", err
	}
	value := map[string]any{"items": items, "next_cursor": next, "project_revision": projectRevision}
	hash, err := contentDigest(value)
	return value, hash, err
}

func ruleHistoryRoute(route string) (string, bool) {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 4 && parts[0] == "database" && parts[1] == "rules" && parts[3] == "history" {
		return parts[2], true
	}
	return "", false
}
