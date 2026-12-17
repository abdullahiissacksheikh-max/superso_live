package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckpoint(t *testing.T) {
	state := t.TempDir()
	if e := os.Chmod(state, 0700); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	unlock, e := consume(state, now)
	if e != nil {
		t.Fatal(e)
	}
	if u, e := consume(state, now.Add(time.Second)); e == nil {
		u()
		t.Fatal("concurrent consumer")
	}
	unlock()
	for _, at := range []time.Time{now, now.Add(-time.Hour)} {
		if _, e := consume(state, at); e != errRetained {
			t.Fatal("accepted replay")
		}
	}
	unlock, e = consume(state, now.Add(time.Nanosecond))
	if e != nil {
		t.Fatal(e)
	}
	unlock()
	if os.WriteFile(filepath.Join(state, "last"), []byte("damaged"), 0600) != nil {
		t.Fatal("fixture")
	}
	if _, e := consume(state, now.Add(time.Hour)); e == nil {
		t.Fatal("reset damaged checkpoint")
	}
}
