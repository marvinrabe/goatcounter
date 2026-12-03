// Package sites selects the configured site that a request is for, from its
// site query parameter.
package sites

import (
	"context"
	"net/http"

	"go.laravel.com/web"

	"app/analytics"
	"app/services"
)

type siteKey struct{}

// From gets the site that Select selected for the request.
func From(ctx context.Context) analytics.Site {
	site, _ := ctx.Value(siteKey{}).(analytics.Site)
	return site
}

// Select selects the site named in the site query parameter, and responds
// with a 400 for one that isn't configured. Pages default to the first site;
// the collector requires the name when there are several sites.
type Select struct {
	RequireName bool
}

func (m Select) Handle(r *web.Request, next web.Next) *web.Response {
	store := services.From(r).Store
	name := r.URL.Query().Get("site")
	if name == "" && len(store.Sites) > 0 && (!m.RequireName || len(store.Sites) == 1) {
		name = store.Sites[0].LinkDomain
	}
	site, ok := store.Site(name)
	if !ok {
		return web.Abortf(http.StatusBadRequest, "Unknown or missing site")
	}
	site.Defaults()
	return next(r.WithContext(context.WithValue(r.Context(), siteKey{}, site)))
}
