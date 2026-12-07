package config

import "testing"

func TestLocalDatabaseGuard(t *testing.T) {
	const dev = "postgresql://owner:fixture@dev.example.test/neondb?sslmode=require"
	for name, c := range map[string]struct {
		env, url, expected string
		ok                 bool
	}{
		"development unpinned":      {"development", "postgres:///disposable", "", true},
		"development pinned":        {"development", dev, "dev.example.test", true},
		"staging requires pin":      {"staging", dev, "", false},
		"staging on dev database":   {"staging", dev, "stg.example.test", false},
		"production database name":  {"development", "postgres://a:b@127.0.0.1:5432/superso_production", "", false},
		"production role":           {"staging", "postgres://superso_live:b@dev.example.test/neondb", "dev.example.test", false},
		"production host":           {"development", "postgres://a:b@api.superso.live/neondb", "", false},
		"query host override":       {"staging", dev + "&host=other.example.test", "dev.example.test", false},
		"query database production": {"development", dev + "&dbname=superso_production", "", false},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateLocalDatabaseURL(c.env, c.url, c.expected); (err == nil) != c.ok {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
