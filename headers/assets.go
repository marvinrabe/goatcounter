package headers

import (
	"strings"

	"go.laravel.com/web"
)

// CacheAssets lets browsers keep the versioned files in public/build/assets
// for a year: a new build gives a changed file a new name.
type CacheAssets struct{}

func (CacheAssets) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if strings.HasPrefix(r.URL.Path, "/build/assets/") && (res.Status == 0 || res.Status == 200) {
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	return res
}
