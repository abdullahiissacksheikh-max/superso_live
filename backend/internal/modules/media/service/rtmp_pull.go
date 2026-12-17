package service

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/media/model"
	"time"
)

// HandleRtmpPublisher is enabled only for an operator-configured, loopback
// MediaMTX instance. No URL, host, path or port is accepted from the webhook.
func (s *MediaServices) HandleRtmpPublisher(ctx context.Context, hash, key, event string) error {
	port := os.Getenv("MEDIA_RTMP_PULL_PORT")
	if port == "" {
		return s.HandleRtmpWebhook(ctx, hash, event)
	}
	source, err := s.store.GetRtmpSourceByKeyHash(ctx, hash)
	if err != nil {
		return err
	}
	if event != "publish" {
		if event == "publish_done" || event == "unpublish" {
			// Hooks identify a key, not a connection. A delayed end hook
			// must not stop its successor. The owning pull observes EOF.
			return nil
		}
		return s.HandleRtmpWebhook(ctx, hash, event)
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return errors.New("invalid MediaMTX port")
	}
	if _, err = hex.DecodeString(key); err != nil || len(key) != 64 || s.HashStreamKey(key) != hash {
		return errors.New("invalid publisher key")
	}
	b, err := s.reserveBridge(source.ID, source.SessionID)
	if err != nil {
		return err
	}
	if _, err = s.localEpoch(ctx, source.SessionID); err != nil {
		s.finishBridge(source.ID, b)
		return err
	}
	attempt := uuid.New()
	if err = s.store.ClaimRtmpPublisher(ctx, source.ID, attempt, hash); err != nil {
		s.finishBridge(source.ID, b)
		return err
	}
	go func() {
		defer s.finishBridge(source.ID, b)
		transition := func(state model.RtmpState) error {
			if err := s.store.PublisherTransition(bg(), source.ID, attempt, state); err != nil {
				return err
			}
			ev := EvRtmpSourceEnded
			if state == model.RtmpStateLive {
				ev = EvRtmpSourceLive
			}
			s.emit(source.ProjectID, source.SessionID, ev, map[string]any{"rtmp_source_id": source.ID, "name": source.Name, "state": state})
			return nil
		}
		started := false
		runErr := s.publishBridge(b, source.ProjectID, source.SessionID, "RTMP "+source.Name, true, func(tracks bridgeTracks) error {
			return pullPublisher(b, tracks, n, key, func() error { err := transition(model.RtmpStateLive); started = err == nil; return err })
		})

		state := model.RtmpStateEnded
		if (!started || errors.Is(runErr, errIngestStalled)) && runErr != nil && b.ctx.Err() == nil {
			state = model.RtmpStateError
		}
		b.err = transition(state)
	}()
	return nil
}

func loopbackSocket() (*net.UDPConn, error) {
	return net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
}

func pullPublisher(b *mediaBridge, tracks bridgeTracks, port uint64, key string, live func() error) error {
	audio, err := loopbackSocket()
	if err != nil {
		return err
	}
	defer audio.Close()
	video, err := loopbackSocket()
	if err != nil {
		return err
	}
	defer video.Close()
	activity := make(chan struct{}, 1)
	failed := make(chan struct{}, 2)
	relay := func(c *net.UDPConn, t *webrtc.TrackLocalStaticRTP) {
		defer func() { failed <- struct{}{} }()
		buf := make([]byte, 1500)
		for {
			n, _, e := c.ReadFromUDP(buf)
			if e != nil {
				return
			}
			if _, e = t.Write(buf[:n]); e != nil {
				return
			}
			select {
			case activity <- struct{}{}:
			default:
			}
		}
	}
	go relay(audio, tracks.audio)
	go relay(video, tracks.video)
	ctx, cancel := context.WithCancel(b.ctx)
	defer cancel()
	// Feed a single validated URL via stdin to avoid exposing keys in argv.
	cmd := exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-analyzeduration", "300000", "-probesize", "50000", "-protocol_whitelist", "pipe,rtmp,tcp", "-f", "concat", "-safe", "0", "-i", "pipe:0",
		"-map", "0:a:0", "-ac", "2", "-ar", "48000", "-c:a", "libopus", "-f", "rtp", "rtp://"+audio.LocalAddr().String()+"?pkt_size=1200",
		"-map", "0:v:0", "-vf", "scale=w='min(1280,iw)':h=-2", "-c:v", "libvpx", "-deadline", "realtime", "-cpu-used", "8", "-threads", "2", "-g", "15", "-f", "rtp", "rtp://"+video.LocalAddr().String()+"?pkt_size=1200")
	cmd.Stdin = strings.NewReader(fmt.Sprintf("ffconcat version 1.0\nfile rtmp://127.0.0.1:%d/live/%s\noption rw_timeout 8000000\noption analyzeduration 300000\noption probesize 50000\n", port, key))
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return supervisePull(ctx, cancel, done, activity, failed, live, 10*time.Second)
}

var errIngestStalled = errors.New("RTMP relay stopped producing media")

// Each activity signal follows a successful RTP write. A pull can stay alive
// after a dead output or a wedged transcoder. Always reap it before returning
// the attempt to the reconnect path.
func supervisePull(ctx context.Context, cancel context.CancelFunc, done <-chan error, activity, failed <-chan struct{}, live func() error, idle time.Duration) error {
	timer := time.NewTimer(idle)
	defer timer.Stop()
	abort := func(err error) error { cancel(); <-done; return err }
	started := false
	for {
		select {
		case err := <-done:
			if !started && err == nil {
				return errIngestStalled
			}
			return err
		case <-ctx.Done():
			return abort(ctx.Err())
		case <-failed:
			return abort(errIngestStalled)
		case <-timer.C:
			return abort(errIngestStalled)
		case <-activity:
			if !started {
				if err := live(); err != nil {
					return abort(err)
				}
				started = true
			}
			timer.Reset(idle)
		}
	}
}
