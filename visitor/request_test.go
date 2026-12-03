package visitor

import (
	"net/http/httptest"
	"testing"
)

func TestFromRequest(t *testing.T) {
	r := httptest.NewRequest("GET", "/count", nil)
	r.RemoteAddr = "10.0.0.1:1234"
	r.Header.Set("X-Real-IP", "198.51.100.7")
	r.Header.Set("CDN-RequestCountryCode", "si")
	r.Header.Set("Accept-Language", "nl-BE,en;q=0.8")
	r.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64; rv:79.0) Gecko/20100101 Firefox/79.0")

	want := Visitor{IP: "198.51.100.7", UserAgent: r.UserAgent(), Country: "SI", Language: "nld"}
	if have := FromRequest(r); have != want {
		t.Errorf("have %+v; want %+v", have, want)
	}
	if have := FromRequest(httptest.NewRequest("GET", "/count", nil)); have.Country != "" || have.Language != "" {
		t.Errorf("without headers: %+v", have)
	}
}

func TestIP(t *testing.T) {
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
		r.Header.Set(ipHeader, tt.realIP)
		// Headers from other CDNs aren't trusted, as bunny.net passes them on.
		r.Header.Set("CF-Connecting-IP", "203.0.113.9")
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
		if have := IP(r); have != tt.want {
			t.Errorf("%q, %q: have %q; want %q", tt.remote, tt.realIP, have, tt.want)
		}
	}
}
