package engine

import (
	"github.com/google/uuid"
	"github.com/pion/rtp"
)

type VoicePacket struct {
	Sender uuid.UUID
	*rtp.Packet
}

// VoiceTap returns a bounded feed of permitted Opus packets excluding the
// recipient. A stalled gateway must never stall the room pump.
func (r *Room) VoiceTap(recipient uuid.UUID) (<-chan VoicePacket, func()) {
	q := make(chan VoicePacket, 8)
	r.voiceTaps.Store(recipient, q)
	return q, func() { r.voiceTaps.CompareAndDelete(recipient, q) }
}

func (r *Room) relayVoice(sender uuid.UUID, p *rtp.Packet) {
	r.voiceTaps.Range(func(id, v any) bool {
		if id != sender {
			select {
			case v.(chan VoicePacket) <- VoicePacket{sender, p.Clone()}:
			default:
			}
		}
		return true
	})
}
