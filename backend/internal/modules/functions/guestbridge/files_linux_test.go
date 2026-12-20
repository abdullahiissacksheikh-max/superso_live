package guestbridge

import "testing"

func TestFileIdentityDeniesReservedIDs(t *testing.T) {
	for _, ids := range [][2]uint32{{0, 1}, {1, 0}, {1, ^uint32(0)}, {^uint32(0), 1}} {
		if e := withVMFiles(VMEndpoint{UID: ids[0], GID: ids[1]}, func() error { return nil }); e != ErrUnavailable {
			t.Fatal("reserved id")
		}
	}
}
