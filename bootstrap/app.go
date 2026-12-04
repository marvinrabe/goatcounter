package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/dashboard"
	"app/handlers/oidc"
	"app/headers"
	"app/libsql"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Bare:   routes.Collector,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// No compression: bunny.net's CDN compresses responses with Brotli or
			// gzip itself, and gzip writers would hold several MB of memory here.
			m.Global.Append(headers.CacheAssets{})
			m.Web.Append(headers.NoStore{})
			if cfg.App.Env != config.Local {
				m.Global.Append(headers.StrictTransport{})
				m.Web.Append(headers.ContentSecurityPolicy{})
			}
		},
		Views:     resources.Views,
		ViewFuncs: dashboard.Funcs,

		Drivers:    []db.Driver{sqlite.Driver, libsql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		// The bot and spam lists are kept in the server's memory, so every
		// server downloads them: when it starts, and whenever they change
		// upstream. An unchanged list costs one conditional request.
		Ticks: []laravel.Tick{{
			Name:        "blocklist",
			Every:       time.Hour,
			Jitter:      5 * time.Minute,
			Immediately: true,
			When:        func(h laravel.Host) bool { return h.IsServer() },
			Run: func(ctx context.Context) error {
				return services.From(ctx).Blocklist.Refresh(ctx)
			},
		}},

		// The OpenID Connect provider that the dashboard signs in with.
		Register: func(app *laravel.Registrar) error {
			app.SocialProvider(oidc.Provider, oidc.Settings(app.Env(), app.Config()))
			return nil
		},

		Services: laravel.BuildServices(services.New),
	}
}
