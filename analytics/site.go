package analytics

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// Site is configured through GOATCOUNTER_SITES. Its name is also the stable
// key stored with every data row.
type Site struct {
	Key        string `db:"site" json:"site"`
	LinkDomain string `db:"-" json:"link_domain"`
}

func (s *Site) Defaults() {
	s.LinkDomain = strings.TrimRight(strings.TrimSpace(s.LinkDomain), "/")
}

func (s Site) LinkDomainURL(withProto bool, paths ...string) string {
	if s.LinkDomain == "" {
		return ""
	}
	d := s.LinkDomain
	if withProto && !(strings.HasPrefix(d, "http://") || strings.HasPrefix(d, "https://")) {
		d = "http://" + d
	} else if !withProto {
		d = strings.TrimPrefix(strings.TrimPrefix(d, "http://"), "https://")
	}
	return strings.TrimRight(d, "/") + path.Join(paths...)
}

// ParseSites reads GOATCOUNTER_SITES: comma-separated site names, each of
// which is stored as the key of its rows, so entries can be reordered,
// added, or removed.
func ParseSites(value string) ([]Site, error) {
	var sites []Site
	seen := make(map[string]bool)
	for name := range strings.SplitSeq(value, ",") {
		name = strings.TrimSpace(strings.TrimRight(name, "/"))
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("has the site %s twice", name)
		}
		seen[key] = true
		s := Site{Key: name, LinkDomain: name}
		s.Defaults()
		sites = append(sites, s)
	}
	if len(sites) == 0 {
		return nil, errors.New("has no site names")
	}
	return sites, nil
}
