// Package libsql connects to a remote libSQL server, such as Turso or sqld,
// as a Laravel database driver. Register [Driver] beside the SQLite driver:
//
//	Drivers: []db.Driver{sqlite.Driver, libsql.Driver}
//
// It handles libsql://, http://, and https:// URLs, and takes the token in the
// URL, as in libsql://example.turso.io?authToken=TOKEN. libSQL speaks SQLite's
// SQL, so queries, the schema builder, and migrations use the SQLite dialect.
package libsql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"

	"github.com/tursodatabase/libsql-client-go/libsql"
	"go.laravel.com/db"
)

// Driver is the [db.Driver] for remote libSQL databases.
var Driver db.Driver = remote{}

type remote struct{}

func (remote) Schemes() []string { return []string{"libsql", "http", "https"} }

// Open validates the URL without connecting. Remote Hrana streams expire after
// a short period of inactivity, so the pool keeps no idle connections; the
// HTTP transport still reuses its own connections. Connections retry their
// first request while a hibernated database wakes up; see [conn].
func (remote) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	// libsql.NewConnector refuses the token in the URL, while its database/sql
	// driver reads it from there, so connect through the driver. Its HTTP
	// connections connect lazily, so opening one only checks the URL.
	conn, err := libsql.Driver{}.Open(cfg.URL)
	if err != nil {
		return nil, 0, err
	}
	conn.Close()
	pool := sql.OpenDB(cfg.WrapConnector(urlConnector{url: cfg.URL}))
	cfg.Apply(pool)
	pool.SetMaxIdleConns(0)
	return pool, db.SQLite, nil
}

func (remote) Code(error) string { return "" }

func (remote) Failure(err error) db.Failure {
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "unique constraint"):
		return db.UniqueViolation
	case strings.Contains(msg, "foreign key constraint"):
		return db.ForeignKeyViolation
	case strings.Contains(msg, "check constraint"):
		return db.CheckViolation
	case strings.Contains(msg, "database is locked"):
		return db.LockTimeout
	}
	return db.OtherFailure
}

type urlConnector struct{ url string }

func (c urlConnector) Connect(context.Context) (driver.Conn, error) {
	inner, err := openInner(c.url)
	if err != nil {
		return nil, err
	}
	return &conn{url: c.url, inner: inner}, nil
}

func (urlConnector) Driver() driver.Driver { return libsql.Driver{} }
