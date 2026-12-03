// Package tests builds the application for tests, with an empty database
// and example.com as the only site.
package tests

import (
	"context"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/laraveltest"

	"app/analytics"
	"app/bootstrap"
	"app/handlers/oidc"
	"app/services"
)

// New is a client that is signed in to the dashboard.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	client := Guest(t, with...)
	client.FakeSocial(oidc.Provider, &social.Profile{ID: "test"}).
		WithoutRedirects().
		Get(oidc.CallbackPath).
		AssertRedirect("/")
	return client
}

// Guest is a client that isn't signed in.
func Guest(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"BCRYPT_ROUNDS":     "4",
			"CACHE_STORE":       "memory",
			"DATABASE_URL":      "sqlite:storage/goatcounter.db",
			"LOG_LEVEL":         "error",
			"OTEL_SDK_DISABLED": "true",
			"SESSION_DRIVER":    "memory",

			"GOATCOUNTER_SITES":              "example.com",
			"GOATCOUNTER_OIDC_AUTHORIZE_URL": "https://id.example/auth",
			"GOATCOUNTER_OIDC_TOKEN_URL":     "https://id.example/token",
			"GOATCOUNTER_OIDC_USERINFO_URL":  "https://id.example/userinfo",
			"GOATCOUNTER_OIDC_CLIENT_ID":     "client",
			"GOATCOUNTER_OIDC_CLIENT_SECRET": "secret",
			"TZ":                             "UTC",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// Store is the analytics store of a new application, with the context its
// queries run in.
func Store(t testing.TB, with ...laraveltest.Option) (context.Context, *analytics.Store) {
	t.Helper()
	ctx := New(t, with...).Context()
	return ctx, services.From(ctx).Store
}

// StoreEvents stores events for the first site through the collector. Events
// from the same RemoteAddr and UserAgentHeader are one visitor, and one visit
// within 30 minutes.
func StoreEvents(t testing.TB, ctx context.Context, store *analytics.Store, events ...analytics.Event) {
	t.Helper()
	for _, e := range events {
		if e.Path == "" {
			e.Path = "/"
		}
		if err := store.Collect(ctx, store.Sites[0], e); err != nil {
			t.Fatalf("StoreEvents: %v", err)
		}
	}
}
