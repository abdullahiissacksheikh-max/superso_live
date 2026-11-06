package engine

// ── Keyframe detection ────────────────────────────────────────────────────────
//
// These helpers inspect raw RTP payload bytes to determine whether the packet
// carries the start of a keyframe (IDR / intra-coded picture). They are used
// for diagnostic logging only — they do not affect media forwarding.
//
// Reference:
//   VP8:  RFC 7741 §4.2  — S=1, partition_index=0, bit 0 of first payload byte = 0 → keyframe
//   H264: RFC 6184       — NAL unit type 5 (IDR), 7 (SPS), 8 (PPS); FU-A with start bit + type 5

// isKeyframe routes to the correct codec-specific check based on the MIME type.
func isKeyframe(mimeType string, payload []byte) bool {
	switch mimeType {
	case "video/VP8":
		return isVP8Keyframe(payload)
	case "video/H264":
		return isH264Keyframe(payload)
	default:
		return false
	}
}

// isVP8Keyframe returns true if the VP8 RTP payload starts a keyframe.
//
// VP8 RTP payload descriptor (RFC 7741 §4.2):
//
//	 0 1 2 3 4 5 6 7
//	+-+-+-+-+-+-+-+-+
//	|X|R|N|S|R| PID |  ← PID is bits[2:0] (3 bits), not 4
//	+-+-+-+-+-+-+-+-+
//
// X (bit 7): extension header present
// S (bit 4): start of VP8 partition — must be 1
// PID (bits 2:0): partition index — must be 0
//
// Extension header byte (present when X=1):
//
//	 0 1 2 3 4 5 6 7
//	+-+-+-+-+-+-+-+-+
//	|I|L|T|K| RSV   |
//	+-+-+-+-+-+-+-+-+
//
// I (bit 7): PictureID present (1 or 2 bytes)
// L (bit 6): TL0PICIDX present (1 byte)
// T (bit 5) or K (bit 4): TID/Y/KEYIDX present — ONE shared byte (RFC 7741 §4.2 note)
//
// VP8 frame header (first byte of bitstream after descriptor):
//
//	bit 0: frame_type — 0=keyframe, 1=inter-frame
func isVP8Keyframe(payload []byte) bool {
	if len(payload) < 2 {
		return false
	}
	desc := payload[0]

	// S bit (bit 4 from LSB). PID (bits 2:0 — 3-bit field, mask 0x07).
	// Bug fix: was 0x0F which included the reserved R bit (bit 3).
	S := (desc >> 4) & 0x1
	partID := desc & 0x07 // corrected: 3-bit PID only
	if S != 1 || partID != 0 {
		return false
	}

	// Optional extension header.
	offset := 1
	if (desc & 0x80) != 0 { // X bit
		if len(payload) < 3 {
			return false
		}
		xByte := payload[1]
		offset = 2

		// I: PictureID (1 or 2 bytes).
		if (xByte & 0x80) != 0 {
			if len(payload) <= offset {
				return false
			}
			if (payload[offset] & 0x80) != 0 {
				offset += 2 // 15-bit PictureID
			} else {
				offset++ // 7-bit PictureID
			}
		}

		// L: TL0PICIDX (1 byte).
		if (xByte & 0x40) != 0 {
			offset++
		}

		// T or K: TID/Y/KEYIDX — ONE shared byte (RFC 7741 §4.2).
		// Bug fix: was two separate increments, erroneously skipping 2 bytes
		// when both T and K are set. T and K always share exactly 1 byte.
		if (xByte&0x20) != 0 || (xByte&0x10) != 0 {
			offset++
		}
	}

	if len(payload) <= offset {
		return false
	}
	// VP8 bitstream frame_type: bit 0 of first byte. 0=keyframe, 1=inter.
	return (payload[offset] & 0x01) == 0
}

// isH264Keyframe returns true if the H264 RTP payload carries an IDR slice,
// a Sequence Parameter Set (SPS), or a Picture Parameter Set (PPS) NAL unit.
// SPS and PPS always precede an IDR in a keyframe access unit.
//
// H264 RTP payload formats (RFC 6184):
//
//	Single NAL (type 1–23):  payload[0] & 0x1F = NAL type
//	STAP-A (type 24):        each 2-byte length + NAL; check first NAL type
//	FU-A (type 28):          payload[1]: S=bit7, E=bit6, NAL_type=bits[0:4]
func isH264Keyframe(payload []byte) bool {
	if len(payload) < 2 {
		return false
	}
	nalType := payload[0] & 0x1F
	switch nalType {
	case 5, 7, 8: // IDR, SPS, PPS
		return true
	case 24: // STAP-A (RFC 6184 §5.7.1): aggregation packet
		// Layout: [NALU_HDR][size_hi][size_lo][NALU_data...]
		// Need at least 4 bytes to read size and one NALU header byte.
		if len(payload) < 4 {
			return false
		}
		size := int(payload[1])<<8 | int(payload[2])
		if size == 0 {
			// Zero-size NALU is malformed; payload[3] is not a NAL header.
			return false
		}
		if len(payload) < 3+size {
			return false
		}
		firstNAL := payload[3] & 0x1F
		return firstNAL == 5 || firstNAL == 7 || firstNAL == 8
	case 28: // FU-A
		if len(payload) < 2 {
			return false
		}
		startBit := (payload[1] >> 7) & 0x1
		fuNALType := payload[1] & 0x1F
		return startBit == 1 && (fuNALType == 5 || fuNALType == 7 || fuNALType == 8)
	}
	return false
}
