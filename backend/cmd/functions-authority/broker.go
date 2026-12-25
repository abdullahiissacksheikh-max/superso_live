package main

import (
	"bytes"
	"encoding/json"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/broker"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

type brokerApproval struct {
	Deployment      uuid.UUID
	Profile         sp.BrokerProfile
	Snapshot        *broker.PolicySnapshot
	Issued, Expires int64
}

func validBrokerSnapshot(raw []byte) bool {
	var p broker.PolicySnapshot
	if len(raw) > 2048 || !exact(raw, &p) {
		return false
	}
	normalized, _, e := broker.CanonicalPolicy(p)
	out, err := json.Marshal(normalized)
	return e == nil && err == nil && bytes.Equal(raw, out)
}

func prepareBroker(raw []byte, purpose string) ([]byte, error) {
	var v brokerApproval
	if !exact(raw, &v) || v.Deployment == uuid.Nil || !v.Profile.Valid(purpose) || validExecution(v.Profile.Stage, v.Profile.Subject) != nil || v.Issued <= 0 || v.Expires <= v.Issued || v.Expires-v.Issued > 300 {
		return nil, denied
	}
	result := json.RawMessage("true")
	if purpose == "broker-profile" {
		raw, err := json.Marshal(v.Snapshot)
		if err != nil || !validBrokerSnapshot(raw) {
			return nil, denied
		}
		result = raw
	} else if v.Snapshot != nil {
		return nil, denied
	}
	hash, e := scopeHash(v.Profile)
	if e != nil {
		return nil, denied
	}
	body, e := json.Marshal(sp.Statement{Deployment: v.Deployment.String(), Purpose: purpose, Binding: hash, Issued: v.Issued, Expires: v.Expires, Result: result})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), body...), nil
}
