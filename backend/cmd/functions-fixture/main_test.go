package main

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	"testing"
)

func TestFixedSourceAndScopedOutput(t *testing.T) {
	b, e := bundle("node-qualification")
	again, _ := bundle("node-qualification")
	if e != nil || !bytes.Equal(b, again) {
		t.Fatal(e)
	}
	if _, e = bundle("../other"); e == nil {
		t.Fatal("runtime")
	}
	args := []string{strings.Repeat("b", 64), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()}
	raw, _ := json.Marshal(map[string]any{"ids": args[1:], "digest": artifact.Digest([]byte("superso.fixture.v1|" + strings.Join(args, "|")))})
	if !check(args, bytes.NewReader(raw)) || check(args, bytes.NewReader(append(raw, 'x'))) {
		t.Fatal("result")
	}
	for i := range args {
		copyArgs := append([]string{}, args...)
		copyArgs[i] = uuid.NewString()
		if i == 0 {
			copyArgs[i] = strings.Repeat("a", 64)
		}
		if check(copyArgs, bytes.NewReader(raw)) {
			t.Fatal("wrong scope", i)
		}
	}
}
