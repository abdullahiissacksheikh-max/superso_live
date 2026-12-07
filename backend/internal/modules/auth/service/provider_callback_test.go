package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/auth/model"
)

func TestProviderCallbackURL(t *testing.T) {
	for base, want := range map[string]string{
		"https://api.example.test/": `"callback_url":"https://api.example.test/v1/auth/google/callback"`,
		"http://localhost:8080":     `"callback_url":"http://localhost:8080/v1/auth/google/callback"`,
		"":                          `"callback_url":null`,
		"http://api.example.test":   `"callback_url":null`, // plain HTTP off localhost: OAuth refuses to run
		"https://x.test/?next=evil": `"callback_url":null`,
	} {
		s := &providerService{}
		s.SetOAuthCallbackBase(base)
		b, _ := json.Marshal(s.withCallback(buildDefaultProviderResponse(uuid.New(), model.ProviderGoogle)))
		if !strings.Contains(string(b), want) {
			t.Errorf("%q: %s", base, b)
		}
		b, _ = json.Marshal(s.withCallback(buildDefaultProviderResponse(uuid.New(), model.ProviderEmail)))
		if strings.Contains(string(b), "callback_url") {
			t.Errorf("email provider has callback_url: %s", b)
		}
	}
}
