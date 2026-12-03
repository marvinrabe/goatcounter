// Package dashboard shows the dashboard: the page, and the rows its charts
// load afterwards. The view is whatever is in the query string; there is
// nothing saved or configurable. There is a file for every part:
//
//	dashboard.go  Show: the page, or only its widgets for a reload.
//	rows.go       Rows: more rows of a chart, or the detail of a row.
//	period.go     The period, chart grouping, and query of a request.
//	widgets.go    Loads every widget at once.
//	kinds.go      The cards and the breakdowns on them.
//	chart.go      A breakdown as the bar chart the views render.
//	funcs.go      Funcs: the functions of the views.
package dashboard

import (
	"time"

	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/analytics"
	"app/services"
	"app/sites"
)

// Timeout is how long the dashboard's queries may take.
const Timeout = 60 * time.Second

// Page is the data of the dashboard view.
type Page struct {
	Widgets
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

// Show shows the dashboard, or with reload only its widgets, as JSON.
func Show(r *web.Request) *web.Response {
	q := r.URL.Query()
	rng, err := periodFrom(r)
	if err != nil {
		return web.Fail(err)
	}
	group, allowGroups := groupFrom(r, rng)
	showRefs := q.Get("showrefs")
	widgets, err := loadWidgets(r, queryFrom(r, rng, group), group, showRefs)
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
		Periods:         periods,
		HLPeriod:        highlightedPeriod(r, rng),
		Group:           group,
		AllowGroups:     allowGroups,
		Filter:          q.Get("filter"),
		ShowRefs:        showRefs,
		Total:           total,
	})
}
