package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// ControlInput contains public enrollment metadata only. The operator selects
// this tuple independently of the requesting host and the signing response.
type ControlInput struct {
	Deployment      uuid.UUID
	Subject         sp.ControlScope
	Issued, Expires int64
}

type controlApproval struct {
	Input     ControlInput
	Observer  ed25519.PublicKey
	Signature []byte
}

// Keep the existing v1 control message exactly. A prepared message is not
// evidence of authority and cannot be used without an enrolled signature.
func (in ControlInput) statement() (sp.Statement, error) {
	v := in.Subject
	now := time.Now().Unix()
	pin, e := hex.DecodeString(v.ConfigSHA256)
	if in.Deployment == uuid.Nil || !controlTarget(v.Stage, v.Database, v.Role) ||
		v.Server != "127.0.0.1" || v.Port != 5432 ||
		e != nil || len(pin) != sha256.Size || hex.EncodeToString(pin) != v.ConfigSHA256 || bytes.Equal(pin, make([]byte, sha256.Size)) ||
		in.Issued < now-300 || in.Issued > now || in.Expires <= now || in.Expires > in.Issued+300 {
		return sp.Statement{}, denied
	}
	binding, e := scopeHash(v)
	if e != nil {
		return sp.Statement{}, denied
	}
	return sp.Statement{Deployment: in.Deployment.String(), Purpose: "control", Binding: binding, Issued: in.Issued, Expires: in.Expires, Result: json.RawMessage("true")}, nil
}

func controlMessage(in ControlInput) (sp.Statement, []byte, error) {
	st, e := in.statement()
	if e != nil {
		return sp.Statement{}, nil, denied
	}
	body, e := json.Marshal(st)
	if e != nil {
		return sp.Statement{}, nil, denied
	}
	return st, append([]byte(sp.Domain), body...), nil
}

func prepareControl(raw []byte) ([]byte, error) {
	var in ControlInput
	if len(raw) > 4096 || !exact(raw, &in) {
		return nil, denied
	}
	_, msg, e := controlMessage(in)
	return msg, e
}

// The expected pin is SHA-256 of the raw observer public key, obtained from
// the independently approved policy profile. Never infer it from stdin.
func assembleControl(r io.Reader, expected string) ([]byte, error) {
	var approval controlApproval
	raw, e := io.ReadAll(io.LimitReader(r, 4097))
	if e != nil || len(raw) > 4096 || !exact(bytes.TrimSpace(raw), &approval) ||
		len(approval.Observer) != ed25519.PublicKeySize || bytes.Equal(approval.Observer, make([]byte, ed25519.PublicKeySize)) {
		return nil, denied
	}
	key := sha256.Sum256(approval.Observer)
	if expected != hex.EncodeToString(key[:]) {
		return nil, denied
	}
	st, msg, e := controlMessage(approval.Input)
	if e != nil || !ed25519.Verify(approval.Observer, msg, approval.Signature) {
		return nil, denied
	}
	return json.Marshal(sp.Envelope{Statement: st, Signature: approval.Signature})
}

// controlTarget binds each Functions stage to its own database and runtime role.
// Production uses the production runtime role; stages never share credentials.
func controlTarget(stage, database, role string) bool {
	switch stage {
	case "staging":
		return database == "superso_staging" && role == "superso_stage_local"
	case "production":
		return database == "superso_production" && role == "superso_live"
	}
	return false
}

// stageEnvironment admits development objects in every stage and production
// objects only in the production stage; staging stays development-only.
func stageEnvironment(stage, environment string) bool {
	return environment == "development" || environment == "production" && stage == "production"
}
