package model

import (
	"net/url"
	"strings"
)

// ValidRedirectURL reports whether a project may allow-list value as an OAuth
// return address: HTTPS, loopback HTTP for local development, or a
// reverse-domain app scheme such as com.example.app://callback.
func ValidRedirectURL(value string) bool {
	if value == "" || len(value) > 2000 || strings.ContainsAny(value, " \t\r\n\\*") {
		return false
	}
	u, err := url.Parse(value)
	if err != nil || u.Fragment != "" || strings.Contains(value, "#") || u.User != nil || u.Opaque != "" {
		return false
	}
	switch u.Scheme {
	case "https":
		return u.Hostname() != ""
	case "http":
		h := u.Hostname()
		return h == "localhost" || h == "127.0.0.1" || h == "::1"
	default:
		return strings.Contains(u.Scheme, ".")
	}
}

// RedirectURLs returns the allow-list stored in a provider's configuration.
func (c ProviderConfigMap) RedirectURLs() []string {
	var out []string
	switch list := c["redirect_urls"].(type) {
	case []string:
		return list
	case []interface{}:
		for _, v := range list {
			if s, ok := v.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}
