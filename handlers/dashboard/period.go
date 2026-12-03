package dashboard

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/analytics"
	"app/services"
	"app/sites"
)

// periods are the "Last …" shortcuts.
var periods = []analytics.Period{analytics.Day, analytics.Week, analytics.Month,
	analytics.Quarter, analytics.HalfYear, analytics.Year}

// defaultPeriod is shown when nothing is given in the query string.
const defaultPeriod = analytics.Week

// periodFrom gets the period from the query string: a "Last …" shortcut in
// "period", or the dates in "period-start" and "period-end".
func periodFrom(r *web.Request) (analytics.Range, error) {
	var (
		q   = r.URL.Query()
		loc = timezone(r).Loc()
		rng analytics.Range
	)
	if i := slices.IndexFunc(periods, func(p analytics.Period) bool { return p.String() == q.Get("period") }); i >= 0 {
		return lastPeriod(r, periods[i]), nil
	}
	if d := q.Get("period-start"); d != "" {
		start, err := time.ParseInLocation(time.DateOnly, d, loc)
		if err != nil {
			return rng, web.Errorf(http.StatusBadRequest, "Invalid start date: %s", d)
		}
		rng.Start = start
	}
	if d := q.Get("period-end"); d != "" {
		end, err := time.ParseInLocation(time.DateTime, d+" 23:59:59", loc)
		if err != nil {
			return rng, web.Errorf(http.StatusBadRequest, "Invalid end date: %s", d)
		}
		rng.End = end
	}

	if q.Get("period-start") == "" || q.Get("period-end") == "" {
		return lastPeriod(r, defaultPeriod), nil
	}
	if rng.End.Before(rng.Start) {
		return rng, web.Errorf(http.StatusBadRequest, "end date is before start date")
	}
	return rng.From(rng.Start).To(rng.End).UTC(), nil
}

// lastPeriod gets the range for a "Last …" shortcut: from exactly this
// period ago to the end of today.
//
// The days are those of the dashboard's timezone, and the range is returned
// in UTC: in +08:00 a day starts at 16:00:00 and ends at 15:59:59 UTC.
func lastPeriod(r *web.Request, p analytics.Period) analytics.Range {
	rng := analytics.NewRange(date.Now(r).In(timezone(r).Loc())).Current(analytics.Day)
	if p != analytics.Day {
		rng = rng.Last(p)
	}
	return rng.UTC()
}

// highlightedPeriod is the "Last …" shortcut that describes rng, if any.
func highlightedPeriod(r *web.Request, rng analytics.Range) string {
	for _, p := range periods {
		if want := lastPeriod(r, p); rng.Start.Equal(want.Start) && rng.End.Equal(want.End) {
			return p.String()
		}
	}
	return ""
}

// groupFrom gets the chart grouping from the query string, and the groupings
// that can be selected for this period.
func groupFrom(r *web.Request, rng analytics.Range) (analytics.Period, []analytics.Period) {
	// Offer only the groupings that give a readable chart for this many days;
	// the limits fit the "Last …" shortcuts. The coarsest one is the default.
	var allow []analytics.Period
	switch d := rng.End.Sub(rng.Start).Hours() / 24; {
	case d < 1.5: // One day, also with a DST change.
		allow = []analytics.Period{analytics.Hour}
	case d < 90:
		allow = []analytics.Period{analytics.Hour, analytics.Day}
	case d < 364:
		allow = []analytics.Period{analytics.Day, analytics.Week}
	default:
		allow = []analytics.Period{analytics.Day, analytics.Week, analytics.Month}
	}

	// Keep the full date range, but avoid rendering millions of empty points.
	group := analytics.ChartGroup(rng, allow[len(allow)-1])
	finest := analytics.ChartGroup(rng, allow[0])
	allow = slices.DeleteFunc(allow, func(g analytics.Period) bool { return g < finest })
	if len(allow) == 0 {
		allow = []analytics.Period{group}
	}

	want := strings.ToLower(r.URL.Query().Get("group"))
	for _, g := range allow {
		if g.String() == want {
			group = g
		}
	}
	return group, allow
}

// queryFrom gets the dashboard's query for the request's site.
func queryFrom(r *web.Request, rng analytics.Range, group analytics.Period) analytics.Query {
	// A chart by week or month has whole weeks or months, so query those. The
	// dates in the form stay as they were picked: they would otherwise jump
	// around when switching the grouping.
	if group == analytics.Week || group == analytics.Month {
		loc := timezone(r).Loc()
		rng.Start = analytics.StartOf(rng.Start.In(loc), group).UTC()
		rng.End = analytics.EndOf(rng.End.In(loc), group).UTC()
	}
	return analytics.Query{
		Site:   sites.From(r),
		Range:  rng,
		Filter: analytics.NewPathFilter(r.URL.Query().Get("filter")),
	}
}

func timezone(r *web.Request) analytics.Timezone {
	return services.From(r).Store.Timezone
}
