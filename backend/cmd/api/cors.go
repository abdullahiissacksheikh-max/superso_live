package main

import (
	"strings"

	"github.com/gofiber/fiber/v2/middleware/cors"
	mediaAPI "superso.io/core/internal/modules/media/api"
)

// corsConfig is the browser CORS policy of the API. AllowHeaders must list
// every custom request header an official browser SDK sends; a header missing
// here makes the browser fail the preflight, and fetch() rejects with a bare
// network error ("Load failed" / "Failed to fetch") before the request ever
// reaches the server.
func corsConfig() cors.Config {
	return cors.Config{
		AllowOrigins: "https://superso.live,https://www.superso.live,http://localhost:5173,http://localhost:3000,http://localhost:5175,http://localhost:5174,http://localhost:5176",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: strings.Join([]string{
			"Origin", "Content-Type", "Accept", "Authorization", "x-api-key",
			"X-App-Version", "X-SDK-Version", "X-Device-Model", "X-Platform",
			// Media participant proof sent by supersosdk on self-service calls
			// (media-state, leave, permission requests, speaker queue).
			mediaAPI.ParticipantTokenHeader,
		}, ","),
		AllowCredentials: true,
	}
}
