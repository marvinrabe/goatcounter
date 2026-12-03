package dashboard

import (
	"context"
	"fmt"
	"html/template"
	"math"
	"strconv"
	"strings"
	"time"

	"app/analytics"
)

// Funcs are the view functions of the dashboard's views.
func Funcs(context.Context) template.FuncMap {
	return template.FuncMap{
		"nformat": formatNumber,
		"tformat": func(t time.Time, format string) string {
			if format == "" {
				format = "2006-01-02"
			}
			return t.Format(format)
		},
		"path_id": func(p string) string {
			p = strings.ReplaceAll(strings.TrimLeft(p, "/"), "/", "-")
			if p == "" {
				return "dashboard"
			}
			return p
		},
		"change": metricChange,
		"metric": func(key, label, value string, c change) metric { return metric{key, label, value, c} },
	}
}

// formatNumber groups the thousands with a narrow space.
func formatNumber(n int) string {
	s := strconv.Itoa(n)
	start := 0
	if n < 0 {
		start = 1
	}
	for i := len(s) - 3; i > start; i -= 3 {
		s = s[:i] + " " + s[i:]
	}
	return s
}

// metric is one of the totals on the dashboard.
type metric struct {
	Key, Label, Value string
	Change            change
}

type change struct {
	Show, Up, Good bool
	Text           string
}

// metricChange describes the change of a metric from the previous period.
// lowerIsBetter is for the bounce rate.
func metricChange(cur, prev any, lowerIsBetter bool) change {
	f := func(v any) float64 {
		switch v := v.(type) {
		case int:
			return float64(v)
		case float64:
			return v
		}
		return 0
	}
	pct, ok := analytics.Change(f(cur), f(prev))
	if !ok {
		return change{}
	}
	c := change{Show: true, Up: pct >= 0, Text: fmt.Sprintf("%.0f%%", math.Abs(pct))}
	c.Good = c.Up != lowerIsBetter
	if c.Text == "0%" {
		c.Good, c.Up = true, true
	}
	return c
}
