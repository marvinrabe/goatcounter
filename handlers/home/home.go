// Package home shows the dashboard. The view is whatever is in the query
// string; there is nothing saved or configurable.
package home

import (
	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/analytics"
	"app/dashboard"
	"app/services"
	"app/sites"
)

// Page is the data of the dashboard view.
type Page struct {
	dashboard.Widgets
	Site            analytics.Site
	Sites           []analytics.Site
	Path            string
	Host            string
	TZName          string
	TZOffsetDisplay string
	HideUI          bool
	Period          analytics.Range
	Periods         []analytics.Period
	HLPeriod        string
	Group           analytics.Period
	AllowGroups     []analytics.Period
	Filter          string
	ShowRefs        string
	Total           int
}

func Show(r *web.Request) *web.Response {
	q := r.URL.Query()
	rng, err := dashboard.Period(r)
	if err != nil {
		return web.Fail(err)
	}
	group, allowGroups := dashboard.Group(r, rng)
	showRefs := q.Get("showrefs")
	widgets, err := dashboard.Load(r, dashboard.Query(r, rng, group), group, showRefs)
	if err != nil {
		return web.Fail(err)
	}
	store := services.From(r).Store
	rng = rng.In(store.Timezone.Loc())
	total := widgets.Totals.Metrics.Visits

	// The filter and period controls reload only the widgets.
	if q.Get("reload") != "" {
		html, err := view.Render(r, "dashboard.widgets", widgets)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{
			"widgets":   string(html),
			"timerange": rng.String(),
			"total":     total,
		})
	}

	return web.View("dashboard", Page{
		Widgets:         widgets,
		Site:            sites.From(r),
		Sites:           store.Sites,
		Path:            r.URL.Path,
		Host:            r.Host,
		TZName:          store.Timezone.Abbr(),
		TZOffsetDisplay: store.Timezone.OffsetDisplay(),
		HideUI:          q.Get("hideui") != "",
		Period:          rng,
		Periods:         dashboard.Periods,
		HLPeriod:        dashboard.HighlightedPeriod(r, rng),
		Group:           group,
		AllowGroups:     allowGroups,
		Filter:          q.Get("filter"),
		ShowRefs:        showRefs,
		Total:           total,
	})
}
