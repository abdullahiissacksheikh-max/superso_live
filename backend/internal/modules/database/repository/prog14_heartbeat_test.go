package repository

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/model"
)

func heartbeatPG(t *testing.T) (*indexRepository, model.IndexJob, uuid.UUID) {
	t.Helper()
	raw := os.Getenv("PROG14_INDEXES_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PostgreSQL PROG14_INDEXES_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.Path != "/prog14_indexes" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture heartbeat database")
	}
	admin, err := database.Connect(raw)
	if err != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "heartbeat_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	if _, err = db.Exec(`CREATE TABLE db_index_jobs(project_id uuid,operation_id uuid,id uuid,state text,lease_id uuid,lease_until timestamptz,last_heartbeat timestamptz,updated_at timestamptz)`); err != nil {
		t.Fatal(err)
	}
	job := model.IndexJob{ProjectID: uuid.New(), OperationID: uuid.New(), ID: uuid.New()}
	lease := uuid.New()
	if _, err = db.Exec(`INSERT INTO db_index_jobs(project_id,operation_id,id,state,lease_id,lease_until)VALUES($1,$2,$3,'building',$4,NOW()-INTERVAL '1 second')`, job.ProjectID, job.OperationID, job.ID, lease); err != nil {
		t.Fatal(err)
	}
	return &indexRepository{db: db}, job, lease
}
func TestPROG14BuildHeartbeatRenewsAndCancelsLostOwnership(t *testing.T) {
	repo, job, lease := heartbeatPG(t)
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	stop := repo.startIndexBuildHeartbeat(ctx, job, lease, 5*time.Millisecond, cancel)
	defer stop()
	deadline := time.Now().Add(2 * time.Second)
	renewed := false
	for time.Now().Before(deadline) {
		if err := repo.db.QueryRow(`SELECT lease_until>NOW()+INTERVAL '4 minutes' AND last_heartbeat IS NOT NULL FROM db_index_jobs WHERE project_id=$1 AND id=$2`, job.ProjectID, job.ID).Scan(&renewed); err != nil {
			t.Fatal(err)
		}
		if renewed {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !renewed {
		t.Fatal("build lease was not renewed")
	}
	foreign := uuid.New()
	if _, err := repo.db.Exec(`UPDATE db_index_jobs SET lease_id=$3 WHERE project_id=$1 AND id=$2`, job.ProjectID, job.ID, foreign); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ctx.Done():
		if !errors.Is(context.Cause(ctx), model.ErrIndexLeaseLost) {
			t.Fatal("wrong cancellation cause")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("lost build ownership did not cancel DDL context")
	}
	stop()
	var actual uuid.UUID
	if err := repo.db.QueryRow(`SELECT lease_id FROM db_index_jobs WHERE project_id=$1 AND id=$2`, job.ProjectID, job.ID).Scan(&actual); err != nil || actual != foreign {
		t.Fatal("heartbeat modified foreign lease", err)
	}
}
func TestPROG14BuildHeartbeatStorageFailureCancelsAndIntentionalStopDoesNot(t *testing.T) {
	for _, storageFailure := range []bool{true, false} {
		t.Run(map[bool]string{true: "storage failure", false: "normal stop"}[storageFailure], func(t *testing.T) {
			repo, job, lease := heartbeatPG(t)
			ctx, cancel := context.WithCancelCause(context.Background())
			defer cancel(nil)
			stop := repo.startIndexBuildHeartbeat(ctx, job, lease, 5*time.Millisecond, cancel)
			defer stop()
			if storageFailure {
				if _, err := repo.db.Exec(`DROP TABLE db_index_jobs`); err != nil {
					t.Fatal(err)
				}
				select {
				case <-ctx.Done():
					if !errors.Is(context.Cause(ctx), model.ErrIndexLeaseLost) {
						t.Fatal("storage error did not fence build")
					}
				case <-time.After(2 * time.Second):
					t.Fatal("heartbeat storage failure left build active")
				}
			} else {
				stop()
				if context.Cause(ctx) != nil {
					t.Fatal("normal heartbeat shutdown cancelled valid build")
				}
			}
		})
	}
}
