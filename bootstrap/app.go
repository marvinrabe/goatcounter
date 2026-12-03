package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"app/dashboard"
	"app/database/migrations"
	"app/database/seeders"
	"app/enrich"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
	"app/support/assets"
	"app/support/libsql"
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
			m.Global.Append(assets.Cache{})
			m.Web.Append(security.NoStore{})
			if cfg.App.Env != config.Local {
				m.Global.Append(security.StrictTransport{})
				m.Web.Append(security.ContentSecurityPolicy{})
			}
		},
		Views:     resources.Views,
		ViewFuncs: dashboard.Funcs,

		Drivers:    []db.Driver{sqlite.Driver, libsql.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Ticks: []laravel.Tick{{
			Name:  "enrich-datasets",
			Every: enrich.UpdateEvery,
			When:  func(h laravel.Host) bool { return h.IsServer() },
			Run:   enrich.Update,
		}},

		Services: laravel.BuildServices(services.New),
	}
}
