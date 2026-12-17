package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OAuthEndpoints is injectable so local tests never call a paid or real provider.
type OAuthEndpoints struct { Authorize, Token, UserInfo string }

type oauthProvider struct { endpoints OAuthEndpoints; client *http.Client }

type oauthProfile struct { ID, Email, Name, Picture string; EmailVerified bool }

func defaultOAuthEndpoints(name string) OAuthEndpoints {
	// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
	if name == "google" { return OAuthEndpoints{
		Authorize: "https://accounts.google.com/o/oauth2/v2/auth",
		Token: "https://oauth2.googleapis.com/token",
		UserInfo: "https://openidconnect.googleapis.com/v1/userinfo",
	} }
	// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
	return OAuthEndpoints{
		Authorize: "https://www.facebook.com/v22.0/dialog/oauth",
		Token: "https://graph.facebook.com/v22.0/oauth/access_token",
		UserInfo: "https://graph.facebook.com/v22.0/me",
	}
}

func (p oauthProvider) authorizationURL(name, clientID, callbackURL, state, challenge string) (string, error) {
	u, err := url.Parse(p.endpoints.Authorize); if err != nil { return "", err }
	q := u.Query(); q.Set("client_id", clientID); q.Set("redirect_uri", callbackURL)
	q.Set("response_type", "code"); q.Set("state", state)
	if name == "google" { q.Set("scope", "openid email profile"); q.Set("code_challenge", challenge); q.Set("code_challenge_method", "S256") } else { q.Set("scope", "public_profile,email") }
	u.RawQuery = q.Encode(); return u.String(), nil
}

func (p oauthProvider) exchange(ctx context.Context, name, clientID, secret, callbackURL, code, verifier string) (oauthProfile, error) {
	if code == "" { return oauthProfile{}, errors.New("missing code") }
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second); defer cancel()
	form := url.Values{"client_id": {clientID}, "client_secret": {secret}, "redirect_uri": {callbackURL}, "code": {code}}
	if name == "google" { form.Set("grant_type", "authorization_code"); form.Set("code_verifier", verifier) }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoints.Token, strings.NewReader(form.Encode()))
	if err != nil { return oauthProfile{}, err }; req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := p.client; if client == nil { client = &http.Client{Timeout: 10*time.Second} }
	// Never follow provider redirects when exchanging credentials.
	copyClient := *client; copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := copyClient.Do(req); if err != nil { return oauthProfile{}, err }; defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return oauthProfile{}, fmt.Errorf("provider token exchange returned %d", resp.StatusCode) }
	var token struct { AccessToken string `json:"access_token"`; TokenType string `json:"token_type"` }
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&token); err != nil || token.AccessToken == "" { return oauthProfile{}, errors.New("invalid provider token response") }
	profileURL, err := url.Parse(p.endpoints.UserInfo); if err != nil { return oauthProfile{}, err }
	if name == "facebook" { q := profileURL.Query(); q.Set("fields", "id,name,email,picture"); profileURL.RawQuery = q.Encode() }
	profileReq, err := http.NewRequestWithContext(ctx, http.MethodGet, profileURL.String(), nil); if err != nil { return oauthProfile{}, err }
	profileReq.Header.Set("Authorization", "Bearer "+token.AccessToken)
	profileResp, err := copyClient.Do(profileReq); if err != nil { return oauthProfile{}, err }; defer profileResp.Body.Close()
	if profileResp.StatusCode != http.StatusOK { return oauthProfile{}, fmt.Errorf("provider profile returned %d", profileResp.StatusCode) }
	var raw struct { Sub string `json:"sub"`; ID string `json:"id"`; Email string `json:"email"`; EmailVerified bool `json:"email_verified"`; Name string `json:"name"`; Picture json.RawMessage `json:"picture"` }
	if err := json.NewDecoder(io.LimitReader(profileResp.Body, 64<<10)).Decode(&raw); err != nil { return oauthProfile{}, err }
	id := raw.Sub; if name == "facebook" { id = raw.ID }
	if id == "" { return oauthProfile{}, errors.New("provider profile has no stable subject") }
	picture := ""; if len(raw.Picture) > 0 && raw.Picture[0] == '"' { _ = json.Unmarshal(raw.Picture, &picture) }
	// Facebook does not attest email verification in /me. Never use that email
	// for account linking or for an automatically verified email identity.
	return oauthProfile{ID:id, Email:raw.Email, Name:raw.Name, Picture:picture, EmailVerified:name == "google" && raw.EmailVerified}, nil
}
