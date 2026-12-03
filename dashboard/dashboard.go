// Package dashboard loads the dashboard's widgets for the period, site, and
// filter in the query string, and has the helpers its views use.
package dashboard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/analytics"
	"app/dashboard/widgets"
	"app/services"
)

// Timeout is how long the dashboard's queries may take.
const Timeout = 60 * time.Second

// Authenticate lets only visitors that the configured authentication allows
// see the dashboard.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	return services.From(r).Auth.Check(r, next)
}

// Widgets are the totals and the cards below them.
type Widgets struct {
	Totals struct {
		analytics.DashboardData
		Err error
	}
	Cards  []widgets.Card
	Panels map[string]widgets.Panel
}

// Load runs the queries of every widget at once. A widget whose query fails
// shows the error in its place, while the others still show their data.
func Load(r *web.Request, query analytics.Query, group analytics.Period, showRefs string) (Widgets, error) {
	store := services.From(r).Store
	var (
		dash  = Widgets{Cards: widgets.Cards, Panels: map[string]widgets.Panel{}}
		kinds = widgets.Kinds()
		data  = make([]analytics.Breakdown, len(kinds))
		refs  analytics.Breakdown
		errs  = make([]error, len(kinds))
	)
	g := task.NewGroup(r)
	g.Go(func(ctx context.Context) error {
		dash.Totals.Err = load(ctx, r, "totals", func(ctx context.Context) (err error) {
			dash.Totals.DashboardData, err = store.Dashboard(ctx, query, group)
			return err
		})
		return nil
	})
	for i, k := range kinds {
		g.Go(func(ctx context.Context) error {
			errs[i] = load(ctx, r, k.Name, func(ctx context.Context) (err error) {
				data[i], err = k.Load(ctx, store, query, "", 0)
				if err == nil && k.Pages && showRefs != "" {
					refs, err = k.Load(ctx, store, query, showRefs, 0)
				}
				return err
			})
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return dash, err
	}
	if err := r.Context().Err(); err != nil {
		return dash, err
	}

	total := dash.Totals.Metrics.Visits
	for i, k := range kinds {
		p := widgets.Panel{Kind: k, Err: errs[i], Chart: k.Chart(data[i], "", total)}
		if k.Pages && showRefs != "" {
			p.Chart.Expand(showRefs, func(count int) widgets.Chart { return k.Chart(refs, showRefs, count) })
		}
		dash.Panels[k.Name] = p
	}
	return dash, nil
}

// load runs one of the dashboard's queries, and gets the error to show in its
// widget instead of the data.
func load(ctx context.Context, r *web.Request, name string, run func(context.Context) error) (shown error) {
	log := slog.With("module", "dashboard", "widget", name)
	defer func() {
		if p := recover(); p != nil {
			log.ErrorContext(ctx, "widget panic", "panic", p, "stack", string(debug.Stack()))
			shown = errors.New(web.PublicMessage(r, fmt.Errorf("widget panic: %v", p)))
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	start := time.Now()
	defer func() { log.DebugContext(ctx, "widget loaded", "took", time.Since(start)) }()

	err := run(ctx)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.DeadlineExceeded):
		log.WarnContext(ctx, "dashboard widget timed out", "error", err)
		return errors.New("server timed out loading data")
	case errors.Is(err, context.Canceled):
		return err
	}
	log.ErrorContext(ctx, "load dashboard widget", "error", err)
	return errors.New(web.PublicMessage(r, err))
}
