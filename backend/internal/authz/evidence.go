package authz

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// WouldDenyBucket is a persisted aggregate, never a request/event log. Buffered
// best-effort counts may not yet be persisted; this read does not flush writes.
type WouldDenyBucket struct {
	Day     string `json:"day"`
	Service string `json:"service"`
	Policy  string `json:"policy"`
	Count   int64  `json:"count"`
}

func (s *Store) WouldDenyBucketsTx(ctx context.Context, tx *sql.Tx, project uuid.UUID, from, to time.Time) ([]WouldDenyBucket, error) {
	rows, err := tx.QueryContext(ctx, `SELECT day::text,policy,count FROM project_policy_would_deny WHERE project_id=$1 AND day BETWEEN $2::date AND $3::date ORDER BY day DESC,policy`, project, from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []WouldDenyBucket{}
	for rows.Next() {
		var bucket WouldDenyBucket
		if err = rows.Scan(&bucket.Day, &bucket.Policy, &bucket.Count); err != nil {
			return nil, err
		}
		// Only the existing three report-only enforcement services contribute
		// supported evidence. Unknown stored identifiers are not advertised.
		switch bucket.Policy {
		case PolicyNotificationsSend:
			bucket.Service = "notifications"
		case PolicyStorageWrite, PolicyStorageManage:
			bucket.Service = "storage"
		case PolicyAIChat:
			bucket.Service = "ai"
		default:
			continue
		}
		result = append(result, bucket)
	}
	return result, rows.Err()
}
