package tests

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/pion/webrtc/v3/pkg/media"
	"net"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/rtp/codecs"
	"github.com/pion/webrtc/v3"
)

// Native client transport. Only encoded RTP samples cross into Dart. No
// private media key or clear frame is supplied to the routing nodes.
func nativeSubscriber(ctx context.Context, cfg map[string]string, ready chan<- map[string]string) int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, "dart", "--packages=../../../../../superso_flutter_sdk/.dart_tool/package_config.json", "browser/native.dart")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "CI=true"}
	in, e := cmd.StdinPipe()
	if e != nil {
		return 10
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return 11
	}
	var mu sync.Mutex
	completed := false
	enc := json.NewEncoder(in)
	send := func(kind string, value any) {
		mu.Lock()
		defer mu.Unlock()
		if completed {
			return
		}
		if enc.Encode(map[string]any{"type": kind, "value": value}) != nil {
			cancel()
		}
	}
	var se webrtc.SettingEngine
	se.SetIncludeLoopbackCandidate(true)
	se.SetIPFilter(func(ip net.IP) bool { return ip.IsLoopback() })
	se.SetNetworkTypes([]webrtc.NetworkType{webrtc.NetworkTypeUDP4})
	var registry webrtc.MediaEngine
	if registry.RegisterDefaultCodecs() != nil {
		return 12
	}
	pc, e := webrtc.NewAPI(webrtc.WithSettingEngine(se), webrtc.WithMediaEngine(&registry)).NewPeerConnection(webrtc.Configuration{})
	if e != nil {
		return 12
	}
	defer pc.Close()
	var codecsOut webrtc.MediaEngine
	if codecsOut.RegisterDefaultCodecs() != nil {
		return 28
	}
	pub, e := webrtc.NewAPI(webrtc.WithSettingEngine(se), webrtc.WithMediaEngine(&codecsOut)).NewPeerConnection(webrtc.Configuration{})
	if e != nil {
		return 28
	}
	defer pub.Close()
	tracks := map[string]*webrtc.TrackLocalStaticSample{}
	for kind, mime := range map[string]string{"audio": webrtc.MimeTypeOpus, "video": webrtc.MimeTypeVP8} {
		t, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: mime}, "native-"+kind, "native")
		if err != nil {
			return 28
		}
		sender, err := pub.AddTrack(t)
		if err != nil {
			return 28
		}
		tracks[kind] = t
		go func() {
			for {
				if _, _, err := sender.ReadRTCP(); err != nil {
					return
				}
			}
		}()
	}
	pub.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			send("pubice", c.ToJSON())
		}
	})
	var pubICE []webrtc.ICECandidateInit
	var announcement map[string]string
	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c != nil {
			send("ice", c.ToJSON())
		}
	})
	pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		var dep rtp.Depacketizer
		switch track.Codec().MimeType {
		case webrtc.MimeTypeOpus:
			dep = &codecs.OpusPacket{}
		case webrtc.MimeTypeVP8:
			dep = &codecs.VP8Packet{}
		default:
			cancel()
			return
		}
		var frame []byte
		var timestamp uint32
		var next uint16
		// An RTP retransmission can precede a decoder's first complete frame.
		// Only deliver distinct, non-padding encoded samples to the cipher.
		seen := map[[32]byte]bool{}
		for ctx.Err() == nil {
			pkt, _, err := track.ReadRTP()
			if err != nil {
				return
			}
			if len(pkt.Payload) == 0 {
				continue
			}
			body, err := dep.Unmarshal(pkt.Payload)
			if err != nil || len(body) == 0 {
				frame = nil
				continue
			}
			if track.Kind() == webrtc.RTPCodecTypeVideo {
				// Never give the cipher an incomplete picture. SampleBuilder may
				// emit a partial frame on timestamp change after a lost marker.
				if pkt.Payload[0]&0x1f == 0x10 {
					frame = nil
					timestamp = pkt.Timestamp
					next = pkt.SequenceNumber
				} else if frame == nil {
					continue
				}
				if timestamp != pkt.Timestamp || next != pkt.SequenceNumber || len(frame)+len(body) > 4<<20 {
					frame = nil
					continue
				}
				frame = append(frame, body...)
				next++
				if !pkt.Marker {
					continue
				}
				body = frame
				frame = nil
			}
			digest := sha256.Sum256(body)
			if seen[digest] {
				continue
			}
			if len(seen) >= 8192 {
				cancel()
				return
			}
			seen[digest] = true
			send(track.Kind().String(), body)
		}
	})
	if e = cmd.Start(); e != nil {
		return 13
	}
	defer func() {
		if !completed {
			cancel()
			_ = in.Close()
			_ = cmd.Wait()
		}
	}()
	send("setup", cfg)
	dec := json.NewDecoder(out)
	var pending []webrtc.ICECandidateInit
	for {
		var m struct {
			Type  string
			Value json.RawMessage
		}
		if dec.Decode(&m) != nil {
			return 14
		}
		switch m.Type {
		case "ready":
			if json.Unmarshal(m.Value, &announcement) != nil || announcement["pin"] == "" {
				return 29
			}
			offer, err := pub.CreateOffer(nil)
			if err != nil || pub.SetLocalDescription(offer) != nil {
				return 30
			}
			send("puboffer", offer.SDP)
		case "pubanswer":
			var sdp string
			if json.Unmarshal(m.Value, &sdp) != nil || pub.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: sdp}) != nil {
				return 31
			}
			for _, ice := range pubICE {
				if pub.AddICECandidate(ice) != nil {
					return 32
				}
			}
			pubICE = nil
			ready <- announcement
		case "pubice":
			var ice webrtc.ICECandidateInit
			if json.Unmarshal(m.Value, &ice) != nil {
				return 32
			}
			if !loopbackICE(ice) {
				continue
			}
			if pub.RemoteDescription() == nil {
				pubICE = append(pubICE, ice)
			} else if pub.AddICECandidate(ice) != nil {
				return 32
			}
		case "audio", "video":
			var data []byte
			if json.Unmarshal(m.Value, &data) != nil || len(data) < 32 {
				return 33
			}
			duration := 20 * time.Millisecond
			if m.Type == "video" {
				duration = 50 * time.Millisecond
			}
			if tracks[m.Type].WriteSample(media.Sample{Data: data, Duration: duration}) != nil {
				return 34
			}
		case "error":
			var stage int
			if json.Unmarshal(m.Value, &stage) != nil {
				return 15
			}
			return 20 + stage
		case "complete":
			mu.Lock()
			completed = true
			mu.Unlock()
			if in.Close() != nil {
				cancel()
			}
			if cmd.Wait() != nil {
				return 27
			}
			return 0
		case "offer":
			var sdp string
			if json.Unmarshal(m.Value, &sdp) != nil || pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: sdp}) != nil {
				return 16
			}
			for _, ice := range pending {
				if pc.AddICECandidate(ice) != nil {
					return 17
				}
			}
			pending = nil
			answer, err := pc.CreateAnswer(nil)
			if err != nil || pc.SetLocalDescription(answer) != nil {
				return 18
			}
			send("answer", answer.SDP)
		case "ice":
			var ice webrtc.ICECandidateInit
			if json.Unmarshal(m.Value, &ice) != nil {
				return 19
			}
			if !loopbackICE(ice) {
				continue
			}
			if pc.RemoteDescription() == nil {
				pending = append(pending, ice)
			} else if pc.AddICECandidate(ice) != nil {
				return 17
			}
		default:
			return 26
		}
	}
}

func loopbackICE(ice webrtc.ICECandidateInit) bool {
	var foundation, protocol, ip string
	var component, priority uint64
	n, _ := fmt.Sscan(ice.Candidate, &foundation, &component, &protocol, &priority, &ip)
	return n == 5 && ip == "127.0.0.1"
}
