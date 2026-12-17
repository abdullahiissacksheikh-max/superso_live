package service

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/dto"
	"superso.io/core/internal/modules/media/engine"
	mediaerr "superso.io/core/internal/modules/media/errors"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
	"superso.io/core/pkg/ua"
)

// Client describes the connecting client (for participant metadata).
type Client struct {
	IP, UserAgent                             string
	Platform, SDKVersion, AppVersion, Network string
}

// JoinInput is the admission request.
type JoinInput struct {
	UserID           *uuid.UUID // verified end-user JWT subject
	DisplayName      string     // guests only
	Password         string
	JoinToken        string
	ParticipantToken string
	Client           Client
}

// JoinResult is the admission outcome.
type JoinResult struct {
	Session      *model.LiveSession
	Participant  *model.LiveParticipant
	Token        string
	TokenExpiry  time.Time
	Waiting      bool
	WaitingEntry *model.WaitingRoomEntry
	BreakoutID   *uuid.UUID
	Settings     *model.MediaSettings
}

// Join admits a user or guest into a session (contract §5). It is the only
// place a participant row is created.
func (s *MediaServices) Join(ctx context.Context, projectID uuid.UUID, sess *model.LiveSession, in JoinInput) (*JoinResult, error) {
	st, err := s.Settings(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !st.Enabled || !st.WebRTCEnabled {
		return nil, mediaerr.New(mediaerr.CodeDisabled, "media is disabled for this project")
	}

	var res *JoinResult
	var created, newlyWaiting bool
	err = s.store.Tx(ctx, func(tx *repository.Store) error {
		locked, err := tx.LockSession(ctx, sess.ID) // serialises admission of one session
		if err != nil {
			return err
		}
		if locked.Status.IsTerminal() {
			return mediaerr.ErrSessionEnded
		}
		if !locked.Status.AcceptsConnections() {
			return mediaerr.New(mediaerr.CodeInvalidState, "session has not started yet")
		}

		// ── identity ────────────────────────────────────────────────────────
		var p *model.LiveParticipant
		if in.ParticipantToken != "" {
			c, err := s.tokens.Verify(in.ParticipantToken)
			if err != nil || c.SessionID != locked.ID || c.ProjectID != projectID {
				return mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
			}
			p, err = tx.LockParticipant(ctx, locked.ID, c.ParticipantID)
			if err != nil {
				return mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
			}
			if in.UserID != nil && (p.UserID == nil || *p.UserID != *in.UserID) {
				return mediaerr.New(mediaerr.CodeParticipantMismatch, "participant token belongs to a different user")
			}
		} else if in.UserID != nil {
			p, err = tx.GetParticipantByUser(ctx, locked.ID, *in.UserID)
			if err != nil && err != repository.ErrNotFound {
				return err
			}
			if err == repository.ErrNotFound {
				p = nil
			}
		}

		if p != nil {
			if err := s.checkNotRemoved(ctx, tx, locked, p); err != nil {
				return err
			}
		}
		isOwner := in.UserID != nil && locked.CreatedBy != uuid.Nil && locked.CreatedBy == *in.UserID
		privileged := isOwner || (p != nil && IsPrivileged(locked, p))

		// ── access rules for newcomers ──────────────────────────────────────
		if p == nil {
			if in.UserID == nil && !locked.GuestAllowed {
				return mediaerr.New(mediaerr.CodeGuestsNotAllowed, "this session does not allow guests; sign in first")
			}
			if !privileged {
				if err := checkAccess(locked, in); err != nil {
					return err
				}
				if locked.RoomLocked {
					return mediaerr.New(mediaerr.CodeRoomLocked, "the room is locked")
				}
				// F07 — participant capacity gate: block HTTP join when the room
				// is already FULL of connected (joined) participants.  Participants
				// in the "ready" (pre-WebSocket) state are not counted here because
				// WebSocket-level capacity is enforced by PrepareConnection.
				if locked.MaxParticipants > 0 {
					n, err := tx.CountParticipants(ctx, locked.ID, model.ParticipantStatusJoined)
					if err != nil {
						return err
					}
					if n >= locked.MaxParticipants {
						return mediaerr.New(mediaerr.CodeSessionFull, "this session has reached its participant limit")
					}
				}
				// F07 — monthly budget gate: block join when the project has
				// exceeded its configured minute quota for the current month.
				if st.MaxMinutesPerMonth > 0 {
					used, err := tx.MonthlyMinutesUsed(ctx, projectID)
					if err != nil {
						return err
					}
					if used >= st.MaxMinutesPerMonth {
						return mediaerr.New(mediaerr.CodeBudgetExhausted, "monthly media minute budget exhausted")
					}
				}
			}
			p, err = s.createParticipant(ctx, tx, locked, in, isOwner)
			if err != nil {
				return err
			}
			created = true
			if isOwner && locked.HostParticipantID == nil {
				if err := tx.SetSessionHost(ctx, locked.ID, &p.ID); err != nil {
					return err
				}
				locked.HostParticipantID = &p.ID
			}
			privileged = privileged || IsPrivileged(locked, p)
		} else if isOwner && p.ClassroomRole != model.ClassroomRoleOwner {
			role := model.ClassroomRoleOwner
			if p, err = tx.UpdateParticipant(ctx, locked.ID, p.ID, repository.ParticipantUpdate{ClassroomRole: &role}); err != nil {
				return err
			}
		}

		// ── waiting room ────────────────────────────────────────────────────
		var entry *model.WaitingRoomEntry
		needsWaiting := false
		if locked.WaitingRoom && !privileged {
			// Anyone who has not been admitted before (or has never connected
			// while the waiting room was off) waits — including a participant
			// whose previous entry was rejected.
			admitted, err := tx.WasAdmitted(ctx, locked.ID, p.ID)
			if err != nil {
				return err
			}
			needsWaiting = !admitted && (created || p.ConnectionState == "new" || p.Status == model.ParticipantStatusWaiting)
		}
		if needsWaiting {
			var isNew bool
			entry, isNew, err = tx.EnsureWaitingEntry(ctx, locked.ID, projectID, p.ID)
			if err != nil {
				return err
			}
			newlyWaiting = isNew
			if p.Status != model.ParticipantStatusWaiting {
				ws := model.ParticipantStatusWaiting
				if p, err = tx.UpdateParticipant(ctx, locked.ID, p.ID, repository.ParticipantUpdate{Status: &ws}); err != nil {
					return err
				}
			}
		} else if p.Status == model.ParticipantStatusLeft || p.Status == model.ParticipantStatusWaiting {
			rs := model.ParticipantStatusReady
			if p, err = tx.UpdateParticipant(ctx, locked.ID, p.ID, repository.ParticipantUpdate{Status: &rs}); err != nil {
				return err
			}
		}

		if !created {
			if err := applyClientUpdate(ctx, tx, locked.ID, p, in); err != nil {
				return err
			}
		}
		res = &JoinResult{Session: locked, Participant: p, Waiting: needsWaiting, WaitingEntry: entry, Settings: st}
		return nil
	})
	if err != nil {
		return nil, internal(err, "join session")
	}
	if a, err := s.store.ActiveAssignment(ctx, sess.ID, res.Participant.ID); err == nil && a != nil {
		res.BreakoutID = &a.BreakoutRoomID
	}
	res.Token, res.TokenExpiry = s.tokens.Issue(res.Participant.ID, sess.ID, projectID)
	s.enrichOne(ctx, res.Participant)
	if !res.Waiting && IsPrivileged(res.Session, res.Participant) {
		s.afterPrivilegedPresent(ctx, res.Session)
	}
	if newlyWaiting {
		s.emitParticipant(res.Session, res.Participant, EvWaitingJoined, nil,
			map[string]interface{}{"entry": dto.ToWaitingEntry(res.WaitingEntry)})
		s.auditSession(ctx, res.Session, res.Participant, "waiting.enqueued", ParticipantActor(projectID, res.Participant), "", nil)
	}
	return res, nil
}

func (s *MediaServices) createParticipant(ctx context.Context, tx *repository.Store, sess *model.LiveSession, in JoinInput, isOwner bool) (*model.LiveParticipant, error) {
	browser, browserVer, osName, device := parseUA(in.Client.UserAgent)
	platform := in.Client.Platform
	if platform == "" {
		switch osName {
		case "iOS":
			platform = "ios"
		case "Android":
			platform = "android"
		default:
			platform = "web"
		}
	}
	n := repository.NewParticipant{
		SessionID: sess.ID, ProjectID: sess.ProjectID, UserID: in.UserID,
		Role: model.ParticipantRoleSubscriber, Status: model.ParticipantStatusReady,
		IsGuest: in.UserID == nil, IPAddress: strPtr(in.Client.IP), UserAgent: strPtr(in.Client.UserAgent),
		Browser: strPtr(browser), BrowserVersion: strPtr(browserVer), OS: strPtr(osName), DeviceType: strPtr(device),
		Platform: strPtr(platform), NetworkType: strPtr(in.Client.Network),
		SDKVersion: strPtr(in.Client.SDKVersion), AppVersion: strPtr(in.Client.AppVersion),
		ScreenPermission: DefaultScreenPermission(sess),
	}
	if in.UserID == nil {
		g := "guest_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:10]
		n.GuestID = &g
		name := strings.TrimSpace(in.DisplayName)
		if len(name) > 80 {
			name = name[:80]
		}
		if name == "" {
			name = "Guest"
		}
		n.DisplayName = &name
		n.ClassroomRole = model.ClassroomRoleGuest
	}
	if isOwner {
		n.ClassroomRole = model.ClassroomRoleOwner
		n.PublishPermission = true
		n.ScreenPermission = true
	}
	if sess.VoiceRoom {
		vr := model.VoiceRoleListener
		switch {
		case isOwner:
			vr = model.VoiceRoleHost
		case sess.RoomType == model.VoiceRoomTypeOpen:
			vr = model.VoiceRoleSpeaker
		}
		n.VoiceRole = &vr
	}
	return tx.CreateParticipant(ctx, n)
}

func applyClientUpdate(ctx context.Context, tx *repository.Store, sessionID uuid.UUID, p *model.LiveParticipant, in JoinInput) error {
	u := repository.ParticipantUpdate{}
	if in.Client.IP != "" {
		u.IPAddress = &in.Client.IP
	}
	if in.Client.UserAgent != "" {
		b, bv, o, d := parseUA(in.Client.UserAgent)
		u.UserAgent, u.Browser, u.BrowserVersion, u.OS, u.DeviceType = &in.Client.UserAgent, strPtr(b), strPtr(bv), strPtr(o), strPtr(d)
	}
	u.SDKVersion, u.AppVersion, u.NetworkType = strPtr(in.Client.SDKVersion), strPtr(in.Client.AppVersion), strPtr(in.Client.Network)
	if in.Client.Platform != "" {
		u.Platform = &in.Client.Platform
	}
	if p.UserID == nil && strings.TrimSpace(in.DisplayName) != "" {
		name := strings.TrimSpace(in.DisplayName)
		if len(name) > 80 {
			name = name[:80]
		}
		u.DisplayName = &name
	}
	updated, err := tx.UpdateParticipant(ctx, sessionID, p.ID, u)
	if err == nil {
		*p = *updated
	}
	return err
}

// checkAccess enforces visibility rules for a newcomer.
func checkAccess(sess *model.LiveSession, in JoinInput) error {
	switch sess.Visibility {
	case model.SessionVisibilityPasswordProtected:
		if in.Password == "" || !checkPassword(sess, in.Password) {
			return mediaerr.New(mediaerr.CodeInvalidPassword, "a valid session password is required")
		}
	case model.SessionVisibilityPrivate, model.SessionVisibilityInviteOnly:
		if sess.JoinToken == nil || in.JoinToken == "" ||
			subtle.ConstantTimeCompare([]byte(*sess.JoinToken), []byte(in.JoinToken)) != 1 {
			return mediaerr.New(mediaerr.CodeForbidden, "this session requires an invitation (join_token)")
		}
	}
	return nil
}

// checkNotRemoved refuses kicked/banned participants (both are permanent for the session).
func (s *MediaServices) checkNotRemoved(ctx context.Context, tx *repository.Store, sess *model.LiveSession, p *model.LiveParticipant) error {
	switch p.Status {
	case model.ParticipantStatusKicked:
		return mediaerr.New(mediaerr.CodeKicked, "you were removed from this session")
	case model.ParticipantStatusBanned:
		return mediaerr.New(mediaerr.CodeBanned, "you are banned from this session")
	}
	return nil
}

// ── Signaling connections ─────────────────────────────────────────────────────

// ConnectInput is a signaling connection request.
type ConnectInput struct {
	ProjectID        uuid.UUID
	SessionID        uuid.UUID
	Role             string
	BreakoutID       uuid.UUID
	ParticipantToken string
	UserID           *uuid.UUID
	DisplayName      string
	Client           Client
}

// ConnectPlan is a validated connection.
type ConnectPlan struct {
	Epoch       int64
	Session     *model.LiveSession
	Participant *model.LiveParticipant
	Token       string
	Room        engine.RoomKey
	ICE         engine.ICEConfig
	Constraints engine.MediaConstraints
	IdleTimeout time.Duration
}

// PrepareConnection validates a signaling connection before the WebSocket
// upgrade (contract §6). It never mutates connection state.
func (s *MediaServices) PrepareConnection(ctx context.Context, in ConnectInput) (*ConnectPlan, error) {
	if in.Role != engine.RolePublisher && in.Role != engine.RoleSubscriber {
		return nil, mediaerr.New(mediaerr.CodeInvalidRequest, "role must be publisher or subscriber")
	}
	sess, err := s.SessionInProject(ctx, in.ProjectID, in.SessionID)
	if err != nil {
		return nil, err
	}
	var p *model.LiveParticipant
	var token string
	var st *model.MediaSettings
	if in.ParticipantToken != "" {
		c, err := s.tokens.Verify(in.ParticipantToken)
		if err != nil || c.SessionID != sess.ID || c.ProjectID != in.ProjectID {
			return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
		}
		if p, err = s.ParticipantInSession(ctx, sess.ID, c.ParticipantID); err != nil {
			return nil, mediaerr.New(mediaerr.CodeUnauthorized, "invalid participant token")
		}
		if in.UserID != nil && (p.UserID == nil || *p.UserID != *in.UserID) {
			return nil, mediaerr.New(mediaerr.CodeParticipantMismatch, "participant token belongs to a different user")
		}
		if sess.Status.IsTerminal() {
			return nil, mediaerr.ErrSessionEnded
		}
		if !sess.Status.AcceptsConnections() {
			return nil, mediaerr.New(mediaerr.CodeInvalidState, "session has not started yet")
		}
		if err := s.checkNotRemoved(ctx, s.store, sess, p); err != nil {
			return nil, err
		}
		if p.Status == model.ParticipantStatusWaiting {
			return nil, mediaerr.New(mediaerr.CodeNotAdmitted, "waiting for a host to admit you")
		}
		if st, err = s.Settings(ctx, in.ProjectID); err != nil {
			return nil, err
		}
		if !st.Enabled || !st.WebRTCEnabled {
			return nil, mediaerr.New(mediaerr.CodeDisabled, "media is disabled for this project")
		}
		token = in.ParticipantToken
	} else {
		res, err := s.Join(ctx, in.ProjectID, sess, JoinInput{UserID: in.UserID, DisplayName: in.DisplayName, Client: in.Client})
		if err != nil {
			return nil, err
		}
		if res.Waiting {
			return nil, mediaerr.New(mediaerr.CodeWaitingRoomRequired,
				"this session has a waiting room: call POST /sessions/:id/join and connect with the participant_token once admitted")
		}
		p, token, st, sess = res.Participant, res.Token, res.Settings, res.Session
	}

	// Breakout routing.
	a, err := s.store.ActiveAssignment(ctx, sess.ID, p.ID)
	if err != nil {
		return nil, internal(err, "load breakout assignment")
	}
	privileged := IsPrivileged(sess, p)
	room := engine.RoomKey{SessionID: sess.ID, BreakoutID: in.BreakoutID}
	switch {
	case a != nil && in.BreakoutID != a.BreakoutRoomID && !privileged:
		return nil, mediaerr.New(mediaerr.CodeInBreakout, "you are assigned to breakout room "+a.BreakoutRoomID.String())
	case in.BreakoutID != uuid.Nil:
		br, err := s.store.GetBreakoutRoom(ctx, sess.ID, in.BreakoutID)
		if err != nil || br.Status != model.BreakoutRoomStatusOpen {
			return nil, mediaerr.ErrBreakoutNotFound
		}
		if a == nil && !privileged {
			return nil, mediaerr.New(mediaerr.CodeInBreakout, "you are not assigned to this breakout room")
		}
	}

	// Capacity & publish policy. Seats are counted and reserved under connMu
	// so concurrent connects cannot overshoot max_participants /
	// max_publishers (SFU state is per process; see contract §1).
	if in.Role == engine.RolePublisher && !MayPublish(sess, p) {
		return nil, mediaerr.New(mediaerr.CodePublishNotAllowed, "you are not allowed to publish in this session")
	}
	epoch, err := s.localEpoch(ctx, sess.ID)
	if err != nil {
		return nil, err
	}
	seatLimit := capOf(sess.MaxParticipants, st.MaxParticipantsPerSession)
	pubLimit := capOf(sess.MaxPublishers, st.MaxPublishersPerSession)
	now := time.Now()
	s.connMu.Lock()
	if s.Clustered() {
		if v, ok := s.owned.Load(sess.ID); !ok || v != epoch || s.stopping.Load() {
			s.connMu.Unlock()
			return nil, mediaerr.New(mediaerr.CodeConflict, "room ownership changed")
		}
	}
	cs := s.conns[p.ID]
	hasSeat := cs != nil && cs.occupiesSeat(now)
	hasPub := cs != nil && cs.occupiesPublisherSlot(now)
	seats, pubs := s.sessionLoadLocked(sess.ID, now)
	if !privileged {
		if !hasSeat && seatLimit > 0 && seats >= seatLimit {
			s.connMu.Unlock()
			return nil, mediaerr.New(mediaerr.CodeSessionFull, "the session is full")
		}
		if in.Role == engine.RolePublisher && !hasPub && pubLimit > 0 && pubs >= pubLimit {
			s.connMu.Unlock()
			return nil, mediaerr.New(mediaerr.CodeSessionFull, "the maximum number of publishers is reached")
		}
	}
	if cs == nil {
		cs = &connState{sessionID: sess.ID, epoch: epoch}
		s.conns[p.ID] = cs
	}
	cs.reservedUntil = now.Add(reservationTTL)
	if in.Role == engine.RolePublisher {
		cs.pubReservedUntil = now.Add(reservationTTL)
	}
	s.connMu.Unlock()
	timeout := time.Duration(st.ConnectionTimeoutSec) * time.Second
	if timeout < 15*time.Second {
		timeout = 15 * time.Second
	}
	return &ConnectPlan{Epoch: epoch, Session: sess, Participant: p, Token: token, Room: room, ICE: iceConfig(st),
		Constraints: mediaConstraints(st), IdleTimeout: timeout}, nil
}

func capOf(sessionCap, projectCap int) int {
	switch {
	case sessionCap > 0 && projectCap > 0:
		if sessionCap < projectCap {
			return sessionCap
		}
		return projectCap
	case sessionCap > 0:
		return sessionCap
	default:
		return projectCap
	}
}

// ConnectionOpened registers a live signaling connection (after upgrade).
//
// It re-reads the session and participant: a kick/ban/end that landed between
// PrepareConnection and the upgrade refuses the connection (returned error
// code is sent to the client as a `disconnect` frame).
func (s *MediaServices) ConnectionOpened(ctx context.Context, plan *ConnectPlan, role string) error {
	fresh, err := s.store.GetSession(ctx, plan.Session.ID)
	if err != nil {
		return mediaerr.ErrSessionNotFound
	}
	if !fresh.Status.AcceptsConnections() {
		return mediaerr.ErrSessionEnded
	}
	fp, err := s.store.GetParticipantInSession(ctx, plan.Session.ID, plan.Participant.ID)
	if err != nil {
		return mediaerr.ErrParticipantNotFound
	}
	if err := s.checkNotRemoved(ctx, s.store, fresh, fp); err != nil {
		return err
	}
	if fp.Status == model.ParticipantStatusWaiting {
		return mediaerr.New(mediaerr.CodeNotAdmitted, "waiting for admission")
	}
	if role == engine.RolePublisher && !MayPublish(fresh, fp) {
		return mediaerr.New(mediaerr.CodePublishNotAllowed, "publishing permission changed")
	}
	if s.Clustered() && !s.store.OwnsPlacement(ctx, fresh.ID, s.node, plan.Epoch) {
		return mediaerr.New(mediaerr.CodeConflict, "room ownership changed")
	}
	if !IsPrivileged(fresh, fp) {
		assignment, e := s.store.ActiveAssignment(ctx, fresh.ID, fp.ID)
		if e != nil {
			return internal(e, "recheck room assignment")
		}
		actual := uuid.Nil
		if assignment != nil {
			actual = assignment.BreakoutRoomID
		}
		if actual != plan.Room.BreakoutID {
			return mediaerr.New(mediaerr.CodeInBreakout, "room assignment changed")
		}
	}
	plan.Session, plan.Participant = fresh, fp
	sess, p := plan.Session, plan.Participant
	s.connMu.Lock()
	if s.Clustered() {
		if v, ok := s.owned.Load(sess.ID); !ok || v != plan.Epoch || s.stopping.Load() {
			s.connMu.Unlock()
			return mediaerr.New(mediaerr.CodeConflict, "room ownership changed")
		}
	}
	cs := s.conns[p.ID]
	if cs == nil {
		cs = &connState{sessionID: sess.ID}
		s.conns[p.ID] = cs
	}
	if cs.leaveTimer != nil {
		cs.leaveTimer.Stop()
		cs.leaveTimer = nil
	}
	first := cs.total == 0
	wasPending := cs.pendingLeave
	cs.pendingLeave = false
	cs.reservedUntil = time.Time{}
	cs.epoch = plan.Epoch
	cs.total++
	if role == engine.RolePublisher {
		cs.publishers++
		cs.pubReservedUntil = time.Time{}
	}
	s.connMu.Unlock()

	s.sfu.SetPolicy(sess.ID, p.ID, MediaPolicy(sess, p))

	joined := model.ParticipantStatusJoined
	rl := model.ParticipantRole(role)
	u := repository.ParticipantUpdate{Status: &joined, ConnectionState: strPtr("connected"), Role: &rl}
	if role == engine.RolePublisher {
		u.IsPublisher = boolPtr(true)
	}
	wasConnected := p.Status == model.ParticipantStatusJoined || wasPending
	if first && !wasConnected {
		now := s.now()
		u.JoinedAt = &now
		u.ClearLeftAt = true
		if p.LeftAt != nil {
			u.IncReconnect = true
		}
	}
	updated, err := s.store.UpdateConnection(ctx, sess.ID, p.ID, s.node, plan.Epoch, u)
	if err != nil {
		slog.Error("media: connection open — update participant failed", "participant_id", p.ID, "error", err)
		s.ConnectionClosed(sess.ID, p.ID, role, "MEDIA_OWNER_CHANGED", plan.Epoch)
		return mediaerr.New(mediaerr.CodeConflict, "connection could not be registered")
	}
	plan.Participant = updated
	if !first || wasConnected {
		return nil
	}
	rejoin := p.LeftAt != nil
	s.usage(sess.ProjectID, repository.UsageParticipants, 1)
	if role == engine.RolePublisher {
		s.usage(sess.ProjectID, repository.UsagePublishers, 1)
	}
	go func() {
		ctx := bg()
		connected, _ := s.store.CountParticipants(ctx, sess.ID, model.ParticipantStatusJoined)
		pubs := s.sfu.SessionPublisherParticipants(sess.ID)
		warn("BumpSessionCounters", s.store.BumpSessionCounters(ctx, sess.ID, !rejoin, connected, pubs))
		warn("RatchetPeaks", s.store.RatchetPeaks(ctx, sess.ProjectID, connected, pubs))
	}()
	if sess.AttendanceEnabled {
		ev := model.AttendanceEventJoined
		if rejoin {
			ev = model.AttendanceEventRejoined
		}
		warn("AddAttendance", s.store.AddAttendance(ctx, sess.ID, sess.ProjectID, p.ID, p.UserID, ev, nil))
		s.emit(sess.ProjectID, sess.ID, EvAttendanceJoined, map[string]interface{}{"participant_id": p.ID, "event": ev})
	}
	warn("TouchSession", s.store.TouchSession(ctx, sess.ID))
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, sess.ID, sess.ProjectID, &p.ID, model.SessionEventParticipantJoined, map[string]string{"role": role}))
	s.emitParticipant(sess, updated, EvParticipantJoined, nil, map[string]interface{}{"rejoin": rejoin})
	if rejoin {
		s.emitParticipant(sess, updated, EvParticipantReconnected, nil, map[string]interface{}{"reconnect_count": updated.ReconnectCount})
	}
	if sess.VoiceRoom {
		s.emitParticipant(sess, updated, EvVoiceJoined, nil, map[string]interface{}{"voice_role": updated.VoiceRole})
	}
	if IsPrivileged(sess, updated) {
		s.afterPrivilegedPresent(ctx, sess)
	}
	return nil
}

// LeaveGrace is how long a participant whose last connection dropped stays
// `joined` awaiting reconnection before the leave is recorded.
var LeaveGrace = 10 * time.Second

// ConnectionClosed unregisters a signaling connection. serverCode is the
// server-initiated close code ("" when the client closed).
func (s *MediaServices) ConnectionClosed(sessionID, participantID uuid.UUID, role, serverCode string, openedEpoch int64) {
	s.connMu.Lock()
	cs := s.conns[participantID]
	if cs == nil || cs.sessionID != sessionID || cs.epoch != openedEpoch || cs.total < 1 {
		s.connMu.Unlock()
		return
	}
	cs.total--
	if role == engine.RolePublisher {
		cs.publishers--
	}
	total, pubs := cs.total, cs.publishers
	epoch := cs.epoch
	if serverCode == "MEDIA_OWNER_CHANGED" {
		if total <= 0 {
			delete(s.conns, participantID)
		}
		s.connMu.Unlock()
		return
	}
	grace := LeaveGrace
	switch serverCode {
	case "MEDIA_BREAKOUT_MOVED", "MEDIA_BREAKOUT_CLOSED":
		grace = 60 * time.Second
	case "MEDIA_KICKED", "MEDIA_BANNED", "MEDIA_SESSION_ENDED", "MEDIA_LEFT":
		grace = 0
	}
	if total <= 0 {
		delete(s.conns, participantID)
		if grace > 0 {
			ncs := &connState{sessionID: sessionID, pendingLeave: true, epoch: epoch}
			ncs.leaveTimer = time.AfterFunc(grace, func() {
				s.connMu.Lock()
				cur := s.conns[participantID]
				if cur != ncs || cur.total > 0 {
					s.connMu.Unlock()
					return
				}
				delete(s.conns, participantID)
				s.connMu.Unlock()
				s.recordLeave(bg(), sessionID, participantID, "network", epoch)
			})
			s.conns[participantID] = ncs
		}
	}
	s.connMu.Unlock()

	if total > 0 {
		if pubs <= 0 && role == engine.RolePublisher {
			if _, err := s.store.UpdateConnection(bg(), sessionID, participantID, s.node, epoch, repository.ParticipantUpdate{IsPublisher: boolPtr(false)}); err != nil {
				warn("UpdateParticipant", err)
			}
		}
		return
	}
	if grace == 0 {
		reason := "left"
		switch serverCode {
		case "MEDIA_KICKED":
			reason = "kicked"
		case "MEDIA_BANNED":
			reason = "banned"
		case "MEDIA_SESSION_ENDED":
			reason = "session_ended"
		}
		s.recordLeave(bg(), sessionID, participantID, reason, epoch)
	}
}

// recordLeave finalises a participant's departure.
func (s *MediaServices) recordLeave(ctx context.Context, sessionID, participantID uuid.UUID, reason string, epoch ...int64) {
	sess, err := s.store.GetSession(ctx, sessionID)
	if err != nil {
		return
	}
	p, err := s.store.GetParticipantInSession(ctx, sessionID, participantID)
	if err != nil || p.ConnectionState == "disconnected" {
		return // unknown, or this departure was already recorded
	}
	now := s.now()
	dur := 0
	if p.ConnectionState == "connected" {
		dur = max(0, int(now.Sub(p.JoinedAt).Seconds()))
	}
	u := repository.ParticipantUpdate{
		IsPublisher: boolPtr(false), ConnectionState: strPtr("disconnected"), LeftAt: &now,
		AddDurationSec: &dur, DisconnectReason: &reason,
		CameraEnabled: boolPtr(false), MicrophoneEnabled: boolPtr(false), ScreenShareActive: boolPtr(false),
		IsSpeaking: boolPtr(false),
	}
	if !p.Status.IsRemoved() {
		left := model.ParticipantStatusLeft
		u.Status = &left
	}
	node := uuid.Nil
	var ownerEpoch int64
	if len(epoch) > 0 {
		node = s.node
		ownerEpoch = epoch[0]
	}
	updated, err := s.store.FinishStay(ctx, p, node, ownerEpoch, u)
	if err != nil {
		return
	}
	s.stopSpeaking(ctx, sess, p)

	// Every connected stay produced an attendance "joined" row; close it with
	// a matching row even when the stay was shorter than a second.
	if sess.AttendanceEnabled && p.ConnectionState == "connected" {
		ev := model.AttendanceEventLeft
		switch reason {
		case "kicked", "banned":
			ev = model.AttendanceEventKicked
		case "network":
			ev = model.AttendanceEventTimeout
		}
		warn("AddAttendance", s.store.AddAttendance(ctx, sessionID, sess.ProjectID, participantID, p.UserID, ev, &dur))
		s.emit(sess.ProjectID, sessionID, EvAttendanceLeft, map[string]interface{}{"participant_id": participantID, "event": ev, "duration_sec": dur})
	}
	warn("AddSessionEvent", s.store.AddSessionEvent(ctx, sessionID, sess.ProjectID, &participantID, model.SessionEventParticipantLeft, map[string]string{"reason": reason}))
	s.emitParticipant(sess, updated, EvParticipantLeft, nil, map[string]interface{}{"duration_sec": dur, "reason": reason})
	// Only a departure of a CONNECTED participant can empty the room or
	// remove the last host; a never-connected (ready/waiting) row cannot.
	if p.ConnectionState == "connected" {
		s.afterLeave(ctx, sessionID)
	}
}

// Leave records an explicit, immediate leave (the SDK's leave()).
func (s *MediaServices) Leave(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant) error {
	n := s.sfu.DisconnectParticipant(sess.ID, p.ID, "MEDIA_LEFT", "left the session")
	if n == 0 {
		s.connMu.Lock()
		if cs := s.conns[p.ID]; cs != nil && cs.leaveTimer != nil {
			cs.leaveTimer.Stop()
			delete(s.conns, p.ID)
		}
		s.connMu.Unlock()
		if p.Status == model.ParticipantStatusJoined || p.Status == model.ParticipantStatusReady || p.Status == model.ParticipantStatusWaiting {
			s.recordLeave(ctx, sess.ID, p.ID, "left")
		}
	}
	return nil
}

// ── Reads ─────────────────────────────────────────────────────────────────────

// ListParticipants lists a session's participants (identity-enriched).
func (s *MediaServices) ListParticipants(ctx context.Context, sessionID uuid.UUID, f repository.ParticipantFilter, limit, offset int) ([]model.LiveParticipant, int64, error) {
	out, total, err := s.store.ListSessionParticipants(ctx, sessionID, f, limit, offset)
	if err != nil {
		return nil, 0, internal(err, "list participants")
	}
	s.enrichMany(ctx, out)
	return out, total, nil
}

// ListProjectParticipants lists participants across a project.
func (s *MediaServices) ListProjectParticipants(ctx context.Context, projectID uuid.UUID, f repository.ParticipantFilter, limit, offset int) ([]model.LiveParticipant, int64, error) {
	out, total, err := s.store.ListProjectParticipants(ctx, projectID, f, limit, offset)
	if err != nil {
		return nil, 0, internal(err, "list participants")
	}
	s.enrichMany(ctx, out)
	return out, total, nil
}

// ParticipantDetail returns a participant of a project plus its tracks.
func (s *MediaServices) ParticipantDetail(ctx context.Context, projectID, participantID uuid.UUID) (*model.LiveParticipant, []model.LiveTrack, *model.LiveSession, error) {
	p, err := s.store.GetParticipantInProject(ctx, projectID, participantID)
	if err == repository.ErrNotFound {
		return nil, nil, nil, mediaerr.ErrParticipantNotFound
	}
	if err != nil {
		return nil, nil, nil, internal(err, "load participant")
	}
	sess, err := s.store.GetSession(ctx, p.SessionID)
	if err != nil {
		return nil, nil, nil, internal(err, "load session")
	}
	tracks, err := s.store.ListParticipantTracks(ctx, p.ID)
	if err != nil {
		return nil, nil, nil, internal(err, "load tracks")
	}
	s.enrichOne(ctx, p)
	return p, tracks, sess, nil
}

// ActiveSpeakers returns speaking / camera-on participants.
func (s *MediaServices) ActiveSpeakers(ctx context.Context, sessionID uuid.UUID) ([]model.LiveParticipant, error) {
	out, err := s.store.ListActiveSpeakers(ctx, sessionID)
	if err != nil {
		return nil, internal(err, "list speakers")
	}
	s.enrichMany(ctx, out)
	return out, nil
}

// Timeline returns a session's timeline.
func (s *MediaServices) Timeline(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.LiveSessionEvent, int64, error) {
	out, total, err := s.store.ListSessionEvents(ctx, sessionID, limit, offset)
	return out, total, internal(err, "load timeline")
}

// Tracks returns a session's tracks.
func (s *MediaServices) Tracks(ctx context.Context, sessionID uuid.UUID, limit, offset int) ([]model.LiveTrack, int64, error) {
	out, total, err := s.store.ListSessionTracks(ctx, sessionID, limit, offset)
	return out, total, internal(err, "load tracks")
}

// ── Media state & telemetry ───────────────────────────────────────────────────

// UpdateMediaState applies the participant's self-reported media state.
func (s *MediaServices) UpdateMediaState(ctx context.Context, sess *model.LiveSession, p *model.LiveParticipant, req *dto.MediaStateRequest) (*model.LiveParticipant, error) {
	if req.CameraEnabled == nil && req.MicrophoneEnabled == nil && req.ScreenShareActive == nil {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "at least one of camera_enabled, microphone_enabled, screen_share_active is required")
	}
	if sess.Status.IsTerminal() {
		return nil, mediaerr.ErrSessionEnded
	}
	if p.Status.IsRemoved() {
		return nil, mediaerr.New(mediaerr.CodeKicked, "you were removed from this session")
	}
	check := func(v *bool, source string) error {
		if v != nil && *v {
			if why := CanSelfEnable(sess, p, source); why != "" {
				return mediaerr.New(mediaerr.CodeForbidden, why)
			}
		}
		return nil
	}
	if err := check(req.MicrophoneEnabled, engine.SourceMicrophone); err != nil {
		return nil, err
	}
	if err := check(req.CameraEnabled, engine.SourceCamera); err != nil {
		return nil, err
	}
	if err := check(req.ScreenShareActive, engine.SourceScreen); err != nil {
		return nil, err
	}
	u := repository.ParticipantUpdate{CameraEnabled: req.CameraEnabled, MicrophoneEnabled: req.MicrophoneEnabled, ScreenShareActive: req.ScreenShareActive}
	selfUnmute := req.MicrophoneEnabled != nil && *req.MicrophoneEnabled && p.IsMuted
	if selfUnmute {
		u.IsMuted = boolPtr(false)
	}
	if req.ScreenShareActive != nil && *req.ScreenShareActive && !p.ScreenShareActive {
		u.ScreenStartedAt = timePtr(s.now())
	}
	updated, err := s.store.UpdateParticipant(ctx, sess.ID, p.ID, u)
	if err != nil {
		return nil, internal(err, "update media state")
	}
	s.sfu.SetPolicy(sess.ID, p.ID, MediaPolicy(sess, updated))
	s.emitParticipant(sess, updated, EvParticipantMediaState, nil, nil)
	if selfUnmute {
		s.emitParticipant(sess, updated, EvUnmuted, nil, map[string]interface{}{"self": true})
	}
	return updated, nil
}

// UpdateTelemetry stores client-reported WebRTC stats. Returns (nil, nil)
// when analytics are disabled for the project (accepted, not stored).
func (s *MediaServices) UpdateTelemetry(ctx context.Context, p *model.LiveParticipant, req *dto.TelemetryRequest) (*model.LiveParticipant, error) {
	st, err := s.Settings(ctx, p.ProjectID)
	if err != nil {
		return nil, err
	}
	if !st.AnalyticsEnabled {
		return nil, nil
	}
	if req.PacketLossPct != nil && (*req.PacketLossPct < 0 || *req.PacketLossPct > 100) {
		return nil, mediaerr.New(mediaerr.CodeValidationFailed, "packet_loss_pct must be between 0 and 100")
	}
	for _, v := range []*int{req.RttMs, req.BitrateKbps} {
		if v != nil && *v < 0 {
			return nil, mediaerr.New(mediaerr.CodeValidationFailed, "numeric telemetry values must be >= 0")
		}
	}
	rtt, loss, jitter := req.RttMs, req.PacketLossPct, req.JitterMs
	if rtt == nil {
		rtt = p.RttMs
	}
	if loss == nil {
		loss = p.PacketLossPct
	}
	if jitter == nil {
		jitter = p.JitterMs
	}
	t := repository.Telemetry{BitrateKbps: req.BitrateKbps, PacketLossPct: req.PacketLossPct, RttMs: req.RttMs,
		JitterMs: req.JitterMs, NetworkType: req.NetworkType, ICEState: req.ICEState, DTLSState: req.DTLSState}
	if req.RttMs != nil || req.PacketLossPct != nil || req.JitterMs != nil {
		score, q := ComputeQuality(rtt, loss, jitter)
		t.ConnectionScore, t.NetworkQuality = &score, &q
	}
	if err := s.store.UpdateTelemetry(ctx, p.ID, t); err != nil {
		return nil, internal(err, "update telemetry")
	}
	if req.ICEState != nil {
		wasDown := p.ICEState != nil && isICEDown(*p.ICEState)
		nowDown := isICEDown(*req.ICEState)
		switch {
		case !wasDown && nowDown:
			warn("AddSessionEvent", s.store.AddSessionEvent(ctx, p.SessionID, p.ProjectID, &p.ID, model.SessionEventConnectionLost, nil))
		case wasDown && *req.ICEState == "connected":
			warn("AddSessionEvent", s.store.AddSessionEvent(ctx, p.SessionID, p.ProjectID, &p.ID, model.SessionEventConnectionRecovered, nil))
		}
	}
	out, err := s.store.GetParticipant(ctx, p.ID)
	return out, internal(err, "reload participant")
}

func isICEDown(s string) bool { return s == "failed" || s == "disconnected" }

// ComputeQuality derives a 0-100 score and label from RTT, loss and jitter.
//
//	RTT penalty (max 40):    ≤50→0   ≤100→10  ≤200→25  >200→40
//	Loss penalty (max 40):   ≤0.5%→0 ≤2%→10   ≤5%→25   >5%→40
//	Jitter penalty (max 20): ≤10ms→0 ≤30ms→7  ≤60ms→14 >60ms→20
//	label: ≥80 excellent, ≥60 good, ≥40 fair, else poor
func ComputeQuality(rttMs *int, lossPct *float64, jitterMs *float64) (int, string) {
	score := 100
	if rttMs != nil {
		switch r := *rttMs; {
		case r > 200:
			score -= 40
		case r > 100:
			score -= 25
		case r > 50:
			score -= 10
		}
	}
	if lossPct != nil {
		switch l := *lossPct; {
		case l > 5:
			score -= 40
		case l > 2:
			score -= 25
		case l > 0.5:
			score -= 10
		}
	}
	if jitterMs != nil {
		switch j := *jitterMs; {
		case j > 60:
			score -= 20
		case j > 30:
			score -= 14
		case j > 10:
			score -= 7
		}
	}
	if score < 0 {
		score = 0
	}
	switch {
	case score >= 80:
		return score, "excellent"
	case score >= 60:
		return score, "good"
	case score >= 40:
		return score, "fair"
	}
	return score, "poor"
}

func parseUA(s string) (browser, version, os, device string) {
	if s == "" {
		return
	}
	info := ua.Parse(s)
	return info.Browser, info.BrowserVersion, info.OS, info.DeviceType
}

// ObserveTransport is invoked only after an authenticated signaling ping.
func (s *MediaServices) ObserveTransport(plan *ConnectPlan) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	p := plan.Participant
	warn("observe transport", s.store.ObserveTransport(ctx, p.SessionID, p.ID, p.JoinedAt, s.node, plan.Epoch))
}
