package service

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCarrierDialReceipt(t *testing.T) {
	const target = "+12025550123"
	const entry = `{"phoneNumber":"+12025550123","status":"Queued","sessionId":"sandbox-one"}`
	body := func(s string) string { return `{"status":"Success","entries":[` + s + `]}` }
	for _, c := range []struct {
		status  int
		raw     string
		success bool
	}{
		{200, body(entry), true}, {202, body(entry), true}, {302, body(entry), false}, {403, "private-provider-body", false},
		{200, body(""), false}, {200, body(entry + "," + entry), false}, {200, body(strings.Replace(entry, target, "+12025550124", 1)), false},
		{200, body(strings.Replace(entry, "Queued", "Failed", 1)), false}, {200, body(strings.Replace(entry, "sandbox-one", "", 1)), false},
		{200, body(entry) + strings.Repeat(" ", 65537), false}, {200, "{", false},
	} {
		ref, err := acceptedDial(&http.Response{StatusCode: c.status, Body: io.NopCloser(strings.NewReader(c.raw))}, target)
		if c.success && (err != nil || ref != "sandbox-one") || !c.success && (err == nil || ref != "") {
			t.Fatal("invalid acceptance result for status", c.status)
		}
		if err != nil && strings.Contains(err.Error(), "private-provider-body") {
			t.Fatal("provider response exposed")
		}
	}
}
