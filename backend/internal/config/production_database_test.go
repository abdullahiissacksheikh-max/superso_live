package config

import (
	"strings"
	"testing"
)

func TestProductionDatabaseURL(t *testing.T) {
	const base = "postgresql://superso_live:fixture%40pass@127.0.0.1:5432/superso_production?sslmode=disable"
	if err := validateProductionDatabaseURL(base); err != nil {
		t.Fatal(err)
	}
	for name, dsn := range map[string]string{
		"placeholder":      strings.Replace(base, "fixture%40pass", "YOUR_PASSWORD", 1),
		"missing password": strings.Replace(base, ":fixture%40pass", "", 1),
		"remote":           strings.Replace(base, "127.0.0.1", "neon.example.test", 1),
		"other database":   strings.Replace(base, "/superso_production", "/other", 1),
		"other user":       strings.Replace(base, "//superso_live", "//postgres", 1),
		"host override":    base + "&host=neon.example.test",
		"service override": base + "&service=external",
		"alternate SSL":    strings.Replace(base, "=disable", "=prefer", 1),
		"duplicate option": base + "&sslmode=disable",
		"malformed":        strings.Replace(base, "%40", "%xx", 1),
	} {
		t.Run(name, func(t *testing.T) {
			err := validateProductionDatabaseURL(dsn)
			if err == nil || strings.Contains(err.Error(), "fixture") {
				t.Fatal("expected a redacted rejection")
			}
		})
	}
}

func TestDatabaseConfigurationDevelopmentOverride(t *testing.T) {
	cfg := Config{AppEnv: "development", DatabaseURL: "postgres:///disposable", JWTSecret: strings.Repeat("x", 32)}
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
}
