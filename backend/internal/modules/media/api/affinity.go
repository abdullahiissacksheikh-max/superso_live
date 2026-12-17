package api

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	"superso.io/core/internal/modules/media/service"
)

const ownerEpochHeader = "X-Superso-Owner-Epoch"

// A forwarding marker can only restrict delivery. All original middleware
// runs again on the owner, which validates tenancy and the current lease.
func routeOwner(c *fiber.Ctx, svcs *service.MediaServices, sess *model.LiveSession, signal bool) (bool, error) {
	target, epoch, err := svcs.OwnerRoute(c.UserContext(), sess)
	marker := c.Get(ownerEpochHeader)
	version := strconv.FormatInt(epoch, 10)
	if err != nil || marker != "" && (target != "" || marker != version || epoch == 0) {
		return true, c.SendStatus(http.StatusServiceUnavailable)
	}
	if target == "" {
		return false, nil
	}
	return true, relayOwner(c, svcs, target, version, signal)
}

func routeCallback(c *fiber.Ctx, s *service.MediaServices, id uuid.UUID) (bool, error) {
	sess, e := s.ActiveRepository().GetSession(c.UserContext(), id)
	if e != nil {
		return true, c.SendStatus(http.StatusServiceUnavailable)
	}
	return routeOwner(c, s, sess, false)
}

// Use one direct request. Never follow redirects or retry a command.
// Preserve the origin, credentials and participant proof explicitly. Keep
// transport failures opaque because the signaling query can carry credentials.
func relayOwner(c *fiber.Ctx, svcs *service.MediaServices, target, epoch string, signal bool) error {
	fail := func() error { return c.SendStatus(http.StatusServiceUnavailable) }
	tlsConfig, e := svcs.OwnerClientTLS(target)
	if e != nil {
		return fail()
	}
	scheme := "http://"
	if tlsConfig != nil {
		scheme = "https://"
	}
	path := c.OriginalURL()
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return fail()
	}
	req, err := http.NewRequestWithContext(c.UserContext(), strings.Clone(c.Method()), scheme+target+path, bytes.NewReader(bytes.Clone(c.BodyRaw())))
	if err != nil {
		return fail()
	}
	for _, key := range []string{"Authorization", "Cookie", "Origin", "Referer", "Content-Type", "Content-Encoding", "X-API-Key", ParticipantTokenHeader, "X-Rtmp-Secret", "X-Sip-Secret", "Idempotency-Key", "Range", "If-None-Match", "User-Agent"} {
		if v := c.Get(key); v != "" {
			req.Header.Set(key, strings.Clone(v))
		}
	}
	req.Header.Set(ownerEpochHeader, epoch)
	if signal {
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		for _, key := range []string{"Sec-WebSocket-Key", "Sec-WebSocket-Version", "Sec-WebSocket-Protocol"} {
			if v := c.Get(key); v != "" {
				req.Header.Set(key, strings.Clone(v))
			}
		}
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	tr := http.Transport{TLSClientConfig: tlsConfig, TLSHandshakeTimeout: 5 * time.Second, DisableKeepAlives: true, DisableCompression: true, ResponseHeaderTimeout: 20 * time.Second,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp", target)
		}}
	res, err := tr.RoundTrip(req)
	if err != nil {
		return fail()
	}
	if res.StatusCode == http.StatusSwitchingProtocols {
		up, ok := res.Body.(io.ReadWriteCloser)
		if !signal || !ok || !strings.EqualFold(res.Header.Get("Upgrade"), "websocket") {
			res.Body.Close()
			return fail()
		}
		c.Status(res.StatusCode)
		c.Set("Connection", "Upgrade")
		c.Set("Upgrade", "websocket")
		for _, key := range []string{"Sec-WebSocket-Accept", "Sec-WebSocket-Protocol"} {
			if v := res.Header.Get(key); v != "" {
				c.Set(key, v)
			}
		}
		c.Context().Hijack(func(client net.Conn) { relayDuplex(client, up) })
		return nil
	}
	c.Status(res.StatusCode)
	for _, key := range []string{"Content-Type", "Cache-Control", "Content-Disposition", "ETag", "Content-Range", "Accept-Ranges", "Retry-After", "Vary", "X-Request-ID"} {
		if v := res.Header.Get(key); v != "" {
			c.Set(key, v)
		}
	}
	return c.SendStream(res.Body, int(res.ContentLength))
}

// fasthttp pools the hijacked reader and connection immediately when the
// handler returns. Close may be a no-op on that wrapper. Wake the other pump
// with a deadline and join both before returning the wrapper to its pool.
func relayDuplex(client net.Conn, up io.ReadWriteCloser) {
	defer client.Close()
	done := make(chan struct{}, 2)
	pump := func(dst io.Writer, src io.Reader) { _, _ = io.Copy(dst, src); done <- struct{}{} }
	go pump(up, client)
	go pump(client, up)
	<-done
	_ = client.SetDeadline(time.Now())
	_ = up.Close()
	<-done
}
