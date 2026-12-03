// Package blocklist recognizes what isn't counted: bots, referrer spam, and
// junk paths.
//
// It has no lists of its own. A few rules recognize what any bot gives away,
// and the rest comes from lists that others keep up to date, which Refresh
// downloads:
//
//	crawlers.go  User-Agents of known bots.
//	clouds.go    Networks of cloud providers.
//	ranges.go    Looking up an address in a list of networks.
//	spam.go      Hosts of referrer spammers.
//	list.go      Downloading a list.
//
// Lists is a service: services.New creates it, and the "blocklist" tick in
// bootstrap refreshes it. Until the first download, only the rules apply.
package blocklist

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"strings"
	"sync"

	"app/visitor"
)

// The lists, and who maintains them. All are updated at least daily.
const (
	// Patterns for the User-Agent of crawlers, monitors, and HTTP libraries.
	crawlersURL = "https://raw.githubusercontent.com/monperrus/crawler-user-agents/master/crawler-user-agents.json"
	// The networks that a network operator announces, by its AS number.
	networksURL = "https://raw.githubusercontent.com/ipverse/asn-ip/master/as/%d/aggregated.json"
	// Matomo's referrer spam list.
	spammersURL = "https://raw.githubusercontent.com/matomo-org/referrer-spam-list/master/spammers.txt"
)

// Lists are the downloaded lists. It is safe for concurrent use, and lookups
// never wait for a download.
type Lists struct {
	crawlers list[crawlers]
	clouds   []*list[Ranges] // One for every AS number in clouds.go.
	spammers list[hosts]

	refreshing sync.Mutex
}

// New creates the lists, empty until Refresh is called.
func New() *Lists {
	l := &Lists{
		crawlers: list[crawlers]{name: "crawlers", url: crawlersURL, parse: parseCrawlers},
		spammers: list[hosts]{name: "referrer spam", url: spammersURL, parse: parseHosts},
	}
	for _, cloud := range clouds {
		for _, asn := range cloud.asns {
			l.clouds = append(l.clouds, &list[Ranges]{
				name:  fmt.Sprintf("%s (AS%d)", cloud.name, asn),
				url:   fmt.Sprintf(networksURL, asn),
				parse: parseNetworks,
			})
		}
	}
	return l
}

// Refresh downloads the lists that changed upstream, one at a time so that
// only one download is in memory. A list that fails to download or parse stays
// as it was, and is in the error.
func (l *Lists) Refresh(ctx context.Context) error {
	l.refreshing.Lock()
	defer l.refreshing.Unlock()

	refreshes := []func(context.Context) error{l.crawlers.refresh, l.spammers.refresh}
	for _, cloud := range l.clouds {
		refreshes = append(refreshes, cloud.refresh)
	}
	var errs []error
	for _, refresh := range refreshes {
		if ctx.Err() != nil {
			break
		}
		errs = append(errs, refresh(ctx))
	}
	return errors.Join(errs...)
}

// IsBot reports whether the request is from a bot or a prefetch, which aren't
// counted. A bot is recognized by its User-Agent, or by coming from a cloud
// provider's network, as people don't browse from servers.
func (l *Lists) IsBot(r *http.Request) bool {
	for _, name := range []string{"X-Moz", "X-Purpose", "Purpose", "Sec-Purpose"} {
		v := r.Header.Get(name)
		if v == "prefetch" || v == "preview" || strings.HasPrefix(v, "prefetch;") {
			return true
		}
	}
	ua := r.UserAgent()
	if botUserAgent(ua) || l.crawlers.Load().match(ua) {
		return true
	}
	ip, err := netip.ParseAddr(visitor.IP(r))
	return err == nil && l.fromCloud(ip)
}

// fromCloud reports whether ip is in the network of a cloud provider.
func (l *Lists) fromCloud(ip netip.Addr) bool {
	for _, cloud := range l.clouds {
		if cloud.Load().Contains(ip) {
			return true
		}
	}
	return false
}

// botUserAgent has the rules that need no list. count.js is run by a
// browser, and every browser's User-Agent starts with "Mozilla/5.0 (", or
// "Opera/" for Opera Mini. Bots that pretend to be one tend to add their name
// and the URL of a page about them.
func botUserAgent(ua string) bool {
	if !strings.HasPrefix(ua, "Mozilla/") && !strings.HasPrefix(ua, "Opera/") {
		return true
	}
	if !strings.Contains(ua, " ") || strings.Contains(ua, "://") {
		return true
	}
	// Cubot makes phones.
	lower := strings.ReplaceAll(strings.ToLower(ua), "cubot", "")
	for _, word := range []string{"bot", "crawl", "spider", "headless"} {
		if strings.Contains(lower, word) {
			return true
		}
	}
	return false
}

// IsSpam reports whether the Referer header is of a known referrer spammer:
// its host is on the list, or is a subdomain of one that is.
func (l *Lists) IsSpam(referrer string) bool {
	return l.spammers.Load().has(refererHost(referrer))
}

// IsJunk reports whether the path, as count.js sent it, is of something that
// isn't a page: a favicon, or a HTML document that a broken page put in its
// address.
func (l *Lists) IsJunk(sent string) bool {
	p, _, _ := strings.Cut(sent, "?")
	if decoded, err := url.PathUnescape(p); err == nil {
		p = decoded
	}
	p = strings.ToLower(p)
	return strings.HasPrefix(path.Base(p), "favicon.") || strings.Contains(p, "<html")
}
