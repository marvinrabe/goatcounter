package dashboard

import (
	"net/http"

	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/services"
)

// Filters are the chart and rows to load, besides the dashboard's own query
// parameters.
type Filters struct {
	Widget string `json:"widget"`
	Key    string `json:"key"`
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
}

// Rows loads more rows of a chart, or the detail of one of its rows.
func Rows(r *web.Request) *web.Response {
	var f Filters
	if err := r.QueryInto(&f); err != nil {
		return web.Fail(err)
	}
	rng, err := periodFrom(r)
	if err != nil {
		return web.Fail(err)
	}
	k, ok := findKind(f.Widget)
	if !ok {
		return web.Abortf(http.StatusBadRequest, "unknown widget: %q", f.Widget)
	}
	if f.Key != "" && k.Detail == "" {
		return web.Abortf(http.StatusBadRequest, "widget %q has no detail", k.Name)
	}

	group, _ := groupFrom(r, rng)
	b, err := k.Load(r, services.From(r).Store, queryFrom(r, rng, group), f.Key, f.Offset)
	if err != nil {
		return web.Fail(err)
	}
	chart := k.Chart(b, f.Key, f.Total)
	chart.RowsOnly = f.Offset > 0

	var html []byte
	if f.Key != "" && !chart.RowsOnly {
		html, err = view.Render(r, "dashboard.chart_detail", ChartRow{Key: f.Key, Count: f.Total, Detail: &chart})
	} else {
		html, err = view.Render(r, "dashboard.chart", chart)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"html": string(html), "more": b.More})
}
