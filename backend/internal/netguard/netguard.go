// Package netguard restricts outbound connections to addresses supplied by
// project owners (storage endpoints, AI base URLs).
package netguard

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"syscall"
)

// PublicAddressOnly is a net.Dialer.Control function. It runs after DNS
// resolution, so a name that resolves to an internal address is refused too.
func PublicAddressOnly(_, address string, _ syscall.RawConn) error {
	addr, err := netip.ParseAddrPort(address)
	if err != nil {
		return errors.New("endpoint address not understood")
	}
	ip := addr.Addr().Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || sharedAddressSpace.Contains(ip) {
		return errors.New("endpoint resolves to a non-public address")
	}
	return nil
}

var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")

// PublicTransport is the default transport with PublicAddressOnly applied. It
// ignores proxy variables, which would hide the real destination from the guard.
func PublicTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Proxy = nil
	t.DialContext = (&net.Dialer{Control: PublicAddressOnly}).DialContext
	return t
}
