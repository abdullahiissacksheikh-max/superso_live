package emailprovider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	notificationprovider "superso.io/core/internal/modules/notification/provider"
	"testing"
)

type fixtureTransport struct{ target *url.URL }

func (f fixtureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.String() != resendEndpoint {
		return nil, errors.New("unexpected destination")
	}
	copy := r.Clone(r.Context())
	copy.URL = f.target
	return (&http.Transport{DisableKeepAlives: true}).RoundTrip(copy)
}

func TestResendDeliveryReceipt(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	for _, tc := range []struct {
		name            string
		code            int
		body            string
		sent, uncertain bool
	}{
		{"accepted", 200, `{"id":"fixture-id"}`, true, false},
		{"rejected", 422, `{"name":"validation_error","message":"private-marker"}`, false, false},
		{"missing", 200, "{}", false, true},
		{"malformed", 202, "{", false, true},
		{"server", 503, "", false, true},
		{"redirect", 307, "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := make(chan struct{}, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var payload struct {
					To            []string
					Reply         []string `json:"reply_to"`
					Subject, HTML string
				}
				if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer fixture" || json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload.To) != 1 || payload.To[0] != "to@example.invalid" || len(payload.Reply) != 1 || payload.Reply[0] != "reply@example.invalid" || payload.HTML != "test" || payload.Subject != "fixture" {
					t.Error("unexpected Resend request")
				}
				select {
				case called <- struct{}{}:
				default:
					t.Error("duplicate send")
				}
				w.Header().Set("Location", "/redirected")
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			target, _ := url.Parse(server.URL)
			http.DefaultTransport = fixtureTransport{target}
			client := NewResendProvider("fixture", "from@example.invalid", "Tester", "reply@example.invalid")
			result, err := client.Send(context.Background(), notificationprovider.Message{RecipientRef: "to@example.invalid", Body: "test", Subject: "fixture"})
			if strings.Contains(result.ErrorMessage+result.RawResponse, "private-marker") || (err != nil && strings.Contains(err.Error(), "private-marker")) {
				t.Fatal("provider body escaped")
			}
			if len(called) != 1 || (err == nil) != tc.sent || errors.Is(err, ErrDeliveryUnconfirmed) != tc.uncertain || (result.Status == "sent") != tc.sent || (result.ProviderID == "fixture-id") != tc.sent {
				t.Fatal("delivery classification")
			}
		})
	}
}
