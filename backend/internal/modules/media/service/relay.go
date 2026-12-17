package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- HMAC-SHA1 is required by the TURN REST credential scheme
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/engine"
	"superso.io/core/internal/modules/media/model"
)

const turnCredentialTTL = 4 * time.Hour

// MediaChannelAllowed returns true when the given user is allowed to subscribe
// to the realtime media channel of the session. It satisfies the
// realtimeEngine.MediaChannelAuthorizer signature.
//
// Rules (F02):
//   - Public sessions: any project member may subscribe (userID nil = API-key-only, also allowed)
//   - Private/unlisted sessions: only an admitted (joined) participant may subscribe
//
// Called off the Hub event loop — database I/O is acceptable.
func (s *MediaServices) MediaChannelAllowed(ctx context.Context, projectID, sessionID uuid.UUID, userID *string) bool {
	sess, err := s.store.GetSession(ctx, sessionID)
	if err != nil || sess == nil || sess.ProjectID != projectID {
		return false
	}
	if sess.Visibility == model.SessionVisibilityPublic {
		return true
	}
	if userID == nil {
		return false // non-public session, anonymous client
	}
	uid, err := uuid.Parse(*userID)
	if err != nil {
		return false
	}
	p, err := s.store.GetParticipantByUser(ctx, sessionID, uid)
	if err != nil || p == nil {
		return false
	}
	// Waiting participants have not been admitted to the private channel.
	return p.Status == model.ParticipantStatusReady || p.Status == model.ParticipantStatusJoined
}

// ExpiringICEServersFor returns ICE server configs for a joining participant.
// When the project has a TURNSecret configured, it generates short-lived HMAC
// credentials (draft-uberti-rtcweb-turn-rest). Otherwise it falls back to the
// static username/credential pair. The raw secret is never returned to callers.
func ExpiringICEServersFor(st *model.MediaSettings, participantID uuid.UUID) []engine.ICEServerConfig {
	cfg := iceConfig(st)
	if !cfg.TURNEnabled || cfg.TURNUrl == "" {
		return cfg.ClientServers()
	}

	if st.TURNSecret != nil && *st.TURNSecret != "" {
		user, cred := expiringTURNCredentials(*st.TURNSecret, participantID.String(), turnCredentialTTL)
		cfg.TURNUsername = user
		cfg.TURNCredential = cred
	}
	return cfg.ClientServers()
}

// expiringTURNCredentials generates HMAC-SHA1 TURN credentials that expire
// after ttl. The username embeds the expiry unix timestamp so TURN servers
// can verify freshness without storing state.
func expiringTURNCredentials(secret, identifier string, ttl time.Duration) (username, credential string) {
	expiry := time.Now().Add(ttl).Unix()
	username = fmt.Sprintf("%d:%s", expiry, identifier)
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write([]byte(username))
	credential = base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return
}
