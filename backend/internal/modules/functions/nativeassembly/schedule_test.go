package nativeassembly

import (
	"context"
	"database/sql"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/supervisorproof"
	"testing"
)

func TestScheduleProfileRequiresRegistration(t *testing.T) {
	db := new(sql.DB)
	p := &supervisorproof.Policy{DB: db, Proof: new(supervisorproof.Authority)}
	s := Supervised{Authority: p, Config: RuntimeConfig{Services: Config{DB: db}}}
	if err := s.configureSchedules(context.Background(), p, "key", nil); err != migrations.ErrTriggerHeld || s.Schedules != nil {
		t.Fatal("unregistered schedule plane", err)
	}
}
