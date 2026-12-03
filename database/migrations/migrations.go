package migrations

import "go.laravel.com/db"

// All are the application's migrations, which migrate runs in name order.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_events_tables", Run: createEventsTables},
}
