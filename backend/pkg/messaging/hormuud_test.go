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
			_, _ = w.Write([]byte(`{"ResponseCode":"` + sendCode + `","ResponseMessage":"x","Data":{"MessageID":"m-1","Details":{"TotalSMS":2}}}`))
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
	if (*last)["mobile"] != "252615000001" || (*last)["senderid"] != "SUPERSO" || (*last)["refid"] != "r1" {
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
