// Package collector holds what the /count endpoint needs besides its
// handler.
package collector

import (
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/enrich"
)

// Throttle allows each visitor 4 events a second. A visitor is an IP address
// and User-Agent, so people in the same building don't share a limit.
// Requests from localhost, such as from a proxy without forwarding headers,
// aren't limited.
type Throttle struct{}

func (Throttle) Handle(r *web.Request, next web.Next) *web.Response {
	ip := enrich.ClientIP(r.Request)
	if ip == "127.0.0.1" || ip == "::1" {
		return next(r)
	}
	return middleware.ThrottlePerSecond(4).WithBucket("count").WithKey(ip+" "+r.UserAgent()).Handle(r, next)
}
