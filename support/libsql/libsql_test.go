package libsql

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestOpenValidatesTheURL(t *testing.T) {
	if _, _, err := Driver.Open(db.Config{URL: "http://[::1"}); err == nil {
		t.Error("opened an invalid URL")
	}
	pool, dialect, err := Driver.Open(db.Config{URL: "http://127.0.0.1:1"})
	if err != nil {
		t.Fatalf("connected while opening: %v", err)
	}
	pool.Close()
	if dialect != db.SQLite {
		t.Errorf("dialect = %v", dialect)
	}
}

func TestOpenRemoteAuthToken(t *testing.T) {
	// Stop at the HTTP boundary: the first query must get past URL parsing
	// and send the token as a header, not in the request URL.
	const token = "test+token/with=encoding"
	requests := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		select {
		case requests <- r.Header.Get("Authorization"):
		default:
		}
		http.Error(w, "test database reached", http.StatusForbidden)
	}))
	defer server.Close()

	pool, _, err := Driver.Open(db.Config{URL: server.URL + "?authToken=" + url.QueryEscape(token)})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = pool.ExecContext(ctx, "select 1")
	if err == nil || !strings.Contains(err.Error(), "test database reached") {
		t.Fatalf("expected test server error, got %v", err)
	}
	select {
	case auth := <-requests:
		if auth != "Bearer "+token {
			t.Errorf("Authorization = %q; want %q", auth, "Bearer "+token)
		}
	default:
		t.Fatal("database connection never reached the test server")
	}
}
