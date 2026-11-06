package main

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestDatabaseReadiness(t *testing.T) {
	failure := false
	app := fiber.New()
	app.Get("/ready", databaseReadiness(func(ctx context.Context) error {
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("missing readiness timeout")
		}
		if failure {
			return errors.New("private connection details")
		}
		return nil
	}))
	for _, expected := range []int{200, 503} {
		resp, err := app.Test(httptest.NewRequest("GET", "/ready", nil))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != expected || resp.Header.Get("Cache-Control") != "no-store" ||
			strings.Contains(string(body), "private") {
			t.Fatalf("unexpected readiness response for expected status %d", expected)
		}
		failure = true
	}
}
