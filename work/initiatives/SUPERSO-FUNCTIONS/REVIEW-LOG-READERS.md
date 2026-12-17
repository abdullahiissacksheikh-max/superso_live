# Independent log-reader review

Reviewer: root. Author: sdk. Status: PASSED for locally verified read-only foundations. Updated: 2026-12-11T21:47:20.040312+00:00

63 logs/migrations race-test cases and vet passed. Reader unit custody is explicitly simulated; actual object custody, W03, closure persistence, retention and stage acceptance are not established. Tests never execute function source. Final log: .run/functions/log-reader-independent-lr03-final.jsonl.

LR01: actual PostgreSQL quota-before-lease writer blocked by lease-before-quota reader. LR02: an index attached to the owning physical lease but declaring another existing parent disappeared behind the parent filter and produced false complete-empty. Both failed reviewer regressions are retained at .run/functions/log-reader-review-findings.jsonl. Corrected quota lock order and parent-OR-physical-index validation pass.

LR03: terminal consumed job without physical lease history was treated as pristine. Failed reviewer regression retained at .run/functions/log-reader-review-history-finding.jsonl. Correction checks positive consumed counters/assignment fields, exact retained history and legitimate terminal generation fencing; unknown history returns unavailable.

Reviewed native owner/environment ancestry, charged log objects, bounded UTF8/hash/size custody, exact signed cursor/filter/snapshot/poll behavior, retry sequence0 and retention bookmarks, explicit worker/unspecified provenance, nullable historical closure and no fabricated delivery. Bare after_sequence is only unambiguous for zero/one physical lease; opaque cursors preserve later retries. Native HTTP and007 registration are subsequent integration deltas, not approved by this source review.

| File | SHA256 |
| --- | --- |
| `backend/internal/modules/functions/logs/history.go` | `0255eedc00bd76816331dfee13097852daef2199e89d36e52d3c61837d54513d` |
| `backend/internal/modules/functions/logs/logs_test.go` | `2c03f7ace605a8267670f20b21b7d36c129d3d51a3543d9f6444ec0a14a2ff51` |
| `backend/internal/modules/functions/logs/model.go` | `ee95775a4c7de9360ef6b8ac5cfb1c86f748157fe7a9660dc7a6545d8f72d7bf` |
| `backend/internal/modules/functions/logs/read.go` | `394465cea6dc558dc952506c2c50dbf4792fa408cd4a11cfb8c8f16c805e06b3` |
| `backend/internal/modules/functions/logs/review_test.go` | `92fc4e1afc99971c5d74ae3b31bed37bfee0ae4e3b45c01a3fdde8501c49cd96` |
| `backend/internal/modules/functions/migrations/007_lease_log_closure.sql` | `2666bb21d4b1e0f1fa7051f263f8eeb82cad36dec374afd3361f5ab8ae3fd454` |
