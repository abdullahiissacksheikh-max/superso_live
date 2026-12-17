package triggerauthority

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// This is synthetic shape metadata, not an authenticated admission or SQL proof.
func TestReviewProofDecodeStrictMetadata(t *testing.T) {
	id := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	h := strings.Repeat("a", 64)
	start := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	p := Proof{Schema: Schema, ProjectID: id, Environment: "development", FunctionID: id,
		DeliveryID: id, TriggerID: id, EventID: id, TriggerRevision: 1,
		TriggerSnapshotSHA256: h, PayloadSHA256: h, ScheduleSHA256: h,
		ExecutionID: id, DeploymentID: id, ConfigurationID: id, InputObjectID: id,
		PolicyEpoch: 0, AdmittedAt: start, DeadlineAt: start.Add(time.Second),
		InputSHA256: h, InputBytes: 1, InputMAC: h, InputMACKeyID: "m1",
		InputBindingSHA256: h, AnchorSHA256: h}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal("synthetic shape encoding failed")
	}
	if _, err := Decode(raw); err != nil {
		t.Fatal("canonical shape control rejected")
	}
	for name, candidate := range map[string]string{
		"duplicate_schema":         `{"schema":"wrong",` + string(raw[1:]),
		"casefolded_schema":        strings.Replace(string(raw), `"schema"`, `"SCHEMA"`, 1),
		"missing_zero_epoch":       strings.Replace(string(raw), `,"policy_epoch":0`, "", 1),
		"offset_timestamp":         strings.Replace(string(raw), "2026-12-12T00:00:00Z", "2026-12-12T03:00:00+03:00", 1),
		"submicrosecond_timestamp": strings.Replace(string(raw), "2026-12-12T00:00:00Z", "2026-12-12T00:00:00.000000001Z", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Decode([]byte(candidate)); err == nil {
				t.Fatal("noncanonical or incomplete proof metadata accepted")
			}
		})
	}
}
