package handler

import (
	"net"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
)

// Background writers keep these strings after the handler returns, when
// fasthttp has already reused the request buffers for someone else.
func TestClientStringsSurviveRequestBufferReuse(t *testing.T) {
	app := fiber.New(fiber.Config{ProxyHeader: fiber.HeaderXForwardedFor})
	raw := &fasthttp.RequestCtx{}
	raw.Init(&fasthttp.Request{}, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}, nil)
	raw.Request.Header.Set("User-Agent", "first-agent")
	raw.Request.Header.Set(fiber.HeaderXForwardedFor, "10.0.0.1")
	c := app.AcquireCtx(raw)
	defer app.ReleaseCtx(c)

	ip, ua := clientIP(c), clientUA(c)
	raw.Request.Header.Set("User-Agent", "other-agent")
	raw.Request.Header.Set(fiber.HeaderXForwardedFor, "10.9.9.9")

	if ip != "10.0.0.1" || ua != "first-agent" {
		t.Fatalf("request strings changed after buffer reuse: ip=%q ua=%q", ip, ua)
	}
}
