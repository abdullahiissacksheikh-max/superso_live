package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fakeHormuud imitates the documented gateway; nothing real is contacted.
func fakeHormuud(t *testing.T, sendCode string) (*httptest.Server, *int32, *int32, *map[string]any) {
	var tokens, sends int32
	last := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			atomic.AddInt32(&tokens, 1)
			_ = r.ParseForm()
			if r.PostForm.Get("grant_type") != "password" || r.PostForm.Get("password") != "right" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"bearer","expires_in":3600}`))
		case "/api/SendSMS", "/api/sms/Send":
			atomic.AddInt32(&sends, 1)
			if r.URL.Path == "/api/SendSMS" && r.Header.Get("Authorization") != "Bearer tok" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_ = json.NewDecoder(r.Body).Decode(&last)
			if sendCode == "hang" {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			_, _ = w.Write([]byte(`{"ResponseCode":"` + sendCode + `","ResponseMessage":"gateway says no for 615000001","Data":{"MessageID":"m-1","Details":{"TotalSMS":2}}}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &tokens, &sends, &last
}

func adapter(srv *httptest.Server, pass string, auth HormuudAuthType) *HormuudAdapter {
	a := NewHormuudAdapter("user-"+srv.URL, pass, "SUPERSO", 0, auth)
	a.BaseURL, a.Client = srv.URL, srv.Client()
	return a
}

func TestHormuudSendSuccessAndTokenReuse(t *testing.T) {
	srv, tokens, sends, last := fakeHormuud(t, "200")
	a := adapter(srv, "right", HormuudAuthBearer)
	for i := 0; i < 2; i++ {
		res, err := a.Send(context.Background(), SMSMessage{To: "+252615000001", Body: "code 123456", LogMeta: map[string]string{"refid": "r1"}})
		if err != nil || res.MessageID != "m-1" || res.Parts != 2 {
			t.Fatalf("send: %+v %v", res, err)
		}
	}
	if *tokens != 1 || *sends != 2 {
		t.Fatalf("tokens %d sends %d", *tokens, *sends)
	}
	// PLAT-02: the body matches the request verified in Production.
	if len(*last) != 3 || (*last)["mobile"] != "615000001" || (*last)["senderid"] != "SUPERSO" || (*last)["message"] != "code 123456" {
		t.Fatalf("payload %v", *last)
	}
}

func TestHormuudDocumentedCodes(t *testing.T) {
	for code, want := range map[string]error{"201": ErrHormuudAuthFailed, "203": ErrHormuudInvalidSender, "204": ErrHormuudZeroBalance,
		"205": ErrHormuudInsufficientBalance, "206": ErrHormuudTooManyParts, "207": ErrHormuudWrongMobile, "500": ErrHormuudUncertain, "hang": ErrHormuudUncertain} {
		srv, _, sends, _ := fakeHormuud(t, code)
		_, err := adapter(srv, "right", HormuudAuthBearer).Send(context.Background(), SMSMessage{To: "+252615000001", Body: "x"})
		if !errors.Is(err, want) || *sends != 1 {
			t.Fatalf("code %s: %v (sends %d)", code, err, *sends)
		}
		if IsDefinitiveHormuudFailure(err) == errors.Is(err, ErrHormuudUncertain) {
			t.Fatalf("code %s: definitive/uncertain classification wrong", code)
		}
	}
}

func TestHormuudVerifyCredentialsNeverSends(t *testing.T) {
	srv, _, sends, _ := fakeHormuud(t, "200")
	if err := adapter(srv, "right", HormuudAuthBearer).VerifyCredentials(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := adapter(srv, "wrong", HormuudAuthBearer).VerifyCredentials(context.Background()); !errors.Is(err, ErrHormuudAuthFailed) {
		t.Fatalf("wrong password: %v", err)
	}
	if err := adapter(srv, "right", HormuudAuthBasic).VerifyCredentials(context.Background()); !errors.Is(err, ErrHormuudVerifyUnsupported) {
		t.Fatalf("basic: %v", err)
	}
	if *sends != 0 {
		t.Fatal("verification sent an SMS")
	}
}

func TestHormuudRejectsBadNumberWithoutRequest(t *testing.T) {
	srv, _, sends, _ := fakeHormuud(t, "200")
	if _, err := adapter(srv, "right", HormuudAuthBearer).Send(context.Background(), SMSMessage{To: "+25,1", Body: "x"}); !errors.Is(err, ErrHormuudWrongMobile) || *sends != 0 {
		t.Fatalf("%v sends %d", err, *sends)
	}
}

func TestEstimateSMSParts(t *testing.T) {
	long := make([]byte, 161)
	for i := range long {
		long[i] = 'a'
	}
	for body, want := range map[string]int{"hi": 1, string(long): 2, "Soo dhawoow ✓": 1, string(long[:159]) + "[": 2} {
		if got := EstimateSMSParts(body); got != want {
			t.Fatalf("%q: %d want %d", body, got, want)
		}
	}
}

// PLAT-02: the public API accepts E.164; the adapter sends Somali numbers in
// the documented national form ("61xxxxxxx", Documentation.pdf send example).
func TestHormuudMobileForm(t *testing.T) {
	for in, want := range map[string]string{
		"+252615000001": "615000001", "+252771234567": "771234567", " +252905551234 ": "905551234",
		"252615000001": "615000001", "+254700000001": "254700000001", "+15550001234": "15550001234",
	} {
		if got, ok := HormuudMobile(in); !ok || got != want {
			t.Fatalf("%q: got %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{"+2526150000", "+2526150000012", "+2520615000001", "+25,1", "", "+252"} {
		if got, ok := HormuudMobile(bad); ok {
			t.Fatalf("%q accepted as %q", bad, got)
		}
	}
}

// PLAT-02: an undocumented code (209 was returned in Production) stays
// uncertain and carries Hormuud's ResponseMessage, sanitized, for diagnosis.
func TestHormuudUndocumentedCodeKeepsSanitizedMessage(t *testing.T) {
	srv, _, sends, _ := fakeHormuud(t, "209")
	res, err := adapter(srv, "right", HormuudAuthBearer).Send(context.Background(), SMSMessage{To: "+252615000001", Body: "Your code is 482913"})
	if !errors.Is(err, ErrHormuudUncertain) || IsDefinitiveHormuudFailure(err) || *sends != 1 {
		t.Fatalf("209: %v (sends %d)", err, *sends)
	}
	want := `HORMUUD_OUTCOME_UNCERTAIN: response code "209": "gateway says no for <number>"`
	if err.Error() != want || res.Error != want {
		t.Fatalf("got %q / %q, want %q", err.Error(), res.Error, want)
	}
	// Documented codes keep their sentinel and also carry the message.
	srv2, _, _, _ := fakeHormuud(t, "207")
	_, err = adapter(srv2, "right", HormuudAuthBearer).Send(context.Background(), SMSMessage{To: "+252615000001", Body: "x"})
	if !errors.Is(err, ErrHormuudWrongMobile) || !IsDefinitiveHormuudFailure(err) || err.Error() != `HORMUUD_WRONG_MOBILE_NUMBER: "gateway says no for <number>"` {
		t.Fatalf("207: %v", err)
	}
}

// Review follow-up: alphabetic/alphanumeric OTP codes echoed by the gateway
// are redacted too (numeric runs are covered by sanitizeProviderText).
func TestHormuudEchoedCodeIsRedacted(t *testing.T) {
	got := sanitizeProviderText(redactBodyTokens("rejected: Your code is QX7PZK and 482913", "Your code is QX7PZK. Expires in 5 minutes. 482913"))
	if got != "rejected: Your code is <redacted> and <redacted>" {
		t.Fatalf("got %q", got)
	}
	if redactBodyTokens("Invalid sender", "Your code is QX7PZK") != "Invalid sender" {
		t.Fatal("unrelated text changed")
	}
}

// PLAT-02: without a configured sender ID the body is exactly the documented
// minimal request {mobile, message}, verified to deliver (probe step A).
func TestHormuudPayloadWithoutSenderIsDocumentedMinimal(t *testing.T) {
	srv, _, _, last := fakeHormuud(t, "200")
	a := NewHormuudAdapter("user-"+srv.URL, "right", "", 3600, HormuudAuthBearer)
	a.BaseURL, a.Client = srv.URL, srv.Client()
	if _, err := a.Send(context.Background(), SMSMessage{To: "+252615000001", Body: "hi", LogMeta: map[string]string{"refid": "r1"}}); err != nil {
		t.Fatal(err)
	}
	if len(*last) != 2 || (*last)["mobile"] != "615000001" || (*last)["message"] != "hi" {
		t.Fatalf("payload %v", *last)
	}
}
