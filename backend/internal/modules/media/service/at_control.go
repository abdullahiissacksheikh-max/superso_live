package service

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/repository"
)

// Optional operator sandbox relay. This contract is not a vendor REST API.
// Never send an AT API key, destination number, or webhook secret here.
type atControl struct {
	projects []uuid.UUID
	key      []byte
	endpoint string
}

func loadATControl() (*atControl, error) {
	port := os.Getenv("MEDIA_AT_SANDBOX_CONTROL_PORT")
	secret := os.Getenv("MEDIA_AT_SANDBOX_CONTROL_HMAC")
	if port == "" && secret == "" {
		return nil, nil
	}
	bad := errors.New("invalid AT sandbox control configuration")
	p, err := strconv.Atoi(port)
	if err != nil || p < 1024 || p > 65535 || strconv.Itoa(p) != port {
		return nil, bad
	}
	key, err := hex.DecodeString(secret)
	if err != nil || len(key) != 32 || bytes.Equal(key, make([]byte, 32)) {
		return nil, bad
	}
	c := &atControl{key: key, endpoint: "http://127.0.0.1:" + port + "/v1/africastalking/sandbox/control"}
	seen := map[uuid.UUID]bool{}
	for _, id := range strings.Split(os.Getenv("MEDIA_SIP_CARRIER_PROJECTS"), ",") {
		project, e := uuid.Parse(strings.TrimSpace(id))
		if e != nil || project == uuid.Nil || seen[project] || !carrierEnabled(project) || len(seen) >= 256 {
			return nil, bad
		}
		seen[project] = true
		c.projects = append(c.projects, project)
	}
	return c, nil
}

type atAction struct {
	Project   uuid.UUID `json:"project"`
	Session   uuid.UUID `json:"session"`
	Leg       uuid.UUID `json:"leg"`
	Ref       string    `json:"sessionId"`
	Operation string    `json:"operation"`
	Attempt   uuid.UUID `json:"attempt"`
	Issued    int64     `json:"issued"`
}
type atResult struct {
	Ref      string    `json:"sessionId"`
	Attempt  uuid.UUID `json:"attempt"`
	Terminal string    `json:"callSessionState"`
	Currency string    `json:"currency"`
	Amount   *int64    `json:"amountMicros"`
	Seconds  *int64    `json:"billedSeconds"`
}

var atCurrency = regexp.MustCompile("^[A-Z]{3}$")

func (c *atControl) mac(domain string, req, resp []byte) []byte {
	mac := hmac.New(sha256.New, c.key)
	mac.Write([]byte(domain + "\n"))
	mac.Write(req)
	if resp != nil {
		mac.Write([]byte("\n"))
		mac.Write(resp)
	}
	return mac.Sum(nil)
}

func (c *atControl) execute(ctx context.Context, a atAction) (atResult, error) {
	var out atResult
	invalid := errors.New("unconfirmed sandbox carrier result")
	if !validCarrierRef(a.Ref) {
		return out, invalid
	}
	b, err := json.Marshal(a)
	if err != nil {
		return out, invalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(b))
	if err != nil {
		return out, invalid
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", a.Leg.String()+"/"+a.Operation)
	req.Header.Set("X-Control-MAC", hex.EncodeToString(c.mac("at-request-v1", b, nil)))
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, DisableCompression: true, MaxResponseHeaderBytes: 8192}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return out, invalid
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, invalid
	}
	msg, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(msg) > 4096 {
		return out, invalid
	}
	sig, err := hex.DecodeString(resp.Header.Get("X-Control-MAC"))
	if err != nil || !hmac.Equal(sig, c.mac("at-response-v1", b, msg)) {
		return out, invalid
	}
	if json.Unmarshal(msg, &out) != nil || out.Attempt != a.Attempt || out.Ref != a.Ref ||
		(out.Terminal != "Completed" && out.Terminal != "Failed") || !atCurrency.MatchString(out.Currency) ||
		out.Amount == nil || *out.Amount < 0 || out.Seconds == nil || *out.Seconds < 0 {
		return out, invalid
	}
	return out, nil
}

func (s *MediaServices) controlAT(ctx context.Context, project uuid.UUID) error {
	attempt := uuid.New()
	leg, err := s.store.ClaimATControl(ctx, project, attempt)
	if errors.Is(err, repository.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	action := "disconnect"
	if leg.State == model.SipLegStateEnded || leg.State == model.SipLegStateFailed {
		action = "reconcile"
	}
	out, err := s.atControl.execute(ctx, atAction{project, leg.SessionID, leg.ID, *leg.CarrierRef, action, attempt, time.Now().Unix()})
	if err != nil {
		if err := s.store.DeferATControl(ctx, leg.ID, attempt); err != nil {
			return err
		}
		slog.Info("media: sandbox carrier control pending retry", "leg_id", leg.ID)
		return nil
	}
	state := model.SipLegState(MapATEventToSIPEvent(out.Terminal))
	changed, err := s.store.SettleAT(ctx, leg, attempt, state, out.Currency, *out.Amount, *out.Seconds)
	if changed {
		s.emit(project, leg.SessionID, EvSipLegEnded, map[string]interface{}{"sip_leg_id": leg.ID, "state": string(state)})
	}
	return err
}

func (s *MediaServices) serveATControl(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		for _, project := range s.atControl.projects {
			if ctx.Err() != nil {
				return
			}
			op, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := s.controlAT(op, project)
			cancel()
			if err != nil && ctx.Err() == nil {
				slog.Warn("media: sandbox carrier control unconfirmed", "project_id", project)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
