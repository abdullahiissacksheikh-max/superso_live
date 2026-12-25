// Command functions-authority answers one role's challenges using independently
// signed, exact-scope supervisor observations. Never run as a worker or API UID.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	obs "superso.io/core/internal/modules/functions/hostobservation"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

var denied = errors.New("authority unavailable")

type config struct {
	ArtifactObserver               ed25519.PublicKey `json:",omitempty"`
	Artifacts                      *ArtifactPins     `json:",omitempty"`
	Gateway                        *GatewayIssuer    `json:",omitempty"`
	ledger                         *quotaLedger
	DispatchPolicy                 bool             `json:",omitempty"`
	Readiness                      *ReadinessIssuer `json:",omitempty"`
	ExecutionPolicy                bool             `json:",omitempty"`
	records                        *os.Root
	Spool                          string `json:",omitempty"`
	spool                          *os.Root
	ReaderGID                      uint32             `json:",omitempty"`
	Launchers                      map[string]obs.Pin `json:",omitempty"`
	Stage, Role, Socket, Directory string
	Deployment                     uuid.UUID
	Observer                       ed25519.PublicKey
	Seed                           []byte
	// replyBy is set per connection (handle works on its own copy): the
	// latest instant a first-decision wait may run to, leaving time to answer
	// before the connection deadline. Zero means no connection is attached.
	replyBy time.Time
	// why collects this connection's typed refusal reason (P12, operator log only).
	why *refusalNote
}

func exact(data []byte, dst any) bool {
	if json.Unmarshal(data, dst) != nil {
		return false
	}
	canonical, e := json.Marshal(dst)
	return e == nil && bytes.Equal(data, canonical)
}

func load(path, pin string) (config, error) {
	var c config
	info, e := os.Lstat(path)
	if e != nil || !filepath.IsAbs(path) || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 16384 {
		return c, denied
	}
	f, e := os.Open(path)
	if e != nil {
		return c, denied
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !os.SameFile(info, st) || st.Mode().Perm()&0077 != 0 {
		return c, denied
	}
	data, e := io.ReadAll(io.LimitReader(f, 16385))
	defer clear(data)
	h := sha256.Sum256(data)
	if e != nil || len(data) > 16384 || hex.EncodeToString(h[:]) != pin || !exact(data, &c) ||
		c.Stage != "development" && c.Stage != "staging" && c.Stage != "production" || c.Role != "physical" && c.Role != "policy" || c.Deployment == uuid.Nil ||
		!filepath.IsAbs(c.Directory) || !filepath.IsAbs(c.Socket) || filepath.Dir(c.Socket) == c.Directory ||
		len(c.Observer) != 32 || len(c.Seed) != 32 || bytes.Equal(c.Seed, make([]byte, 32)) || bytes.Equal(c.Observer, make([]byte, 32)) ||
		bytes.Equal(c.Observer, ed25519.NewKeyFromSeed(c.Seed).Public().(ed25519.PublicKey)) {
		return config{}, denied
	}
	if !c.validSpool() || !c.validObserver() || c.Artifacts != nil && !c.validArtifacts() {
		return config{}, denied
	}
	if c.Gateway != nil && !c.validGateway() {
		return config{}, denied
	}
	if c.DispatchPolicy && c.Role == "physical" && c.Launchers == nil {
		return config{}, denied
	}
	if c.Readiness != nil && !c.validIssuer() {
		return config{}, denied
	}
	if (c.Launchers != nil) != (c.ReaderGID != 0) || c.ExecutionPolicy && c.Launchers == nil {
		return config{}, denied
	}
	if c.Launchers != nil {
		if c.Role != "physical" || len(c.Launchers) == 0 || len(c.Launchers) > 64 {
			return config{}, denied
		}
		seen := map[string]bool{string(c.Observer): true, string(ed25519.NewKeyFromSeed(c.Seed)[32:]): true, string(make([]byte, 32)): true}
		for cert, pin := range c.Launchers {
			hash, err := hex.DecodeString(cert)
			if err != nil || len(hash) != 32 || hex.EncodeToString(hash) != cert || len(pin.Key) != 32 || seen[string(pin.Key)] || pin.Runtime == "" ||
				pin.Pool != "execution" && pin.Pool != "build" && pin.Pool != "readiness" {
				return config{}, denied
			}
			seen[string(pin.Key)] = true
		}
	}
	for _, dir := range []string{c.Directory, filepath.Dir(c.Socket)} {
		st, err := os.Lstat(dir)
		if err != nil || !st.IsDir() || st.Mode().Perm()&0022 != 0 {
			return config{}, denied
		}
	}
	return c, nil
}

func role(p string) string {
	switch p {
	case "expire-preparation", "launcher-readiness", "launcher-eof", "peer", "job", "stopped", "meter", "recover", "recover-unmetered", "expire-queued", "drained-eof":
		return "physical"
	case "broker-profile", "broker-fingerprint", "reviewed-scan", "reviewed-seal", "readiness-release", "gateway", "physical-reserved", "physical-published", "physical-aborted", "gateway-key", "readiness-profile", "assignment", "readiness-complete", "input-mac", "capability-key", "wrapping", "control", "build", "invocation", "activate", "grants", "artifact-scan", "artifact-seal", "capture", "secrets", "operation-key", "broker", "schedule-qualify", "schedule-mac", "schedule-admit", "schedule-execute", "http-secret", "http-admit", "document-qualify", "document-admit", "document-execute":
		return "policy"
	}
	return ""
}

func (c config) answer(root *os.Root, q sp.Request) ([]byte, error) {
	id, e := uuid.Parse(q.Challenge)
	digest, err := hex.DecodeString(q.Binding)
	if e != nil || id == uuid.Nil || id.String() != q.Challenge || err != nil || len(digest) != 32 || hex.EncodeToString(digest) != q.Binding ||
		q.Deployment != c.Deployment.String() || role(q.Purpose) != c.Role {
		return nil, refuse("request")
	}
	// A hidden projection is encoded as JSON null. On unmarshal a RawMessage
	// contains the four bytes "null", not a nil slice. Its signed binding is
	// the digest of the private subject held by Core, never the digest of null.
	hidden := len(q.Subject) == 0 || bytes.Equal(q.Subject, []byte("null"))
	if sp.ProjectsSubject(q.Purpose) == hidden {
		return nil, refuse("subject")
	}
	if !hidden {
		hash := sha256.Sum256(q.Subject)
		if !bytes.Equal(hash[:], digest) {
			return nil, refuse("subject")
		}
	}
	if q.Purpose == "reviewed-scan" || q.Purpose == "reviewed-seal" {
		return c.artifactDecision(root, q)
	}
	if c.Gateway != nil {
		switch q.Purpose {
		case "gateway", "gateway-key", "physical-reserved", "physical-published", "physical-aborted":
			return c.gatewayDecision(root, q)
		}
	}
	if q.Purpose == "readiness-release" || q.Purpose == "readiness-profile" && c.Readiness != nil {
		return c.issueReadiness(root, q)
	}
	if (q.Purpose == "launcher-readiness" || q.Purpose == "launcher-eof") && c.Launchers == nil {
		return nil, denied
	}
	if c.Launchers != nil && (q.Purpose == "launcher-readiness" || q.Purpose == "launcher-eof" || q.Purpose == "meter" || q.Purpose == "stopped") {
		return c.measured(c.records, q)
	}
	if c.DispatchPolicy && (q.Purpose == "job" || q.Purpose == "assignment") {
		return c.dispatch(root, q)
	}
	if q.Purpose == "recover-unmetered" {
		// Build/readiness only, for a pinned launcher; the observer gates it on
		// the database (open, current, expired lease past the job deadline).
		var b sp.Physical
		if !exact(q.Subject, &b) || b.Lease.LeaseToken != "" || b.Job.Kind != "build" && b.Job.Kind != "readiness" || b.Peer.Pool != b.Job.Kind {
			return nil, refuse("subject")
		}
		if pin, ok := c.Launchers[b.Peer.CertificateFingerprint]; c.Launchers != nil && (!ok || pin.Pool != b.Peer.Pool || pin.Runtime != b.Job.RuntimeKey) {
			return nil, refuse("launcher-pin")
		}
		return c.exactDecision(root, q)
	}
	if c.ExecutionPolicy && (q.Purpose == "job" || q.Purpose == "recover") {
		return c.executionDecision(root, q)
	}
	return c.exactDecision(root, q)
}

func (c config) exactDecision(root *os.Root, q sp.Request) ([]byte, error) {
	var subject []byte
	if sp.ProjectsSubject(q.Purpose) {
		subject = q.Subject
	}
	s, e := c.approvedFor(root, q, subject)
	if e != nil {
		return nil, e
	}
	return c.sign(s, q)
}

// approved is only called with a validated wire request or an internally
// derived constant purpose and SHA-256 digest. Read every time for revocation.
// Legacy profiles retain their enrolled observer. A dedicated artifact
// observer can never sign other policy purposes, even during rotation.
func (c config) validObserver() bool {
	k := c.ArtifactObserver
	if k == nil {
		return true
	}
	if c.Deployment == uuid.Nil || (c.Stage != "staging" && c.Stage != "development" && c.Stage != "production") || !c.validArtifacts() || len(k) != ed25519.PublicKeySize || bytes.Equal(k, make([]byte, 32)) {
		return false
	}
	key := ed25519.NewKeyFromSeed(c.Seed)
	defer clear(key)
	for _, other := range []ed25519.PublicKey{c.Observer, c.Artifacts.Scanner, c.Artifacts.Verifier, ed25519.PublicKey(key[32:])} {
		if bytes.Equal(k, other) {
			return false
		}
	}
	return c.Gateway == nil || !bytes.Equal(k, c.Gateway.Profile.Public)
}
func (c config) approved(root *os.Root, q sp.Request) (sp.Statement, error) {
	auth := c.Observer
	if q.Purpose == "artifact-review" && c.ArtifactObserver != nil {
		if !c.validObserver() || q.Deployment != c.Deployment.String() {
			return sp.Statement{}, denied
		}
		auth = c.ArtifactObserver
	}
	name := q.Purpose + "-" + q.Binding + ".json"
	st, e := root.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0022 != 0 || st.Size() > 2<<20 {
		return sp.Statement{}, denied
	}
	f, e := root.Open(name)
	if e != nil {
		return sp.Statement{}, denied
	}
	defer f.Close()
	nowFile, e := f.Stat()
	if e != nil || !os.SameFile(st, nowFile) || nowFile.Mode().Perm()&0022 != 0 {
		return sp.Statement{}, denied
	}
	data, e := io.ReadAll(io.LimitReader(f, (2<<20)+1))
	var receipt sp.Envelope
	if e != nil || len(data) > 2<<20 || !exact(data, &receipt) {
		return sp.Statement{}, denied
	}
	s := receipt.Statement
	body, e := json.Marshal(s)
	now := time.Now().Unix()
	if e != nil || s.Deployment != q.Deployment || s.Purpose != q.Purpose || s.Binding != q.Binding || s.Challenge != "" ||
		s.Issued < now-300 || s.Issued > now || s.Expires <= now || s.Expires > s.Issued+300 ||
		!ed25519.Verify(auth, append([]byte(sp.Domain), body...), receipt.Signature) {
		return sp.Statement{}, denied
	}
	// An observer may revoke a decision by unlinking or replacing the file.
	cur, e := root.Lstat(name)
	if e != nil || !os.SameFile(cur, st) || cur.Mode().Perm()&0022 != 0 {
		return sp.Statement{}, denied
	}
	return s, nil
}

func (c config) sign(s sp.Statement, q sp.Request) ([]byte, error) {
	s.Challenge = q.Challenge
	body, e := json.Marshal(s)
	if e != nil {
		return nil, denied
	}
	key := ed25519.NewKeyFromSeed(c.Seed)
	defer clear(key)
	return json.Marshal(sp.Envelope{Statement: s, Signature: ed25519.Sign(key, append([]byte(sp.Domain), body...))})
}

func (c config) handle(root *os.Root, conn net.Conn) {
	defer conn.Close()
	deadline := time.Now().Add(connectionDeadline)
	if conn.SetDeadline(deadline) != nil {
		return
	}
	c.replyBy = deadline.Add(-answerReserve)
	r := io.LimitReader(conn, 320<<10)
	dec := json.NewDecoder(r)
	var raw json.RawMessage
	var q sp.Request
	if dec.Decode(&raw) != nil || !exact(raw, &q) {
		logRefusal("invalid", "request")
		return
	}
	c.why = &refusalNote{}
	result, e := c.answer(root, q)
	if e == nil && len(result) > 2<<20 {
		e = refuse("reply-size")
	}
	if e != nil {
		// No reply on refusal: the client learns nothing; the operator log
		// gets a typed reason.
		reason := reasonOf(e)
		c.why.mu.Lock()
		if c.why.reason != "" {
			reason = c.why.reason
		}
		c.why.mu.Unlock()
		purpose := q.Purpose
		if role(purpose) == "" {
			purpose = "invalid" // never echo a client-chosen purpose
		}
		logRefusal(purpose, reason)
		return
	}
	_, _ = conn.Write(result)
}

func run(ctx context.Context, c config) error {
	root, e := os.OpenRoot(c.Directory)
	if e != nil {
		return denied
	}
	defer root.Close()
	listener, e := net.ListenUnix("unix", &net.UnixAddr{Name: c.Socket, Net: "unix"})
	if e != nil {
		return denied
	}
	defer listener.Close()
	if os.Chmod(c.Socket, 0660) != nil {
		return denied
	}
	// Type=notify keeps API startup ordered after the private socket is ready.
	if endpoint := os.Getenv("NOTIFY_SOCKET"); endpoint != "" {
		if !filepath.IsAbs(endpoint) && endpoint[0] != '@' {
			return denied
		}
		notify, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: endpoint, Net: "unixgram"})
		if err != nil {
			return denied
		}
		_ = notify.SetWriteDeadline(time.Now().Add(time.Second))
		_, err = notify.Write([]byte("READY=1"))
		notify.Close()
		if err != nil {
			return denied
		}
	}
	stop := context.AfterFunc(ctx, func() { listener.Close() })
	defer stop()
	var wg sync.WaitGroup
	defer wg.Wait()
	slots := make(chan struct{}, 16)
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return denied
		}
		select {
		case slots <- struct{}{}:
			wg.Add(1)
			go func() { defer wg.Done(); defer func() { <-slots }(); c.handle(root, conn) }()
		default:
			conn.Close()
		}
	}
}

func main() {
	if len(os.Args) == 3 && (os.Args[1] == "prepare" || os.Args[1] == "assemble-control" || os.Args[1] == "assemble-build-policy") || len(os.Args) == 2 && os.Args[1] == "assemble" {
		var data []byte
		var e error
		if os.Args[1] == "prepare" {
			data, e = prepare(os.Stdin, os.Args[2])
		} else if os.Args[1] == "assemble-build-policy" {
			data, e = assemblePolicy(os.Stdin, os.Args[2], time.Now())
		} else if os.Args[1] == "assemble-control" {
			data, e = assembleControl(os.Stdin, os.Args[2])
		} else {
			data, e = assemble(os.Stdin)
		}
		if e != nil {
			os.Exit(78)
		}
		if n, e := os.Stdout.Write(data); e != nil || n != len(data) {
			os.Exit(74)
		}
		return
	}
	if len(os.Args) != 4 || os.Args[1] != "run" && os.Args[1] != "check" {
		os.Exit(64)
	}
	c, err := load(os.Args[2], os.Args[3])
	if err != nil {
		os.Exit(78)
	}
	defer clear(c.Seed)
	if c.Readiness != nil {
		defer clear(c.Readiness.Seed)
	}
	if c.Gateway != nil {
		defer clear(c.Gateway.Seed)
		c.ledger, err = openLedger(c)
		if err != nil {
			os.Exit(78)
		}
		defer c.ledger.root.Close()
	}
	if c.Launchers != nil {
		if os.Geteuid() == 0 || os.Getegid() == int(c.ReaderGID) {
			os.Exit(78)
		}
		groups, e := os.Getgroups()
		if e != nil || !slices.Contains(groups, int(c.ReaderGID)) {
			os.Exit(78)
		}
		c.records, e = obs.OpenDirectory(c.Deployment, c.ReaderGID)
		if e != nil {
			os.Exit(78)
		}
		defer c.records.Close()
	}
	if c.Spool != "" {
		c.spool, err = os.OpenRoot(c.Spool)
		if err != nil {
			os.Exit(78)
		}
		defer c.spool.Close()
		cleanSpool(c.spool)
	}
	if os.Args[1] == "check" {
		return
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	if run(ctx, c) != nil {
		os.Exit(78)
	}
}

// Never accept a launcher signature for recovery intent, redaction, peer or job
// qualification. When enabled, ordinary files cannot override measurement.
func (c config) measured(root *os.Root, q sp.Request) ([]byte, error) {
	s, e := c.verifiedStop(root, q)
	if e != nil {
		return nil, denied
	}
	result := json.RawMessage("true")
	if q.Purpose == "launcher-readiness" {
		profile, e := readinessSubject(q)
		if e != nil || !s.Ready || s.Pool != "readiness" || s.ApplicationSHA256 != profile.Candidate.ArtifactSHA256 || s.ImageSHA256 != profile.Candidate.RuntimeImageSHA256 {
			return nil, denied
		}
	}
	if q.Purpose == "launcher-eof" {
		if s.Pool == "readiness" || s.NotStarted {
			return nil, denied
		}
		proof := sp.LauncherDrain{NeedsRedaction: s.NeedsRedaction}
		if s.Drain != nil {
			proof.Chunks = *s.Drain
		}
		result, e = json.Marshal(proof)
		if e != nil {
			return nil, denied
		}
	}
	if q.Purpose == "meter" {
		result, e = json.Marshal(s.Measurements)
		if e != nil {
			return nil, denied
		}
	}
	return c.sign(sp.Statement{Purpose: q.Purpose, Binding: q.Binding, Deployment: q.Deployment, Issued: s.Issued, Expires: s.Expires, Result: result}, q)
}
func sameID(a, b *uuid.UUID) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

func (c config) verifiedStop(root *os.Root, q sp.Request) (obs.Stop, error) {
	var b sp.Physical
	if !exact(q.Subject, &b) || b.Lease.LeaseToken != "" || b.Job.BuildID == nil || b.Job.SourceID == nil {
		return obs.Stop{}, denied
	}
	p := b.Peer
	pin, ok := c.Launchers[p.CertificateFingerprint]
	if !ok || pin.Pool != p.Pool || pin.Runtime != b.Job.RuntimeKey {
		return obs.Stop{}, denied
	}
	s, e := obs.Read(root, pin.Key, q.Binding)
	if e != nil || !matchesStop(s, b, pin, c.Stage, c.Deployment) {
		c.note("launcher-stop")
		return obs.Stop{}, denied
	}
	return s, nil
}
func matchesStop(s obs.Stop, b sp.Physical, pin obs.Pin, stage string, deployment uuid.UUID) bool {
	return s.Matches(b, pin, stage, deployment)
}
