package engine

// Server-side capture of a room's published tracks. Each allowed track is
// forwarded over loopback RTP to its own FFmpeg process, which keeps the
// sender's timing and writes a Matroska file without re-encoding.

import (
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
)

const (
	maxActiveTracks = 32
	// maxSegments bounds the files of one recording. A track that pauses for
	// longer than FFmpeg waits continues in a new segment.
	maxSegments = 128
	// consentRecheck is how often a running track asks whether it may go on.
	consentRecheck = time.Second
	sinkStartLimit = 5 * time.Second
	sinkStopLimit  = 15 * time.Second
)

// ErrRecordingActive is returned when the room is already being recorded.
var ErrRecordingActive = errors.New("sfu: room is already being recorded")

// RecordedTrack is one captured track file.
type RecordedTrack struct {
	ParticipantID uuid.UUID
	Kind          string // audio | video
	Source        string
	Path          string
	// Offset is when the track began, from the start of the recording.
	Offset time.Duration
}

// ConsentFunc reports whether a participant has granted recording consent. An
// error means the answer is unknown, not that consent is missing.
type ConsentFunc func(participantID uuid.UUID) (CaptureScope, error)

// Recorder captures one room.
type Recorder struct {
	dir     string
	ffmpeg  string
	started time.Time
	allowed ConsentFunc
	room    func() *Room

	mu              sync.Mutex
	stopped         bool
	paused, partial bool
	segments        int
	sinks           map[*PubTrack]*trackSink
	consent         map[uuid.UUID]*consentState
	done            []finishedSegment
	closing         sync.WaitGroup
}

// consentState is what the recorder last learned about one participant.
type consentState struct {
	scope    CaptureScope
	revision uint64
	checking bool
	checked  time.Time
	// discardUpTo drops the participant's segments numbered up to it: they
	// were captured before a withdrawal.
	discardUpTo [8]int
}

type finishedSegment struct {
	RecordedTrack
	number int
}

// Dir is the directory holding the captured files.
func (rec *Recorder) Dir() string { return rec.dir }

type trackSink struct {
	mu     sync.Mutex
	conn   *net.UDPConn // nil until FFmpeg listens, and after the sink ends
	cmd    *exec.Cmd
	exited chan struct{}
	ended  bool
	sent   bool
	number int
	track  RecordedTrack
}

// StartRecording begins capturing a room's tracks into dir. allowed is asked
// for each participant before and during capture.
func (s *SFU) StartRecording(key RoomKey, dir string, allowed ConsentFunc) (*Recorder, error) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil, errors.New("sfu: ffmpeg is not installed")
	}
	s.mu.Lock()
	if s.recorders == nil {
		s.recorders = map[RoomKey]*Recorder{}
	}
	if _, busy := s.recorders[key]; busy {
		s.mu.Unlock()
		return nil, ErrRecordingActive
	}
	rec := &Recorder{dir: dir, ffmpeg: ffmpeg, started: time.Now(), allowed: allowed, sinks: map[*PubTrack]*trackSink{},
		consent: map[uuid.UUID]*consentState{}}
	rec.room = func() *Room {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.rooms[key]
	}
	s.recorders[key] = rec
	room := s.rooms[key]
	if room != nil {
		room.recorder.Store(rec)
	}
	s.mu.Unlock()
	return rec, nil
}

// Recording returns the active recorder of a room, or nil.
func (s *SFU) Recording(key RoomKey) *Recorder {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.recorders[key]
}

// StopRecording ends a room's capture and returns the finished files. Files of
// participants who are no longer allowed are removed. It returns nil when the
// room is not being recorded.
func (s *SFU) StopRecording(key RoomKey) (*Recorder, []RecordedTrack) {
	s.mu.Lock()
	rec := s.recorders[key]
	delete(s.recorders, key)
	if room := s.rooms[key]; room != nil {
		room.recorder.Store(nil)
	}
	s.mu.Unlock()
	if rec == nil {
		return nil, nil
	}

	rec.mu.Lock()
	rec.stopped = true
	for t, sink := range rec.sinks {
		delete(rec.sinks, t)
		rec.finishLocked(sink)
	}
	rec.mu.Unlock()
	rec.closing.Wait()

	// SetConsent may still arrive from a caller that found the recorder before
	// it was removed.
	rec.mu.Lock()
	defer rec.mu.Unlock()
	var out []RecordedTrack
	verdicts := map[uuid.UUID]CaptureScope{}
	for _, seg := range rec.done {
		if info, err := os.Stat(seg.Path); err != nil || info.Size() == 0 {
			rec.partial = true
			continue
		}
		pid := seg.ParticipantID
		keep, seen := verdicts[pid]
		if !seen {
			var err error
			keep, err = rec.allowed(pid)
			if err != nil {
				keep = 0
				rec.partial = true
			}
			verdicts[pid] = keep
		}
		bit := captureBit(seg.Kind, seg.Source)
		if c := rec.consent[pid]; keep&bit == 0 || (c != nil && seg.number <= c.discardUpTo[bit]) {
			_ = os.Remove(seg.Path)
			continue
		}
		out = append(out, seg.RecordedTrack)
	}
	return rec, out
}

// SetConsent applies a participant's new consent answer at once. A withdrawal
// ends their capture and drops what was recorded before it.
func (rec *Recorder) SetConsent(participantID uuid.UUID, scope CaptureScope) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	rec.setConsentLocked(participantID, scope)
}

func (rec *Recorder) setConsentLocked(participantID uuid.UUID, scope CaptureScope) {
	c := rec.consentLocked(participantID)
	c.scope, c.checked = scope, time.Now()
	c.revision++
	c.checking = false
	for _, bit := range []CaptureScope{CaptureAudio, CaptureCamera, CaptureScreen} {
		if scope&bit == 0 {
			c.discardUpTo[bit] = rec.segments
		}
	}
	for t, sink := range rec.sinks {
		if sink.track.ParticipantID == participantID && scope&captureBit(sink.track.Kind, sink.track.Source) == 0 {
			delete(rec.sinks, t)
			rec.finishLocked(sink)
		}
	}
}

func (rec *Recorder) consentLocked(participantID uuid.UUID) *consentState {
	c := rec.consent[participantID]
	if c == nil {
		c = &consentState{}
		rec.consent[participantID] = c
	}
	return c
}

// check asks for a participant's consent off the media path.
func (rec *Recorder) check(participantID uuid.UUID, revision uint64) {
	scope, err := rec.allowed(participantID)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	c := rec.consentLocked(participantID)
	if rec.stopped || c.revision != revision {
		return
	}
	if err != nil {
		c.checking = false
		c.checked = time.Now()
		c.scope = 0
		rec.partial = true
		for t, sink := range rec.sinks {
			if sink.track.ParticipantID == participantID {
				delete(rec.sinks, t)
				rec.finishLocked(sink)
			}
		}
		return
	}
	rec.setConsentLocked(participantID, scope)
}

// write forwards one RTP packet of a published track to its capture process.
// Nothing is captured until the participant's consent is confirmed, and the
// media path never waits for the database or FFmpeg.
func (rec *Recorder) write(t *PubTrack, packet []byte) {
	rec.mu.Lock()
	if rec.stopped || rec.paused {
		rec.mu.Unlock()
		return
	}
	pid := t.owner.ParticipantID
	c := rec.consentLocked(pid)
	if !c.checking && time.Since(c.checked) > consentRecheck {
		c.checking = true
		go rec.check(pid, c.revision)
	}
	sink := rec.sinks[t]
	source := t.Source()
	if sink != nil && sink.track.Source != source {
		delete(rec.sinks, t)
		rec.finishLocked(sink)
		sink = nil
	}
	if c.scope&captureBit(t.kind.String(), source) == 0 {
		rec.mu.Unlock()
		return
	}
	if sink == nil {
		if len(rec.sinks) >= maxActiveTracks || rec.segments >= maxSegments {
			rec.partial = true
			rec.mu.Unlock()
			return
		}
		rec.segments++
		sink = &trackSink{exited: make(chan struct{}), number: rec.segments, track: RecordedTrack{
			ParticipantID: pid, Kind: t.kind.String(), Source: source,
			Path: filepath.Join(rec.dir, fmt.Sprintf("track-%03d.mkv", rec.segments)),
		}}
		rec.sinks[t] = sink
		rec.closing.Add(1)
		go rec.run(t, sink)
	}
	rec.mu.Unlock()

	sink.mu.Lock()
	defer sink.mu.Unlock()
	if sink.conn == nil {
		return
	}
	if !sink.sent {
		sink.sent = true
		sink.track.Offset = time.Since(rec.started)
	}
	_, _ = sink.conn.Write(packet)
}

// end finishes the file of a track that stopped publishing.
func (rec *Recorder) end(t *PubTrack) {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if sink := rec.sinks[t]; sink != nil {
		delete(rec.sinks, t)
		rec.finishLocked(sink)
	}
}

func (rec *Recorder) finishLocked(sink *trackSink) {
	sink.mu.Lock()
	sink.ended = true
	if sink.conn != nil {
		_ = sink.conn.Close()
		sink.conn = nil
	}
	cmd := sink.cmd
	sink.mu.Unlock()
	if cmd == nil {
		return // run() sees ended and never starts the process
	}
	// SIGINT makes FFmpeg write the container trailer.
	_ = cmd.Process.Signal(os.Interrupt)
	go func() {
		select {
		case <-sink.exited:
		case <-time.After(sinkStopLimit):
			_ = cmd.Process.Kill()
		}
	}()
}

// run starts the FFmpeg process of one track and waits for it to exit.
func (rec *Recorder) run(t *PubTrack, sink *trackSink) {
	defer rec.closing.Done()
	defer func() {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if rec.sinks[t] == sink {
			delete(rec.sinks, t)
			rec.partial = true
		}
	}()
	defer close(sink.exited)

	if err := rec.journal(sink.track); err != nil {
		slog.Error("sfu: capture journal failed", "error", err)
		return
	}
	codec := t.remote.Codec()
	port, err := freePortPair()
	if err != nil {
		slog.Error("sfu: recording port", "error", err)
		return
	}
	sdp := sessionDescription(codec, t.kind, port)
	sdpPath := sink.track.Path + ".sdp"
	if err := os.WriteFile(sdpPath, []byte(sdp), 0o600); err != nil {
		slog.Error("sfu: recording description", "error", err)
		return
	}
	defer func() { _ = os.Remove(sdpPath) }()
	cmd := exec.Command(rec.ffmpeg, // #nosec G204 -- fixed arguments and server-generated paths
		"-nostdin", "-loglevel", "error", "-y",
		"-protocol_whitelist", "file,udp,rtp",
		// A video header needs a key frame; allow time for one to arrive.
		"-analyzeduration", "10000000", "-probesize", "10000000",
		"-i", sdpPath, "-c", "copy", "-f", "matroska", "-cluster_time_limit", "1000", "-flush_packets", "1", sink.track.Path)

	sink.mu.Lock()
	if sink.ended {
		sink.mu.Unlock()
		return
	}
	if err := cmd.Start(); err != nil {
		sink.mu.Unlock()
		slog.Error("sfu: recording process", "error", err)
		return
	}
	sink.cmd = cmd
	sink.mu.Unlock()

	go rec.connect(t, sink, port)
	err = cmd.Wait()
	// FFmpeg stops by itself after a silence (mute, paused camera). Free the
	// track so the next packet opens a new segment.
	rec.mu.Lock()
	if rec.sinks[t] == sink {
		delete(rec.sinks, t)
	}
	sink.mu.Lock()
	ended := sink.ended
	sink.ended = true
	if sink.conn != nil {
		_ = sink.conn.Close()
		sink.conn = nil
	}
	track, sent := sink.track, sink.sent
	sink.mu.Unlock()
	// FFmpeg writes a header even when nothing reached it; keep only segments
	// that received media.
	if err != nil && !ended {
		rec.partial = true
	}
	if sent {
		rec.done = append(rec.done, finishedSegment{track, sink.number})
	}
	rec.mu.Unlock()
	if err != nil && !ended {
		slog.Info("sfu: recording segment ended", "participant", track.ParticipantID, "error", err)
	}
}

// connect waits until FFmpeg listens, then opens the packet path and asks the
// publisher for key frames.
func (rec *Recorder) connect(t *PubTrack, sink *trackSink, port int) {
	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}
	for deadline := time.Now().Add(sinkStartLimit); ; time.Sleep(20 * time.Millisecond) {
		probe, err := net.ListenUDP("udp4", addr)
		if err != nil {
			break // the port is taken: FFmpeg is listening
		}
		_ = probe.Close()
		if time.Now().After(deadline) {
			slog.Warn("sfu: recording process never listened", "participant", sink.track.ParticipantID)
			return
		}
	}
	conn, err := net.DialUDP("udp4", nil, addr)
	if err != nil {
		return
	}
	sink.mu.Lock()
	if sink.ended {
		sink.mu.Unlock()
		_ = conn.Close()
		return
	}
	sink.conn = conn
	sink.mu.Unlock()

	if t.kind == webrtc.RTPCodecTypeVideo {
		for range 3 {
			if room := rec.room(); room != nil {
				room.requestKeyframesFrom(sink.track.ParticipantID)
			}
			time.Sleep(time.Second)
		}
	}
}

func sessionDescription(codec webrtc.RTPCodecParameters, kind webrtc.RTPCodecType, port int) string {
	name := codec.MimeType[len(kind.String())+1:]
	rtpmap := fmt.Sprintf("%s/%d", name, codec.ClockRate)
	if codec.Channels > 1 {
		rtpmap = fmt.Sprintf("%s/%d", rtpmap, codec.Channels)
	}
	sdp := fmt.Sprintf("v=0\no=- 0 0 IN IP4 127.0.0.1\ns=recording\nc=IN IP4 127.0.0.1\nt=0 0\nm=%s %d RTP/AVP %d\na=rtpmap:%d %s\n",
		kind.String(), port, codec.PayloadType, codec.PayloadType, rtpmap)
	if codec.SDPFmtpLine != "" {
		sdp += fmt.Sprintf("a=fmtp:%d %s\n", codec.PayloadType, codec.SDPFmtpLine)
	}
	return sdp
}

// freePortPair finds an even RTP port whose RTCP neighbour is free too.
func freePortPair() (int, error) {
	for range 50 {
		port := 20000 + 2*rand.IntN(20000) // #nosec G404 -- port choice, not a secret
		a, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port})
		if err != nil {
			continue
		}
		b, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port + 1})
		_ = a.Close()
		if err != nil {
			continue
		}
		_ = b.Close()
		return port, nil
	}
	return 0, errors.New("no free local port pair")
}
