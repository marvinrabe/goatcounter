package analytics

import (
	"errors"
	"fmt"
	"strings"
)

// Site is configured through GOATCOUNTER_SITES. Its name is also the stable
// key stored with every data row.
type Site struct {
	Key        string `db:"site" json:"site"`
	LinkDomain string `db:"-" json:"link_domain"`
}

// Host is the link domain without a scheme, which is how favicon services
// take it.
func (s Site) Host() string {
	return strings.TrimPrefix(strings.TrimPrefix(s.LinkDomain, "https://"), "http://")
}

// ParseSites reads GOATCOUNTER_SITES: comma-separated site names, each of
// which is stored as the key of its rows, so entries can be reordered,
// added, or removed.
func ParseSites(value string) ([]Site, error) {
	var sites []Site
	seen := make(map[string]bool)
	for name := range strings.SplitSeq(value, ",") {
		name = strings.TrimRight(strings.TrimSpace(name), "/ ")
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("has the site %s twice", name)
		}
		seen[key] = true
		sites = append(sites, Site{Key: name, LinkDomain: name})
	}
	if len(sites) == 0 {
		return nil, errors.New("has no site names")
	}
	return sites, nil
}
