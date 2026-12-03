package routes

import (
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/oidc"
	"app/sites"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get(oidc.CallbackPath, oidc.Callback)
	route.Get("/auth/logout", oidc.Logout)

	// Both the dashboard and its widget requests can run expensive queries, so
	// they authenticate before loading any site data.
	route.Middleware(oidc.Authenticate{}, sites.Select{}).
		Timeout(dashboard.Timeout + time.Second).
		Group(func(route *routing.Router) {
			route.Get("/", dashboard.Show)
			route.Get("/load-widget", dashboard.Rows)
		})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
