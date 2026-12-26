package supervisorproof

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"regexp"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	w "superso.io/core/internal/modules/functions/workerengine"
)

// BrokerProfile is the reviewed policy subject. Only the per-invocation IDs
// and deadline are omitted from the job, which must be separately approved
// in full by the live physical authority. No capability or config crosses UDS.
type BrokerProfile struct {
	Stage                                             string
	Subject                                           QualifiedJob
	ConfigurationSHA256, PolicySHA256, OperationKeyID string
}

var brokerKeyID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

func (b BrokerProfile) Valid(purpose string) bool {
	sha := func(s string) bool {
		v, e := hex.DecodeString(s)
		return e == nil && len(v) == 32 && hex.EncodeToString(v) == s
	}
	j, p := b.Subject.Job, b.Subject.Peer
	if b.Stage != "development" && b.Stage != "staging" && b.Stage != "production" || !StageEnvironment(b.Stage, j.Environment) || p.ID == uuid.Nil || p.Pool != "execution" || j.Kind != p.Pool || !sha(p.CertificateFingerprint) || j.ID != uuid.Nil || j.ResourceID != uuid.Nil || j.ExecutionID != nil || !j.DeadlineAt.IsZero() || !sha(b.ConfigurationSHA256) {
		return false
	}
	switch purpose {
	case "broker-profile":
		return b.OperationKeyID == "" && b.PolicySHA256 == ""
	case "broker-fingerprint":
		return brokerKeyID.MatchString(b.OperationKeyID) && sha(b.PolicySHA256)
	}
	return false
}

func (p *Policy) brokerBinding(ctx context.Context, tx *sql.Tx, s broker.Scope, config, operationKey, purpose string) (BrokerProfile, error) {
	j, l, c := s.Job, s.Lease, s.Claims
	var empty BrokerProfile
	if p == nil || p.BrokerEvidence == nil || p.Proof == nil || p.BrokerEvidence.domain != p.Proof.domain || p.BrokerEvidence.socket == "" || p.Proof.socket == "" || bytes.Equal(p.BrokerEvidence.key, p.Proof.key) || tx == nil {
		return empty, w.ErrUnavailable
	}
	if _, err := physical(s.Peer, j, l); err != nil || j.ExecutionID == nil || *j.ExecutionID == uuid.Nil || *j.ExecutionID != j.ResourceID || l.ExecutionAttemptID == nil || *l.ExecutionAttemptID == uuid.Nil || !l.DeadlineAt.Equal(j.DeadlineAt) || !j.DeadlineAt.After(time.Now()) {
		return empty, w.ErrUnavailable
	}
	b := BrokerProfile{Stage: p.Stage, Subject: QualifiedJob{s.Peer, j}, ConfigurationSHA256: config, OperationKeyID: operationKey}
	if purpose == "broker-fingerprint" {
		b.PolicySHA256 = c.PolicySHA256
	}
	// WithCapabilityAuthority authenticates the token and checks the full
	// actor, grant, runtime and SQL graph. A claims-free lookup may only
	// obtain the initial policy, never a fingerprint grant.
	if c != (brokercap.Claims{}) || purpose == "broker-fingerprint" {
		if brokercap.Validate(c, time.Now()) != nil || w.CheckBrokerIdentity(s.Peer, j, l, c) != nil || c.Issuer != p.Proof.domain || c.ConfigurationSHA256 != config {
			return empty, w.ErrUnavailable
		}
	}
	t := &b.Subject.Job
	t.ID, t.ResourceID, t.ExecutionID, t.DeadlineAt = uuid.Nil, uuid.Nil, nil, time.Time{}
	if !b.Valid(purpose) || p.BrokerEvidence.Job(ctx, tx, s.Peer, j) != nil {
		return empty, w.ErrUnavailable
	}
	return b, nil
}

// StageEnvironment admits development objects in every stage and production
// objects only in the production stage; staging stays development-only.
func StageEnvironment(stage, environment string) bool {
	return environment == "development" || environment == "production" && stage == "production"
}
