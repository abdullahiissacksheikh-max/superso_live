package errors

import (
	stderrors "errors"
	"fmt"
	"testing"
)

func TestEveryCodeHasAClientStatus(t *testing.T) {
	for code, st := range status {
		if st < 400 || st > 599 {
			t.Fatalf("%s maps to non-error status %d", code, st)
		}
		if code != CodeInternal && st >= 500 {
			t.Fatalf("domain code %s must be a 4xx, got %d", code, st)
		}
	}
	if Code("MEDIA_UNKNOWN").HTTPStatus() != 500 {
		t.Fatal("unknown code must map to 500")
	}
}

func TestWrapHidesCause(t *testing.T) {
	cause := stderrors.New("pq: relation live_sessions does not exist")
	err := fmt.Errorf("outer: %w", Wrap(cause, "load session"))
	if CodeOf(err) != CodeInternal {
		t.Fatalf("CodeOf = %s", CodeOf(err))
	}
	if !stderrors.Is(err, cause) {
		t.Fatal("cause must stay reachable for logging")
	}
	if m := PublicMessage(err); m != "internal server error" {
		t.Fatalf("internal cause leaked: %q", m)
	}
	if m := PublicMessage(New(CodeKicked, "you were removed")); m != "you were removed" {
		t.Fatalf("domain message lost: %q", m)
	}
	if m := PublicMessage(stderrors.New("raw")); m != "internal server error" {
		t.Fatalf("non-media error leaked: %q", m)
	}
}

func TestIs(t *testing.T) {
	if !Is(ErrSessionNotFound, CodeSessionNotFound) || Is(nil, CodeSessionNotFound) || Is(ErrSessionEnded, CodeConflict) {
		t.Fatal("Is mismatch")
	}
}
