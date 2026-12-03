package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/countscript"
	"app/handlers/events"
	"app/headers"
	"app/sites"
)

// Collector registers what the tracked sites load and send: count.js and the
// events it posts. They have no session or CSRF token.
func Collector(route *routing.Router, cfg *config.Config) {
	route.Get("/count.js", countscript.Show)

	route.Post("/count", events.Store).
		Middleware(headers.NoStore{}, events.Throttle{}, sites.Select{RequireName: true}).
		Timeout(3 * time.Second)
}
