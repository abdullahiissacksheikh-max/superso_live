package httpingress

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type reviewBudgetReader func([]byte) (int, error)

func (f reviewBudgetReader) Read(p []byte) (int, error) { return f(p) }

func TestBodyBudgetReviewCancellationAtEOFReturnsNoBody(t *testing.T) {
	b, err := NewBodyBudget(1, 3)
	if err != nil {
		t.Fatal("fixture budget unavailable")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var observed []byte
	// Retain only a synthetic instrumentation alias to observe failure cleanup;
	// actual transport readers must follow io.Reader's no-retained-buffer rule.
	r := reviewBudgetReader(func(p []byte) (int, error) {
		observed = p
		for i := range p {
			p[i] = 'x'
		}
		cancel()
		return 1, io.EOF
	})
	body, err := b.Read(ctx, r, 2)
	if body != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation at terminal read exposed an owned body")
	}
	for _, v := range observed {
		if v != 0 {
			t.Fatal("failure cleanup retained bytes outside the reported read length")
		}
	}
	replacement, err := b.Read(context.Background(), strings.NewReader("ok"), 2)
	if err != nil || replacement.Len() != 2 {
		t.Fatal("terminal-read cancellation leaked its reservation")
	}
	defer replacement.Close()
}
