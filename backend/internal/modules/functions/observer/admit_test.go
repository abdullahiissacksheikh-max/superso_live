package observer

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
)

type admitFixture struct {
	*readyFixture
	scope readinessScope
}

func newAdmitFixture(t *testing.T) *admitFixture {
	r := newReadyFixture(t)
	r.o.Manifest.Role = "policy"
	r.o.Manifest.Purposes = []string{"readiness-admit", "readiness-finish"}
	r.o.Manifest.ReadinessMaxProjectPending, r.o.Manifest.ReadinessMaxGlobalPending = 4, 16
	r.o.Manifest.ReadinessEvidenceSHA256 = strings.Repeat("5", 64)
	c := r.profile.Candidate
	c.JobID, c.DeploymentID, c.DeadlineAt = uuid.Nil, uuid.Nil, time.Time{}
	pub := r.o.Manifest.ReadinessKeys["s9-readiness"]
	r.f.version.ArtifactSHA256, r.f.version.ArtifactCharged = c.ArtifactSHA256, true
	r.f.manifest = c.ManifestSHA256
	r.f.cfgHash, r.f.cfgRes, r.f.cfgSnap = c.ConfigurationHash, c.Resources, c.ConfigurationSnapshotSHA256
	return &admitFixture{r, readinessScope{Stage: "staging", Deployment: r.o.Manifest.Deployment, KeyID: "s9-readiness", Public: pub,
		MaxProjectPending: 4, MaxGlobalPending: 16, EvidenceSHA256: strings.Repeat("5", 64), Candidate: c}}
}

func (x *admitFixture) offer(purpose string, s readinessScope) Offer {
	raw, _ := json.Marshal(s)
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func TestReadinessAdmitAndFinish(t *testing.T) {
	x := newAdmitFixture(t)
	for _, p := range []string{"readiness-admit", "readiness-finish"} {
		if _, e := x.o.Decide(context.Background(), x.offer(p, x.scope)); e != nil {
			t.Fatal("valid", p, "refused", e)
		}
	}
	for name, mutate := range map[string]func(x *admitFixture, s *readinessScope){
		"config hash":      func(x *admitFixture, s *readinessScope) { x.f.cfgHash = strings.Repeat("e", 64) },
		"config snapshot":  func(x *admitFixture, s *readinessScope) { x.f.cfgSnap = strings.Repeat("e", 64) },
		"resources":        func(x *admitFixture, s *readinessScope) { x.f.cfgRes.MemoryMiB++ },
		"config error":     func(x *admitFixture, s *readinessScope) { x.f.configErr = errors.New("x") },
		"manifest":         func(x *admitFixture, s *readinessScope) { x.f.manifest = strings.Repeat("e", 64) },
		"artifact sha":     func(x *admitFixture, s *readinessScope) { x.f.version.ArtifactSHA256 = strings.Repeat("e", 64) },
		"not charged":      func(x *admitFixture, s *readinessScope) { x.f.version.ArtifactCharged = false },
		"generation":       func(x *admitFixture, s *readinessScope) { x.f.version.Generation++ },
		"epoch":            func(x *admitFixture, s *readinessScope) { s.Candidate.PolicyEpoch++ },
		"image":            func(x *admitFixture, s *readinessScope) { s.Candidate.RuntimeImageSHA256 = strings.Repeat("e", 64) },
		"unpinned key":     func(x *admitFixture, s *readinessScope) { k, _, _ := ed25519.GenerateKey(nil); s.Public = k },
		"limits":           func(x *admitFixture, s *readinessScope) { s.MaxGlobalPending = 17 },
		"evidence":         func(x *admitFixture, s *readinessScope) { s.EvidenceSHA256 = strings.Repeat("6", 64) },
		"job id kept":      func(x *admitFixture, s *readinessScope) { s.Candidate.JobID = uuid.New() },
		"deadline kept":    func(x *admitFixture, s *readinessScope) { s.Candidate.DeadlineAt = time.Now() },
		"unlisted project": func(x *admitFixture, s *readinessScope) { s.Candidate.ProjectID = uuid.New() },
		"physical role":    func(x *admitFixture, s *readinessScope) { x.o.Manifest.Role = "physical" },
		"production env":   func(x *admitFixture, s *readinessScope) { s.Candidate.Environment = "production" },
	} {
		x := newAdmitFixture(t)
		s := x.scope
		mutate(x, &s)
		if _, e := x.o.Decide(context.Background(), x.offer("readiness-admit", s)); e == nil {
			t.Fatal("readiness-admit signed despite:", name)
		}
	}
	// Finish needs the admission profile recorded and signed by the same key.
	x = newAdmitFixture(t)
	x.f.profiles = nil
	if _, e := x.o.Decide(context.Background(), x.offer("readiness-finish", x.scope)); e == nil {
		t.Fatal("finish signed without a recorded profile")
	}
	x = newAdmitFixture(t)
	_, other, _ := ed25519.GenerateKey(nil)
	x.f.profiles = []StoredProfile{signedProfile(t, other, x.profile)}
	if _, e := x.o.Decide(context.Background(), x.offer("readiness-finish", x.scope)); e == nil {
		t.Fatal("finish signed with a profile from another key")
	}
}

// Condition 3: configuration values never appear in audit, errors, spool or
// records. A fact error carrying a canary must stay inside the observer.
func TestConfigurationValuesNeverLeave(t *testing.T) {
	canary := "CANARY-ENV-" + uuid.NewString()
	x := newAdmitFixture(t)
	x.f.configErr = errors.New("db said: environment_variables=" + canary)
	base := t.TempDir()
	for _, n := range []string{"spool", "records"} {
		os.Mkdir(filepath.Join(base, n), 0o700)
	}
	spool, _ := os.OpenRoot(filepath.Join(base, "spool"))
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	defer spool.Close()
	defer records.Close()
	x.o.Out = Dir{Spool: spool, Records: records}
	f := x.offer("readiness-admit", x.scope)
	raw, _ := json.Marshal(f)
	spool.WriteFile(f.Purpose+"-"+f.Binding+".json", raw, 0o640)
	var audit bytes.Buffer
	x.o.Audit = func(dc string, o Offer, r string) {
		audit.WriteString(dc + " " + o.Purpose + " " + o.Binding + " " + r + "\n")
	}
	_, _, err := x.o.Once(context.Background())
	_, derr := x.o.Decide(context.Background(), f)
	if strings.Contains(audit.String(), canary) || (err != nil && strings.Contains(err.Error(), canary)) || strings.Contains(derr.Error(), canary) {
		t.Fatal("configuration value leaked into audit or errors")
	}
	filepath.Walk(base, func(p string, info os.FileInfo, e error) error {
		if e == nil && !info.IsDir() {
			if b, _ := os.ReadFile(p); bytes.Contains(b, []byte(canary)) {
				t.Fatal("configuration value leaked into", p)
			}
		}
		return nil
	})
	_ = d.Resources{}
}
