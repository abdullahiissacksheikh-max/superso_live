package messaging

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// PLAT-02: an Africa's Talking rejection keeps its reason (no phone numbers)
// so a failed OTP can be diagnosed from the message log; no network is used.
func TestAfricasTalkingRejectionReasonIsKeptAndRedacted(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		want       string
	}{
		{"invalid sender", `{"SMSMessageData":{"Message":"InvalidSenderId","Recipients":[]}}`, 201, "no recipients in response: InvalidSenderId"},
		{"recipient status", `{"SMSMessageData":{"Message":"Sent to 0/1","Recipients":[{"number":"+252615551234","status":"InvalidPhoneNumber","messageId":"None"}]}}`, 201, "InvalidPhoneNumber"},
		{"http error with number", `Unsupported number +252 61 5551234 for this account`, 401, "HTTP 401: Unsupported number <number> for this account"},
		{"dashed number and echoed code", `Rejected +252-61-555-1234: body "code 4821"`, 400, `HTTP 400: Rejected <number>: body "code <number>"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := NewAfricasTalkingAdapter("test-key", "acme", "")
			a.client = &http.Client{Transport: rtFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: c.status, Body: io.NopCloser(strings.NewReader(c.body)), Header: http.Header{}}, nil
			})}
			res, _ := a.Send(context.Background(), SMSMessage{To: "+252615551234", Body: "Your code is 123456"})
			if res.Status != "failed" || res.Error != c.want {
				t.Fatalf("got %+v, want error %q", res, c.want)
			}
			if strings.Contains(res.Error, "5551234") || strings.Contains(res.Error, "555-1234") || strings.Contains(res.Error, "4821") || strings.Contains(res.Error, "123456") {
				t.Fatal("phone number or code leaked into the error")
			}
		})
	}
}
