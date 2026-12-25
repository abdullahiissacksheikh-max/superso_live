// Package hostworker runs the private worker protocol. No dashboard, provider,
// signing or database credentials are accepted by this package.
package hostworker

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/netip"
	"reflect"
	"strconv"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/broker"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/logcapture"
	"superso.io/core/internal/modules/functions/orchestration"
	fn "superso.io/core/internal/modules/functions/runtime"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workersecrets"
	"sync"
	"time"
)

var denied = errors.New("worker authority unavailable")
var empty = errors.New("empty queue")

type client struct {
	http *http.Client
	base string
}
type attempt struct {
	artifactID uuid.UUID
	*client
	job       uuid.UUID
	proof     w.Proof
	epoch     int64
	sequence  int64
	captureMu sync.Mutex
	filter    *logcapture.Filter
	closed    bool
	binding   g.Binding
}

func (c *client) request(ctx context.Context, path string, input any, proof *w.Proof, token string) (*http.Response, error) {
	method := "GET"
	var body io.Reader
	if input != nil {
		method = "POST"
		data, e := json.Marshal(input)
		if e != nil {
			return nil, denied
		}
		body = bytes.NewReader(data)
	}
	req, e := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if e != nil {
		return nil, denied
	}
	req.Header.Set("Content-Type", "application/json")
	if proof != nil {
		setProof(req, *proof)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, e := c.http.Do(req)
	if e != nil {
		return nil, denied
	}
	expected := http.StatusOK
	if method == http.MethodPost && strings.HasSuffix(path, "/artifacts") {
		expected = http.StatusCreated
	}
	if resp.StatusCode == expected {
		return resp, nil
	}
	resp.Body.Close()
	if resp.StatusCode == 204 && path == "jobs/claim" {
		return nil, empty
	}
	return nil, denied
}
func setProof(req *http.Request, p w.Proof) {
	req.Header.Set("X-Lease-Token", p.LeaseToken)
	req.Header.Set("X-Lease-Id", p.LeaseID.String())
	req.Header.Set("X-Lease-Generation", strconv.FormatInt(p.Generation, 10))
}
func decode(resp *http.Response, out any) error {
	defer resp.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	defer clear(raw)
	var envelope struct {
		Success bool
		Data    json.RawMessage
	}
	defer func() { clear(envelope.Data) }()
	if e != nil || fn.ValidateJSON(raw, 2<<20) != nil || json.Unmarshal(raw, &envelope) != nil || !envelope.Success || len(envelope.Data) == 0 || bytes.Equal(envelope.Data, []byte("null")) || json.Unmarshal(envelope.Data, out) != nil {
		return denied
	}
	return nil
}
func (c *client) call(ctx context.Context, path string, input, out any, proof *w.Proof, token string) error {
	resp, e := c.request(ctx, path, input, proof, token)
	if e != nil {
		return e
	}
	return decode(resp, out)
}
func (a *attempt) path(op string) string { return "jobs/" + a.job.String() + "/" + op }
func (a *attempt) heartbeat(ctx context.Context) error {
	var status orchestration.LeaseStatus
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if a.call(ctx, a.path("heartbeat"), w.HeartbeatRequest{Proof: a.proof, Phase: "running"}, &status, nil, "") != nil || status.CancelRequested || status.PolicyEpoch != a.epoch || !status.ExpiresAt.After(time.Now()) {
		return denied
	}
	return nil
}
func (a *attempt) CheckCurrent(ctx context.Context, b g.Binding) error {
	if !reflect.DeepEqual(b, a.binding) || b.JobID != a.job || b.LeaseID != a.proof.LeaseID || b.Generation != a.proof.Generation || b.Nonce != a.binding.Nonce || !b.Deadline.After(time.Now()) {
		return denied
	}
	return a.heartbeat(ctx)
}
func (a *attempt) OpenSource(ctx context.Context, b g.Binding, r fn.BuildRequest) (io.ReadCloser, error) {
	if b.Kind != "build" || a.CheckCurrent(ctx, b) != nil {
		return nil, denied
	}
	resp, e := a.request(ctx, a.path("source"), nil, &a.proof, "")
	if e != nil {
		return nil, e
	}
	if resp.ContentLength != r.SourceSizeBytes {
		resp.Body.Close()
		return nil, denied
	}
	return resp.Body, nil
}
func (a *attempt) Invoke(ctx context.Context, b g.Binding, op g.Operation) (json.RawMessage, error) {
	if b.Kind != "execution" || b.ExecutionID == nil || b.ExecutionAttemptID == nil || a.CheckCurrent(ctx, b) != nil {
		return nil, denied
	}
	service, _, _ := strings.Cut(op.Action, ".")
	call := broker.Call{ExecutionID: *b.ExecutionID, AttemptID: *b.ExecutionAttemptID, Generation: b.Generation, OperationID: op.ID, Service: service, Action: op.Action, Resource: op.Resource, Input: op.Input}
	if !broker.ValidWireCall(call) {
		return nil, denied
	}
	var cap broker.Capability
	if a.call(ctx, a.path("capability"), a.proof, &cap, nil, "") != nil || cap.Token == "" || !cap.ExpiresAt.After(time.Now()) || cap.PolicyEpoch != a.epoch {
		return nil, denied
	}
	var result broker.Result
	if a.call(ctx, "broker/call", call, &result, nil, cap.Token) != nil || result.OperationID != op.ID {
		return nil, denied
	}
	return result.Output, nil
}
func (a *attempt) enableCapture(patterns [][]byte) error {
	a.captureMu.Lock()
	defer a.captureMu.Unlock()
	if a.closed || a.filter != nil {
		return denied
	}
	f, e := logcapture.NewFilter(patterns)
	if e != nil {
		return denied
	}
	a.filter = f
	return nil
}
func (a *attempt) Abort() {
	a.captureMu.Lock()
	defer a.captureMu.Unlock()
	a.closed = true
	a.filter.Destroy()
}
func (a *attempt) FinishGuestInput(ctx context.Context, b g.Binding) error {
	return a.capture(ctx, b, nil, true)
}
func (a *attempt) Append(ctx context.Context, b g.Binding, stream string, data []byte) error {
	if (stream != "stdout" && stream != "stderr") || len(data) == 0 {
		return denied
	}
	return a.capture(ctx, b, data, false)
}
func (a *attempt) capture(ctx context.Context, b g.Binding, data []byte, final bool) error {
	a.captureMu.Lock()
	defer a.captureMu.Unlock()
	if a.closed || ctx.Err() != nil || !reflect.DeepEqual(a.binding, b) {
		return denied
	}
	if final {
		a.closed = true
	}
	if b.Kind == "readiness" && final {
		return nil
	}
	if b.Kind == "build" && a.filter == nil {
		f, e := logcapture.NewFilter(nil)
		if e != nil {
			return denied
		}
		a.filter = f
	}
	if a.filter == nil {
		return denied
	}
	return a.filter.Feed(data, final, func(raw []byte) error {
		content := string(raw)
		req := workerlogs.Append{LeaseToken: a.proof.LeaseToken, Generation: a.proof.Generation, LeaseID: a.proof.LeaseID, Sequence: a.sequence, SHA256: artifact.Digest([]byte(content)), Content: content}
		var ack workerlogs.Ack
		if a.call(ctx, a.path("logs"), req, &ack, nil, "") != nil || !ack.Accepted {
			return denied
		}
		a.sequence++
		return nil
	})
}

// ConnectExecution opens a private, certificate-authenticated client for one
// execution binding. The server independently resolves every lease and grant.
// Callers own the transport until the guest broker loop has joined.
func ConnectExecution(address string, config *tls.Config, b g.Binding, proof w.Proof, epoch int64) (g.Broker, func(), error) {
	ip, e := netip.ParseAddrPort(address)
	if e != nil || ip.Port() == 0 || ip.Addr().Zone() != "" || !(ip.Addr().IsPrivate() || ip.Addr().IsLoopback()) || config == nil || config.RootCAs == nil || config.MinVersion < tls.VersionTLS13 || config.InsecureSkipVerify || len(config.Certificates) != 1 || config.ServerName != "" || b.Kind != "execution" || b.JobID == uuid.Nil || b.LeaseID != proof.LeaseID || b.Generation != proof.Generation || b.ExecutionID == nil || b.ExecutionAttemptID == nil {
		return nil, nil, denied
	}
	c, close := privateClient(address, config)
	execution, attemptID := *b.ExecutionID, *b.ExecutionAttemptID
	b.ExecutionID, b.ExecutionAttemptID = &execution, &attemptID
	if b.DeploymentID != nil {
		deployment := *b.DeploymentID
		b.DeploymentID = &deployment
	}
	return &attempt{client: c, job: b.JobID, proof: proof, epoch: epoch, binding: b}, close, nil
}
func privateClient(address string, config *tls.Config) (*client, func()) {
	transport := &http.Transport{TLSClientConfig: config.Clone(), DisableCompression: true, MaxConnsPerHost: 6, MaxResponseHeaderBytes: 16384}
	return &client{http: &http.Client{Timeout: 15 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, base: "https://" + address + "/internal/v1/functions/"}, transport.CloseIdleConnections
}

// ResolveGuest accepts no caller-selected secret names or versions.
func (a *attempt) ResolveGuest(ctx context.Context, b g.Binding) (*g.Material, error) {
	if b.Kind != "execution" || b.SettingsSHA256 == "" || a.CheckCurrent(ctx, b) != nil {
		return nil, denied
	}
	var current w.Assignment
	defer func() { clear(current.Input) }()
	if a.call(ctx, a.path("assignment"), nil, &current, &a.proof, "") != nil || current.JobID != b.JobID || current.Context.ProjectID != b.ProjectID || current.Context.FunctionID != b.FunctionID || current.Context.Environment != b.Environment {
		return nil, denied
	}
	c := current.Configuration
	if c == nil || c.ProjectID != b.ProjectID || c.Environment != b.Environment || c.FunctionID != b.FunctionID || b.ExecutionID == nil || b.ExecutionAttemptID == nil || b.DeploymentID == nil || !reflect.DeepEqual(current.Context.ExecutionID, b.ExecutionID) || !reflect.DeepEqual(current.Context.ExecutionAttemptID, b.ExecutionAttemptID) || !reflect.DeepEqual(current.Context.DeploymentID, b.DeploymentID) {
		return nil, denied
	}
	settings := launch.Settings(current)
	id, e := settings.Digest()
	if e != nil || id != b.SettingsSHA256 {
		return nil, denied
	}
	m := &g.Material{Settings: settings, Values: map[string][]byte{}, Nonce: b.Nonce}

	var resolved workersecrets.Material
	defer resolved.Destroy()
	if a.call(ctx, a.path("secrets/resolve"), a.proof, &resolved, nil, "") != nil || !workersecrets.ValidMaterial(resolved) || len(resolved.Bindings) != len(settings.Versions) {
		return nil, denied
	}
	for _, v := range resolved.Bindings {
		if settings.Versions[v.Name] != v.VersionID {
			return nil, denied
		}
	}
	for i, v := range resolved.Bindings {
		m.Values[v.Name] = v.Value
		resolved.Bindings[i].Value = nil
	}
	patterns := make([][]byte, 0, len(settings.Variables)+len(m.Values))
	for _, v := range settings.Variables {
		if v != "" {
			p := []byte(v)
			defer clear(p)
			patterns = append(patterns, p)
		}
	}
	for _, v := range m.Values {
		patterns = append(patterns, v)
	}
	if a.enableCapture(patterns) != nil {
		m.Destroy()
		return nil, denied
	}
	return m, nil
}

// watchLease bounds the time a quiet guest can run without fresh authority.
// Budget 500 ms between probes and 600 ms for a local control response,
// leaving time for the launcher to reclaim the guest within the 2s grace.
// The same worker may issue additional checks before individual effects.
const heartbeatProbe = 2500 * time.Millisecond

func (a *attempt) watchLease(ctx context.Context, cancel context.CancelFunc) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// The probe must outlast the longest time an authorized same-lease
			// request may hold the lease row (WithAuthority/WithLogAuthority are
			// bounded at 1 s) plus the heartbeat's own 1 s budget; otherwise this
			// worker's own custody I/O makes its heartbeat "late" and it abandons
			// a live lease. Still far inside the 15 s lease extension.
			probe, stop := context.WithTimeout(ctx, heartbeatProbe)
			err := a.heartbeat(probe)
			late := probe.Err() != nil
			stop()
			if err != nil || late {
				cancel()
				return
			}
		}
	}
}
