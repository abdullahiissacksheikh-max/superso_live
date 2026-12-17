package triggerauthority

import (
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"testing"
	"time"
)

func finiteProofFixture() Proof {
	return Proof{Schema: Schema, ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), DeliveryID: uuid.New(), TriggerID: uuid.New(), EventID: uuid.New(), TriggerRevision: 1, TriggerSnapshotSHA256: strings.Repeat("a", 64), ScheduleSHA256: strings.Repeat("b", 64), PayloadSHA256: strings.Repeat("b", 64), ExecutionID: uuid.New(), DeploymentID: uuid.New(), ConfigurationID: uuid.New(), InputObjectID: uuid.New(), PolicyEpoch: 0, AdmittedAt: time.Unix(1, 0).UTC(), DeadlineAt: time.Unix(2, 0).UTC(), InputSHA256: strings.Repeat("c", 64), InputBytes: 4, InputMAC: strings.Repeat("d", 64), InputMACKeyID: "dedicated-test-v1", InputBindingSHA256: strings.Repeat("e", 64), AnchorSHA256: strings.Repeat("f", 64)}
}
func TestProofFiniteStrictDecodeDoesNotInventLegacyIdentity(t *testing.T) {
	p := finiteProofFixture()
	b, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	if got, e := Decode(b); e != nil || got != p {
		t.Fatal("valid finite proof", e)
	}
	for _, change := range []func(*Proof){func(p *Proof) { p.Schema = "signed_http" }, func(p *Proof) { p.InputBytes = 0 }, func(p *Proof) { p.InputBytes = 262145 }, func(p *Proof) { p.InputMACKeyID = "" }, func(p *Proof) { p.InputMAC = "invalid" }, func(p *Proof) { p.DeliveryID = uuid.Nil }, func(p *Proof) { p.PolicyEpoch = -1 }, func(p *Proof) { p.DeadlineAt = p.AdmittedAt }} {
		q := p
		change(&q)
		raw, _ := json.Marshal(q)
		if _, e := Decode(raw); e == nil {
			t.Fatal("invalid identity accepted")
		}
	}
	for _, raw := range []string{`null`, `{}`, string(b) + `{}`, strings.TrimSuffix(string(b), "}") + `,"unknown":true}`, strings.Repeat(" ", MaxProofBytes+1)} {
		if _, e := Decode([]byte(raw)); e == nil {
			t.Fatal("invalid envelope accepted")
		}
	}
}

func TestProofStrictShapeOriginalEncodingAndClockSpelling(t *testing.T) {
	p := finiteProofFixture()
	p.ProjectID = uuid.MustParse("abcdef01-abcd-4abc-8abc-abcdef012345")
	b, _ := json.Marshal(p)
	for _, raw := range [][]byte{append([]byte(`{"schema":"wrong",`), b[1:]...), []byte(strings.Replace(string(b), `"schema"`, `"SCHEMA"`, 1)), []byte(strings.Replace(string(b), `,"policy_epoch":0`, "", 1)), []byte(strings.Replace(string(b), `"policy_epoch":0`, `"policy_epoch":-0`, 1)), []byte(strings.Replace(string(b), `1970-01-01T00:00:01Z`, `1970-01-01T03:00:01+03:00`, 1)), []byte(strings.Replace(string(b), `1970-01-01T00:00:01Z`, `1970-01-01T00:00:01.000000001Z`, 1)), []byte(strings.Replace(string(b), p.ProjectID.String(), strings.ToUpper(p.ProjectID.String()), 1)), append([]byte{255}, b...)} {
		if _, e := Decode(raw); e == nil {
			t.Fatal("ambiguous original proof encoding accepted")
		}
	}
	// SQL writer emits six digits, including trailing zeroes; Go typed encoding
	// may omit them. Both are exact UTC microsecond spellings with equal meaning.
	if _, e := Decode([]byte(strings.Replace(string(b), `1970-01-01T00:00:01Z`, `1970-01-01T00:00:01.000000Z`, 1))); e != nil {
		t.Fatal("SQL fixed microsecond shape rejected", e)
	}
}
