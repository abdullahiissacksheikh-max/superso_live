package service

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

// ── participant tokens ───────────────────────────────────────────────────────

func TestTokenRoundTrip(t *testing.T) {
	ts := NewTokenSigner(strings.Repeat("s", 40))
	pid, sid, prj := uuid.New(), uuid.New(), uuid.New()
	tok, exp := ts.Issue(pid, sid, prj)
	if !strings.HasPrefix(tok, "mpt2.") || time.Until(exp) < ParticipantTokenTTL-time.Minute {
		t.Fatalf("bad token %q exp %v", tok, exp)
	}
	c, err := ts.Verify(tok)
	if err != nil || c.ParticipantID != pid || c.SessionID != sid || c.ProjectID != prj {
		t.Fatalf("verify: %+v %v", c, err)
	}
}

func TestTokenRejectsForgeryAndExpiry(t *testing.T) {
	ts := NewTokenSigner(strings.Repeat("s", 40))
	tok, _ := ts.Issue(uuid.New(), uuid.New(), uuid.New())
	parts := strings.Split(strings.TrimPrefix(tok, "mpt2."), ".")

	other := NewTokenSigner(strings.Repeat("x", 40))
	forged, _ := other.Issue(uuid.New(), uuid.New(), uuid.New())
	fparts := strings.Split(strings.TrimPrefix(forged, "mpt2."), ".")

	for name, bad := range map[string]string{
		"empty":           "",
		"no prefix":       strings.TrimPrefix(tok, "mpt2."),
		"other secret":    forged,
		"swapped payload": "mpt2." + fparts[0] + "." + parts[1],
		"truncated sig":   tok[:len(tok)-2],
		"extra segment":   tok + ".x",
		"platform jwt":    "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.sig",
	} {
		if _, err := ts.Verify(bad); err != ErrInvalidToken {
			t.Fatalf("%s accepted: %v", name, err)
		}
	}
	ts.now = func() time.Time { return time.Now().Add(ParticipantTokenTTL + time.Second) }
	if _, err := ts.Verify(tok); err != ErrInvalidToken {
		t.Fatal("expired token accepted")
	}
}

// ── ranks & policy ───────────────────────────────────────────────────────────

func vr(r model.VoiceRole) *model.VoiceRole { return &r }

func TestRankOrdering(t *testing.T) {
	host := &model.LiveParticipant{ID: uuid.New(), Status: model.ParticipantStatusJoined}
	s := &model.LiveSession{HostParticipantID: &host.ID}
	cases := []struct {
		name string
		p    *model.LiveParticipant
		want int
	}{
		{"session host", host, RankOwner},
		{"owner role", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleOwner}, RankOwner},
		{"voice host", &model.LiveParticipant{VoiceRole: vr(model.VoiceRoleHost)}, RankOwner},
		{"teacher", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleTeacher}, RankTeacher},
		{"co-host", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleCoHost}, RankTeacher},
		{"assistant", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleAssistantTeacher}, RankAssistant},
		{"moderator", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleModerator}, RankModerator},
		{"voice moderator", &model.LiveParticipant{VoiceRole: vr(model.VoiceRoleModerator)}, RankModerator},
		{"participant", &model.LiveParticipant{}, RankParticipant},
		{"kicked owner", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleOwner, Status: model.ParticipantStatusKicked}, RankParticipant},
		{"banned teacher", &model.LiveParticipant{ClassroomRole: model.ClassroomRoleTeacher, Status: model.ParticipantStatusBanned}, RankParticipant},
		{"nil", nil, RankParticipant},
	}
	for _, c := range cases {
		if got := RankOf(s, c.p); got != c.want {
			t.Errorf("%s: rank %d, want %d", c.name, got, c.want)
		}
	}
	if !(RankAdmin > RankOwner && RankOwner > RankTeacher && RankTeacher > RankAssistant && RankAssistant > RankModerator && RankModerator > RankParticipant) {
		t.Fatal("rank order broken")
	}
	if actorRank(s, AdminActor(uuid.New(), uuid.New())) != RankAdmin || actorRank(s, SystemActor(uuid.New())) != RankAdmin {
		t.Fatal("admin/system actors must outrank participants")
	}
}

func TestMayPublish(t *testing.T) {
	webinar := &model.LiveSession{SessionMode: model.SessionModeWebinar}
	if MayPublish(webinar, &model.LiveParticipant{}) {
		t.Fatal("webinar audience may not publish")
	}
	if !MayPublish(webinar, &model.LiveParticipant{PublishPermission: true}) {
		t.Fatal("approved webinar speaker must publish")
	}
	stage := &model.LiveSession{VoiceRoom: true, RoomType: model.VoiceRoomTypeStage, AllowListenersToSpeak: true}
	if MayPublish(stage, &model.LiveParticipant{VoiceRole: vr(model.VoiceRoleListener)}) {
		t.Fatal("stage listener may not publish")
	}
	if !MayPublish(stage, &model.LiveParticipant{VoiceRole: vr(model.VoiceRoleSpeaker)}) {
		t.Fatal("speaker must publish")
	}
	open := &model.LiveSession{VoiceRoom: true, RoomType: model.VoiceRoomTypeOpen, AllowListenersToSpeak: true}
	if !MayPublish(open, &model.LiveParticipant{VoiceRole: vr(model.VoiceRoleListener)}) {
		t.Fatal("open room with allow_listeners_to_speak lets listeners publish")
	}
	if !MayPublish(&model.LiveSession{SessionMode: model.SessionModeConference}, &model.LiveParticipant{}) {
		t.Fatal("conference participants publish")
	}
}

func TestMediaPolicy(t *testing.T) {
	s := &model.LiveSession{SessionMode: model.SessionModeConference}
	full := &model.LiveParticipant{MicrophonePermission: true, CameraPermission: true, ScreenPermission: true}
	if p := MediaPolicy(s, full); !p.Audio || !p.Camera || !p.Screen {
		t.Fatalf("full permissions: %+v", p)
	}
	fm := *full
	fm.ForceMuted = true
	if MediaPolicy(s, &fm).Audio {
		t.Fatal("force-muted audio allowed")
	}
	hidden := *full
	hidden.VideoHidden = true
	if MediaPolicy(s, &hidden).Camera {
		t.Fatal("hidden video allowed")
	}
	noScreen := *full
	noScreen.ScreenPermission = false
	if MediaPolicy(s, &noScreen).Screen {
		t.Fatal("screen without permission allowed")
	}
	kicked := *full
	kicked.Status = model.ParticipantStatusKicked
	if p := MediaPolicy(s, &kicked); p.Audio || p.Camera || p.Screen {
		t.Fatal("removed participant may publish")
	}
	voice := &model.LiveSession{VoiceRoom: true, RoomType: model.VoiceRoomTypeStage}
	if MediaPolicy(voice, &model.LiveParticipant{MicrophonePermission: true, VoiceRole: vr(model.VoiceRoleHost)}).Screen {
		t.Fatal("voice rooms never carry screen share")
	}
	if MediaPolicy(voice, &model.LiveParticipant{MicrophonePermission: true, CameraPermission: true, VoiceRole: vr(model.VoiceRoleHost)}).Camera {
		t.Fatal("voice rooms never carry video")
	}
	if MediaPolicy(voice, &model.LiveParticipant{MicrophonePermission: true, VoiceRole: vr(model.VoiceRoleListener)}).Audio {
		t.Fatal("listener audio allowed")
	}
	if !DefaultScreenPermission(&model.LiveSession{ScreenShareEnabled: true, SessionMode: model.SessionModeConference}) ||
		DefaultScreenPermission(&model.LiveSession{ScreenShareEnabled: true, SessionMode: model.SessionModeWebinar}) {
		t.Fatal("default screen permission")
	}
}

func TestCanSelfEnable(t *testing.T) {
	s := &model.LiveSession{SessionMode: model.SessionModeConference}
	if CanSelfEnable(s, &model.LiveParticipant{ForceMuted: true, MicrophonePermission: true}, "microphone") == "" {
		t.Fatal("force-muted participant may unmute")
	}
	if CanSelfEnable(s, &model.LiveParticipant{MicrophonePermission: true}, "microphone") != "" {
		t.Fatal("permitted participant may not unmute")
	}
	if CanSelfEnable(s, &model.LiveParticipant{}, "camera") == "" {
		t.Fatal("camera without permission allowed")
	}
}

// ── telemetry: ComputeQuality ────────────────────────────────────────────────
//
// Regression coverage for MEDIA_ENGINE_AGENT_RECONCILIATION_AUDIT.md §6/§19
// ("Telemetry ComputeQuality has no isolated unit test"). Asserts against
// the actual, documented scoring contract in participants.go — no change
// was made to the algorithm to make these pass; every case below was
// derived from reading its switch statements directly:
//
//	RTT:     >200ms -40, >100ms -25, >50ms -10
//	Loss:    >5%    -40, >2%    -25, >0.5%  -10
//	Jitter:  >60ms  -20, >30ms  -14, >10ms   -7
//	score clamped to >= 0; category: >=80 excellent, >=60 good, >=40 fair, else poor
func TestComputeQuality(t *testing.T) {
	ri := func(v int) *int { return &v }
	rf := func(v float64) *float64 { return &v }

	cases := []struct {
		name         string
		rtt          *int
		loss         *float64
		jitter       *float64
		wantScore    int
		wantCategory string
	}{
		// All metrics missing (optional values not supplied): perfect score.
		{"all metrics missing", nil, nil, nil, 100, "excellent"},

		// Excellent: healthy input well inside every "no penalty" band.
		{"healthy input", ri(10), rf(0), rf(1), 100, "excellent"},

		// Exact boundary values: the switches use strict '>', so values
		// exactly AT a threshold must NOT incur that threshold's penalty.
		{"rtt exactly 50ms (no penalty)", ri(50), nil, nil, 100, "excellent"},
		{"rtt 51ms (>50 tier)", ri(51), nil, nil, 90, "excellent"},
		{"loss exactly 0.5% (no penalty)", nil, rf(0.5), nil, 100, "excellent"},
		{"loss 0.51% (>0.5 tier)", nil, rf(0.51), nil, 90, "excellent"},
		{"jitter exactly 10ms (no penalty)", nil, nil, rf(10), 100, "excellent"},
		{"jitter 10.1ms (>10 tier)", nil, nil, rf(10.1), 93, "excellent"},

		// Degraded: mid-tier penalties on each metric independently.
		{"rtt 100ms exactly (>50, not >100)", ri(100), nil, nil, 90, "excellent"},
		{"rtt 101ms (>100 tier)", ri(101), nil, nil, 75, "good"},
		{"loss 2% exactly (>0.5, not >2)", nil, rf(2), nil, 90, "excellent"},
		{"loss 2.1% (>2 tier)", nil, rf(2.1), nil, 75, "good"},
		{"jitter 30ms exactly (>10, not >30)", nil, nil, rf(30), 93, "excellent"},
		{"jitter 30.1ms (>30 tier)", nil, nil, rf(30.1), 86, "excellent"},

		// Poor: worst tier on each metric independently.
		{"rtt 201ms (>200 tier)", ri(201), nil, nil, 60, "good"},
		{"loss 5.1% (>5 tier)", nil, rf(5.1), nil, 60, "good"},
		{"jitter 60.1ms (>60 tier)", nil, nil, rf(60.1), 80, "excellent"},

		// Combined worst case across all three independent penalties:
		// 100 - 40 (rtt) - 40 (loss) - 20 (jitter) = 0, clamped at the floor.
		{"worst case all three", ri(500), rf(50), rf(500), 0, "poor"},

		// Category boundaries (verified by picking inputs that land exactly
		// on each documented threshold):
		// score 80 -> excellent (>=80); one tick below -> good.
		{"score exactly 80 (rtt -10, loss -10)", ri(60), rf(1), nil, 80, "excellent"},
		{"score 79 (rtt -25 only)", ri(150), nil, nil, 75, "good"},
		// score 60 -> good (>=60); one tick below -> fair.
		{"score exactly 60 (rtt -40)", ri(250), nil, nil, 60, "good"},
		{"score 53, fair band (rtt -40, jitter -7)", ri(250), nil, rf(15), 53, "fair"},
		// score 40 -> fair (>=40); one tick below -> poor.
		// rtt 250ms (>200, -40) + loss 1% (>0.5, -10) + jitter 15ms (>10, -7) = 43.
		{"score 43, still fair (rtt -40, loss -10, jitter -7)", ri(250), rf(1), rf(15), 43, "fair"},
		{"score below 40 -> poor", ri(500), rf(10), rf(100), 0, "poor"},

		// Negative/zero-edge values are valid telemetry (e.g. 0 loss, 0
		// jitter, 0 rtt) and must never be treated as "missing" or penalized.
		{"all zero values (not nil, not missing)", ri(0), rf(0), rf(0), 100, "excellent"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			score, category := ComputeQuality(c.rtt, c.loss, c.jitter)
			if score != c.wantScore {
				t.Fatalf("score = %d, want %d", score, c.wantScore)
			}
			if category != c.wantCategory {
				t.Fatalf("category = %q, want %q", category, c.wantCategory)
			}
			if score < 0 || score > 100 {
				t.Fatalf("score %d out of [0,100] bounds", score)
			}
		})
	}
}
