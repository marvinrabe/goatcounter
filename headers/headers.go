// Package headers sets the response headers that keep browsers from caching
// analytics, framing the dashboard, or running scripts from elsewhere, and
// that let them keep the files Vite builds.
package headers

import (
	"strings"

	"go.laravel.com/web"
)

// StrictTransport tells browsers to use HTTPS for two years.
type StrictTransport struct{}

func (StrictTransport) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Strict-Transport-Security", "max-age=63072000")
}

// NoStore keeps browsers and proxies from storing the response.
type NoStore struct{}

func (NoStore) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Cache-Control", "no-store,no-cache")
}

// ContentSecurityPolicy lets the dashboard load only its own scripts, styles,
// and fonts, and the sites' favicons.
type ContentSecurityPolicy struct{}

var policy = strings.Join([]string{
	"default-src 'none'",
	"font-src 'self'",
	"form-action 'self'",
	"frame-ancestors 'none'",
	"manifest-src 'self'",
	"script-src 'self'",
	"style-src 'self' 'unsafe-inline'",
	"connect-src 'self'",
	"img-src 'self' data: https://a.favicon.im",
	"frame-src 'self'",
}, ";") + ";"

func (ContentSecurityPolicy) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("Content-Security-Policy", policy)
}
