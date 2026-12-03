package blocklist

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"go.laravel.com/httpclient"
)

// list is a value parsed from a list that is maintained upstream. It is empty,
// the zero T, until the first refresh; after that a newer version replaces it
// as a whole.
type list[T any] struct {
	name string
	url  string
	// parse must reject incomplete data, as it replaces all that's in use.
	parse func(io.Reader) (T, error)

	v    atomic.Pointer[T]
	etag string // Only used by refresh, which Lists.Refresh serializes.
}

// Load gets the current value. It never blocks.
func (l *list[T]) Load() T {
	if v := l.v.Load(); v != nil {
		return *v
	}
	var empty T
	return empty
}

// maxSize is the largest download accepted, so that a broken upstream can't
// use up the memory. The largest list is half a megabyte.
const maxSize = 16 << 20

// refresh downloads the list and replaces the value, unless it's unchanged:
// the request is conditional, so that costs no download.
//
// The request goes through the application's HTTP client, which tests fake.
// The body is parsed as it comes in rather than read into memory first.
func (l *list[T]) refresh(ctx context.Context) error {
	client := httpclient.UserAgent("GoatCounter (list update)").Timeout(time.Minute)
	if l.etag != "" {
		client = client.Header("If-None-Match", l.etag)
	}
	res, err := client.Stream(ctx, http.MethodGet, l.url)
	if err != nil {
		return fmt.Errorf("blocklist: %s: %w", l.name, err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotModified:
		return nil
	default:
		return fmt.Errorf("blocklist: %s: %s returned %s", l.name, l.url, res.Status)
	}

	v, err := l.parse(&limitReader{r: res.Body, n: maxSize})
	if err != nil {
		return fmt.Errorf("blocklist: %s: %s: %w", l.name, l.url, err)
	}
	l.v.Store(&v)
	l.etag = res.Header.Get("ETag")
	slog.InfoContext(ctx, "blocklist updated", "list", l.name)
	return nil
}

// limitReader is io.LimitReader, but it fails rather than cutting off the
// data at the limit.
type limitReader struct {
	r io.Reader
	n int64
}

var errTooLarge = errors.New("download is too large")

func (l *limitReader) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if l.n -= int64(n); l.n < 0 {
		return 0, errTooLarge
	}
	return n, err
}
