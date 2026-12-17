package logcapture

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/guestbridge"
)

// Current policy uses owned native SQL; qualification, key provider and appender
// acknowledgements remain simulated. No physical drain/receipt is claimed.
func TestRecoveryGuestInputExactRemainingBinding(t *testing.T) {
	_, c, _ := captureFixture(t)
	cases := map[string]func(*guestbridge.Binding){
		"project":     func(b *guestbridge.Binding) { b.ProjectID = uuid.New() },
		"function":    func(b *guestbridge.Binding) { b.FunctionID = uuid.New() },
		"environment": func(b *guestbridge.Binding) { b.Environment = "staging" },
		"lease":       func(b *guestbridge.Binding) { b.LeaseID = uuid.New() },
		"generation":  func(b *guestbridge.Binding) { b.Generation++ },
		"source":      func(b *guestbridge.Binding) { b.SourceID = uuid.New() },
		"build":       func(b *guestbridge.Binding) { b.BuildID = uuid.New() },
		"runtime":     func(b *guestbridge.Binding) { b.RuntimeKey = "different" },
		"deadline":    func(b *guestbridge.Binding) { b.Deadline = b.Deadline.Add(time.Nanosecond) },
		"kind":        func(b *guestbridge.Binding) { b.Kind = "execution" },
		"deployment":  func(b *guestbridge.Binding) { v := uuid.New(); b.DeploymentID = &v },
		"execution":   func(b *guestbridge.Binding) { v := uuid.New(); b.ExecutionID = &v },
		"image":       func(b *guestbridge.Binding) { b.ImageSHA256 = "different" },
		"adapter":     func(b *guestbridge.Binding) { b.AdapterSHA256 = "different" },
		"application": func(b *guestbridge.Binding) { b.ApplicationSHA256 = "different" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s, e := New(context.Background(), c)
			if e != nil {
				t.Fatal(e)
			}
			b := cloneBinding(c.Binding)
			mutate(&b)
			if s.FinishGuestInput(context.Background(), b) == nil {
				t.Fatal("changed binding finalized")
			}
			if !s.closed || s.stream.pending != nil || s.stream.output != nil || s.policy.Fingerprint() != "" {
				t.Fatal("failed capture retained state")
			}
			if s.FinishGuestInput(context.Background(), c.Binding) == nil {
				t.Fatal("failed capture was reopened")
			}
			s.Abort()
		})
	}
}
func TestRecoveryGuestInputRejectsUnfinishedUTF8AtEOF(t *testing.T) {
	_, c, appender := captureFixture(t)
	s, e := New(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Append(context.Background(), c.Binding, "stdout", []byte{0xf0, 0x9f}); e != nil {
		t.Fatal(e)
	}
	if e = s.FinishGuestInput(context.Background(), c.Binding); e == nil {
		t.Fatal("invalid final UTF8 accepted")
	}
	if len(appender.chunks) != 0 || !s.closed || s.stream.pending != nil || s.stream.output != nil || s.policy.Fingerprint() != "" {
		t.Fatal("invalid tail was published or retained")
	}
}
