package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/analytics"
	"app/blocklist"
)

type Services struct {
	Store     *analytics.Store
	Blocklist *blocklist.Lists
}

// New reads the settings of the collector and the dashboard. An invalid
// setting stops the application at startup, with the others Laravel reports.
func New(env *config.Env, app *laravel.App) Services {
	store := &analytics.Store{
		Sites:    env.Value("GOATCOUNTER_SITES", defaultSites(), analytics.ParseSites),
		Timezone: env.Value("TZ", analytics.LocalTimezone(), analytics.ParseTimezone),
	}

	return Services{Store: store, Blocklist: blocklist.New()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func defaultSites() []analytics.Site {
	sites, _ := analytics.ParseSites("example.com")
	return sites
}
