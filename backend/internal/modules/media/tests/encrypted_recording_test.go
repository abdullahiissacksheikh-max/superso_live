package tests

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"os"
	"testing"

	media "superso.io/core/internal/modules/media/service"
	storagedto "superso.io/core/internal/modules/storage/dto"
	storage "superso.io/core/internal/modules/storage/service"
)

// A09. Test both exclusions on the same eligible room through the SDK API.
// No encoded frames are required to establish whether a recorder may open.
func TestEncryptedRoomRejectsServerRecording(t *testing.T) {
	base := getEnv(t)
	a := newTenant(t, base)
	host := newUser(t, base, a, "Host")
	session := createLiveSession(t, base, a, host, nil)
	memberFixture(t)
	root, capture := t.TempDir(), t.TempDir()
	t.Setenv("STORAGE_LOCAL_ROOT", root)
	t.Setenv("MEDIA_CAPTURE_ROOT", capture)
	e, shutdown := inboundNode(t, base)
	defer shutdown()
	files := storage.NewStorageServices(e.db)
	if _, err := files.UpsertProviderConfig(context.Background(), a.ProjectID, storagedto.UpsertProviderConfigRequest{
		Provider: "local", IsEnabled: true, IsDefault: true, Config: map[string]any{"base_path": root, "base_url": "http://unused.invalid"},
	}); err != nil {
		t.Fatal(err)
	}
	e.svcs.SetRecordingStorage(media.NewMediaStorageIntegration(files))
	joined := mustJoin(t, e, a, session.ID, host, nil)
	hostRequest := func(method, suffix string, body any) req {
		return req{Method: method, Path: sdk("/sessions/%s/"+suffix, session.ID), APIKey: a.WriteKey, Bearer: host.Token, PToken: joined.Token, Body: body}
	}
	expect(t, do(t, e, hostRequest("PUT", "consent", map[string]any{"consent_state": "granted", "scope": []string{"audio"}})), 200, "")
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(key.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	public := base64.RawURLEncoding.EncodeToString(der)
	announce := hostRequest("POST", "e2ee/keys", map[string]any{"algorithm": "x25519", "epoch": 1, "public_key": public})
	start := hostRequest("POST", "recording/start", nil)
	conflict := func(r req, reason string) {
		t.Helper()
		result := do(t, e, r)
		expect(t, result, 409, "MEDIA_CONFLICT")
		if result.Error == nil || result.Error.Message != reason {
			t.Fatalf("wrong denial reason, expected %q", reason)
		}
	}
	active := func(want bool) {
		t.Helper()
		result := do(t, e, hostRequest("GET", "recording", nil))
		expect(t, result, 200, "")
		var data map[string]bool
		result.into(t, &data)
		if got, present := data["recording"]; !present || got != want {
			t.Fatal("unexpected recorder state")
		}
	}
	expect(t, do(t, e, start), 201, "")
	active(true)
	conflict(announce, "stop recording before enabling encryption")
	active(true)
	// An empty capture stops without creating an export.
	conflict(hostRequest("POST", "recording/stop", nil), "nothing was recorded")
	active(false)
	expect(t, do(t, e, announce), 201, "")
	result := do(t, e, hostRequest("GET", "e2ee/keys", nil))
	expect(t, result, 200, "")
	var keys []struct {
		Public      string `json:"public_key"`
		Member      string `json:"membership"`
		Participant string `json:"participant_id"`
		Epoch       int    `json:"epoch"`
	}
	result.into(t, &keys)
	if len(keys) != 1 || keys[0].Member == "" || keys[0].Public != public || keys[0].Epoch != 1 || keys[0].Participant != joined.Participant.ID.String() {
		t.Fatal("missing authenticated key announcement")
	}
	conflict(start, "an end-to-end encrypted session cannot be recorded")
	active(false)
	if entries, err := os.ReadDir(capture); err != nil || len(entries) != 0 {
		t.Fatal("unexpected capture retained", err)
	}
}
