package blocklist

import (
	"math/rand/v2"
	"net/netip"
	"slices"
	"testing"
)

func TestRanges(t *testing.T) {
	r := NewRanges([]netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/24"),
		netip.MustParsePrefix("10.0.0.128/25"), // Inside the one before.
		netip.MustParsePrefix("10.0.1.0/24"),   // Adjacent.
		netip.MustParsePrefix("192.0.2.7/32"),
		netip.MustParsePrefix("255.255.255.0/24"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("2001:db8:1::/48"),
		netip.MustParsePrefix("::ffff:198.51.100.0/120"), // Mapped IPv4.
		netip.MustParsePrefix("ffff:ffff:ffff:ffff::/64"),
	})
	if r.Len() != 6 {
		t.Errorf("Len = %d; want 6", r.Len())
	}
	for ip, want := range map[string]bool{
		"9.255.255.255":          false,
		"10.0.0.0":               true,
		"10.0.1.255":             true,
		"10.0.2.0":               false,
		"192.0.2.6":              false,
		"192.0.2.7":              true,
		"192.0.2.8":              false,
		"255.255.255.255":        true,
		"198.51.100.1":           true,
		"::ffff:10.0.0.1":        true,
		"2001:db7:ffff::1":       false,
		"2001:db8::1":            true,
		"2001:db8:ffff:ffff::1":  true,
		"2001:db9::":             false,
		"ffff:ffff:ffff:ffff::1": true,
		"ffff:ffff:ffff:fffe::1": false,
		"ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff": true,
	} {
		if have := r.Contains(netip.MustParseAddr(ip)); have != want {
			t.Errorf("%s: %t; want %t", ip, have, want)
		}
	}
	if (Ranges{}).Contains(netip.MustParseAddr("10.0.0.1")) || r.Contains(netip.Addr{}) {
		t.Error("empty")
	}
}

// The merged spans must give the same answer as checking every prefix,
// whatever order the prefixes are in.
func TestRangesRandom(t *testing.T) {
	rnd := rand.New(rand.NewPCG(1, 2))
	var prefixes []netip.Prefix
	for range 2000 {
		// Close together, so that many overlap or are adjacent.
		if rnd.IntN(2) == 0 {
			ip := netip.AddrFrom4([4]byte{10, byte(rnd.IntN(4)), byte(rnd.IntN(256)), byte(rnd.IntN(256))})
			prefixes = append(prefixes, netip.PrefixFrom(ip, 20+rnd.IntN(13)).Masked())
			continue
		}
		b := netip.MustParseAddr("2001:db8::").As16()
		b[5], b[6], b[7] = byte(rnd.IntN(4)), byte(rnd.IntN(256)), byte(rnd.IntN(256))
		prefixes = append(prefixes, netip.PrefixFrom(netip.AddrFrom16(b), 44+rnd.IntN(21)).Masked())
	}
	sorted := slices.Clone(prefixes)
	slices.SortFunc(sorted, func(a, b netip.Prefix) int { return a.Addr().Compare(b.Addr()) })

	for _, list := range [][]netip.Prefix{prefixes, sorted} {
		r := NewRanges(list)
		for range 20_000 {
			// Near a network from the list.
			p := list[rnd.IntN(len(list))]
			if p.Addr().Is4() {
				b := p.Addr().As4()
				b[3] ^= byte(rnd.IntN(256))
				b[2] ^= byte(rnd.IntN(16))
				b[1] ^= byte(rnd.IntN(2))
				check(t, r, list, netip.AddrFrom4(b))
				continue
			}
			b := p.Addr().As16()
			b[4+rnd.IntN(6)] ^= byte(rnd.IntN(256))
			check(t, r, list, netip.AddrFrom16(b))
		}
	}
}

func check(t *testing.T, r Ranges, prefixes []netip.Prefix, ip netip.Addr) {
	t.Helper()
	want := false
	for _, p := range prefixes {
		if p.Contains(ip) {
			want = true
			break
		}
	}
	if have := r.Contains(ip); have != want {
		t.Fatalf("%s: %t; want %t", ip, have, want)
	}
}
