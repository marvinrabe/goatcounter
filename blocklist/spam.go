package blocklist

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// hosts is a set of host names.
type hosts map[string]struct{}

// has reports whether host is in the set, or is a subdomain of one that is.
func (h hosts) has(host string) bool {
	for host != "" {
		if _, ok := h[host]; ok {
			return true
		}
		_, host, _ = strings.Cut(host, ".")
	}
	return false
}

// refererHost is the host of a Referer header, in lower case.
func refererHost(referrer string) string {
	u, err := url.Parse(strings.TrimSpace(referrer))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// minHosts is the fewest hosts the list must have; it has a few thousand, so
// less is a broken download.
const minHosts = 1000

// parseHosts reads a list with a host on every line, and comments starting
// with "#".
func parseHosts(r io.Reader) (hosts, error) {
	h := hosts{}
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		if host := strings.ToLower(strings.TrimSpace(scan.Text())); host != "" && host[0] != '#' {
			h[host] = struct{}{}
		}
	}
	if err := scan.Err(); err != nil {
		return nil, err
	}
	if len(h) < minHosts {
		return nil, fmt.Errorf("only %d hosts; expected at least %d", len(h), minHosts)
	}
	return h, nil
}
