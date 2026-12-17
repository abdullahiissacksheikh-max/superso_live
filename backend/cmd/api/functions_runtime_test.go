package main

import (
	"context"
	"database/sql"
	"superso.io/core/internal/modules/functions/nativeassembly"
	"testing"
)

func TestFunctionsNativeGate(t *testing.T) {
	factory := func(context.Context, *sql.DB, string) (nativeassembly.Supervised, error) {
		panic("mode must not call provider")
	}
	for _, tc := range []struct {
		mode     string
		enabled  bool
		factory  functionsFactory
		expected bool
		failure  bool
	}{
		{"", true, nil, false, false}, {"false", false, nil, false, false}, {"true", false, factory, false, true}, {"true", true, nil, false, true}, {"true", true, factory, true, false}, {"TRUE", true, factory, false, true},
	} {
		got, e := functionsMode(tc.mode, tc.enabled, tc.factory)
		if got != tc.expected || (e != nil) != tc.failure {
			t.Fatal(tc.mode)
		}
	}
	for address, want := range map[string]bool{"127.0.0.1:9876": true, "[::1]:10000": true, "10.5.3.2:42": true, "0.0.0.0:6000": false, "192.0.2.2:1234": false, "localhost:443": false, "127.0.0.1:0": false} {
		if privateControl(address) != want {
			t.Fatal(address)
		}
	}
}
