package visitor

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Request headers set by the CDN in front, bunny.net. GoatCounter trusts them,
// so all traffic must go through the CDN; switching CDNs means changing these.
const (
	// ipHeader has the visitor's IP address.
	ipHeader = "X-Real-IP"
	// countryHeader has the visitor's ISO 3166-1 alpha-2 country code.
	countryHeader = "CDN-RequestCountryCode"
)

// Visitor is what a request tells about who sent it.
type Visitor struct {
	// IP address, as IP gets it.
	IP string
	// UserAgent is the User-Agent header as it was sent; ParseUserAgent tells
	// what it means.
	UserAgent string
	// Country is the ISO 3166-1 alpha-2 code of the country the CDN says the
	// request is from, or "" if it's unknown.
	Country string
	// Language is the ISO 639-3 code of the language the browser prefers, or
	// "" if it's unknown.
	Language string
}

// FromRequest reads what a request tells about its visitor. It and IP are the
// only functions here that know about requests and their headers; the others
// take a value, wherever that came from.
func FromRequest(r *http.Request) Visitor {
	return Visitor{
		IP:        IP(r),
		UserAgent: r.UserAgent(),
		Country:   country(r.Header.Get(countryHeader)),
		Language:  language(r.Header.Get("Accept-Language")),
	}
}

// IP is the visitor's address from the CDN's header, or else the address of
// the connection.
func IP(r *http.Request) string {
	if ip, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(ipHeader))); err == nil {
		return ip.String()
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
