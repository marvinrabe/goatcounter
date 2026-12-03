package enrich

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Request headers set by the CDN in front, bunny.net. GoatCounter trusts them,
// so all traffic must go through the CDN; switching CDNs means changing these.
const (
	// IPHeader has the visitor's IP address.
	IPHeader = "X-Real-IP"
	// CountryHeader has the visitor's ISO 3166-1 alpha-2 country code.
	CountryHeader = "CDN-RequestCountryCode"
)

// ClientIP is the visitor's address from the CDN's IPHeader, or else the
// address of the connection.
func ClientIP(r *http.Request) string {
	if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(IPHeader))); err == nil {
		return ip.String()
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
