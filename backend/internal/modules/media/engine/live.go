package engine

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

var (
	liveOrigins    sync.Map // *Room -> *liveOrigin
	liveSlots      = make(chan struct{}, 4)
	livePath       = regexp.MustCompile(`^(0|1)_[0-9]{1,16}\.ts$`)
	ErrLivePending = errors.New("live media pending")
)

type liveOrigin struct {
	host     uuid.UUID
	revision time.Time
	tracks   [2]*PubTrack
	outputs  [2]*net.UDPConn
	dir      string
	last     atomic.Int64
	cancel   context.CancelFunc
	done     chan struct{}
	ctx      context.Context
}

func (r *Room) forwardLive(t *PubTrack, packet []byte) {
	if v, ok := liveOrigins.Load(r); ok {
		v.(*liveOrigin).write(t, packet)
	}
	if v, ok := r.sfu.pushes.Load(r.key.SessionID); ok {
		o := v.(*liveOrigin)
		if o.write(t, packet) {
			o.last.Store(time.Now().Unix())
		}
	}
}
func (o *liveOrigin) write(t *PubTrack, packet []byte) bool {
	if o.ctx.Err() != nil {
		return false
	}
	for i, track := range o.tracks {
		if track == t && t.Source() == []string{SourceCamera, SourceMicrophone}[i] {
			_, err := o.outputs[i].Write(packet)
			return err == nil
		}
	}
	return false
}

func (r *Room) liveTracks(host uuid.UUID) (tracks [2]*PubTrack) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, c := range r.conns {
		if c.ParticipantID != host || c.Role != RolePublisher {
			continue
		}
		c.mu.Lock()
		for _, t := range c.tracks {
			switch t.Source() {
			case SourceCamera:
				if t.kind.String() == "video" {
					tracks[0] = t
				}
			case SourceMicrophone:
				if t.kind.String() == "audio" {
					tracks[1] = t
				}
			}
		}
		c.mu.Unlock()
	}
	return tracks
}

// LiveHLS is an ephemeral packet window. Nothing is retained as an artifact.
// Persistent publishing still uses the Storage Engine.
func (s *SFU) LiveHLS(key RoomKey, project, host uuid.UUID, revision time.Time, file string, permitted func(context.Context) bool) ([]byte, error) {
	s.mu.RLock()
	r := s.rooms[key]
	s.mu.RUnlock()
	if r == nil || r.projectID != project {
		return nil, ErrLivePending
	}
	if file == "master" {
		return []byte("#EXTM3U\n#EXT-X-STREAM-INF:BANDWIDTH=1400000\nstream?live=0\n#EXT-X-STREAM-INF:BANDWIDTH=600000\nstream?live=1\n"), nil
	}
	if file != "0" && file != "1" && !livePath.MatchString(file) {
		return nil, os.ErrNotExist
	}
	v, ok := liveOrigins.Load(r)
	if !ok {
		if file != "0" && file != "1" {
			return nil, os.ErrNotExist
		}
		tracks := r.liveTracks(host)
		if tracks[0] == nil || tracks[1] == nil {
			return nil, ErrLivePending
		}
		if err := r.startLive(tracks, host, revision, permitted, 0, 4*time.Hour); err != nil {
			return nil, err
		}
		return nil, ErrLivePending
	}
	o := v.(*liveOrigin)
	if o.host != host || !revision.Equal(o.revision) {
		o.cancel()
		return nil, ErrLivePending
	}
	o.last.Store(time.Now().Unix())
	if file == "0" || file == "1" {
		data, err := os.ReadFile(filepath.Join(o.dir, file+".m3u8"))
		if err != nil {
			return nil, ErrLivePending
		}
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if livePath.MatchString(line) {
				lines[i] = "stream?live=" + line
			}
		}
		return []byte(strings.Join(lines, "\n")), nil
	}
	return os.ReadFile(filepath.Join(o.dir, file))
}

func (r *Room) startLive(tracks [2]*PubTrack, host uuid.UUID, revision time.Time, permitted func(context.Context) bool, pushPort uint16, lifetime time.Duration) error {
	select {
	case liveSlots <- struct{}{}:
	default:
		return ErrLivePending
	}
	origins, key := &liveOrigins, any(r)
	args := liveArgs()
	if pushPort != 0 {
		origins, key = &r.sfu.pushes, r.key.SessionID
		args = pushArgs(pushPort)
	}
	ctx, cancel := context.WithTimeout(context.Background(), lifetime)
	o := &liveOrigin{host: host, revision: revision, tracks: tracks, cancel: cancel, ctx: ctx, done: make(chan struct{})}
	o.last.Store(time.Now().Unix())
	cleanup := func() {
		origins.CompareAndDelete(key, o)
		defer close(o.done)
		cancel()
		for _, conn := range o.outputs {
			if conn != nil {
				_ = conn.Close()
			}
		}
		if o.dir != "" {
			_ = os.RemoveAll(o.dir)
		}
		<-liveSlots
	}
	started := false
	defer func() {
		if !started {
			cleanup()
		}
	}()
	var err error
	o.dir, err = os.MkdirTemp("", "superso-live-")
	if err != nil {
		return err
	}
	var sdp string
	first := 0
	for i, t := range tracks {
		port, err := freePortPair()
		if err != nil {
			return err
		}
		if i == 1 && port == first {
			return ErrLivePending
		}
		first = port
		conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err != nil {
			return err
		}
		o.outputs[i] = conn
		desc := sessionDescription(t.remote.Codec(), t.kind, port)
		if i == 0 {
			sdp = desc
		} else {
			sdp += desc[strings.Index(desc, "m=audio"):]
		}
	}
	if err := os.WriteFile(filepath.Join(o.dir, "in.sdp"), []byte(sdp), 0600); err != nil {
		return err
	}
	if _, loaded := origins.LoadOrStore(key, o); loaded {
		return ErrLivePending
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Dir = o.dir
	if pushPort != 0 {
		cmd.Env = []string{}
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("live encoder: %w", err)
	}
	started = true
	go func() { defer cleanup(); _ = cmd.Wait() }()
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				check, stop := context.WithTimeout(ctx, time.Second)
				ok := permitted(check)
				stop()
				if !ok || time.Now().Unix()-o.last.Load() > 20 || r.liveTracks(host) != tracks {
					cancel()
					return
				}
				r.requestKeyframesFrom(host)
			}
		}
	}()
	return nil
}

// Both encoders consume the same policy-filtered RTP source format.
func liveInputArgs() []string {
	return []string{"-nostdin", "-loglevel", "error", "-protocol_whitelist", "file,udp,rtp", "-analyzeduration", "1000000", "-probesize", "1000000", "-i", "in.sdp"}
}
func liveArgs() []string {
	return append(liveInputArgs(),
		"-map", "0:v:0", "-map", "0:a:0", "-map", "0:v:0", "-map", "0:a:0", "-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-r", "25", "-g", "50", "-sc_threshold", "0", "-threads", "2", "-filter:v:0", "scale=-2:480", "-filter:v:1", "scale=-2:240", "-b:v:0", "1000k", "-b:v:1", "350k", "-c:a", "aac", "-b:a", "96k", "-f", "hls", "-hls_time", "2", "-hls_list_size", "5", "-hls_flags", "delete_segments+temp_file+omit_endlist+independent_segments", "-hls_start_number_source", "epoch", "-var_stream_map", "v:0,a:0 v:1,a:1", "-hls_segment_filename", "%v_%d.ts", "%v.m3u8")
}
