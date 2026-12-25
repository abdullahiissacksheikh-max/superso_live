package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"os"
	"time"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/gateway"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

// The supervisor approves a qualified host, the exact content, one project,
// and a distinct physical allocation ticket. This authority never receives
// plaintext, wrapping keys, access credentials or the native transaction.
type GatewayProfile struct {
	Host                         g.Host
	LedgerRoot, EvidenceSHA256   string
	KeyID, VaultID, ReceiptID    string
	Public                       ed25519.PublicKey
	MaxStoredBytes, MinFreeBytes int64
	MaxObjects                   int
}
type GatewayIssuer struct {
	Profile GatewayProfile
	Seed    []byte
}
type GatewayScope struct {
	Stage      string
	Deployment uuid.UUID
	Profile    GatewayProfile
	Object     g.ObjectSpec
}

func gatewayGrant(purpose string) bool {
	switch purpose {
	case "custody-put", "custody-stat", "custody-open", "custody-capacity":
		return true
	}
	return false
}
func (p GatewayProfile) valid() bool {
	for _, s := range []string{p.Host.DataRoot, p.Host.JournalRoot, p.LedgerRoot, p.EvidenceSHA256} {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 || hex.EncodeToString(b) != s || bytes.Equal(b, make([]byte, 32)) {
			return false
		}
	}
	for _, s := range []string{p.KeyID, p.VaultID, p.ReceiptID} {
		if s == "" || len(s) > 128 {
			return false
		}
	}
	return (p.Host.OS == "linux" || p.Host.OS == "darwin") && (p.Host.Arch == "amd64" || p.Host.Arch == "arm64") && p.Host.DataRoot != p.Host.JournalRoot && p.LedgerRoot != p.Host.DataRoot && p.LedgerRoot != p.Host.JournalRoot &&
		len(p.Public) == 32 && !bytes.Equal(p.Public, make([]byte, 32)) && p.MaxStoredBytes > 0 && p.MinFreeBytes > 0 && p.MaxObjects > 0 && p.MaxObjects <= 10000
}
func (c config) validGateway() bool {
	i := c.Gateway
	if c.Role != "policy" || i == nil || !i.Profile.valid() || len(i.Seed) != 32 || bytes.Equal(i.Seed, make([]byte, 32)) || bytes.Equal(i.Seed, c.Seed) || bytes.Equal(i.Profile.Public, c.Observer) || c.Readiness != nil && bytes.Equal(i.Seed, c.Readiness.Seed) {
		return false
	}
	key := ed25519.NewKeyFromSeed(i.Seed)
	defer clear(key)
	return bytes.Equal(key[32:], i.Profile.Public)
}
func (s GatewayScope) preimage() ([]byte, error) {
	if s.Stage != "development" && s.Stage != "staging" && s.Stage != "production" || s.Deployment == uuid.Nil || !sp.StageEnvironment(s.Stage, s.Object.Environment) || !s.Profile.valid() {
		return nil, denied
	}
	_, n, e := g.CheckedObject(s.Object)
	if e != nil || n > s.Profile.MaxStoredBytes {
		return nil, denied
	}
	s.Object.ID, s.Object.StorageKey = uuid.Nil, ""
	return json.Marshal(s)
}
func (s GatewayScope) binding() (string, error) {
	b, e := s.preimage()
	if e != nil {
		return "", denied
	}
	return hashBytes(b), nil
}
func prepareGateway(raw []byte, purpose string) ([]byte, error) {
	var in struct {
		Scope           GatewayScope
		Ticket          uuid.UUID
		Issued, Expires int64
	}
	if !exact(raw, &in) || !gatewayGrant(purpose) || in.Scope.Object.ID != uuid.Nil || in.Scope.Object.StorageKey != "" || in.Ticket == uuid.Nil || in.Issued <= 0 || in.Expires <= in.Issued || in.Expires-in.Issued > 300 {
		return nil, denied
	}
	// A dummy ID allows the shared bounds check. It is erased from the digest.
	in.Scope.Object.ID = in.Ticket
	hash, e := in.Scope.binding()
	if e != nil {
		return nil, denied
	}
	ticket, _ := json.Marshal(in.Ticket)
	b, e := json.Marshal(sp.Statement{Deployment: in.Scope.Deployment.String(), Purpose: purpose, Binding: hash, Issued: in.Issued, Expires: in.Expires, Result: ticket})
	if e != nil {
		return nil, denied
	}
	return append([]byte(sp.Domain), b...), nil
}

type gatewayRequest struct {
	spec      g.ObjectSpec
	operation string
	weight    int64
	digest    string
}

func (p GatewayProfile) parse(q sp.Request) (gatewayRequest, error) {
	var r gatewayRequest
	var fields []json.RawMessage
	if !exact(q.Subject, &fields) {
		return r, denied
	}
	var claimed string
	switch q.Purpose {
	case "gateway":
		var h g.Host
		if len(fields) != 3 || !exact(fields[0], &r.operation) || !exact(fields[1], &r.spec) || !exact(fields[2], &h) || h != p.Host {
			return r, denied
		}
	case "gateway-key":
		var id, purpose string
		if len(fields) != 4 || !exact(fields[0], &r.operation) || !exact(fields[1], &r.spec) || !exact(fields[2], &id) || !exact(fields[3], &purpose) {
			return r, denied
		}
		if !((purpose == "object-key" || purpose == "object-metadata") && id == p.VaultID || purpose == "superso.functions.private-object/1" && id == p.ReceiptID) {
			return r, denied
		}
	case "physical-reserved":
		r.operation = "put"
		if len(fields) != 2 || !exact(fields[0], &r.spec) || !exact(fields[1], &r.weight) {
			return r, denied
		}
	case "physical-published", "physical-aborted":
		r.operation = "put"
		if len(fields) != 2 || !exact(fields[0], &claimed) || !exact(fields[1], &r.spec) {
			return r, denied
		}
	default:
		return r, denied
	}
	if r.operation != "put" && r.operation != "stat" && r.operation != "open" {
		return r, denied
	}
	b, n, e := g.CheckedObject(r.spec)
	if e != nil || b != r.spec || q.Purpose == "physical-reserved" && r.weight != n {
		return r, denied
	}
	r.weight = n
	r.digest, e = scopeHash(b)
	if e != nil || (q.Purpose == "physical-published" || q.Purpose == "physical-aborted") && claimed != r.digest {
		return r, denied
	}
	return r, nil
}
func (c config) gatewayDecision(root *os.Root, q sp.Request) ([]byte, error) {
	if !c.validGateway() || c.ledger == nil {
		return nil, denied
	}
	profile := c.Gateway.Profile
	r, e := profile.parse(q)
	if e != nil {
		return nil, denied
	}
	scope := GatewayScope{c.Stage, c.Deployment, profile, r.spec}
	pre, e := scope.preimage()
	if e != nil {
		return nil, denied
	}
	hash := hashBytes(pre)
	grant, e := c.approvedFor(root, sp.Request{Deployment: q.Deployment, Purpose: "custody-" + r.operation, Binding: hash}, pre)
	var ticket uuid.UUID
	if e != nil || !exact(grant.Result, &ticket) || ticket == uuid.Nil {
		return nil, denied
	}
	expires := grant.Expires
	if r.operation == "put" {
		cap, e := c.approvedFor(root, sp.Request{Deployment: q.Deployment, Purpose: "custody-capacity", Binding: hash}, pre)
		if e != nil || !bytes.Equal(grant.Result, cap.Result) {
			return nil, denied
		}
		expires = min(expires, cap.Expires)
	}
	if e := c.ledger.check(q.Purpose, r, ticket); e != nil {
		c.note(reasonOf(e))
		return nil, denied
	}
	now := time.Now().UTC()
	expires = min(expires, now.Unix()+60)
	if expires <= now.Unix() {
		return nil, denied
	}
	result := json.RawMessage("true")
	if q.Purpose == "gateway" {
		claim := g.PolicyClaim{ObjectSHA256: r.digest, Operation: r.operation, Host: profile.Host, EvidenceSHA256: profile.EvidenceSHA256, IssuedAt: now, ExpiresAt: time.Unix(expires, 0).UTC(), MaxStoredBytes: profile.MaxStoredBytes, MinFreeBytes: profile.MinFreeBytes, MaxObjects: profile.MaxObjects}
		payload, e := json.Marshal(claim)
		if e != nil {
			return nil, denied
		}
		key := ed25519.NewKeyFromSeed(c.Gateway.Seed)
		defer clear(key)
		sig := ed25519.Sign(key, append([]byte("superso.functions.private-object-policy/1\x00"), payload...))
		result, e = json.Marshal(g.Signed{KeyID: profile.KeyID, Payload: payload, Signature: sig})
		if e != nil {
			return nil, denied
		}
	}
	return c.sign(sp.Statement{Purpose: q.Purpose, Deployment: q.Deployment, Binding: q.Binding, Issued: now.Unix(), Expires: expires, Result: result}, q)
}
