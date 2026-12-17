package catalog

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/cursor"
)

func TestM33HistoryTimeStrictness(t *testing.T) {
	for _, raw := range []string{"", "2026-01-01", "2026-01-01T00:00:00", "2026-01-01t00:00:00Z", "2026-01-01T00:00:00.1234567890Z", "2026-01-01T00:00:00,1Z", "2026-01-01T00:00:00+24:00", "2026-01-01T00:00:00+00:60", "0000-01-01T00:00:00Z", "0001-01-01T00:00:00+00:01", "9999-12-31T23:59:59.999999999Z", "9999-12-31T23:59:59-00:01", "2026-02-30T00:00:00Z", "2026-01-01T00:00:60Z"} {
		t.Run(raw, func(t *testing.T) {
			if _, _, err := historyTime(raw); err != ErrInvalid {
				t.Fatal("expected invalid")
			}
		})
	}
	for _, raw := range []string{"0001-01-01T00:00:00Z", "9999-12-31T23:59:59.999999Z", "1600-01-01T00:00:00.000000001Z", "2500-01-01T00:00:00.000000001Z", "2026-01-01T01:00:00.123456789+01:00"} {
		t.Run(raw, func(t *testing.T) {
			exact, rounded, err := historyTime(raw)
			if err != nil {
				t.Fatal(err)
			}
			if rounded.Before(exact) || rounded.Sub(exact) >= time.Microsecond || rounded.Nanosecond()%1000 != 0 {
				t.Fatal("invalid ceil")
			}
		})
	}
}
func TestM33HistoryFilterNormalization(t *testing.T) {
	f, err := normalizeExecutionFilters(Executions, Options{DeploymentID: "ABCDEF00-0000-4000-8000-000000000001", From: "2026-01-01T01:00:00.000000001+01:00", To: "2026-01-01T00:00:00.000000002Z"})
	if err != nil {
		t.Fatal(err)
	}
	if f.deployment != "abcdef00-0000-4000-8000-000000000001" || f.from != "2026-01-01T00:00:00.000000001Z" || !f.sqlFrom.Equal(f.sqlTo) {
		t.Fatal("canonical / equal-grid range")
	}
	for _, o := range []Options{{From: "2026-01-01T00:00:00Z"}, {To: "2026-01-01T00:00:00Z"}, {From: "2026-01-01T00:00:00Z", To: "2026-01-01T00:00:00Z"}, {From: "2026-01-02T00:00:00Z", To: "2026-01-01T00:00:00Z"}, {DeploymentID: "00000000-0000-0000-0000-000000000000"}, {DeploymentID: "abcdef00000040008000000000000001"}, {DeploymentID: "{abcdef00-0000-4000-8000-000000000001}"}} {
		if _, err := normalizeExecutionFilters(Executions, o); err != ErrInvalid {
			t.Fatal("invalid filter accepted")
		}
	}
	for _, kind := range []Kind{Sources, Builds, Versions, Deployments} {
		if _, err := normalizeExecutionFilters(kind, Options{From: "2026-01-01T00:00:00Z", To: "2026-01-02T00:00:00Z"}); err != ErrInvalid {
			t.Fatal("new filters on other kind")
		}
	}
	for _, o := range []Options{{From: "0001-01-01T00:00:00Z", To: "9999-01-01T00:00:00Z"}, {From: "2999-01-01T00:00:00Z", To: "3000-01-01T00:00:00Z"}} {
		if _, err := normalizeExecutionFilters(Executions, o); err != nil {
			t.Fatal("unapproved duration/future restriction")
		}
	}
}
func TestM33HistoryActualLegacyEncoderFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/m33_legacy_cursor.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		SourceSHA string          `json:"old_catalog_sha256"`
		Key       string          `json:"synthetic_key_hex"`
		Body      json.RawMessage `json:"original_payload"`
		Token     string          `json:"original_token"`
	}
	if err = json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.SourceSHA != "89e47f1f82fe4e60ef47fe8213bb0840a24e0b755692f7a1723d15efeb618ac2" {
		t.Fatal("old source provenance changed")
	}
	key, err := hex.DecodeString(fixture.Key)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := cursor.New(key)
	if err != nil {
		t.Fatal(err)
	}
	body, err := signer.Open(fixture.Token)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, compactJSON(t, fixture.Body)) {
		t.Fatal("captured payload mismatch")
	}
	var decoded pageCursor
	if err = json.Unmarshal(body, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.DeploymentID != "" || decoded.From != "" || decoded.To != "" {
		t.Fatal("legacy default changed")
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, body) {
		t.Fatal("absent new fields changed actual old encoder bytes")
	}
	for _, field := range []string{"deployment_id", "from", "to"} {
		if strings.Contains(string(encoded), `"`+field+`"`) {
			t.Fatal("new fields not omitted")
		}
	}
	bind := pageCursor{Owner: decoded.Owner, Project: decoded.Project, Function: decoded.Function, Kind: decoded.Kind, Status: decoded.Status, Search: decoded.Search, Sort: decoded.Sort, Environment: decoded.Environment}
	decoded.Snapshot = time.Time{}
	decoded.Time = time.Time{}
	decoded.ID = [16]byte{}
	if decoded != bind {
		t.Fatal("new decoder rejects actual absent-filter old binding")
	}
	bind.From = "2026-01-01T00:00:00Z"
	if decoded == bind {
		t.Fatal("new filter did not change binding")
	}
}
func compactJSON(t *testing.T, raw []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := json.Compact(&b, raw); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
