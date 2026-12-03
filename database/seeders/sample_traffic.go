package seeders

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/analytics"
	"app/services"
)

// sampleDays is how many days sampleTraffic stores traffic for, up to yesterday.
const sampleDays = 30

// sampleTraffic stores generated visits, pageviews, and events for the first
// site through the collector, for trying the dashboard locally:
//
//	laravel db:seed sample_traffic
//
// Paths, sources, and locations are picked with the same distribution as the
// site's imported Plausible rows, if there are any. The traffic is the same
// on every run, so run it on an empty database: migrate:fresh --seed.
func sampleTraffic(ctx context.Context) error {
	if config.From(ctx).App.Env == config.Production {
		return errors.New("sample traffic isn't stored in production")
	}
	store := services.From(ctx).Store
	if len(store.Sites) == 0 {
		return errors.New("no site in GOATCOUNTER_SITES")
	}
	site := store.Sites[0]
	site.Defaults()

	dist := func(aggregate, value, value2, metric string, fallback []weighted) ([]weighted, error) {
		var w []weighted
		err := db.SelectInto(ctx, &w, `select `+value+` as value, `+value2+` as value2, sum(`+metric+`) as weight
			from events where site = ? and aggregate = ? and `+metric+` > 0 group by 1, 2`, site.Key, aggregate)
		if len(w) == 0 {
			w = fallback
		}
		return w, err
	}
	fallbackPages := []weighted{{"/", "", 5}, {"/about/", "", 2}, {"/blog/", "", 3}}
	pages, err := dist("entry_pages", "path", "''", "entrances", fallbackPages)
	if err != nil {
		return err
	}
	allPages, err := dist("pages", "path", "''", "visitors", fallbackPages)
	if err != nil {
		return err
	}
	sources, err := dist("sources", "referrer", "utm_campaign", "visits", []weighted{{"", "", 5}, {"google.com", "", 4}})
	if err != nil {
		return err
	}
	countries, err := dist("locations", "country", "''", "visits", []weighted{{"DE", "", 5}, {"US", "", 1}})
	if err != nil {
		return err
	}

	collect := func(e analytics.Event) error { return store.Collect(ctx, site, e) }
	loc := store.Timezone.Loc()
	now := date.Now(ctx).In(loc)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	r := rand.New(rand.NewPCG(1, 1))
	for d := today.AddDate(0, 0, -sampleDays); d.Before(today); d = d.AddDate(0, 0, 1) {
		for v := range 1 + r.IntN(12) {
			agent := agents[r.IntN(len(agents))]
			ip := fmt.Sprintf("10.%d.%d.%d", r.IntN(250), v, 1+r.IntN(250))
			country := pick(r, countries).Value

			// Some visitors come back later the same day: a new visit.
			nVisits := 1
			if r.IntN(6) == 0 {
				nVisits = 2
			}
			// Spread start times over the day, early enough to fit all visits.
			at := d.Add(time.Duration(r.IntN(14*60)) * time.Minute).Add(time.Duration(r.IntN(60)) * time.Second)
			for range nVisits {
				src := pick(r, sources)
				ref := ""
				if src.Value != "" {
					ref = "https://www." + src.Value + "/"
				}
				entry := pick(r, pages).Value
				if src.Value2 != "" {
					entry += "?utm_source=newsletter&utm_medium=email&utm_campaign=" + url.QueryEscape(src.Value2)
				}

				n := 1 + r.IntN(4)
				if r.IntN(2) == 0 {
					n = 1 // About half bounce.
				}
				for i := range n {
					e := analytics.Event{
						Site: site.Key, CreatedAt: at, RemoteAddr: ip, UserAgentHeader: agent,
						Path: entry, Ref: ref, Hostname: site.Key, Language: "deu", Country: country,
					}
					if i > 0 {
						e.Path, e.Ref = pick(r, allPages).Value, "https://"+site.Key+"/"
					}
					if err := collect(e); err != nil {
						return err
					}
					if i < n-1 {
						at = at.Add(time.Duration(10+r.IntN(170)) * time.Second)
					}
				}
				if r.IntN(8) == 0 {
					at = at.Add(time.Duration(5+r.IntN(30)) * time.Second)
					err := collect(analytics.Event{
						Site: site.Key, CreatedAt: at, RemoteAddr: ip, UserAgentHeader: agent,
						Path: "/", Hostname: site.Key, Name: "Outbound Link: Click",
						Props: `{"url":"https://www.roll-pastuch.de/"}`, Country: country,
					})
					if err != nil {
						return err
					}
				}
				at = at.Add(time.Duration(31+r.IntN(120)) * time.Minute) // A new visit.
			}
		}
	}
	return nil
}

type weighted struct {
	Value  string `db:"value"`
	Value2 string `db:"value2"`
	Weight int    `db:"weight"`
}

func pick(r *rand.Rand, w []weighted) weighted {
	total := 0
	for _, x := range w {
		total += x.Weight
	}
	n := r.IntN(total)
	for _, x := range w {
		if n -= x.Weight; n < 0 {
			return x
		}
	}
	return w[len(w)-1]
}

// agents are picked with about the share of browsers and devices of a
// typical site.
var agents = func() []string {
	var all []string
	for _, a := range []struct {
		ua     string
		weight int
	}{
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36", 30},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 Edg/129.0.2792.65", 15},
		{"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Safari/605.1.15", 12},
		{"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:131.0) Gecko/20100101 Firefox/131.0", 10},
		{"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1", 18},
		{"Mozilla/5.0 (Linux; Android 14; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Mobile Safari/537.36", 10},
		{"Mozilla/5.0 (iPad; CPU OS 17_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.6 Mobile/15E148 Safari/604.1", 5},
	} {
		for range a.weight {
			all = append(all, a.ua)
		}
	}
	return all
}()
