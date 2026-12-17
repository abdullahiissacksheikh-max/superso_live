package api

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"superso.io/core/internal/middleware"
	apiKeyRepo "superso.io/core/internal/modules/apikey/repository"
	extMiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/media/service"
	projectRepo "superso.io/core/internal/modules/project/repository"
)

// RegisterAdminRoutes mounts the Admin API under
// /api/v1/projects/:projectId/media (dashboard JWT + project ownership).
func RegisterAdminRoutes(api fiber.Router, svcs *service.MediaServices, projects projectRepo.ProjectRepository, secret string) {
	h := NewHandlers(svcs, secret)
	m := api.Group("/projects/:projectId/media", middleware.JWTProtected(secret), adminProject(projects))
	register(m, h, svcs, nil, true)
}

// RegisterSDKRoutes mounts the SDK API under /v1/media (API key + optional
// end-user JWT + participant tokens) and the signaling WebSocket.
func RegisterSDKRoutes(app *fiber.App, svcs *service.MediaServices, keys apiKeyRepo.APIKeyRepository, secret string) {
	h := NewHandlers(svcs, secret)
	read := extMiddleware.APIKeyMiddleware(keys, "read")
	// WebSocket signaling: registered on the app so the upgrade sees the raw ctx.
	app.Get("/v1/media/signal", read, h.SignalUpgrade, websocket.New(h.SignalHandle))

	scopes := &sdkScopes{
		read:   []fiber.Handler{extMiddleware.APIKeyMiddleware(keys, "read"), sdkProject(secret)},
		write:  []fiber.Handler{extMiddleware.APIKeyMiddleware(keys, "write"), sdkProject(secret)},
		delete: []fiber.Handler{extMiddleware.APIKeyMiddleware(keys, "delete"), sdkProject(secret)},
	}
	m := app.Group("/v1/media")
	register(m, h, svcs, scopes, false)

	// F12 — internal webhook routes (no SDK auth — secret header only)
	app.Post("/internal/rtmp/authorize", h.RtmpAuthorize)
	app.Post("/internal/rtmp/webhook", h.RtmpWebhook)
	app.Post("/internal/sip/webhook", h.SipWebhook)
	app.Post("/internal/sip/africastalking/webhook", h.AfricasTalkingSipWebhook)
}

// sdkScopes are the API-key chains of the SDK router (nil on the admin router).
type sdkScopes struct{ read, write, delete []fiber.Handler }

// register declares every route once for both routers. On the admin router
// scope/user/host/self middlewares collapse to "admin acts as owner".
func register(m fiber.Router, h *Handlers, svcs *service.MediaServices, k *sdkScopes, admin bool) {
	R := func(hs ...fiber.Handler) []fiber.Handler { // read key
		if k == nil {
			return hs
		}
		return append(append([]fiber.Handler{}, k.read...), hs...)
	}
	W := func(hs ...fiber.Handler) []fiber.Handler { // write key
		if k == nil {
			return hs
		}
		return append(append([]fiber.Handler{}, k.write...), hs...)
	}
	D := func(hs ...fiber.Handler) []fiber.Handler { // delete (server) key
		if k == nil {
			return hs
		}
		return append(append([]fiber.Handler{}, k.delete...), hs...)
	}
	S := sessionScope(svcs, "sessionId", false)
	V := sessionScope(svcs, "roomId", true)
	P := participantScope(svcs)
	U := requireUser()
	H := requireHost(svcs)
	SELF := requireSelf(svcs)
	SOH := requireSelfOrHost(svcs)
	HS := requireHostOrServer(svcs)

	// Project-level
	m.Get("/overview", R(h.Overview)...)
	m.Get("/usage", R(h.Usage)...)
	m.Get("/capabilities", R(h.Capabilities)...) // F04 — SFU capability discovery
	m.Get("/settings", R(h.GetSettings)...)
	m.Put("/settings", D(h.UpdateSettings)...)
	m.Get("/regions", R(h.ListRegions)...) // F11 — read-only via SDK key
	if admin {
		m.Get("/audit", h.AuditLogs)
		m.Get("/events", h.EventStream)
		m.Get("/sessions/:sessionId/events", S, h.EventStream)
	}
	m.Get("/participants", R(h.ListProjectParticipants)...)
	m.Get("/participants/:participantId", R(h.ParticipantDetail)...)
	m.Patch("/participants/:participantId/telemetry", W(h.Telemetry)...)

	// Sessions
	m.Get("/sessions", R(h.ListSessions)...)
	m.Post("/sessions", W(h.CreateSession)...)
	m.Get("/sessions/by-join-token", R(h.SessionByJoinToken)...)
	m.Get("/sessions/:sessionId", R(S, h.GetSession)...)
	m.Patch("/sessions/:sessionId", W(S, U, H, h.UpdateSession)...)
	m.Post("/sessions/:sessionId/start", W(S, h.StartSession)...)
	m.Post("/sessions/:sessionId/end", W(S, U, H, h.EndSession)...)
	m.Delete("/sessions/:sessionId", W(S, U, H, h.CancelSession)...)
	if admin {
		m.Post("/sessions/:sessionId/archive", S, h.ArchiveSession)
		m.Delete("/sessions/:sessionId/purge", S, h.PurgeSession)
	}
	m.Post("/sessions/:sessionId/join", W(S, h.Join)...)
	m.Get("/sessions/:sessionId/participants", R(S, h.ListSessionParticipants)...)
	m.Get("/sessions/:sessionId/speakers", R(S, h.ActiveSpeakers)...)
	m.Get("/sessions/:sessionId/timeline", R(S, h.Timeline)...)
	m.Get("/sessions/:sessionId/tracks", R(S, h.Tracks)...)
	m.Get("/sessions/:sessionId/permission-requests", R(S, U, H, h.PendingRequests)...)
	m.Get("/sessions/:sessionId/permission-audit", R(S, U, H, h.PermissionAudit)...)

	// Waiting room (literal paths before :entryId)
	m.Get("/sessions/:sessionId/waiting-room/queue", R(S, U, H, h.WaitingQueue)...)
	m.Post("/sessions/:sessionId/waiting-room/admit-all", W(S, U, H, h.AdmitAll)...)
	m.Get("/sessions/:sessionId/waiting-room/:entryId", R(S, h.WaitingEntry)...)
	m.Post("/sessions/:sessionId/waiting-room/:entryId/admit", W(S, U, H, h.DecideWaiting(service.WaitingAdmit))...)
	m.Post("/sessions/:sessionId/waiting-room/:entryId/reject", W(S, U, H, h.DecideWaiting(service.WaitingReject))...)
	m.Post("/sessions/:sessionId/waiting-room/:entryId/ban", W(S, U, H, h.DecideWaiting(service.WaitingBan))...)

	// Breakout rooms (literal paths before :roomId)
	m.Get("/sessions/:sessionId/breakout-rooms", R(S, h.ListBreakoutRooms)...)
	m.Post("/sessions/:sessionId/breakout-rooms", W(S, U, H, h.CreateBreakoutRoom)...)
	m.Post("/sessions/:sessionId/breakout-rooms/close-all", W(S, U, H, h.CloseAllBreakoutRooms)...)
	m.Post("/sessions/:sessionId/breakout-rooms/participants/:participantId/return", W(S, U, H, P, h.ReturnFromBreakout)...)
	m.Get("/sessions/:sessionId/breakout-rooms/:roomId", R(S, h.GetBreakoutRoom)...)
	m.Patch("/sessions/:sessionId/breakout-rooms/:roomId", W(S, U, H, h.RenameBreakoutRoom)...)
	m.Post("/sessions/:sessionId/breakout-rooms/:roomId/close", W(S, U, H, h.CloseBreakoutRoom)...)
	m.Delete("/sessions/:sessionId/breakout-rooms/:roomId", W(S, U, H, h.DeleteBreakoutRoom)...)
	m.Post("/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move", W(S, U, H, P, h.MoveToBreakout)...)

	// Attendance & speaker queue (literal paths before params)
	m.Get("/sessions/:sessionId/attendance", R(S, U, H, h.AttendanceSummary)...)
	m.Get("/sessions/:sessionId/attendance/events", R(S, U, H, h.AttendanceEvents)...)
	m.Get("/sessions/:sessionId/speaker-queue", R(S, h.SpeakerQueue)...)
	m.Post("/sessions/:sessionId/speaker-queue", W(S, h.JoinSpeakerQueue)...)
	m.Post("/sessions/:sessionId/speaker-queue/promote", W(S, U, H, h.PromoteSpeaker)...)
	m.Post("/sessions/:sessionId/speaker-queue/entries/:entryId/end", W(S, U, H, h.EndSpeakerTurn(false))...)
	m.Delete("/sessions/:sessionId/speaker-queue/entries/:entryId", W(S, U, H, h.EndSpeakerTurn(true))...)
	m.Patch("/sessions/:sessionId/speaker-queue/entries/:entryId/priority", W(S, U, H, h.SpeakerPriority)...)
	m.Delete("/sessions/:sessionId/speaker-queue/:participantId", W(S, P, SOH, h.LeaveSpeakerQueue)...)

	// Participant-scoped
	pp := "/sessions/:sessionId/participants/:participantId"
	m.Get(pp, R(S, P, h.GetSessionParticipant)...)
	m.Post(pp+"/leave", W(S, P, SELF, h.Leave)...)
	m.Patch(pp+"/media-state", W(S, P, SELF, h.MediaState)...)
	for _, a := range service.SelfActions {
		m.Post(pp+"/"+a, W(S, P, SELF, h.Self(a))...)
	}
	for _, a := range service.ModerationActions {
		m.Post(pp+"/"+a, W(S, U, H, P, h.Moderate(a))...)
	}

	// F08 — Nodes and placement (admin-only for node management; session placement on both)
	if admin {
		// Nodes are shared by every project, so only the platform owner sees them.
		m.Get("/nodes", middleware.SuperAdminOnly, h.ListNodes)
		m.Post("/nodes/heartbeat", middleware.SuperAdminOnly, h.NodeHeartbeat)
		m.Post("/nodes/:nodeId/drain", middleware.SuperAdminOnly, h.DrainNode)
		m.Get("/nodes/stats", middleware.SuperAdminOnly, h.PlacementStats)
	}
	m.Get("/sessions/:sessionId/placement", R(S, h.GetSessionPlacement)...)

	// F11 — Regional scaling (GET shared; write/delete admin-only)
	if admin {
		m.Put("/regions", h.UpsertRegion)
		m.Delete("/regions/:regionId", h.DeleteRegion)
	}

	// F09 — Recording consent
	m.Put("/sessions/:sessionId/consent", W(S, h.SetConsent)...)
	m.Get("/sessions/:sessionId/consent", R(S, h.GetConsent)...)

	// F09 — Server-side recording of consenting participants
	m.Post("/sessions/:sessionId/recording/start", W(S, HS, h.StartRecording)...)
	m.Post("/sessions/:sessionId/recording/pause", W(S, HS, h.PauseRecording)...)
	m.Post("/sessions/:sessionId/recording/resume", W(S, HS, h.ResumeRecording)...)
	m.Post("/sessions/:sessionId/recording/stop", W(S, HS, h.StopRecording)...)
	m.Get("/sessions/:sessionId/recording", R(S, h.RecordingStatus)...)

	// F09 — Processing jobs
	m.Post("/sessions/:sessionId/jobs", W(S, HS, h.CreateJob)...)
	m.Get("/sessions/:sessionId/jobs", R(S, h.ListJobs)...)
	m.Get("/sessions/:sessionId/jobs/:jobId", R(S, h.GetJob)...)
	m.Post("/sessions/:sessionId/jobs/:jobId/cancel", W(S, HS, h.CancelJob)...)
	m.Delete("/sessions/:sessionId/jobs/:jobId", D(S, h.DeleteJob)...)

	// F09 — Worker endpoints (server-key required, admin equivalent on admin router)
	m.Post("/worker/claim", D(h.WorkerClaim)...)
	m.Post("/worker/jobs/:jobId/start", D(h.WorkerStart)...)
	m.Post("/worker/jobs/:jobId/finish", D(h.WorkerFinish)...)
	m.Post("/worker/jobs/:jobId/fail", D(h.WorkerFail)...)

	// F10 — Viewer leases
	m.Post("/sessions/:sessionId/leases", W(S, h.IssueViewerLease)...)
	m.Post("/leases/:leaseToken/renew", W(h.RenewViewerLease)...)
	m.Post("/leases/:leaseToken/revoke", W(h.RevokeViewerLease)...)
	// DeliverStream validates a lease and redirects to the CDN content.
	// Clients must use this endpoint; raw CDN origin URLs are not exposed.
	m.Get("/leases/:leaseToken/stream", h.DeliverStream)
	m.Get("/leases/:leaseToken/segments/:fileId", h.DeliverSegment)

	// F12 — E2EE key announcement (participant token required for write; read-key for list)
	m.Post("/sessions/:sessionId/e2ee/keys", W(S, h.AnnounceE2EEKey)...)
	m.Get("/sessions/:sessionId/e2ee/keys", R(S, h.ListE2EEKeys)...)

	// F12 — RTMP ingest sources
	m.Post("/sessions/:sessionId/rtmp-sources", W(S, U, H, h.CreateRtmpSource)...)
	m.Get("/sessions/:sessionId/rtmp-sources", R(S, h.ListRtmpSources)...)
	m.Post("/sessions/:sessionId/rtmp-sources/:sourceId/regenerate-key", W(S, U, H, h.RegenerateStreamKey)...)
	m.Delete("/sessions/:sessionId/rtmp-sources/:sourceId", W(S, U, H, h.DeleteRtmpSource)...)

	// F12 — AI pipeline jobs
	m.Post("/sessions/:sessionId/ai-jobs", W(S, U, H, h.RequestAIJob)...)
	m.Get("/sessions/:sessionId/ai-jobs", R(S, HS, h.ListAIJobs)...)
	m.Get("/sessions/:sessionId/ai-jobs/:jobId", R(S, HS, h.GetAIJob)...)
	m.Post("/sessions/:sessionId/ai-jobs/:jobId/process", W(S, U, H, h.ProcessAIJob)...)
	m.Delete("/sessions/:sessionId/ai-jobs/:jobId", W(S, U, H, h.CancelAIJob)...)

	// F12 — SIP/telephony
	m.Post("/sessions/:sessionId/sip/dial", W(S, U, H, h.DialOut)...)
	m.Get("/sessions/:sessionId/sip/legs", R(S, HS, h.ListSipLegs)...)
	m.Delete("/sessions/:sessionId/sip/legs/:legId", W(S, U, H, h.HangupSipLeg)...)

	// Voice rooms
	m.Get("/voice-rooms", R(h.ListVoiceRooms)...)
	m.Post("/voice-rooms", W(h.CreateVoiceRoom)...)
	m.Get("/voice-rooms/:roomId", R(V, h.GetSession)...)
	m.Patch("/voice-rooms/:roomId", W(V, U, H, h.UpdateVoiceRoom)...)
	m.Post("/voice-rooms/:roomId/start", W(V, h.StartSession)...)
	m.Post("/voice-rooms/:roomId/end", W(V, U, H, h.EndSession)...)
	m.Post("/voice-rooms/:roomId/transfer-host", W(V, U, H, h.TransferHost)...)
	m.Post("/voice-rooms/:roomId/join", W(V, h.Join)...)
	m.Get("/voice-rooms/:roomId/participants", R(V, h.ListSessionParticipants)...)
	vp := "/voice-rooms/:roomId/participants/:participantId"
	for _, a := range service.VoiceSelfActions {
		m.Post(vp+"/"+a, W(V, P, SELF, h.VoiceAction(a))...)
	}
	for _, a := range service.VoiceHostActions {
		m.Post(vp+"/"+a, W(V, U, H, P, h.VoiceAction(a))...)
	}
}
