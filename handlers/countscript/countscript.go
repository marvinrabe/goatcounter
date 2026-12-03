// Package countscript serves count.js at a fixed URL, which the tracked sites
// embed, so it can't carry the content hash of Vite's other files.
package countscript

import (
	"go.laravel.com/config"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return web.File(config.From(r).App.PublicPath("build", "count.js")).
		WithHeader("Content-Type", "text/javascript; charset=utf-8").
		WithHeader("Cache-Control", "public, max-age=604800").
		WithHeader("Cross-Origin-Resource-Policy", "cross-origin")
}
