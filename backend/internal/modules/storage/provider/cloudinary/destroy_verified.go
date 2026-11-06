package cloudinary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// DestroyVerified deletes one asset using the resource type derived from its
// MIME type and checks Cloudinary's answer body, which reports
// {"result":"ok"} or {"result":"not found"} with HTTP 200. Both mean the
// asset no longer exists under that resource type; anything else is an error.
//
// It is used only by project deletion (storage project purge), which must not
// report success while an object is still stored. The existing Delete method
// and its callers are unchanged.
func (p *Provider) DestroyVerified(ctx context.Context, providerID, mimeType string) error {
	if !p.hasSignedCreds() {
		return errors.New("cloudinary: deleting assets requires the project's api_key and api_secret")
	}
	resourceType := mimeToResourceType(mimeType)
	endpoint := fmt.Sprintf("%s/%s/%s/destroy", apiBase, p.cfg.CloudName, resourceType)
	params := map[string]string{
		"public_id":  providerID,
		"timestamp":  strconv.FormatInt(time.Now().Unix(), 10),
		"api_key":    p.cfg.APIKey,
		"invalidate": "true",
	}
	sig := p.sign(params)
	form := url.Values{}
	for k, v := range params {
		form.Set(k, v)
	}
	form.Set("signature", sig)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("cloudinary: build destroy request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("cloudinary: destroy request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode >= 400 {
		var apiErr cloudinaryError
		if json.Unmarshal(body, &apiErr) == nil && apiErr.Error.Message != "" {
			return fmt.Errorf("cloudinary: destroy failed (%d): %s", resp.StatusCode, apiErr.Error.Message)
		}
		return fmt.Errorf("cloudinary: destroy failed with status %d", resp.StatusCode)
	}
	var out struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return fmt.Errorf("cloudinary: unreadable destroy response")
	}
	switch out.Result {
	case "ok", "not found":
		return nil
	}
	return fmt.Errorf("cloudinary: destroy result %q", out.Result)
}
