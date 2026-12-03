package routes

import (
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/dashboard"
	"app/handlers/home"
	"app/handlers/oidc"
	"app/handlers/widgetrows"
	"app/sites"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/auth/callback", oidc.Callback)
	route.Get("/auth/logout", oidc.Logout)

	// Both the dashboard and its widget requests can run expensive queries, so
	// they authenticate before loading any site data.
	route.Middleware(dashboard.Authenticate{}, sites.Select{}).
		Timeout(dashboard.Timeout + time.Second).
		Group(func(route *routing.Router) {
			route.Get("/", home.Show)
			route.Get("/load-widget", widgetrows.Index)
		})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
