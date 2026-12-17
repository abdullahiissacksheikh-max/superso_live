package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

const HTTPName = "functions_012_http_admission_proof"
const HTTPDigest = "e768454dacfc9549af1186c704b2a2181873780cb14926d530d2eeb9e8cde8e0"

func CheckHTTPStage(ctx context.Context, db *sql.DB) error {
	if CheckTriggerStage(ctx, db) != nil || len(All) < 12 || All[11].Name != HTTPName {
		return ErrTriggerHeld
	}
	sum := sha256.Sum256([]byte(All[11].SQL))
	if hex.EncodeToString(sum[:]) != HTTPDigest {
		return ErrTriggerHeld
	}
	return checkHTTPInstalled(ctx, db)
}
func checkHTTPInstalled(ctx context.Context, db stageReader) error {
	var ok bool
	if db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM public.schema_migrations WHERE name=$1)
 AND EXISTS(SELECT FROM pg_catalog.pg_constraint WHERE conname='functions_impl012_http_link' AND conrelid='public.functions_deliveries'::regclass AND convalidated AND contype='c')
 AND EXISTS(SELECT FROM pg_catalog.pg_index WHERE indexrelid='public.functions_impl012_http_execution'::regclass AND indisvalid AND indisready AND indisunique AND indrelid='public.functions_deliveries'::regclass AND indnkeyatts=1 AND pg_get_indexdef(indexrelid,1,true)='http_execution_id' AND pg_get_expr(indpred,indrelid)='(http_execution_id IS NOT NULL)')
 AND (SELECT count(*) FROM pg_catalog.pg_trigger WHERE tgenabled IN ('O','A') AND tgqual IS NULL AND tgattr=''::int2vector AND tgfoid=to_regprocedure('public.'||quote_ident(tgname)||'()') AND (
 (tgname='functions_impl012_http_guard' AND tgrelid='public.functions_deliveries'::regclass AND tgtype=31) OR
 (tgname='functions_impl012_http_final' AND tgrelid='public.functions_deliveries'::regclass AND tgtype=21 AND tgdeferrable AND tginitdeferred) OR
 (tgname='functions_impl012_http_execution' AND tgrelid='public.functions_executions'::regclass AND tgtype=19)))=3`, HTTPName).Scan(&ok) != nil || !ok {
		return ErrTriggerHeld
	}
	return nil
}
