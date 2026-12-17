package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
)

const DocumentName = "functions_013_document_admission_proof"
const DocumentDigest = "5accb27661c35bb75f0e217071843686d83020765a98676d68ac940f5db4d69c"

func CheckDocumentStage(ctx context.Context, db *sql.DB) error {
	if CheckHTTPStage(ctx, db) != nil || len(All) < 13 || All[12].Name != DocumentName {
		return ErrTriggerHeld
	}
	sum := sha256.Sum256([]byte(All[12].SQL))
	if hex.EncodeToString(sum[:]) != DocumentDigest {
		return ErrTriggerHeld
	}
	return checkDocumentInstalled(ctx, db)
}
func checkDocumentInstalled(ctx context.Context, db stageReader) error {
	var ok bool
	if db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM public.schema_migrations WHERE name=$1)
 AND EXISTS(SELECT FROM pg_catalog.pg_constraint WHERE conname='functions_impl013_document_link' AND conrelid='public.functions_deliveries'::regclass AND convalidated AND contype='c')
 AND EXISTS(SELECT FROM pg_catalog.pg_index WHERE indexrelid='public.functions_impl013_document_execution'::regclass AND indisvalid AND indisready AND indisunique AND indrelid='public.functions_deliveries'::regclass AND indnkeyatts=1 AND pg_get_indexdef(indexrelid,1,true)='document_execution_id' AND pg_get_expr(indpred,indrelid)='(document_execution_id IS NOT NULL)')
 AND (SELECT count(*) FROM pg_catalog.pg_trigger WHERE tgenabled IN ('O','A') AND tgqual IS NULL AND tgattr=''::int2vector AND tgfoid=to_regprocedure('public.'||quote_ident(tgname)||'()') AND (
 (tgname='functions_impl013_document_guard' AND tgrelid='public.functions_deliveries'::regclass AND tgtype=31) OR
 (tgname='functions_impl013_document_final' AND tgrelid='public.functions_deliveries'::regclass AND tgtype=21 AND tgdeferrable AND tginitdeferred) OR
 (tgname='functions_impl013_document_execution' AND tgrelid='public.functions_executions'::regclass AND tgtype=19) OR (tgname='functions_impl013_source' AND tgrelid='public.functions_outbox'::regclass AND tgtype=31)))=4`, DocumentName).Scan(&ok) != nil || !ok {
		return ErrTriggerHeld
	}
	return nil
}
