package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"net/netip"
	"net/url"
	"strings"
	"superso.io/core/internal/modules/database/validator"
)

func exactFilter(raw string, allowed ...string) bool {
	if len(raw) == 0 || len(raw) > 2048 {
		return false
	}
	seen := map[string]bool{}
	for _, kv := range strings.Split(raw, "&") {
		k, v, found := strings.Cut(kv, "=")
		if !found || seen[k] || strings.Contains(v, ";") {
			return false
		}
		for _, a := range allowed {
			if a == k {
				seen[k] = true
				break
			}
		}
		decoded, err := url.QueryUnescape(v)
		if !seen[k] || err != nil || strings.ContainsAny(decoded, "\x00\r\n") {
			return false
		}
	}
	return true
}

func ownerKeyTarget(method, target string) bool {
	path, query, hasQuery := strings.Cut(target, "?")
	project, rest, ok := strings.Cut(path, "/api-keys")
	if !ok || !projectTarget("GET", project) || !strings.HasPrefix(project, "/api/v1/projects/") {
		return false
	}
	if rest == "" {
		return method == "GET" && (!hasQuery || exactFilter(query, "q", "sort", "status", "env")) || method == "POST" && !hasQuery
	}
	if hasQuery || len(rest) < 37 || rest[0] != '/' {
		return false
	}
	id, err := uuid.Parse(rest[1:37])
	if err != nil || id == uuid.Nil || id.String() != rest[1:37] {
		return false
	}
	switch rest[37:] {
	case "":
		return method == "GET" || method == "PUT" || method == "DELETE"
	case "/copy":
		return method == "POST"
	case "/rotate", "/status":
		return method == "PUT"
	}
	return false
}

func collectionReadTarget(method, target string) bool {
	if method != "GET" && method != "OPTIONS" {
		return false
	}
	const base = "/v1/database/collections"
	path, query, hasQuery := strings.Cut(target, "?")
	if path == base {
		return !hasQuery || exactFilter(query, "parent_path")
	}
	slug, ok := strings.CutPrefix(path, base+"/")
	return ok && !hasQuery && !strings.ContainsAny(slug, "/%") && validator.ValidateCollectionPath(slug) == nil
}

func ownerProjectAPISurface(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("X-Superso-Profile", "owner-project-api")
	method, target := c.Method(), c.OriginalURL()
	if projectTarget(method, target) || ownerKeyTarget(method, target) {
		return c.Next()
	}
	if !collectionReadTarget(method, target) {
		return c.SendStatus(404)
	}
	// The restricted profile has no end-user session resolver. Never downgrade
	// a bearer request to anonymous, or accept proxy fallback for IP-scoped keys.
	if c.Get("Authorization") != "" {
		return c.SendStatus(401)
	}
	if method == "OPTIONS" && c.Get("Access-Control-Request-Method") != "GET" {
		return c.SendStatus(405)
	}
	addr, err := netip.ParseAddr(c.Get("X-Real-IP"))
	if err != nil || addr.Zone() != "" || c.IP() != c.Get("X-Real-IP") {
		return c.SendStatus(403)
	}
	return c.Next()
}
