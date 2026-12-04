package libsql

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
)

const okPipeline = `{"baton":"b","base_url":null,"results":[{"type":"ok","response":{"type":"execute","result":{"cols":[],"rows":[],"affected_row_count":0,"last_insert_rowid":null}}}]}`

// sleepyServer answers the first n requests with the error Bunny returns
// while a hibernated database wakes up, and later requests with that error
// too when fail reports true for them, or with a successful result.
func sleepyServer(t *testing.T, n int32, fail func(i int32) bool) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	wakeDelay, maxDelay = time.Millisecond, 4*time.Millisecond
	t.Cleanup(func() { wakeDelay, maxDelay = 250*time.Millisecond, 2*time.Second })
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := requests.Add(1)
		if i <= n || (fail != nil && fail(i)) {
			http.Error(w, `{"error":"An issue happened"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(okPipeline))
	}))
	t.Cleanup(server.Close)
	return server, &requests
}

func TestRetriesWhileTheDatabaseWakes(t *testing.T) {
	server, requests := sleepyServer(t, 3, nil)
	pool, _, err := Driver.Open(db.Config{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.ExecContext(context.Background(), "select 1"); err != nil {
		t.Fatalf("exec: %v", err)
	}
	if got := requests.Load(); got != 4 {
		t.Errorf("requests = %d; want 4", got)
	}
	rows, err := pool.QueryContext(context.Background(), "select 1")
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	rows.Close()
}

func TestGivesUpAfterTheWakeTimeout(t *testing.T) {
	server, _ := sleepyServer(t, 1<<30, nil)
	wakeTimeout = 20 * time.Millisecond
	defer func() { wakeTimeout = 15 * time.Second }()
	pool, _, err := Driver.Open(db.Config{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	start := time.Now()
	_, err = pool.ExecContext(context.Background(), "select 1")
	if err == nil || !strings.Contains(err.Error(), "error code 500") {
		t.Fatalf("expected server error, got %v", err)
	}
	if time.Since(start) > time.Second {
		t.Errorf("took %v", time.Since(start))
	}
}

func TestStopsRetryingWhenTheContextEnds(t *testing.T) {
	server, _ := sleepyServer(t, 1<<30, nil)
	wakeDelay = time.Hour
	pool, _, err := Driver.Open(db.Config{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := pool.ExecContext(ctx, "select 1"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDoesNotRetryInsideATransaction(t *testing.T) {
	// BEGIN succeeds, then the database fails: the transaction's stream is
	// gone, so retrying the statement would run it outside the transaction.
	server, requests := sleepyServer(t, 0, func(i int32) bool { return i == 2 })
	pool, _, err := Driver.Open(db.Config{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx, err := pool.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("select 1"); err == nil {
		t.Fatal("expected the server error")
	}
	tx.Rollback()
	if got := requests.Load(); got < 2 || got > 3 {
		t.Errorf("requests = %d; want 2 or 3 (with rollback)", got)
	}
}

func TestDoesNotRetryOtherErrors(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer server.Close()
	pool, _, err := Driver.Open(db.Config{URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pool.ExecContext(context.Background(), "select 1")
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d; want 1", got)
	}
}
