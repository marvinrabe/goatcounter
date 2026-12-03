package feature_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// lines is a list with a line for each i below n, as upstream lists need a
// minimum size to be accepted.
func lines(n int, format string, first ...string) string {
	var b strings.Builder
	for _, line := range first {
		b.WriteString(line + "\n")
	}
	for i := range n {
		fmt.Fprintf(&b, format+"\n", i)
	}
	return b.String()
}

// fakeBlocklists answers the downloads of the "blocklist" tick. Hetzner's
// networks are 198.51.100.0/24 and 2001:db8::/32; the other clouds have one
// that isn't used.
func fakeBlocklists(client *laraveltest.Client) *httpclienttest.Fake {
	crawlers := `[{"pattern": "Chrome-Lighthouse", "instances": []}` + lines(100, `, {"pattern": "Filler%d"}`) + `]`
	return httpclienttest.New(client).
		Respond("*/crawler-user-agents.json", httpclienttest.Text(crawlers)).
		Respond("*/as/24940/aggregated.json", httpclienttest.Text(hetzner)).
		Respond("*/aggregated.json", httpclienttest.Text(otherCloud)).
		Respond("*/spammers.txt", httpclienttest.Text(lines(1000, "spam%d.example", "adcash.com"))).
		PreventStrayRequests()
}

const (
	hetzner    = `{"asn": 24940, "prefixes": {"ipv4": ["198.51.100.0/24"], "ipv6": ["2001:db8::/32"]}}`
	otherCloud = `{"prefixes": {"ipv4": ["10.0.0.0/8"], "ipv6": []}}`
)

func TestBlocklistsAreDownloaded(t *testing.T) {
	client := tests.New(t)
	fakeBlocklists(client)
	lighthouse := client.WithHeader("User-Agent", firefox+" Chrome-Lighthouse")

	// Without the lists, only the rules apply.
	count(client, "198.51.100.1", "example.com", "/before").AssertNoContent()
	lighthouse.PostBody("/count?p=/before&site=example.com", "text/plain", nil).AssertNoContent()
	client.AssertDatabaseCount("events", 2)

	if err := client.Tick("blocklist"); err != nil {
		t.Fatal(err)
	}

	count(client, "198.51.100.1", "example.com", "/cloud").AssertNoContent()
	count(client, "2001:db8:1::1", "example.com", "/cloud").AssertNoContent()
	lighthouse.PostBody("/count?p=/crawler&site=example.com", "text/plain", nil).AssertNoContent()
	client.AssertDatabaseCount("events", 2)

	count(client, "192.0.2.1", "example.com", "/home").AssertNoContent()
	client.AssertDatabaseHas("events", db.Values{"path": "/home"})

	// The visitor's address is the one the CDN passes on.
	client.WithIP("192.0.2.1").WithHeader("X-Real-IP", "198.51.100.1").WithHeader("User-Agent", firefox).
		PostBody("/count?p=/cdn&site=example.com", "text/plain", nil).AssertNoContent()
	client.AssertDatabaseMissing("events", db.Values{"path": "/cdn"})
}

func TestReferrerSpamIsADirectVisit(t *testing.T) {
	client := tests.New(t)
	fakeBlocklists(client)
	if err := client.Tick("blocklist"); err != nil {
		t.Fatal(err)
	}
	visit := func(ip, path, referrer string) {
		t.Helper()
		client.WithIP(ip).WithHeader("User-Agent", firefox).
			PostBody("/count?site=example.com&p="+path+"&r="+referrer, "text/plain", nil).AssertNoContent()
	}

	visit("192.0.2.1", "/spam", "https://www.adcash.com/offer")
	visit("192.0.2.2", "/subdomain", "https://d.adcash.com/")
	visit("192.0.2.3", "/search", "https://www.google.com/")

	client.AssertDatabaseHas("events", db.Values{"path": "/spam", "source": "", "referrer": ""})
	client.AssertDatabaseHas("events", db.Values{"path": "/subdomain", "source": "", "referrer": ""})
	client.AssertDatabaseHas("events", db.Values{"path": "/search", "source": "Google", "referrer": "google.com"})
}

func TestBlocklistsAreKeptWhenADownloadFails(t *testing.T) {
	client := tests.New(t)
	spam := lines(1000, "spam%d.example", "adcash.com")
	fake := httpclienttest.New(client).
		// Unchanged since the first download, broken, and too short.
		Respond("*/spammers.txt", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.HasHeader("If-None-Match", `"v1"`) {
				return httpclienttest.Status(http.StatusNotModified)
			}
			return httpclienttest.Text(spam).WithHeader("ETag", `"v1"`)
		})).
		Respond("*/as/24940/aggregated.json", httpclienttest.NewSequence(
			httpclienttest.Text(hetzner),
			httpclienttest.Status(http.StatusServiceUnavailable),
			httpclienttest.Text(`{"prefixes": {"ipv4": []}}`),
		)).
		Respond("*", httpclienttest.Status(http.StatusNotFound))

	// The lists that can't be downloaded are reported, and the others are used.
	for range 3 {
		err := client.Tick("blocklist")
		if err == nil || !strings.Contains(err.Error(), "crawlers") || strings.Contains(err.Error(), "spam") {
			t.Fatalf("error of the tick: %v", err)
		}

		count(client, "198.51.100.1", "example.com", "/cloud").AssertNoContent()
		client.WithIP("192.0.2.1").WithHeader("User-Agent", firefox).
			PostBody("/count?site=example.com&p=/spam&r=https://adcash.com/", "text/plain", nil).AssertNoContent()
		client.AssertDatabaseMissing("events", db.Values{"path": "/cloud"})
		client.AssertDatabaseMissing("events", db.Values{"referrer": "adcash.com"})
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/spammers.txt") && req.HasHeader("If-None-Match", `"v1"`)
	})
}
