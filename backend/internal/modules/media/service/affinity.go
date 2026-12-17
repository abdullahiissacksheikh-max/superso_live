package service

import (
	"context"
	"errors"
	"net/netip"
	"strings"

	"superso.io/core/internal/modules/media/model"
)

// MEDIA_NODE_ROUTES uses operator-owned listeners. Plain HTTP is loopback-only, e.g.
// east=127.0.0.1:8101,west=127.0.0.1:8102. Each name identifies one API
// process. Never resolve client input or a database value as an address.
func nodeRoutes(name, value string) (map[string]string, error) {
	return parseNodeRoutes(name, value, false)
}
func parseNodeRoutes(name, value string, secure bool) (map[string]string, error) {
	if value == "" {
		return nil, nil
	}
	bad := errors.New("invalid media node routing table")
	out := map[string]string{}
	seen := map[netip.AddrPort]bool{}
	for _, pair := range strings.Split(value, ",") {
		k, v, ok := strings.Cut(pair, "=")
		a, e := netip.ParseAddrPort(v)
		if !ok || k == "" || strings.ContainsAny(k, ": \t\n") || out[k] != "" || e != nil || (!a.Addr().IsLoopback() && !(secure && a.Addr().IsPrivate())) || a.Addr().Is4In6() || a.Addr().Zone() != "" || a.Port() < 1024 || seen[a] {
			return nil, bad
		}
		seen[a] = true
		out[k] = a.String()
	}
	if out[name] == "" {
		return nil, bad
	}
	return out, nil
}

func (s *MediaServices) RoutesOwners() bool { return len(s.routes) > 0 }

// OwnerRoute is called only after project scope or authenticated callback resolution.
// The recipient must verify the same active incarnation and epoch before handling.
func (s *MediaServices) OwnerRoute(ctx context.Context, session *model.LiveSession) (target string, epoch int64, err error) {
	if !s.RoutesOwners() || !session.Status.AcceptsConnections() {
		return "", 0, nil
	}
	unavailable := errors.New("media owner unavailable")
	if s.stopping.Load() {
		return "", 0, unavailable
	}
	p, e := s.EnsurePlacement(ctx, session.ID)
	if e != nil {
		return "", 0, unavailable
	}
	if p.Node.ID == s.node {
		lease, e := s.localEpoch(ctx, session.ID)
		if e != nil || lease != p.Epoch {
			return "", 0, unavailable
		}
		return "", lease, nil
	}
	fields := strings.Split(p.Node.ExternalID, ":")
	if len(fields) != 3 || fields[0] != "sfu" || s.routes[fields[1]] == "" {
		return "", 0, unavailable
	}
	return s.routes[fields[1]], p.Epoch, nil
}
