package routes

import (
	"time"

	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/collector"
	"app/handlers/countscript"
	"app/handlers/events"
	"app/security"
	"app/sites"
)

// Collector registers what the tracked sites load and send: count.js and the
// events it posts. They have no session or CSRF token.
func Collector(route *routing.Router, cfg *config.Config) {
	route.Get("/count.js", countscript.Show)

	route.Post("/count", events.Store).
		Middleware(security.NoStore{}, collector.Throttle{}, sites.Select{RequireName: true}).
		Timeout(3 * time.Second)
}
