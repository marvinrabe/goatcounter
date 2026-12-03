package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/analytics"
	"app/dashauth"
)

type Services struct {
	Store *analytics.Store
	Auth  dashauth.Auth
}

// New reads the settings of the collector and the dashboard. An invalid
// setting stops the application at startup, with the others Laravel reports.
func New(env *config.Env, app *laravel.App) Services {
	store := &analytics.Store{
		Sites:    env.Value("GOATCOUNTER_SITES", defaultSites(), analytics.ParseSites),
		Timezone: env.Value("TZ", analytics.LocalTimezone(), analytics.ParseTimezone),
	}

	auth := dashauth.Auth{Mode: env.Value("GOATCOUNTER_AUTH", dashauth.Public, dashauth.ParseMode)}
	switch auth.Mode {
	case dashauth.Basic:
		env.Require("GOATCOUNTER_BASIC_AUTH")
		auth.BasicUsers = env.Value("GOATCOUNTER_BASIC_AUTH", nil, dashauth.ParseBasicUsers)
	case dashauth.OIDC:
		auth.Provider = &dashauth.Provider{
			Issuer:       env.Require("GOATCOUNTER_OIDC_ISSUER"),
			ClientID:     env.Require("GOATCOUNTER_OIDC_CLIENT_ID"),
			ClientSecret: env.Require("GOATCOUNTER_OIDC_CLIENT_SECRET"),
		}
	}

	return Services{Store: store, Auth: auth}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func defaultSites() []analytics.Site {
	sites, _ := analytics.ParseSites("example.com")
	return sites
}
