package blocklist

import (
	"encoding/json"
	"errors"
	"io"
	"net/netip"
)

// clouds are the providers whose networks count as servers, with the AS
// numbers they announce their networks under. Those numbers are theirs for
// good; the networks behind them change all the time, and are downloaded.
//
// Only providers that rent out servers are here. VPN providers and the CDNs
// that carry iCloud Private Relay aren't: there are people behind those.
var clouds = []struct {
	name string
	asns []int
}{
	{"AWS", []int{16509, 14618}},
	{"Azure", []int{8075}},
	{"Google Cloud", []int{396982}},
	{"Oracle", []int{31898}},
	{"Alibaba", []int{45102, 37963}},
	{"Hetzner", []int{24940, 213230}},
	{"OVH", []int{16276}},
	{"DigitalOcean", []int{14061}},
	{"Linode", []int{63949}},
}

// parseNetworks reads the networks of an AS number as ipverse publishes them:
//
//	{"asn": 24940, "prefixes": {"ipv4": ["5.9.0.0/16"], "ipv6": ["2a01:4f8::/32"]}}
func parseNetworks(r io.Reader) (Ranges, error) {
	var data struct {
		Prefixes struct {
			V4 []string `json:"ipv4"`
			V6 []string `json:"ipv6"`
		} `json:"prefixes"`
	}
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return Ranges{}, err
	}
	var ranges Ranges
	for _, list := range [][]string{data.Prefixes.V4, data.Prefixes.V6} {
		for _, s := range list {
			p, err := netip.ParsePrefix(s)
			if err != nil {
				return Ranges{}, err
			}
			ranges.add(p)
		}
	}
	if ranges.Len() == 0 {
		return Ranges{}, errors.New("no networks")
	}
	ranges.v4, ranges.v6 = merge(ranges.v4), merge(ranges.v6)
	return ranges, nil
}
