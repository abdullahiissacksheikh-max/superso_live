package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/netip"
	"os"
	"regexp"
	"time"

	"github.com/gofiber/fiber/v2"
)

var publisherPath = regexp.MustCompile(`^live/[0-9a-f]{64}$`)

// RtmpAuthorize consumes a MediaMTX authHTTP request from the operator's
// authenticated edge. The proxy supplies the same private hook credential.
// Reading is reserved for the co-located bridge. Publisher admission does
// not replace the atomic claim and publisher policy at actual bridge join.
func (h *Handlers) RtmpAuthorize(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	secret := os.Getenv("MEDIA_RTMP_WEBHOOK_SECRET")
	if secret == "" || os.Getenv("MEDIA_RTMP_PULL_PORT") == "" {
		return c.SendStatus(404)
	}
	if subtle.ConstantTimeCompare([]byte(c.Get("X-Rtmp-Secret")), []byte(secret)) != 1 {
		return c.SendStatus(401)
	}
	var request struct{ Action, Protocol, Path, IP, Query string }
	if len(c.Body()) > 8192 || json.Unmarshal(c.Body(), &request) != nil || request.Protocol != "rtmp" || !publisherPath.MatchString(request.Path) || request.Query != "" {
		return c.SendStatus(403)
	}
	addr, e := netip.ParseAddr(request.IP)
	read := request.Action == "read"
	if e != nil || addr.Zone() != "" || addr.IsUnspecified() || addr.IsMulticast() || (!read && request.Action != "publish") || read && addr.Unmap() != netip.MustParseAddr("127.0.0.1") {
		return c.SendStatus(403)
	}
	ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
	defer cancel()
	if !h.svcs.ActiveRepository().AuthorizeRtmpPath(ctx, h.svcs.HashStreamKey(request.Path[5:]), read) {
		return c.SendStatus(403)
	}
	return c.SendStatus(204)
}
