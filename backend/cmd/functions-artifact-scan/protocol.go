package main

import (
	"encoding/binary"
	"io"
)

func protocol(stream io.ReadWriter, p policy, r io.Reader) error {
	var want string
	if r == nil {
		if _, e := io.WriteString(stream, "zVERSION\x00"); e != nil {
			return denied
		}
		want = p.Version + "\x00"
	} else {
		if _, e := io.WriteString(stream, "zINSTREAM\x00"); e != nil {
			return denied
		}
		var buf [32772]byte
		defer clear(buf[:])
		for {
			n, err := r.Read(buf[4:])
			if n > 0 {
				binary.BigEndian.PutUint32(buf[:4], uint32(n))
				if _, e := stream.Write(buf[:4+n]); e != nil {
					return denied
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil || n == 0 {
				return denied
			}
		}
		if _, e := stream.Write([]byte{0, 0, 0, 0}); e != nil {
			return denied
		}
		want = "stream: OK\x00"
	}
	reply, e := io.ReadAll(io.LimitReader(stream, int64(len(want)+1)))
	if e != nil || string(reply) != want {
		return denied
	}
	return nil
}
