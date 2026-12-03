package feature_test

import (
	"encoding/base64"
	"net/url"
	"strings"
	"testing"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"app/services"
	"app/tests"
)

func basicAuth(user, password string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))
}

func TestBasicAuthProtectsTheDashboard(t *testing.T) {
	client := tests.New(t, laravelEnv("GOATCOUNTER_AUTH", "basic", "GOATCOUNTER_BASIC_AUTH", "alice:secret,bob:two:with-colon"))

	for _, path := range []string{"/", "/load-widget?widget=pages", "/?site=unknown"} {
		client.Get(path).
			AssertUnauthorized().
			AssertHeader("WWW-Authenticate", `Basic realm="GoatCounter"`)
	}
	client.WithHeader("Authorization", basicAuth("alice", "wrong")).Get("/").AssertUnauthorized()
	client.WithHeader("Authorization", basicAuth("unknown", "secret")).Get("/").AssertUnauthorized()
	client.WithHeader("Authorization", basicAuth("alice", "secret")).Get("/").AssertOK()
	client.WithHeader("Authorization", basicAuth("bob", "two:with-colon")).Get("/").AssertOK()

	// The collector and health check are never protected.
	count(client, "10.0.0.1", "example.com", "/a").AssertNoContent()
	client.Get("/up").AssertOK()
	// Without OIDC, its routes don't exist.
	client.Get("/auth/callback").AssertNotFound()
}

func TestOIDCStartsLogin(t *testing.T) {
	client := tests.New(t, laravelEnv(
		"GOATCOUNTER_AUTH", "oidc",
		"GOATCOUNTER_OIDC_ISSUER", "https://id.example",
		"GOATCOUNTER_OIDC_CLIENT_ID", "client",
		"GOATCOUNTER_OIDC_CLIENT_SECRET", "secret",
		"APP_URL", "https://stats.example/",
	)).WithoutRedirects()
	services.From(client.Context()).Auth.Provider.SetEndpoint(
		oauth2.Endpoint{AuthURL: "https://id.example/auth", TokenURL: "https://id.example/token"},
		oidc.NewVerifier("https://id.example", &oidc.StaticKeySet{}, &oidc.Config{ClientID: "client"}),
	)

	res := client.Get("/?site=example.com").AssertFound()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil || !strings.HasPrefix(location.String(), "https://id.example/auth?") {
		t.Fatalf("redirect to %q", res.Header.Get("Location"))
	}
	q := location.Query()
	if q.Get("client_id") != "client" || q.Get("state") == "" || q.Get("nonce") == "" ||
		q.Get("code_challenge_method") != "S256" || q.Get("redirect_uri") != "https://stats.example/auth/callback" {
		t.Errorf("login URL: %s", location)
	}

	// A wrong state isn't accepted, and the provider's errors are shown.
	client.Get("/auth/callback?state=wrong&code=x").AssertBadRequest()
	client.Get("/auth/callback?error=access_denied").AssertUnauthorized()
	client.Get("/auth/logout").AssertRedirect("/")
}
