// Package geo provides best-effort IP geolocation.
// It is designed for enriching authentication events with approximate location
// data (country, city, timezone, region, ISP, ASN). All lookups are non-critical:
// errors are logged internally and a zero-value GeoInfo is returned to callers.
//
// Usage:
//
//	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
//	defer cancel()
//	info := geo.Lookup(ctx, "1.2.3.4")
//	// info.Country, info.City, info.Timezone — may all be empty strings
package geo

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// GeoInfo contains approximate location metadata for an IP address.
// All fields may be empty if the lookup failed or the IP is private.
type GeoInfo struct {
	Country  string // e.g. "Kenya", "United States"
	City     string // e.g. "Nairobi", "San Francisco"
	Timezone string // e.g. "Africa/Nairobi", "America/Los_Angeles"
	Region   string // e.g. "Nairobi County", "California"
	ASN      string // e.g. "AS15169 Google LLC"
	ISP      string // e.g. "Google LLC", "Safaricom PLC"
}

// geoClient has a conservative timeout so it never blocks the caller.
var geoClient = &http.Client{Timeout: 3 * time.Second}

// Lookup performs a best-effort geolocation for the given IP address using the
// ip-api.com free endpoint. It returns an empty GeoInfo and logs a warning on
// failure — it never returns an error to the caller.
//
// Private and loopback addresses are skipped immediately (no HTTP request made).
func Lookup(ctx context.Context, ip string) GeoInfo {
	if ip == "" || isPrivateOrLoopback(ip) {
		return GeoInfo{}
	}

	url := fmt.Sprintf("http://ip-api.com/json/%s?fields=status,country,city,timezone,regionName,as,isp", ip)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		slog.Debug("geo.Lookup: build request failed", "ip", ip, "error", err)
		return GeoInfo{}
	}

	resp, err := geoClient.Do(req)
	if err != nil {
		slog.Debug("geo.Lookup: request failed", "ip", ip, "error", err)
		return GeoInfo{}
	}
	defer resp.Body.Close()

	var payload struct {
		Status     string `json:"status"`
		Country    string `json:"country"`
		City       string `json:"city"`
		Timezone   string `json:"timezone"`
		RegionName string `json:"regionName"`
		AS         string `json:"as"`  // e.g. "AS15169 Google LLC"
		ISP        string `json:"isp"` // e.g. "Google LLC"
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		slog.Debug("geo.Lookup: decode failed", "ip", ip, "error", err)
		return GeoInfo{}
	}
	if payload.Status != "success" {
		// Common reasons: private range, reserved range, invalid IP.
		return GeoInfo{}
	}
	return GeoInfo{
		Country:  payload.Country,
		City:     payload.City,
		Timezone: payload.Timezone,
		Region:   payload.RegionName,
		ASN:      payload.AS,
		ISP:      payload.ISP,
	}
}

// isPrivateOrLoopback returns true for loopback, link-local, and RFC-1918 addresses.
// Avoids making network requests for IPs that will never have geo data.
func isPrivateOrLoopback(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}
