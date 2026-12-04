package libsql

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"regexp"
	"time"

	"github.com/tursodatabase/libsql-client-go/libsql"
)

// Serverless libSQL hosts such as Bunny hibernate idle databases and answer
// with server errors while one wakes up, so a connection retries its first
// request with backoff for up to wakeTimeout. Once a request has succeeded the
// database is awake and the stream may hold transaction state, so later
// failures are returned at once.
var (
	wakeTimeout = 15 * time.Second
	wakeDelay   = 250 * time.Millisecond
	maxDelay    = 2 * time.Second
)

// innerConn is the set of interfaces the libSQL HTTP connection implements.
type innerConn interface {
	driver.Conn
	driver.ConnPrepareContext
	driver.ConnBeginTx
	driver.ExecerContext
	driver.QueryerContext
	PingContext(ctx context.Context) error
	driver.SessionResetter
}

// conn wraps a libSQL HTTP connection to retry requests while the database
// wakes up. Rows are read in full before a query returns, so a retried query
// never repeats rows the caller already saw.
type conn struct {
	url   string
	inner innerConn
	// used is set once a request succeeded on inner's current stream.
	used bool
	// broken is set when inner's stream was closed by a failed request.
	broken bool
}

var serverError = regexp.MustCompile(`error code 5\d\d\b`)

// waking reports whether err looks like the database is not ready yet: an
// HTTP 5xx answer or a refused connection. Neither ran the statement.
func waking(err error) bool {
	if serverError.MatchString(err.Error()) {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

func (c *conn) do(ctx context.Context, fn func(innerConn) error) error {
	deadline := time.Now().Add(wakeTimeout)
	delay := wakeDelay
	for {
		if c.broken {
			if err := c.reopen(); err != nil {
				return err
			}
		}
		err := fn(c.inner)
		if err == nil {
			c.used = true
			return nil
		}
		if c.used || !waking(err) {
			return err
		}
		c.broken = true
		if time.Now().Add(delay).After(deadline) {
			return err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return err
		case <-timer.C:
		}
		delay = min(delay*2, maxDelay)
	}
}

func (c *conn) reopen() error {
	c.inner.Close()
	inner, err := openInner(c.url)
	if err != nil {
		return err
	}
	c.inner, c.broken, c.used = inner, false, false
	return nil
}

func openInner(url string) (innerConn, error) {
	c, err := libsql.Driver{}.Open(url)
	if err != nil {
		return nil, err
	}
	inner, ok := c.(innerConn)
	if !ok {
		c.Close()
		return nil, fmt.Errorf("libsql: unexpected connection type %T", c)
	}
	return inner, nil
}

func (c *conn) Close() error { return c.inner.Close() }

func (c *conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

// PrepareContext only parses the query, so the statement runs through c and
// is retried like any other request.
func (c *conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	s, err := c.inner.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	return &stmt{conn: c, query: query, numInput: s.NumInput()}, nil
}

func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *conn) BeginTx(ctx context.Context, opts driver.TxOptions) (tx driver.Tx, err error) {
	err = c.do(ctx, func(inner innerConn) (err error) {
		tx, err = inner.BeginTx(ctx, opts)
		return err
	})
	return tx, err
}

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (res driver.Result, err error) {
	err = c.do(ctx, func(inner innerConn) (err error) {
		res, err = inner.ExecContext(ctx, query, args)
		return err
	})
	return res, err
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (rows driver.Rows, err error) {
	err = c.do(ctx, func(inner innerConn) (err error) {
		rows, err = inner.QueryContext(ctx, query, args)
		return err
	})
	return rows, err
}

func (c *conn) Ping(ctx context.Context) error {
	return c.do(ctx, func(inner innerConn) error { return inner.PingContext(ctx) })
}

// ResetSession closes the stream, so the next request starts a fresh one
// that may be retried again.
func (c *conn) ResetSession(ctx context.Context) error {
	if c.broken {
		return c.reopen()
	}
	c.used = false
	return c.inner.ResetSession(ctx)
}

type stmt struct {
	conn     *conn
	query    string
	numInput int
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return s.numInput }

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), named(args))
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), named(args))
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return s.conn.ExecContext(ctx, s.query, args)
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	return s.conn.QueryContext(ctx, s.query, args)
}

func named(args []driver.Value) []driver.NamedValue {
	out := make([]driver.NamedValue, len(args))
	for i, v := range args {
		out[i] = driver.NamedValue{Ordinal: i + 1, Value: v}
	}
	return out
}
