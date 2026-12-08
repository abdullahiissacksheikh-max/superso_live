package main

import (
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Temporary compatibility alias (ARCH-06, owner decision 4).
//
// supersosdk 0.5.2 sent every payment and Stripe request to
// "<baseUrl>/v1/payment/..." and "<baseUrl>/v1/stripe/...", so with the
// documented base "https://api.superso.live/v1" the request arrived as
// "/v1/v1/payment/..." and failed with 404. This middleware rewrites exactly
// those two prefixes to the canonical route before routing, so the request
// runs through the same handlers, API key checks and payment security as a
// canonical request; method, query and body are untouched. Nothing else is
// rewritten and no duplicate route is registered.
//
// Removal condition: remove once supersosdk >= 0.5.3 has been published for
// 30 days and the deprecation log shows no hits for 14 consecutive days, and
// in any case no later than legacyV1V1Sunset.
const legacyV1V1Sunset = "Wed, 31 Mar 2027 00:00:00 GMT"

var legacyV1V1Prefixes = []string{"/v1/v1/payment/", "/v1/v1/stripe/"}

func legacyV1V1Alias() fiber.Handler {
	return func(c *fiber.Ctx) error {
		p := c.Path()
		for _, prefix := range legacyV1V1Prefixes {
			if strings.HasPrefix(p, prefix) {
				canonical := p[len("/v1"):]
				c.Path(canonical)
				c.Set("Deprecation", "true")
				c.Set("Sunset", legacyV1V1Sunset)
				c.Set("Link", `<https://www.npmjs.com/package/supersosdk>; rel="successor-version"`)
				// Telemetry without sensitive data: no key, token, query or body.
				slog.Warn("deprecated /v1/v1 payment alias used (supersosdk 0.5.2); upgrade to >= 0.5.3",
					"method", c.Method(), "route", strings.SplitN(canonical, "/", 4)[2])
				break
			}
		}
		return c.Next()
	}
}
