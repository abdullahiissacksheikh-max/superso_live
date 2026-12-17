package managementcore

import (
	"context"
	"database/sql"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
)

func (a *Adapter) readEvidence(ctx context.Context, tx *sql.Tx, project uuid.UUID, route string, query url.Values) (any, string, error) {
	for key, values := range query {
		if len(values) != 1 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		switch key {
		case "from", "to", "service", "policy", "limit", "cursor":
		default:
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	from, to := today.AddDate(0, 0, -6), today
	var err error
	if raw := query.Get("from"); raw != "" {
		from, err = time.Parse("2006-01-02", raw)
		if err != nil {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	if raw := query.Get("to"); raw != "" {
		to, err = time.Parse("2006-01-02", raw)
		if err != nil {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	if from.After(to) || to.After(today) || to.Sub(from) > 29*24*time.Hour {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	service, policy := query.Get("service"), query.Get("policy")
	if service != "" && service != "storage" && service != "notifications" && service != "ai" {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	if policy != "" {
		switch policy {
		case authz.PolicyStorageWrite, authz.PolicyStorageManage, authz.PolicyNotificationsSend, authz.PolicyAIChat:
		default:
			return nil, "", problem(400, "UNKNOWN_POLICY")
		}
	}
	buckets, err := a.Policies.WouldDenyBucketsTx(ctx, tx, project, from, to)
	if err != nil {
		return nil, "", err
	}
	filtered := []authz.WouldDenyBucket{}
	for _, bucket := range buckets {
		if (service == "" || service == bucket.Service) && (policy == "" || policy == bucket.Policy) {
			filtered = append(filtered, bucket)
		}
	}
	coverage := map[string]any{"best_effort": true, "request_logs": false, "tested_flows": []string{}, "limitations": []string{"persisted aggregate counters only; buffered counts may be absent", "an empty result does not establish application flow coverage", "retention is not inferred from absence of rows"}}
	base := map[string]any{"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"), "coverage": coverage}
	var revision int64
	if err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT revision FROM management_project_heads WHERE project_id=$1),0)`, project).Scan(&revision); err != nil {
		return nil, "", err
	}
	base["project_revision"] = strconv.FormatInt(revision, 10)
	hash, err := contentDigest(map[string]any{"buckets": filtered, "from": base["from"], "to": base["to"]})
	if err != nil {
		return nil, "", err
	}
	if route == "/security/would-deny/summary" {
		if query.Has("cursor") || query.Has("limit") {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
		totals := []authz.WouldDenyCount{}
		for _, name := range []string{authz.PolicyAIChat, authz.PolicyNotificationsSend, authz.PolicyStorageManage, authz.PolicyStorageWrite} {
			var count int64
			seen := false
			for _, b := range filtered {
				if b.Policy == name {
					count += b.Count
					seen = true
				}
			}
			if seen {
				totals = append(totals, authz.WouldDenyCount{Policy: name, Count: count})
			}
		}
		base["totals"] = totals
		return evidenceResponse(project, route, service, policy, 0, 0, base)
	}
	limit := 50
	if raw := query.Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			return nil, "", problem(400, "VALIDATION_FAILED")
		}
	}
	if a.Cursor == nil {
		return nil, "", problem(503, "MANAGEMENT_UNAVAILABLE")
	}
	kind := "would-deny:" + hash + ":" + service + ":" + policy
	offset, err := a.Cursor.DecodeResourceCursor(project, kind, query.Get("cursor"))
	if err != nil {
		return nil, "", err
	}
	if offset > int64(len(filtered)) {
		return nil, "", problem(400, "VALIDATION_FAILED")
	}
	end := offset + int64(limit)
	if end > int64(len(filtered)) {
		end = int64(len(filtered))
	}
	base["items"] = filtered[offset:end]
	base["next_cursor"] = nil
	if end < int64(len(filtered)) {
		base["next_cursor"] = a.Cursor.EncodeResourceCursor(project, kind, end)
	}
	return evidenceResponse(project, route, service, policy, offset, limit, base)
}

// A cursor binds a counter snapshot across pages. A response validator also
// identifies the selected page or summary and its current project revision.
func evidenceResponse(project uuid.UUID, route, service, policy string, offset int64, limit int, body map[string]any) (any, string, error) {
	tag, err := contentDigest(map[string]any{
		"project": project, "route": route, "service": service, "policy": policy,
		"offset": offset, "limit": limit, "response": body,
	})
	return body, tag, err
}
