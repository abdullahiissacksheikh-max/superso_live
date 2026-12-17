package engine

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
)

func TestManagedDatabaseStateOverridesCachedAllowAndRestore(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	user := "user"
	c := arch04Client(project, &user)
	rules := &fakeRules{allow: map[string]bool{"notes|list|user": true}}
	h.SetDatabaseReadAuthorizer(rules.fn)
	var mu sync.Mutex
	version := "1"
	blocked := false
	h.SetDatabaseCollectionStateGuard(func(context.Context, uuid.UUID, string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		if blocked {
			return "", errors.New("managed tombstone")
		}
		return version, nil
	})
	if !h.databaseReadAllowed(c, "database:notes") {
		t.Fatal("active collection denied")
	}
	mu.Lock()
	blocked = true
	version = "2"
	mu.Unlock()
	if h.databaseReadAllowed(c, "database:notes") {
		t.Fatal("cached allow bypassed managed tombstone")
	}
	rules.set("notes|list|user", false)
	mu.Lock()
	blocked = false
	version = "3"
	mu.Unlock()
	if h.databaseReadAllowed(c, "database:notes") {
		t.Fatal("restored deny-live reused pre-delete allow cache")
	}
}
func TestOldInflightDatabaseDecisionCannotPoisonNewStateCache(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	user := "user"
	c := arch04Client(project, &user)
	var mu sync.Mutex
	version := "1"
	calls := 0
	started, release := make(chan struct{}), make(chan struct{})
	h.SetDatabaseCollectionStateGuard(func(context.Context, uuid.UUID, string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		return version, nil
	})
	h.SetDatabaseReadAuthorizer(func(context.Context, uuid.UUID, string, string, *string) bool {
		mu.Lock()
		calls++
		first := calls == 1
		mu.Unlock()
		if first {
			close(started)
			<-release
			return true
		}
		return false
	})
	done := make(chan bool, 1)
	go func() { done <- h.databaseReadAllowed(c, "database:notes") }()
	<-started
	mu.Lock()
	version = "3"
	mu.Unlock()
	if !h.databaseCollectionActive(project, "database:notes") {
		t.Fatal("restored collection state unavailable")
	}
	close(release)
	<-done
	if h.databaseReadAllowed(c, "database:notes") {
		t.Fatal("late old-generation allow reused after restore")
	}
}

func TestDispatcherRechecksManagedStateBeforeCachedSubscription(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	user := "user"
	c := arch04Client(project, &user)
	d := NewDispatcher(h)
	rules := &fakeRules{allow: map[string]bool{"notes|list|user": true}}
	h.SetDatabaseReadAuthorizer(rules.fn)
	var mu sync.Mutex
	blocked := false
	h.SetDatabaseCollectionStateGuard(func(context.Context, uuid.UUID, string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		if blocked {
			return "", errors.New("deleted")
		}
		return "1", nil
	})
	if !h.databaseReadAllowed(c, "database:notes") {
		t.Fatal("initial allow unavailable")
	}
	mu.Lock()
	blocked = true
	mu.Unlock()
	// Register in the real hub loop; do not race it by consuming its private queue.
	h.clientsMu.Lock()
	h.clients[c] = struct{}{}
	h.clientsMu.Unlock()
	d.Handle(c, InboundMessage{Type: "subscribe", Channel: "database:notes", ID: "after-delete"})
	response, ok := next(t, c)
	if !ok || response.Type != "error" || response.Code != "ACCESS_DENIED" {
		t.Fatalf("cached subscribe bypassed tombstone: %+v", response)
	}
}

func TestOlderCollectionStateCompletionCannotRegressGeneration(t *testing.T) {
	h := NewHub(nil)
	project := uuid.New()
	var mu sync.Mutex
	calls := 0
	started, release := make(chan struct{}), make(chan struct{})
	h.SetDatabaseCollectionStateGuard(func(context.Context, uuid.UUID, string) (string, error) {
		mu.Lock()
		calls++
		first := calls == 1
		mu.Unlock()
		if first {
			close(started)
			<-release
			return "1", nil
		}
		return "3", nil
	})
	old := make(chan bool, 1)
	go func() { old <- h.databaseCollectionActive(project, "database:notes") }()
	<-started
	if !h.databaseCollectionActive(project, "database:notes") {
		t.Fatal("new generation rejected")
	}
	close(release)
	if <-old {
		t.Fatal("old completed state was accepted")
	}
	if h.databaseStateVersion(project) != "3" {
		t.Fatal("observed generation regressed")
	}
}
