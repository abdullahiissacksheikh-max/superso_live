package tests

// Closure review 2026-12-08: notification preferences and devices are
// user-owned data. A signed-in user only reaches their own; project-wide
// listings need a trusted server key; key-only requests are logged in
// report-only projects and refused in enforced ones. Report-only denials are
// counted per day (owner evidence before enforcing).

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"superso.io/core/internal/authz"
)

func TestARCH08NotificationUserData(t *testing.T) {
	e := getSvcEnv(t)
	st := newSvcTenant(t)
	a, b := st.userA.ID.String(), st.userB.ID.String()
	key := func(tok string) map[string]string {
		h := map[string]string{"X-API-Key": st.Key}
		if tok != "" {
			h["Authorization"] = "Bearer " + tok
		}
		return h
	}
	trusted := map[string]string{"X-API-Key": st.Trusted}

	// Signed-in user: own data only; another user_id refused.
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/preferences?user_id="+b, nil, key(st.tokA)), 403, "FORBIDDEN_USER", "A reads B's preferences")
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/preferences/users/"+b, nil, key(st.tokA)), 403, "FORBIDDEN_USER", "A reads B's preferences by path")
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/devices?user_id="+b, nil, key(st.tokA)), 403, "FORBIDDEN_USER", "A lists B's devices")
	expectStatus(t, svcCall(t, e, http.MethodPost, "/v1/notifications/devices", map[string]string{"user_id": b, "device_token": "tok-x", "platform": "web"}, key(st.tokA)), 403, "FORBIDDEN_USER", "A registers a device for B")
	for _, path := range []string{"/v1/notifications/preferences", "/v1/notifications/preferences/categories", "/v1/notifications/devices"} {
		if r := svcCall(t, e, http.MethodGet, path, nil, key(st.tokA)); r.Status != 200 {
			t.Fatalf("A reads own %s without user_id: %d %s", path, r.Status, r.Raw)
		}
	}
	if r := svcCall(t, e, http.MethodPost, "/v1/notifications/preferences/preview", map[string]string{"channel": "email"}, key(st.tokA)); r.Status == 400 && strings.Contains(r.Raw, "user_id") {
		t.Fatalf("preview without user_id did not take the token user: %s", r.Raw)
	}
	// Device registered by A is A's; B cannot update or deactivate it.
	r := svcCall(t, e, http.MethodPost, "/v1/notifications/devices", map[string]string{"device_token": "tok-a-" + a[:8], "platform": "web"}, key(st.tokA))
	if r.Status != 201 {
		t.Fatalf("A registers own device: %d %s", r.Status, r.Raw)
	}
	did, _ := r.data()["id"].(string)
	if owner, _ := r.data()["user_id"].(string); owner != a {
		t.Fatalf("device user_id %q, want the token user", owner)
	}
	expectStatus(t, svcCall(t, e, http.MethodDelete, "/v1/notifications/devices/"+did, nil, key(st.tokB)), 404, "DEVICE_NOT_FOUND", "B deactivates A's device")
	if r := svcCall(t, e, http.MethodDelete, "/v1/notifications/devices/"+did, nil, key(st.tokA)); r.Status != 200 {
		t.Fatalf("A deactivates own device: %d %s", r.Status, r.Raw)
	}
	// Review H1: non-JSON / disguised bodies cannot carry another user_id.
	for _, tc := range []struct{ ct, body string }{
		{"application/json", ` {"user_id":"` + b + `","device_token":"t1","platform":"web"}`},
		{"application/x-www-form-urlencoded", "UserID=" + b + "&device_token=t2&platform=web"},
		{"application/xml", "<RegisterDeviceRequest><UserID>" + b + "</UserID></RegisterDeviceRequest>"},
	} {
		req, _ := http.NewRequest(http.MethodPost, e.base+"/v1/notifications/devices", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.ct)
		for k, v := range key(st.tokA) {
			req.Header.Set(k, v)
		}
		res, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Data struct {
				UserID string `json:"user_id"`
			} `json:"data"`
		}
		_ = json.NewDecoder(res.Body).Decode(&out)
		res.Body.Close()
		if res.StatusCode == 201 && out.Data.UserID != a {
			t.Fatalf("body %q registered a device for %q", tc.ct, out.Data.UserID)
		}
		if tc.ct != "application/json" && res.StatusCode != 415 {
			t.Fatalf("non-JSON body %q: want 415, got %d", tc.ct, res.StatusCode)
		}
	}
	// A body key JSON folds to user_id is overridden by the token user.
	r2 := svcCall(t, e, http.MethodPost, "/v1/notifications/devices", map[string]string{"uſer_id": b, "device_token": "t3-" + a[:8], "platform": "web"}, key(st.tokA))
	if r2.Status == 201 {
		if owner, _ := r2.data()["user_id"].(string); owner != a {
			t.Fatalf("folded user_id key registered a device for %q", owner)
		}
	}
	// Project-wide listing: trusted key only.
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/preferences/all", nil, key(st.tokA)), 403, "TRUSTED_KEY_REQUIRED", "user lists all preferences")
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/preferences/all", nil, key("")), 403, "TRUSTED_KEY_REQUIRED", "public key lists all preferences (enforced)")
	if r := svcCall(t, e, http.MethodGet, "/v1/notifications/preferences/all", nil, trusted); r.Status != 200 {
		t.Fatalf("trusted lists all preferences: %d %s", r.Status, r.Raw)
	}
	// Enforced project: key-only user data refused.
	expectStatus(t, svcCall(t, e, http.MethodGet, "/v1/notifications/devices?user_id="+a, nil, key("")), 401, "MISSING_ACCESS_TOKEN", "public key lists a user's devices (enforced)")
	// Reference data stays key-readable.
	if r := svcCall(t, e, http.MethodGet, "/v1/notifications/preferences/languages", nil, key("")); r.Status != 200 {
		t.Fatalf("languages: %d %s", r.Status, r.Raw)
	}

	// Report-only project: key-only continues, header + counter.
	ro := newSvcTenant(t)
	ro.reportOnly(t, e, "notifications")
	r = svcCall(t, e, http.MethodGet, "/v1/notifications/devices?user_id="+ro.userA.ID.String(), nil, map[string]string{"X-API-Key": ro.Key})
	if r.Status != 200 || r.Header.Get("X-Superso-Policy") != "would-deny notifications.user_data" {
		t.Fatalf("report-only key-only devices: %d %q %s", r.Status, r.Header.Get("X-Superso-Policy"), r.Raw)
	}
	counts, err := authz.NewStore(e.db).WouldDeny(context.Background(), ro.ProjectID, 7)
	if err != nil || len(counts) == 0 || counts[0].Policy != "notifications.user_data" || counts[0].Count < 1 {
		t.Fatalf("would-deny counts: %+v %v", counts, err)
	}
}
