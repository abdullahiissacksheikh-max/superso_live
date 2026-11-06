package middleware

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestLongLivedDashboardSessionFailsClosed(t *testing.T) {
	defer ConfigureAccountLookup(nil)
	id := uuid.New()
	state := AccountState{Role: "developer", Status: "active", SessionVersion: 7}
	var lookupErr error
	ConfigureAccountLookup(func(context.Context, uuid.UUID) (AccountState, error) { return state, lookupErr })
	deadline := time.Now().Add(time.Minute)
	check := func(want bool) {
		t.Helper()
		if got := DashboardSessionActive(context.Background(), id, 7, deadline); got != want {
			t.Fatalf("session active=%v; want %v", got, want)
		}
	}
	check(true)
	state.Status = "inactive"
	check(false)
	state.Status = "active"
	state.SessionVersion = 8
	check(false)
	// Re-enable never restores the stream authenticated at the previous version.
	state.SessionVersion = 9
	check(false)
	state.SessionVersion = 7
	state.Deactivated = true
	check(false)
	state.Deactivated = false
	state.MustChangePassword = true
	check(false)
	state.MustChangePassword = false
	state.Role = "unknown"
	check(false)
	state.Role = "developer"
	lookupErr = errors.New("database offline")
	check(false)
	lookupErr = nil
	deadline = time.Now().Add(-time.Second)
	check(false)
	deadline = time.Now().Add(time.Minute)
	ConfigureAccountLookup(nil)
	check(false)
}
