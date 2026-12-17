package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
)

const TriggerName = "functions_011_trigger_admission_proof"
const TriggerDigest = "99ac9eb8ce0b7c4a5d68884cb78e8b732029b0d5558e26afd5567af713928459"

var ErrTriggerHeld = errors.New("trigger proof registration or stage verification pending")

// CheckTriggerStage is read-only. Neither the presence of the file nor a
// manually created column can authorize scheduling. Registration remains an
// explicit reviewed change to All, separate from any shared-stage operation.
func CheckTriggerStage(ctx context.Context, db *sql.DB) error {
	if len(All) < 11 || All[10].Name != TriggerName || db == nil {
		return ErrTriggerHeld
	}
	sum := sha256.Sum256([]byte(All[10].SQL))
	if hex.EncodeToString(sum[:]) != TriggerDigest {
		return ErrTriggerHeld
	}
	return checkInstalled(ctx, db)
}

type stageReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func checkInstalled(ctx context.Context, db stageReader) error {
	var ok bool
	if db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM public.schema_migrations WHERE name=$1)
 AND EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema='public' AND table_name='functions_deliveries' AND column_name='admission_proof' AND data_type='jsonb')
 AND to_regprocedure('public.functions_impl011_shape(jsonb)') IS NOT NULL
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_constraint WHERE conname='functions_impl011_known_shape'
 AND conrelid='public.functions_deliveries'::regclass AND contype='c' AND convalidated
 AND pg_get_expr(conbin,conrelid)='functions_impl011_shape(admission_proof)')
 AND EXISTS(SELECT 1 FROM pg_catalog.pg_index WHERE indexrelid='public.functions_impl011_known_execution'::regclass
 AND indrelid='public.functions_deliveries'::regclass AND indisvalid AND indisready AND indisunique
 AND indnkeyatts=3 AND pg_get_indexdef(indexrelid,1,true)='project_id'
 AND pg_get_indexdef(indexrelid,2,true)='environment' AND pg_get_indexdef(indexrelid,3,true)='execution_id'
 AND pg_get_expr(indpred,indrelid)='(admission_proof IS NOT NULL)')
 AND (SELECT count(*) FROM pg_catalog.pg_trigger WHERE tgenabled IN ('O','A')
 AND tgqual IS NULL AND tgattr=''::int2vector AND tgfoid=to_regprocedure('public.'||quote_ident(tgname)||'()') AND
 ((tgname='functions_impl011_final_graph' AND tgtype=21 AND tgdeferrable AND tginitdeferred AND tgrelid='public.functions_deliveries'::regclass)
 OR (tgname='functions_impl011_delivery_guard' AND tgtype=31 AND tgrelid='public.functions_deliveries'::regclass)
 OR (tgname='functions_impl011_execution_guard' AND tgtype=19 AND tgrelid='public.functions_executions'::regclass)))=3`, TriggerName).Scan(&ok) != nil || !ok {
		return ErrTriggerHeld
	}
	return nil
}
