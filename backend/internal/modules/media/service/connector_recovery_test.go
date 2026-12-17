package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRTMPPullLifecycle(t *testing.T) {
	for _, scenario := range []string{"stalled", "failed", "approval", "end", "cancel", "empty"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			done := make(chan error, 1)
			activity := make(chan struct{}, 2)
			failed := make(chan struct{}, 1)
			if scenario == "empty" {
				done <- nil
			} else {
				activity <- struct{}{}
				go func() {
					<-ctx.Done()
					select {
					case done <- ctx.Err():
					default:
					}
				}()
			}
			calls := 0
			denied := errors.New("rejected")
			err := supervisePull(ctx, cancel, done, activity, failed, func() error {
				calls++
				switch scenario {
				case "failed":
					failed <- struct{}{}
				case "approval":
					return denied
				case "end":
					done <- nil
				case "cancel":
					cancel()
				case "stalled":
					activity <- struct{}{}
				}
				return nil
			}, 80*time.Millisecond)
			want := errIngestStalled
			switch scenario {
			case "approval":
				want = denied
			case "end":
				want = nil
			case "cancel":
				want = context.Canceled
			}
			if !errors.Is(err, want) || calls > 1 || scenario != "empty" && calls != 1 {
				t.Fatalf("unexpected outcome %v %d", err, calls)
			}
			if scenario != "end" && scenario != "empty" && ctx.Err() == nil {
				t.Fatal("process not stopped")
			}
		})
	}
}
func TestSIPSingleLocalProfile(t *testing.T) {
	const profile = "c=IN IP4 127.0.0.1\r\nm=audio 40100 RTP/AVP 111\r\na=rtpmap:111 opus/48000/2\r\na=sendrecv\r\n"
	if _, err := parseOpusAnswer(profile); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"c=IN IP4 192.0.2.4", "a=recvonly", "a=sendonly", "a=inactive", "a=rtpmap:111 PCMA/8000", "m=audio 41000 RTP/AVP 111"} {
		if _, err := parseOpusAnswer(profile + suffix + "\r\n"); err == nil {
			t.Fatal("accepted conflicting audio profile")
		}
	}
}
