package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestSampleTrafficSeeder(t *testing.T) {
	client := tests.New(t)
	client.Command("db:seed sample_traffic").AssertSuccessful()

	days, err := db.SelectOne[int](client.Context(),
		`select count(distinct ts / 86400) from events where site = 'example.com' and aggregate = ''`)
	if err != nil {
		t.Fatal(err)
	}
	if days != 30 {
		t.Errorf("traffic on %d days; want 30", days)
	}
	client.AssertDatabaseHas("events", db.Values{"name": "Outbound Link: Click"})
	client.Get("/?period=month").AssertOK().AssertSeeHTML(`data-id="/"`)
}

func TestSampleTrafficSeederRefusesProduction(t *testing.T) {
	tests.Guest(t, laraveltest.Env(map[string]string{"APP_ENV": "production"})).
		Command("db:seed sample_traffic --force").
		AssertFailed().
		AssertErrorOutputContains("sample traffic isn't stored in production")
}
