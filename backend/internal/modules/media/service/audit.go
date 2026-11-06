package service

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// auditEntry is one live_logs row.
type auditEntry struct {
	ProjectID     uuid.UUID
	SessionID     *uuid.UUID
	ParticipantID *uuid.UUID
	Event         string
	Actor         Actor
	Result        string // success | denied | failure
	Message       string
	Metadata      map[string]interface{}
}

// audit writes an audit log row (honours settings.audit_enabled). Failures
// are logged, never returned: auditing must not fail the audited operation.
func (s *MediaServices) audit(ctx context.Context, e auditEntry) {
	if st, err := s.store.GetSettings(ctx, e.ProjectID); err == nil && !st.AuditEnabled {
		return
	}
	if e.Result == "" {
		e.Result = "success"
	}
	l := &model.LiveLog{
		ProjectID: e.ProjectID, SessionID: e.SessionID, ParticipantID: e.ParticipantID,
		EventType: e.Event, ActorID: e.Actor.id(), ActorType: string(e.Actor.Kind), Result: e.Result,
	}
	if l.ActorType == "" {
		l.ActorType = string(ActorSystem)
	}
	if e.Message != "" {
		m := e.Message
		l.Message = &m
	}
	if e.Metadata != nil {
		if b, err := json.Marshal(e.Metadata); err == nil {
			l.Metadata = b
		}
	}
	if err := s.store.AddLog(ctx, l); err != nil {
		slog.Error("media: audit write failed", "event", e.Event, "error", err)
	}
}

// auditSession is a convenience for session-scoped audit rows.
func (s *MediaServices) auditSession(ctx context.Context, sess *model.LiveSession, target *model.LiveParticipant, event string, actor Actor, msg string, meta map[string]interface{}) {
	e := auditEntry{ProjectID: sess.ProjectID, SessionID: &sess.ID, Event: event, Actor: actor, Message: msg, Metadata: meta}
	if target != nil {
		id := target.ID
		e.ParticipantID = &id
	}
	s.audit(ctx, e)
}

// ── Identity enrichment ───────────────────────────────────────────────────────

// enrichOne resolves an authenticated participant's profile from Auth.
func (s *MediaServices) enrichOne(ctx context.Context, p *model.LiveParticipant) {
	if s.users == nil || p == nil || p.UserID == nil {
		return
	}
	id, err := s.users.LookupUser(ctx, *p.UserID, p.ProjectID)
	if err != nil {
		// Never silent: a participant surfacing without a name when Auth knows
		// them is exactly the "Unlabeled participant" defect operators must be
		// able to diagnose from logs (spec §22, §28).
		slog.Warn("media: identity lookup failed — participant will carry no display name",
			"project_id", p.ProjectID, "session_id", p.SessionID, "participant_id", p.ID, "user_id", *p.UserID, "error", err)
		return
	}
	if id == nil {
		slog.Warn("media: identity lookup found no Auth user for participant",
			"project_id", p.ProjectID, "session_id", p.SessionID, "participant_id", p.ID, "user_id", *p.UserID)
		return
	}
	applyIdentity(p, id)
}

// enrichMany resolves profiles for a batch in one Auth query.
func (s *MediaServices) enrichMany(ctx context.Context, ps []model.LiveParticipant) {
	if s.users == nil || len(ps) == 0 {
		return
	}
	byProject := map[uuid.UUID][]uuid.UUID{}
	for i := range ps {
		if ps[i].UserID != nil {
			byProject[ps[i].ProjectID] = append(byProject[ps[i].ProjectID], *ps[i].UserID)
		}
	}
	for projectID, ids := range byProject {
		found, err := s.users.LookupUsers(ctx, ids, projectID)
		if err != nil {
			slog.Warn("media: batch identity lookup failed — participants will carry no display name",
				"project_id", projectID, "users", len(ids), "error", err)
			continue
		}
		for i := range ps {
			if ps[i].UserID != nil && ps[i].ProjectID == projectID {
				if id := found[*ps[i].UserID]; id != nil {
					applyIdentity(&ps[i], id)
				} else {
					slog.Warn("media: identity lookup found no Auth user for participant",
						"project_id", projectID, "session_id", ps[i].SessionID, "participant_id", ps[i].ID, "user_id", *ps[i].UserID)
				}
			}
		}
	}
}

func applyIdentity(p *model.LiveParticipant, id *UserIdentity) {
	if name := id.DisplayName(); name != "" {
		p.DisplayName = &name
	}
	p.Username, p.AvatarURL, p.Email = id.Username, id.AvatarURL, id.Email
}
