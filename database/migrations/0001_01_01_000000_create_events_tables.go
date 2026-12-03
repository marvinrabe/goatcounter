package migrations

import (
	"context"
	_ "embed"

	"go.laravel.com/db"
)

//go:embed 0001_01_01_000000_create_events_tables.sql
var eventsTables string

// createEventsTables creates the events and salts tables. The statements
// skip tables that exist, so a database created before migrations adopts
// this migration as it is.
func createEventsTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, eventsTables)
	return err
}
