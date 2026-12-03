package blocklist

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"strings"
	"testing"
)

func TestBotUserAgent(t *testing.T) {
	for ua, want := range map[string]bool{
		"Mozilla/5.0 (X11; Linux x86_64; rv:79.0) Gecko/20100101 Firefox/79.0":                                                      false,
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/604.1": false,
		"Opera/9.80 (Android; Opera Mini/7.5.33361/191.273; U; en) Presto/2.12.423 Version/12.16":                                   false,
		"Mozilla/5.0 (Linux; Android 9; CUBOT_X19) Mobile Safari/537.36":                                                            false,

		"":                  true,
		"Mozilla/5.0":       true,
		"curl/8.0 (x86_64)": true,
		"Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)":        true,
		"Mozilla/5.0 (compatible; Examplecrawler/1.0)":                                    true,
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 HeadlessChrome/120.0.0.0":     true,
		"Mozilla/5.0 (Linux; Android 9; CUBOT_X19) Mobile Safari/537.36 (somebot)":        true,
		"Mozilla/5.0 (Windows NT 10.0) Chrome/120.0.0.0 Safari/537.36 https://example.io": true,
	} {
		if have := botUserAgent(ua); have != want {
			t.Errorf("%q: %t; want %t", ua, have, want)
		}
	}
}

func TestIsJunk(t *testing.T) {
	for path, want := range map[string]bool{
		"/":                     false,
		"/blog/favicons":        false,
		"/docs/page.html?a=1":   false,
		"/search?q=<html>":      false,
		"/favicon.ico":          true,
		"/favicon.ico?v=2":      true,
		"/assets/Favicon.png":   true,
		"/<html><body>":         true,
		"/%3CHTML%20lang=en%3E": true,
		"/%":                    false,
	} {
		if have := New().IsJunk(path); have != want {
			t.Errorf("%q: %t; want %t", path, have, want)
		}
	}
}

func TestParseCrawlers(t *testing.T) {
	var in strings.Builder
	in.WriteString(`[{"pattern": "Chrome-Lighthouse", "instances": ["x"]}, {"pattern": "PTST\\/", "url": "x"},
		{"pattern": "^Mozilla\\/5\\.0 \\(compatible; ?Monitor"}, {"pattern": "(?<!not)supported"}, {"pattern": ""}`)
	for i := range minCrawlers {
		fmt.Fprintf(&in, `, {"pattern": "Filler%d", "addition_date": "2020/01/01"}`, i)
	}
	in.WriteString("]")

	c, err := parseCrawlers(strings.NewReader(in.String()))
	if err != nil {
		t.Fatal(err)
	}
	// Plain text, also when it's escaped, isn't compiled; the pattern that Go
	// doesn't support and the empty one are skipped.
	if len(c.texts) != minCrawlers+2 || len(c.regexps) != 1 {
		t.Errorf("%d texts and %d regexps", len(c.texts), len(c.regexps))
	}
	for ua, want := range map[string]bool{
		"Mozilla/5.0 (Linux) Chrome/119.0 Safari/537.36 Chrome-Lighthouse": true,
		"Mozilla/5.0 (Windows NT 10.0) Chrome/109.0 PTST/230101":           true,
		"Mozilla/5.0 (compatible;Monitor/1.0)":                             true,
		"Mozilla/5.0 (X11; Linux x86_64; rv:79.0) Firefox/79.0":            false,
		"Mozilla/5.0 (X11; Linux x86_64) PTST":                             false,
	} {
		if have := c.match(ua); have != want {
			t.Errorf("%q: %t; want %t", ua, have, want)
		}
	}

	for name, in := range map[string]string{
		"short":     `[{"pattern": "Chrome-Lighthouse"}]`,
		"truncated": in.String()[:in.Len()/2],
		"an object": `{"pattern": "Chrome-Lighthouse"}`,
	} {
		if _, err := parseCrawlers(strings.NewReader(in)); err == nil {
			t.Errorf("no error for a list that is %s", name)
		}
	}
}

func TestParseHosts(t *testing.T) {
	var in strings.Builder
	in.WriteString("# Spammers\n\nAdcash.com\n")
	for i := range minHosts {
		fmt.Fprintf(&in, "spam%d.example\n", i)
	}
	h, err := parseHosts(strings.NewReader(in.String()))
	if err != nil {
		t.Fatal(err)
	}
	for host, want := range map[string]bool{
		"adcash.com":           true,
		"d.adcash.com":         true,
		"dadcash.com":          false,
		"com":                  false,
		"notinthelist.com":     false,
		"foo.notinthelist.com": false,
		"":                     false,
	} {
		if have := h.has(host); have != want {
			t.Errorf("%q: %t; want %t", host, have, want)
		}
	}
	if (hosts)(nil).has("adcash.com") {
		t.Error("in the empty list")
	}
	if _, err := parseHosts(strings.NewReader("adcash.com\n")); err == nil {
		t.Error("no error for a short list")
	}
}

func TestRefererHost(t *testing.T) {
	for in, want := range map[string]string{
		"https://D.Adcash.com:8080/path?q=1": "d.adcash.com",
		" https://adcash.com ":               "adcash.com",
		"android-app://com.example/":         "com.example",
		"":                                   "",
		"adcash.com":                         "",
		"%":                                  "",
	} {
		if have := refererHost(in); have != want {
			t.Errorf("%q: %q; want %q", in, have, want)
		}
	}
}

func TestFromCloud(t *testing.T) {
	l := New()
	if len(l.clouds) < len(clouds) {
		t.Fatalf("%d lists for %d clouds", len(l.clouds), len(clouds))
	}
	if l.fromCloud(netip.MustParseAddr("198.51.100.1")) {
		t.Error("in a cloud before the lists are downloaded")
	}
	first := NewRanges([]netip.Prefix{netip.MustParsePrefix("198.51.100.0/24")})
	last := NewRanges([]netip.Prefix{netip.MustParsePrefix("2001:db8::/32")})
	l.clouds[0].v.Store(&first)
	l.clouds[len(l.clouds)-1].v.Store(&last)
	for ip, want := range map[string]bool{
		"198.51.100.1": true,
		"192.0.2.1":    false,
		"2001:db8::1":  true,
		"2001:db9::1":  false,
	} {
		if have := l.fromCloud(netip.MustParseAddr(ip)); have != want {
			t.Errorf("%s: %t; want %t", ip, have, want)
		}
	}
}

func TestParseNetworks(t *testing.T) {
	in := `{"asn": 64496, "metadata": {"handle": "EXAMPLE"},
		"prefixes": {"ipv4": ["198.51.100.0/25", "198.51.100.128/25", "203.0.113.0/24"], "ipv6": ["2001:db8::/32"]}}`
	r, err := parseNetworks(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	// The adjacent networks are one span.
	if r.Len() != 3 {
		t.Errorf("Len = %d; want 3", r.Len())
	}
	for ip, want := range map[string]bool{"198.51.100.200": true, "203.0.113.1": true, "192.0.2.1": false, "2001:db8::1": true} {
		if have := r.Contains(netip.MustParseAddr(ip)); have != want {
			t.Errorf("%s: %t; want %t", ip, have, want)
		}
	}

	for name, in := range map[string]string{
		"empty":         `{"asn": 64496, "prefixes": {"ipv4": [], "ipv6": []}}`,
		"truncated":     in[:len(in)/2],
		"not a network": `{"prefixes": {"ipv4": ["198.51.100.1"]}}`,
		"HTML":          "<!doctype html>",
	} {
		if _, err := parseNetworks(strings.NewReader(in)); err == nil {
			t.Errorf("no error for a list that is %s", name)
		}
	}
}

func TestLimitReader(t *testing.T) {
	if b, err := io.ReadAll(&limitReader{r: strings.NewReader("12345"), n: 5}); err != nil || string(b) != "12345" {
		t.Errorf("at the limit: %q, %v", b, err)
	}
	if _, err := io.ReadAll(&limitReader{r: strings.NewReader("123456"), n: 5}); !errors.Is(err, errTooLarge) {
		t.Errorf("over the limit: %v", err)
	}
}
