package guestbuild

import (
	"bytes"
	"encoding/binary"
	"io"
	"superso.io/core/internal/modules/functions/guestbridge"
	"testing"
)

type recoveryHeaderOnly struct {
	header    []byte
	bodyReads int
}

func (r *recoveryHeaderOnly) Read(p []byte) (int, error) {
	if len(r.header) == 0 {
		r.bodyReads++
		return 0, io.ErrUnexpectedEOF
	}
	n := copy(p, r.header)
	r.header = r.header[n:]
	return n, nil
}

type recoveryOneByte struct{ r *bytes.Reader }

func (r recoveryOneByte) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.r.Read(p)
}

func TestBuilderRecoveryFrameBoundRejectsBeforeBodyRead(t *testing.T) {
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], guestbridge.MaxBuilderAssignmentBytes+1)
	r := &recoveryHeaderOnly{header: header[:]}
	if _, e := readBuilderAssignment(r); e == nil || r.bodyReads != 0 {
		t.Fatal("oversized declared assignment read body", e, r.bodyReads)
	}
}
func TestBuilderRecoveryFrameAcceptsExactCapFragmentedAndPreservesBytes(t *testing.T) {
	original := bytes.Repeat([]byte{0x75}, guestbridge.MaxBuilderAssignmentBytes)
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(original)))
	frame := append(header[:], original...)
	raw, e := readBuilderAssignment(recoveryOneByte{bytes.NewReader(frame)})
	if e != nil || !bytes.Equal(raw, original) {
		t.Fatal("fragmented exact-cap assignment changed", e)
	}
	raw[0] ^= 1
	if original[0] != 0x75 {
		t.Fatal("parsed assignment aliases caller framing memory")
	}
}
