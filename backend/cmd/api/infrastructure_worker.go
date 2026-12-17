package main

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbrepo "superso.io/core/internal/modules/database/repository"
	dbservice "superso.io/core/internal/modules/database/service"
	rtengine "superso.io/core/internal/modules/realtime/engine"
)

type databaseOutboxHub interface {
	BroadcastDatabaseAndWait(context.Context, rtengine.BroadcastRequest) error
}

func databaseOutboxPublisher(hub databaseOutboxHub) dbrepo.DocumentRealtimePublisher {
	return func(ctx context.Context, event *dbrepo.DocumentRealtimeEvent) error {
		if event == nil || event.ID == uuid.Nil || event.ProjectID == uuid.Nil || event.Document == nil || event.Document.ProjectID != event.ProjectID || event.Document.Collection != event.Collection || event.Document.DocID != event.DocID || event.EventType != "database.document.deleted" {
			return errors.New("invalid document outbox event")
		}
		doc := event.Document
		owner := ""
		if doc.CreatedBy != nil {
			owner = *doc.CreatedBy
		}
		payload := map[string]interface{}{
			"event_id": event.ID.String(), "event": event.EventType,
			"collection": event.Collection, "doc_id": event.DocID,
			"timestamp": doc.UpdatedAt.UnixMilli(),
			"data": map[string]interface{}{
				"id": doc.ID.String(), "doc_id": doc.DocID, "collection": doc.Collection,
				"path": doc.Path, "data": doc.Data, "version": doc.Version, "updated_at": doc.UpdatedAt,
			},
		}
		// A partial two-channel dispatch may be retried. Stable event_id lets
		// consumers deduplicate. No disconnected-client receipt is promised.
		for _, channel := range []string{"database:" + event.Collection, "database:" + event.Collection + "/" + event.DocID} {
			if err := hub.BroadcastDatabaseAndWait(ctx, rtengine.BroadcastRequest{ProjectID: event.ProjectID, Channel: channel, Event: event.EventType, Data: payload, ActorType: "server", Doc: &rtengine.DocResource{CreatedBy: owner, Data: doc.Data}}); err != nil {
				return err
			}
		}
		return nil
	}
}

// The installed, approved TTL revision supplies recurring authority; no expired
// developer grant is replayed. RunTTLBatch rechecks index/project/collection and
// document state and enforces its per-project budget inside the native service.
func runInfrastructureWorker(ctx context.Context, db *database.DB, indexes dbservice.ManagedIndexService, documents dbservice.TransactionalDocumentService, publish dbrepo.DocumentRealtimePublisher) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var lastProject, lastIndex uuid.UUID
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if ctx.Err() != nil {
				return
			}
			// Dispatch committed events first with a separate budget, even if
			// TTL discovery/builds fail or exhaust their entire tick timeout.
			func() {
				drainCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()
				if _, err := documents.DrainRealtimeOutbox(drainCtx, 100, publish); err != nil {
					reportInfrastructureFailure(drainCtx)
				}
			}()
			func() {
				tickCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
				defer cancel()
				// Keyset rotation prevents a busy early project starving later ones.
				rows, err := db.QueryContext(tickCtx, `SELECT i.project_id,i.id FROM db_indexes i JOIN projects p ON p.id=i.project_id WHERE p.status='active' AND i.state='ready' AND i.physical_verified AND i.index_type='ttl' AND i.ttl->>'state'='active' AND (i.project_id,i.id)>($1::uuid,$2::uuid) ORDER BY i.project_id,i.id LIMIT 20`, lastProject, lastIndex)
				if err != nil {
					reportInfrastructureFailure(tickCtx)
					return
				}
				targets := [][2]uuid.UUID{}
				for rows.Next() {
					var p, id uuid.UUID
					if err = rows.Scan(&p, &id); err != nil {
						break
					}
					targets = append(targets, [2]uuid.UUID{p, id})
				}
				if err == nil {
					err = rows.Err()
				}
				rows.Close()
				if err != nil {
					reportInfrastructureFailure(tickCtx)
					return
				}
				for _, pair := range targets {
					lastProject, lastIndex = pair[0], pair[1]
					if _, err = indexes.RunTTLBatch(tickCtx, pair[0], pair[1], 100); err != nil {
						reportInfrastructureFailure(tickCtx)
					}
				}
				if len(targets) < 20 {
					lastProject, lastIndex = uuid.Nil, uuid.Nil
				}
			}()
		}
	}
}

func reportInfrastructureFailure(ctx context.Context) {
	if ctx.Err() == nil {
		slog.Error("infrastructure worker iteration failed", "code", "INFRASTRUCTURE_WORKER_FAILED")
	}
}
