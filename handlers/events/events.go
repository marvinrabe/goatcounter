// Package events stores the pageviews and events that count.js sends.
package events

import (
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/analytics"
	"app/services"
	"app/sites"
)

// Store stores a pageview or event sent by count.js with sendBeacon() or
// fetch(). Parameters are in the query string; the response is always empty.
//
// Errors are reported in the X-Goatcounter header, for debugging.
func Store(r *web.Request) *web.Response {
	// Bots, prefetches, and junk paths aren't stored, and the client doesn't need to know.
	blocklist := services.From(r).Blocklist
	if blocklist.IsBot(r.Request) {
		return noContent()
	}

	event := analytics.EventFromRequest(r.Request)
	event.CreatedAt = date.Now(r).UTC()
	if err := r.QueryInto(&event); err != nil {
		return invalid("error decoding parameters: %s", err)
	}
	if event.Bot > 0 && event.Bot < 150 {
		return invalid("wrong value: b=%d", event.Bot)
	}
	if event.Bot > 0 {
		return noContent()
	}
	if err := event.Validate(); err != nil {
		return invalid("not valid: %s", err)
	}
	if blocklist.IsJunk(event.Path) {
		return noContent()
	}
	// A visit from referrer spam is counted as a direct one.
	if blocklist.IsSpam(event.Ref) {
		event.Ref = ""
	}

	if err := services.From(r).Store.Collect(r, sites.From(r), event); err != nil {
		return web.Fail(err)
	}
	return noContent()
}

func noContent() *web.Response {
	return web.NoContent().WithHeader("Access-Control-Allow-Origin", "*")
}

func invalid(msg string, args ...any) *web.Response {
	return web.NoContent().
		WithStatus(http.StatusBadRequest).
		WithHeader("Access-Control-Allow-Origin", "*").
		WithHeader("X-Goatcounter", fmt.Sprintf(msg, args...))
}
