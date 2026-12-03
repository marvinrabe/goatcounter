package enrich

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	for _, tt := range []struct {
		remote, realIP, want string
	}{
		{"192.0.2.1:1234", "", "192.0.2.1"},
		{"10.0.0.1:1234", "198.51.100.7", "198.51.100.7"},
		{"10.0.0.1:1234", " 2001:db8::1 ", "2001:db8::1"},
		{"10.0.0.1:1234", "not-an-ip", "10.0.0.1"},
	} {
		r := httptest.NewRequest("GET", "/count", nil)
		r.RemoteAddr = tt.remote
		r.Header.Set(IPHeader, tt.realIP)
		// Headers from other CDNs aren't trusted, as bunny.net passes them on.
		r.Header.Set("CF-Connecting-IP", "203.0.113.9")
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
		if have := ClientIP(r); have != tt.want {
			t.Errorf("%q, %q: have %q; want %q", tt.remote, tt.realIP, have, tt.want)
		}
	}
}
