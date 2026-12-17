// Reviewer-owned regression for the distributed project deletion boundary.
package control_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/control"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	mediamigrations "superso.io/core/internal/modules/media/migrations"
	projectdto "superso.io/core/internal/modules/project/dto"
	projecterrors "superso.io/core/internal/modules/project/errors"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	projectrepository "superso.io/core/internal/modules/project/repository"
)

func TestIndependentDeletionFenceSurvivesCleanupGapAndRetry(t *testing.T) {
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functionsmigrations.All, mediamigrations.All} {
		if err := coremigrations.NewRunner(db).Run(ctx, all); err != nil {
			t.Fatal(err)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := db.QueryRow(q, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('native-review','native-review@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','native-review') RETURNING id`, owner)
	id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('review-runtime','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	store := control.Store{DB: db.DB}
	principal := control.Principal{ProjectID: project, DeveloperID: owner}
	if _, err := store.CreateDraft(ctx, principal, uuid.New(), control.Create{Name: "before-delete", RuntimeID: "review-runtime"}); err != nil {
		t.Fatal(err)
	}
	// This zero-byte synthetic object has never had external payload. Its pending
	// state makes the missing-purger path fail closed without faking real erasure.
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','review-never-stored',repeat('a',64),0,'quarantined') RETURNING id`, project)
	if err := (control.Lifecycle{DB: db.DB}).DeleteProject(ctx, project); !errors.Is(err, control.ErrCleanupIncomplete) {
		t.Fatalf("missing cleanup should block: %v", err)
	}
	repo := projectrepository.NewProjectRepository(db)
	checkGap := func() {
		t.Helper()
		var archived bool
		var fences int
		if err := db.QueryRow(`SELECT is_archived AND status='archived' FROM projects WHERE id=$1`, project).Scan(&archived); err != nil || !archived {
			t.Fatalf("project escaped archived fence: %v", err)
		}
		if err := db.QueryRow(`SELECT count(*) FROM functions_operations WHERE project_id=$1 AND kind='internal_project_delete'`, project).Scan(&fences); err != nil || fences != 1 {
			t.Fatalf("durable fence count=%d err=%v", fences, err)
		}
		// The final native DELETE is deliberately delayed. These concurrent requests
		// exercise the exact formerly unprotected gap after metadata cleanup commits.
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 0; i < 4; i++ {
			wg.Add(3)
			go func() {
				defer wg.Done()
				<-start
				if _, err := repo.SetArchived(ctx, project, owner, false, "active"); !errors.Is(err, projecterrors.ErrProjectDeletionFenced) {
					t.Errorf("restore crossed fence: %v", err)
				}
			}()
			go func() {
				defer wg.Done()
				<-start
				req := projectdto.UpdateProjectRequest{Name: "Fixture", Environment: "development", Region: "us", Timezone: "UTC", Color: "blue", Status: "active"}
				if _, err := repo.Update(ctx, project, owner, &req); !errors.Is(err, projecterrors.ErrProjectDeletionFenced) {
					t.Errorf("update crossed fence: %v", err)
				}
			}()
			go func() {
				defer wg.Done()
				<-start
				if _, err := store.CreateDraft(ctx, principal, uuid.New(), control.Create{Name: "recreate-in-gap", RuntimeID: "review-runtime"}); !errors.Is(err, control.ErrConflict) {
					t.Errorf("create crossed fence: %v", err)
				}
			}()
		}
		close(start)
		wg.Wait()
	}
	checkGap()
	if _, err := db.Exec(`UPDATE functions_objects SET state='deleted' WHERE id=$1`, object); err != nil {
		t.Fatal(err)
	}
	// New lifecycle instance models retry after a request/process interruption.
	if err := (control.Lifecycle{DB: db.DB}).DeleteProject(ctx, project); err != nil {
		t.Fatal(err)
	}
	checkGap()
	var functions int
	if err := db.QueryRow(`SELECT count(*) FROM functions_functions WHERE project_id=$1`, project).Scan(&functions); err != nil || functions != 0 {
		t.Fatalf("metadata erasure rows=%d err=%v", functions, err)
	}
	if err := repo.Delete(ctx, project, owner); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM projects WHERE id=$1)+(SELECT count(*) FROM functions_operations WHERE project_id=$1)`, project).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("final atomic project/fence delete rows=%d err=%v", remaining, err)
	}
}
