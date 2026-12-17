package workerobjects

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/custody"
)

func TestDownloadRetainsBudgetUntilCloseAndClearsBuffer(t *testing.T) {
	b, e := custody.NewTransferBudget(1)
	if e != nil {
		t.Fatal(e)
	}
	release, e := b.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	raw := []byte("trusted transfer fixture")
	d := &download{ctx: ctx, data: raw, reader: bytes.NewReader(raw), release: release, cancel: cancel}
	if _, e = b.Acquire(context.Background()); e == nil {
		t.Fatal("inflight buffer not charged to budget")
	}
	out, e := io.ReadAll(d)
	if e != nil || string(out) != string(raw) {
		t.Fatal("download changed bytes", e)
	}
	if _, e = b.Acquire(context.Background()); e == nil {
		t.Fatal("EOF released still-owned plaintext buffer")
	}
	d.Close()
	d.Close()
	for _, v := range raw {
		if v != 0 {
			t.Fatal("plaintext buffer retained after close")
		}
	}
	if _, e = d.Read(make([]byte, 1)); e == nil {
		t.Fatal("closed download readable")
	}
	r, e := b.Acquire(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	r()
}
