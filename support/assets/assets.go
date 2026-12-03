// Package assets sets how long browsers keep the files Vite builds.
package assets

import (
	"strings"

	"go.laravel.com/web"
)

// Cache lets browsers keep the versioned files in public/build/assets for a
// year: a new build gives a changed file a new name.
type Cache struct{}

func (Cache) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if strings.HasPrefix(r.URL.Path, "/build/assets/") && (res.Status == 0 || res.Status == 200) {
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	return res
}
