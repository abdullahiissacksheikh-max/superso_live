package engine

import (
	"context"
	"github.com/google/uuid"
	"strconv"
	"strings"
)

// DatabaseCollectionStateGuard is uncached resource-state authorization. Its
// version changes on provision/tombstone/restore; even trusted/cached rule
// decisions cannot override a tombstone or a restored deny-live configuration.
type DatabaseCollectionStateGuard func(context.Context, uuid.UUID, string) (string, error)

func (h *Hub) SetDatabaseCollectionStateGuard(guard DatabaseCollectionStateGuard) {
	h.dbAuthzMu.Lock()
	h.dbStateGuard = guard
	h.dbStateVersions = map[uuid.UUID]string{}
	h.dbAuthzMu.Unlock()
}
func (h *Hub) databaseCollectionActive(project uuid.UUID, channel string) bool {
	collection, _, isDatabase, valid := databaseChannelTarget(channel)
	if !isDatabase {
		return true
	}
	if !valid {
		return false
	}
	h.dbAuthzMu.RLock()
	guard := h.dbStateGuard
	h.dbAuthzMu.RUnlock()
	if guard == nil {
		return true
	} // existing standalone hub fixtures have no managed resources
	ctx, cancel := context.WithTimeout(context.Background(), databaseAuthTimeout)
	defer cancel()
	version, e := guard(ctx, project, collection)
	if e != nil || version == "" {
		return false
	}
	numeric, e := strconv.ParseUint(version, 10, 63)
	if e != nil || numeric == 0 {
		return false
	}
	h.dbAuthzMu.Lock()
	if h.dbStateVersions == nil {
		h.dbStateVersions = map[uuid.UUID]string{}
	}
	previous, known := h.dbStateVersions[project]
	old, _ := strconv.ParseUint(previous, 10, 63)
	if known && numeric < old {
		h.dbAuthzMu.Unlock()
		return false
	}
	// Never erase an observed generation while older requests may still finish.
	// At the bounded project ceiling, deny new entries rather than regress state.
	if !known && len(h.dbStateVersions) >= 10000 {
		h.dbAuthzMu.Unlock()
		return false
	}
	changed := !known || previous != version
	h.dbStateVersions[project] = version
	h.dbAuthzMu.Unlock()
	if changed {
		h.dbAuthCacheMu.Lock()
		prefix := project.String() + "|"
		for key := range h.dbAuthCache {
			if strings.HasPrefix(key, prefix) {
				delete(h.dbAuthCache, key)
			}
		}
		h.dbAuthCacheMu.Unlock()
	}
	return true
}

func (h *Hub) databaseStateVersion(project uuid.UUID) string {
	h.dbAuthzMu.RLock()
	defer h.dbAuthzMu.RUnlock()
	return h.dbStateVersions[project]
}

func (h *Hub) hasDatabaseStateGuard() bool {
	h.dbAuthzMu.RLock()
	defer h.dbAuthzMu.RUnlock()
	return h.dbStateGuard != nil
}
