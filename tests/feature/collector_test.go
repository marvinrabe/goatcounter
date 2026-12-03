package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

const firefox = "Mozilla/5.0 (X11; Linux x86_64; rv:72.0) Gecko/20100101 Firefox/72.0"

// count sends a pageview as count.js does: the parameters in the query string
// and no body.
func count(client *laraveltest.Client, ip, site, path string) *webtest.Response {
	q := url.Values{"p": {path}}
	if site != "" {
		q.Set("site", site)
	}
	return client.WithIP(ip).WithHeader("User-Agent", firefox).PostBody("/count?"+q.Encode(), "text/plain", nil)
}

func TestCountStoresPageviews(t *testing.T) {
	client := tests.New(t)

	count(client, "10.0.0.1", "example.com", "/a").
		AssertNoContent().
		AssertHeader("Access-Control-Allow-Origin", "*").
		AssertHeader("Cache-Control", "no-store,no-cache").
		AssertHeaderMissing("Content-Security-Policy")
	// With a single site, the collector doesn't need its name.
	count(client, "10.0.0.2", "", "/b").AssertNoContent()

	client.AssertDatabaseHas("events", db.Values{"site": "example.com", "path": "/a", "browser": "Firefox"})
	client.AssertDatabaseCount("events", 2)
}

func TestCountRejectsInvalidPageviews(t *testing.T) {
	client := tests.New(t)

	count(client, "10.0.0.1", "unknown.example", "/a").AssertBadRequest()
	count(client, "10.0.0.1", "example.com", "").
		AssertBadRequest().
		AssertHeader("Access-Control-Allow-Origin", "*")
	client.Get("/count?p=/a&site=example.com").AssertMethodNotAllowed()

	client.AssertDatabaseEmpty("events")
}

func TestCountIgnoresBots(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("User-Agent", "Googlebot/2.1 (+http://www.google.com/bot.html)").
		PostBody("/count?p=/a&site=example.com", "text/plain", nil).
		AssertNoContent()
	client.WithHeader("User-Agent", firefox).
		PostBody("/count?p=/a&site=example.com&b=150", "text/plain", nil).
		AssertNoContent()

	client.AssertDatabaseEmpty("events")
}

func TestCountIgnoresJunkPaths(t *testing.T) {
	client := tests.New(t)

	count(client, "10.0.0.1", "example.com", "/favicon.ico").AssertNoContent()
	count(client, "10.0.0.1", "example.com", "/%3Chtml%3E%3Cbody%3E").AssertNoContent()

	client.AssertDatabaseEmpty("events")
}

func TestCountRequiresTheSiteWithSeveralSites(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"GOATCOUNTER_SITES": "example.com,second.example.com"}))

	count(client, "10.0.0.1", "", "/a").AssertBadRequest()
	count(client, "10.0.0.1", "SECOND.EXAMPLE.COM", "/a").AssertNoContent()

	client.AssertDatabaseHas("events", db.Values{"site": "second.example.com"})
}

func TestCountIsRateLimited(t *testing.T) {
	client := tests.New(t).Freeze()

	for range 4 {
		count(client, "10.0.0.1", "example.com", "/a").AssertNoContent()
	}
	count(client, "10.0.0.1", "example.com", "/a").AssertStatus(http.StatusTooManyRequests)
	// Another visitor has a limit of its own.
	count(client, "10.0.0.2", "example.com", "/a").AssertNoContent()
	// As has localhost, a proxy without the CDN's headers.
	for range 5 {
		count(client, "127.0.0.1", "example.com", "/a").AssertNoContent()
	}
}

func TestCountTrustsTheCDNsAddress(t *testing.T) {
	client := tests.New(t).Freeze()

	// The limit is for the visitor's address, not the CDN's.
	for i := range 5 {
		count(client.WithHeader("X-Real-IP", fmt.Sprintf("198.51.100.%d", i+1)), "10.0.0.1", "example.com", "/a").
			AssertNoContent()
	}
}

func TestCountScript(t *testing.T) {
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "public", "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "public", "build", "count.js"), []byte("// count"), 0o644); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": base}))

	client.Get("/count.js").
		AssertOK().
		AssertHeader("Cache-Control", "public, max-age=604800").
		AssertHeader("Cross-Origin-Resource-Policy", "cross-origin").
		AssertHeader("Content-Type", "text/javascript; charset=utf-8")
}

func TestHealthCheck(t *testing.T) {
	tests.New(t).Get("/up").AssertOK()
}
