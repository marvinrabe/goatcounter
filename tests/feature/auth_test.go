package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth/social"

	"app/handlers/oidc"
	"app/tests"
)

func TestLoginProtectsTheDashboard(t *testing.T) {
	client := tests.Guest(t, laravelEnv("APP_URL", "https://stats.example/")).WithoutRedirects()

	for _, path := range []string{"/load-widget?widget=pages", "/?site=unknown"} {
		client.Get(path).AssertFound()
	}
	res := client.Get("/?site=example.com").AssertFound()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil || !strings.HasPrefix(location.String(), "https://id.example/auth?") {
		t.Fatalf("redirect to %q", res.Header.Get("Location"))
	}
	q := location.Query()
	if q.Get("client_id") != "client" || q.Get("state") == "" || q.Get("scope") != "openid" ||
		q.Get("code_challenge") == "" || q.Get("code_challenge_method") != "S256" ||
		q.Get("redirect_uri") != "https://stats.example/auth/callback" {
		t.Errorf("login URL: %s", location)
	}

	// A callback that isn't of this login isn't accepted, and neither is a
	// login the visitor cancelled.
	client.Get("/auth/callback?state=wrong&code=x").AssertForbidden()
	client.Get("/auth/callback?error=access_denied&state=" + q.Get("state")).AssertForbidden()
	client.Get("/").AssertFound()
	client.Get("/auth/logout").AssertRedirect("/")

	// The collector and health check are never protected.
	count(client, "10.0.0.1", "example.com", "/a").AssertNoContent()
	client.Get("/up").AssertOK()
}

func TestLoginAndLogout(t *testing.T) {
	client := tests.Guest(t).WithoutRedirects()
	provider := client.FakeSocial(oidc.Provider, &social.Profile{ID: "alice"})

	// The login returns to the page it started from.
	provider.Get("/?site=example.com&period=month").AssertRedirect("https://social.fake/oidc/authorize")
	provider.Get("/auth/callback").AssertRedirect("/?site=example.com&period=month")
	client.Get("/").AssertOK()
	client.Get("/load-widget?widget=pages").AssertOK()

	// It ends with the provider's access token, and at most a day later.
	client.Travel(25 * time.Hour).Get("/").AssertFound()

	provider.Get("/auth/callback").AssertRedirect("/")
	client.Get("/").AssertOK()
	client.Get("/auth/logout").AssertRedirect("/")
	client.Get("/").AssertFound()
}
