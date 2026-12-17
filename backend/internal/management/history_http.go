package management

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/pkg/response"
)

// SetCursorKey is configured once before routing from a purpose-derived server
// key. No request can choose this key. Callers without it get per-process cursors.
func (s *Service) SetCursorKey(key []byte) error {
	if len(key) < 32 {
		return errors.New("cursor key must be at least32bytes")
	}
	s.cursorKey = append([]byte(nil), key...)
	return nil
}
func (s *Service) cursor(project uuid.UUID, kind, payload string) string {
	mac := hmac.New(sha256.New, s.cursorKey)
	mac.Write([]byte(project.String() + "\x00" + kind + "\x00" + payload))
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func (s *Service) parseCursor(project uuid.UUID, kind, value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	b, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	expected := s.cursor(project, kind, string(b))
	if !hmac.Equal([]byte(expected), []byte(value)) {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	v, e := strconv.ParseInt(string(b), 10, 64)
	if e != nil || v < 1 {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	return v, nil
}

// EncodeResourceCursor reuses the coordinator's authenticated, project-bound
// cursor contract. The resource supplies a namespace including filter/revision.
func (s *Service) EncodeResourceCursor(project uuid.UUID, kind string, value int64) string {
	return s.cursor(project, kind, strconv.FormatInt(value, 10))
}
func (s *Service) DecodeResourceCursor(project uuid.UUID, kind, value string) (int64, error) {
	return s.parseCursor(project, kind, value)
}

const auditMaxQuery = 4096
const auditMaxCursor = 2048
const auditMaxPayload = 1024
const auditMaxWindow = 30 * 24 * time.Hour

// Bounded raw length is checked before QueryArgs parsing/copying values.
func historyQuery(c *fiber.Ctx, audit bool) (map[string]string, error) {
	if len(c.Request().URI().QueryString()) > auditMaxQuery {
		return nil, fault(400, "VALIDATION_FAILED")
	}
	out := map[string]string{}
	invalid := false
	c.Request().URI().QueryArgs().VisitAll(func(k, v []byte) {
		key := string(k)
		max := 0
		switch key {
		case "limit":
			max = 3
		case "cursor":
			max = auditMaxCursor
		case "from", "to":
			if audit {
				max = 64
			}
		case "actor":
			if audit {
				max = 36
			}
		case "resource":
			if audit {
				max = 256
			}
		}
		if _, exists := out[key]; exists || max == 0 || len(v) == 0 || len(v) > max {
			invalid = true
			return
		}
		out[key] = string(v)
	})
	if invalid {
		return nil, fault(400, "VALIDATION_FAILED")
	}
	return out, nil
}
func historyLimit(q map[string]string) (int, error) {
	raw, ok := q["limit"]
	if !ok {
		return 50, nil
	}
	n, e := strconv.Atoi(raw)
	if e != nil || n < 1 || n > 100 || strconv.Itoa(n) != raw {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	return n, nil
}

var auditRFC3339 = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func auditTime(raw string) (time.Time, error) {
	if len(raw) > 64 || !auditRFC3339.MatchString(raw) {
		return time.Time{}, fault(400, "VALIDATION_FAILED")
	}

	t, e := time.Parse(time.RFC3339Nano, raw)
	if e != nil || t.Year() < 1 || t.Year() > 9999 {
		return t, fault(400, "VALIDATION_FAILED")
	}
	return t.UTC().Truncate(time.Microsecond), nil
}
func auditRange(from, to time.Time) bool {
	return from.Year() >= 1 && to.Year() <= 9999 && from.Before(to) && to.Sub(from) <= auditMaxWindow
}
func auditResource(route string) bool {
	if len(route) == 0 || len(route) > 256 || strings.HasSuffix(route, "/") {
		return false
	}
	for _, ch := range route {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.ContainsRune("/._-~", ch)) {
			return false
		}
	}
	// Reuse the coordinator's route allowlist, without trusting any client
	// command/method/scopes. The filter is exact recorded route equality only.
	valid := false
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		if _, e := normalizeCommands([]Command{{ID: "audit-filter", Method: method, Route: route}}); e == nil {
			valid = true
			break
		}
	}
	if !valid {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(route, "/"), "/")
	if len(parts) >= 3 && parts[0] == "database" && !(parts[1] == "rules" && parts[2] == "default") {
		id, e := uuid.Parse(parts[2])
		if e != nil || id == uuid.Nil || id.String() != parts[2] {
			return false
		}
	}
	return true
}

type auditWindow struct {
	From, To                 time.Time
	FromProvided, ToProvided bool
	Actor, Resource          string
	Limit                    int
}
type auditPageCursor struct {
	Version      int    `json:"v"`
	Before       string `json:"before"`
	Upper        string `json:"upper"`
	From         string `json:"from"`
	To           string `json:"to"`
	FromProvided bool   `json:"from_provided"`
	ToProvided   bool   `json:"to_provided"`
	Actor        string `json:"actor"`
	Resource     string `json:"resource"`
	Limit        int    `json:"limit"`
}

func auditSequence(raw string) (int64, error) {
	n, e := strconv.ParseInt(raw, 10, 64)
	if e != nil || n < 1 || strconv.FormatInt(n, 10) != raw {
		return 0, fault(400, "VALIDATION_FAILED")
	}
	return n, nil
}
func (s *Service) decodeAuditCursor(project uuid.UUID, value string) (auditPageCursor, error) {
	var p auditPageCursor
	if len(value) == 0 || len(value) > auditMaxCursor || strings.Count(value, ".") != 1 {
		return p, fault(400, "VALIDATION_FAILED")
	}
	encoded, _, _ := strings.Cut(value, ".")
	if base64.RawURLEncoding.DecodedLen(len(encoded)) > auditMaxPayload {
		return p, fault(400, "VALIDATION_FAILED")
	}
	raw, e := base64.RawURLEncoding.DecodeString(encoded)
	if e != nil || len(raw) > auditMaxPayload || !hmac.Equal([]byte(s.cursor(project, "audit-v1", string(raw))), []byte(value)) {
		return p, fault(400, "VALIDATION_FAILED")
	}
	if decodeStrict(raw, &p) != nil || p.Version != 1 || p.Limit < 1 || p.Limit > 100 {
		return p, fault(400, "VALIDATION_FAILED")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != 10 {
		return p, fault(400, "VALIDATION_FAILED")
	}
	for _, key := range []string{"v", "before", "upper", "from", "to", "from_provided", "to_provided", "actor", "resource", "limit"} {
		if value, ok := fields[key]; !ok || string(value) == "null" {
			return p, fault(400, "VALIDATION_FAILED")
		}
	}
	before, e := auditSequence(p.Before)
	if e != nil {
		return p, e
	}
	upper, e := auditSequence(p.Upper)
	if e != nil || before > upper {
		return p, fault(400, "VALIDATION_FAILED")
	}
	from, e := auditTime(p.From)
	if e != nil || from.Format(time.RFC3339Nano) != p.From {
		return p, fault(400, "VALIDATION_FAILED")
	}
	to, e := auditTime(p.To)
	if e != nil || to.Format(time.RFC3339Nano) != p.To || !auditRange(from, to) || !(p.FromProvided && p.ToProvided) && to.Sub(from) != auditMaxWindow {
		return p, fault(400, "VALIDATION_FAILED")
	}
	if p.Actor != "" {
		id, e := uuid.Parse(p.Actor)
		if e != nil || id.String() != p.Actor {
			return p, fault(400, "VALIDATION_FAILED")
		}
	}
	if p.Resource != "" && !auditResource(p.Resource) {
		return p, fault(400, "VALIDATION_FAILED")
	}
	return p, nil
}
func (s *Service) auditWindow(project uuid.UUID, q map[string]string, now time.Time) (auditWindow, *auditPageCursor, error) {
	var w auditWindow
	var e error
	w.Limit, e = historyLimit(q)
	if e != nil {
		return w, nil, e
	}
	fromRaw, fp := q["from"]
	toRaw, tp := q["to"]
	w.FromProvided, w.ToProvided = fp, tp
	w.Actor = q["actor"]
	w.Resource = q["resource"]
	if w.Actor != "" {
		id, e := uuid.Parse(w.Actor)
		if e != nil || id.String() != w.Actor {
			return w, nil, fault(400, "VALIDATION_FAILED")
		}
	}
	if w.Resource != "" && !auditResource(w.Resource) {
		return w, nil, fault(400, "VALIDATION_FAILED")
	}
	if fp {
		w.From, e = auditTime(fromRaw)
		if e != nil {
			return w, nil, e
		}
	}
	if tp {
		w.To, e = auditTime(toRaw)
		if e != nil {
			return w, nil, e
		}
	}
	if value := q["cursor"]; value != "" {
		p, e := s.decodeAuditCursor(project, value)
		if e != nil {
			return w, nil, e
		}
		if w.FromProvided != p.FromProvided || w.ToProvided != p.ToProvided || w.Actor != p.Actor || w.Resource != p.Resource || w.Limit != p.Limit {
			return w, nil, fault(400, "VALIDATION_FAILED")
		}
		pf, _ := auditTime(p.From)
		pt, _ := auditTime(p.To)
		if fp && !w.From.Equal(pf) || tp && !w.To.Equal(pt) {
			return w, nil, fault(400, "VALIDATION_FAILED")
		}
		w.From, w.To = pf, pt
		return w, &p, nil
	}
	switch {
	case !fp && !tp:
		w.To = now.UTC().Truncate(time.Microsecond)
		w.From = w.To.Add(-auditMaxWindow)
	case fp && !tp:
		w.To = w.From.Add(auditMaxWindow)
	case !fp && tp:
		w.From = w.To.Add(-auditMaxWindow)
	}
	if !auditRange(w.From, w.To) {
		return w, nil, fault(400, "VALIDATION_FAILED")
	}
	return w, nil, nil
}

func serveAudit(c *fiber.Ctx, s *Service, a Actor) error {
	params, e := historyQuery(c, true)
	if e != nil {
		return writeFailure(c, e)
	}
	window, cursor, e := s.auditWindow(a.ProjectID, params, time.Now())
	if e != nil {
		return writeFailure(c, e)
	}
	tx, e := s.begin(c.UserContext())
	if e != nil {
		return writeFailure(c, e)
	}
	defer tx.Rollback()
	rev, _, e := head(c.UserContext(), tx, a.ProjectID, false)
	if e != nil {
		return writeFailure(c, e)
	}
	var before, upper int64
	if cursor == nil {
		if e = tx.QueryRowContext(c.UserContext(), `SELECT COALESCE(MAX(sequence),0) FROM management_audit WHERE project_id=$1`, a.ProjectID).Scan(&upper); e != nil {
			return writeFailure(c, e)
		}
	} else {
		before, _ = auditSequence(cursor.Before)
		upper, _ = auditSequence(cursor.Upper)
	}
	var actor any
	if window.Actor != "" {
		actor = window.Actor
	}
	// Resource is the exact canonical command route in the immutable linked plan.
	// No-plan legacy/system events stay in unfiltered results only. A generated
	// create UUID absent from the plan cannot be inferred from mutable resources.
	query := `SELECT a.sequence,json_build_object('id',a.id,'actor_id',a.actor_id,'event',a.event,'plan_id',a.plan_id,'operation_id',a.operation_id,'before_revision',a.before_revision::text,'after_revision',a.after_revision::text,'digest',a.digest,'request_id',a.request_id,'result',a.result,'created_at',a.created_at)
 FROM management_audit a WHERE a.project_id=$1 AND ($2::bigint=0 OR a.sequence<$2) AND a.sequence<=$3
 AND a.created_at >= $4::timestamptz AND a.created_at < $5::timestamptz
 AND ($6::uuid IS NULL OR a.actor_id=$6)
 AND ($7::text='' OR EXISTS(SELECT 1 FROM management_plans p WHERE p.id=a.plan_id AND p.project_id=a.project_id
 AND EXISTS(SELECT 1 FROM jsonb_array_elements(CASE WHEN jsonb_typeof(p.document->'commands')='array' THEN p.document->'commands' ELSE '[]'::jsonb END) command WHERE command->>'route'=$7)))
 ORDER BY a.sequence DESC LIMIT $8`
	rows, e := tx.QueryContext(c.UserContext(), query, a.ProjectID, before, upper, window.From, window.To, actor, window.Resource, window.Limit+1)
	if e != nil {
		return writeFailure(c, e)
	}
	items := []json.RawMessage{}
	var next any
	var last int64
	for rows.Next() {
		var position int64
		var raw []byte
		if e = rows.Scan(&position, &raw); e != nil {
			rows.Close()
			return writeFailure(c, e)
		}
		if len(items) == window.Limit {
			p := auditPageCursor{Version: 1, Before: strconv.FormatInt(last, 10), Upper: strconv.FormatInt(upper, 10), From: window.From.Format(time.RFC3339Nano), To: window.To.Format(time.RFC3339Nano), FromProvided: window.FromProvided, ToProvided: window.ToProvided, Actor: window.Actor, Resource: window.Resource, Limit: window.Limit}
			payload, e := json.Marshal(p)
			if e != nil {
				rows.Close()
				return writeFailure(c, e)
			}
			next = s.cursor(a.ProjectID, "audit-v1", string(payload))
			break
		}
		items = append(items, json.RawMessage(raw))
		last = position
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return writeFailure(c, e)
	}
	rows.Close()
	// High-water sequence keysets are not cross-request exported MVCC snapshots.
	return response.Success(c, 200, "", fiber.Map{"items": items, "next_cursor": next, "project_revision": revision(rev)})
}

func registerHistory(g fiber.Router, s *Service, scoped scopedHandler) {
	for _, v := range []struct{ path, scope, kind string }{{"/configuration/history", "configuration.read", "history"}, {"/audit", "audit.read", "audit"}} {
		route := v
		g.Get(route.path, scoped([]string{route.scope}, 120, func(c *fiber.Ctx, a Actor) error {
			if route.kind == "audit" {
				return serveAudit(c, s, a)
			}
			params, e := historyQuery(c, false)
			if e != nil {
				return writeFailure(c, e)
			}
			limit, e := historyLimit(params)
			if e != nil {
				return writeFailure(c, e)
			}
			before, e := s.parseCursor(a.ProjectID, route.kind, params["cursor"])
			if e != nil {
				return writeFailure(c, e)
			}
			tx, e := s.begin(c.UserContext())
			if e != nil {
				return writeFailure(c, e)
			}
			defer tx.Rollback()
			rev, _, e := head(c.UserContext(), tx, a.ProjectID, false)
			if e != nil {
				return writeFailure(c, e)
			}
			query := `SELECT revision, json_build_object('revision',revision::text,'digest',digest,'operation_id',operation_id,'created_at',created_at) FROM management_snapshots WHERE project_id=$1 AND ($2::bigint=0 OR revision<$2) ORDER BY revision DESC LIMIT $3`
			rows, e := tx.QueryContext(c.UserContext(), query, a.ProjectID, before, limit+1)
			if e != nil {
				return writeFailure(c, e)
			}
			items := []json.RawMessage{}
			var next any
			var last int64
			for rows.Next() {
				var position int64
				var raw []byte
				if e = rows.Scan(&position, &raw); e != nil {
					rows.Close()
					return writeFailure(c, e)
				}
				if len(items) == limit {
					next = s.cursor(a.ProjectID, route.kind, strconv.FormatInt(last, 10))
					break
				}
				items = append(items, json.RawMessage(raw))
				last = position
			}
			if e = rows.Err(); e != nil {
				rows.Close()
				return writeFailure(c, e)
			}
			rows.Close()
			return response.Success(c, 200, "", fiber.Map{"items": items, "next_cursor": next, "project_revision": revision(rev)})
		})...)
	}
	g.Post("/configuration/rollback", scoped([]string{"configuration.plan"}, 10, func(c *fiber.Ctx, a Actor) error {
		var in struct {
			TargetRevision string `json:"target_revision"`
			BaseRevision   string `json:"base_revision"`
		}
		if e := body(c, &in); e != nil {
			return writeFailure(c, e)
		}
		version, e := strconv.ParseInt(in.TargetRevision, 10, 64)
		if e != nil || version < 0 {
			return writeFailure(c, fault(400, "VALIDATION_FAILED"))
		}
		var config []byte
		e = s.db.QueryRowContext(c.UserContext(), "SELECT configuration FROM management_snapshots WHERE project_id=$1 AND revision=$2", a.ProjectID, version).Scan(&config)
		if e != nil {
			return writeFailure(c, ErrNotFound)
		}
		p, e := s.Plan(c.UserContext(), a, PlanInput{Configuration: config, BaseRevision: in.BaseRevision}, c.GetRespHeader("X-Request-ID"))
		if e != nil {
			return writeFailure(c, e)
		}
		return response.Success(c, 201, "", p)
	})...)
}
func newCursorKey() []byte {
	key := make([]byte, 32)
	if _, e := rand.Read(key); e != nil {
		panic("secure cursor entropy unavailable")
	}
	return key
}
