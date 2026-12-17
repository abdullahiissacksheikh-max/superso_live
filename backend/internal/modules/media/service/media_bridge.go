package service

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
)

// mediaBridge is one cancellable ingress lifetime. A replacement cannot start
// until the previous peer and all its owned transports have been released.
type mediaBridge struct {
	session uuid.UUID
	voice   sync.RWMutex
	allowed map[uuid.UUID]bool
	ctx     context.Context
	stop    context.CancelFunc
	done    chan struct{}
	err     error
}

func (s *MediaServices) reserveBridge(id, session uuid.UUID) (*mediaBridge, error) {
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Hour)
	b := &mediaBridge{session: session, allowed: make(map[uuid.UUID]bool), ctx: ctx, stop: stop, done: make(chan struct{})}
	if _, ok := s.bridges.LoadOrStore(id, b); ok {
		stop()
		return nil, errors.New("media bridge already running")
	}
	return b, nil
}

func (s *MediaServices) finishBridge(id uuid.UUID, b *mediaBridge) {
	b.stop()
	s.bridges.CompareAndDelete(id, b)
	close(b.done)
}

func (s *MediaServices) stopBridge(ctx context.Context, id uuid.UUID) error {
	if v, ok := s.bridges.Load(id); ok {
		b := v.(*mediaBridge)
		b.stop()
		select {
		case <-b.done:
			return b.err
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(5 * time.Second):
			return errors.New("gateway teardown timed out")
		}
	}
	return errors.New("gateway confirmation unavailable")
}

type bridgeTracks struct {
	audio, video *webrtc.TrackLocalStaticRTP
	room         *engine.Room
	participant  uuid.UUID
}

// The connector joins as a real, unprivileged guest. Admission, budget,
// publish policy, track telemetry, consent and removal use normal room paths.
func (s *MediaServices) publishBridge(b *mediaBridge, project, session uuid.UUID, name string, video bool, run func(bridgeTracks) error) error {
	ctx := b.ctx
	sess, err := s.SessionInProject(ctx, project, session)
	if err != nil {
		return err
	}
	lock := &s.recordingLocks[session[0]%64]
	lock.Lock()
	keys, err := s.store.ListE2EEKeys(ctx, session)
	lock.Unlock()
	if err != nil || len(keys) > 0 || sess.Status != model.SessionStatusLive || sess.WaitingRoom {
		return errors.New("session does not admit unencrypted connectors")
	}
	j, err := s.Join(ctx, project, sess, JoinInput{DisplayName: name})
	if err != nil {
		return err
	}
	defer func() { _ = s.Leave(bg(), sess, j.Participant) }()
	plan, err := s.PrepareConnection(ctx, ConnectInput{SessionID: session, ProjectID: project, Role: engine.RolePublisher, ParticipantToken: j.Token})
	if err != nil {
		return err
	}
	if err = s.ConnectionOpened(ctx, plan, engine.RolePublisher); err != nil {
		return err
	}
	defer s.ConnectionClosed(session, j.Participant.ID, engine.RolePublisher, "MEDIA_LEFT", plan.Epoch)

	// Keep the connector's internal Pion pair on loopback regardless of the
	// externally advertised NAT address of the public SFU.
	var settings webrtc.SettingEngine
	settings.SetIncludeLoopbackCandidate(true)
	settings.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	settings.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	codecs := new(webrtc.MediaEngine)
	if err = codecs.RegisterDefaultCodecs(); err != nil {
		return err
	}
	api := webrtc.NewAPI(webrtc.WithSettingEngine(settings), webrtc.WithMediaEngine(codecs))
	out, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return err
	}
	defer out.Close()
	in, err := api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return err
	}
	defer in.Close()
	room := s.sfu.Room(plan.Room, project)
	pub := &engine.Conn{Epoch: plan.Epoch, ID: uuid.New(), ParticipantID: j.Participant.ID, Role: engine.RolePublisher, PC: in}
	if !room.Join(pub, func(string, string) { b.stop() }) {
		return errors.New("bridge room ownership changed")
	}
	defer room.Leave(pub)
	in.OnTrack(func(t *webrtc.TrackRemote, r *webrtc.RTPReceiver) { room.Publish(pub, t, r) })
	add := func(kind, codec string) (*webrtc.TrackLocalStaticRTP, error) {
		t, e := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: codec}, kind+"-"+pub.ID.String(), pub.ID.String())
		if e != nil {
			return nil, e
		}
		sender, e := out.AddTrack(t)
		if e != nil {
			return nil, e
		}
		go func() {
			buf := make([]byte, 1500)
			for {
				if _, _, e := sender.Read(buf); e != nil {
					return
				}
			}
		}()
		return t, nil
	}
	tracks := bridgeTracks{room: room, participant: j.Participant.ID}
	if tracks.audio, err = add("audio", webrtc.MimeTypeOpus); err != nil {
		return err
	}
	if video {
		if tracks.video, err = add("video", webrtc.MimeTypeVP8); err != nil {
			return err
		}
	}
	ready := make(chan struct{}, 1)
	out.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		if st == webrtc.PeerConnectionStateConnected {
			select {
			case ready <- struct{}{}:
			default:
			}
		}
		if st == webrtc.PeerConnectionStateFailed {
			b.stop()
		}
	})
	wait, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	exchange := func(a, d *webrtc.PeerConnection, desc webrtc.SessionDescription, e error) error {
		if e != nil {
			return e
		}
		gathered := webrtc.GatheringCompletePromise(a)
		if e = a.SetLocalDescription(desc); e != nil {
			return e
		}
		select {
		case <-wait.Done():
			return wait.Err()
		case <-gathered:
		}
		return d.SetRemoteDescription(*a.LocalDescription())
	}
	offer, err := out.CreateOffer(nil)
	if err = exchange(out, in, offer, err); err != nil {
		return err
	}
	answer, err := in.CreateAnswer(nil)
	if err = exchange(in, out, answer, err); err != nil {
		return err
	}
	select {
	case <-wait.Done():
		return wait.Err()
	case <-ready:
	}
	// CloseSession calls the room close callback immediately. This second
	// check covers termination between ConnectionOpened and room.Join.
	fresh, e := s.SessionInProject(ctx, project, session)
	if e != nil || fresh.Status != model.SessionStatusLive {
		return errors.New("bridge session ended")
	}
	return run(tracks)
}

func (s *MediaServices) hasSessionBridge(session uuid.UUID) bool {
	active := false
	s.bridges.Range(func(_, raw any) bool { active = raw.(*mediaBridge).session == session; return !active })
	return active
}

func (s *MediaServices) stopSessionBridges(session uuid.UUID) {
	s.bridges.Range(func(_, raw any) bool {
		b := raw.(*mediaBridge)
		if b.session == session {
			b.stop()
		}
		return true
	})
}
func (b *mediaBridge) allowVoice(pid uuid.UUID, state model.RecordingConsentState, scope json.RawMessage) {
	var names []string
	allowed := state == model.ConsentGranted && json.Unmarshal(scope, &names) == nil && slices.Contains(names, "sip_audio")
	b.voice.Lock()
	defer b.voice.Unlock()
	if allowed {
		b.allowed[pid] = true
	} else {
		delete(b.allowed, pid)
	}
}
func (s *MediaServices) setBridgeConsent(session, pid uuid.UUID, state model.RecordingConsentState, scope json.RawMessage) {
	s.bridges.Range(func(_, raw any) bool {
		b := raw.(*mediaBridge)
		if b.session == session {
			b.allowVoice(pid, state, scope)
		}
		return true
	})
}
