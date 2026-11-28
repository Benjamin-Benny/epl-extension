package footballdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const (
	defaultBaseURL = "https://api.football-data.org/v4"
	// The free tier allows 10 requests per minute; one request every 7s stays under it
	// with headroom, retries included.
	defaultMinInterval = 7 * time.Second
	defaultBaseBackoff = 2 * time.Second
	defaultTimeout     = 20 * time.Second
	maxAttempts        = 3
	maxRetryAfter      = 2 * time.Minute
)

// limiter spaces requests at least interval apart, across all goroutines. A minimum
// spacing is all a 10/min limit needs, so this avoids a dependency on x/time/rate.
type limiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     time.Time
}

func (l *limiter) wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	at := l.next
	if at.Before(now) {
		at = now
	}
	l.next = at.Add(l.interval)
	l.mu.Unlock()
	return sleep(ctx, at.Sub(now))
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// statusError is a non-2xx response.
type statusError struct {
	code       int
	retryAfter time.Duration
}

func (e *statusError) Error() string { return fmt.Sprintf("unexpected status %d", e.code) }

func (e *statusError) retryable() bool {
	return e.code == http.StatusTooManyRequests || e.code >= 500
}

// getJSON GETs path with query and decodes the body into v, retrying 429/5xx and
// transport errors with exponential backoff and jitter.
func (c *Client) getJSON(ctx context.Context, path string, query url.Values, v any) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			if serr := sleep(ctx, c.backoff(attempt, err)); serr != nil {
				return serr
			}
		}
		if werr := c.limiter.wait(ctx); werr != nil {
			return werr
		}
		err = c.do(ctx, u, v)
		if err == nil || !retryable(ctx, err) {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("GET %s: %w", path, err)
	}
	return nil
}

func (c *Client) do(ctx context.Context, u string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Auth-Token", c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body; close error carries nothing useful

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return &statusError{code: resp.StatusCode, retryAfter: retryAfter(resp.Header, time.Now())}
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func retryable(ctx context.Context, err error) bool {
	if ctx.Err() != nil {
		return false
	}
	var se *statusError
	if errors.As(err, &se) {
		return se.retryable()
	}
	var ue *url.Error
	return errors.As(err, &ue) // transport failure (connection reset, timeout, ...)
}

// backoff returns the wait before the given attempt: exponential with jitter, or the
// server's Retry-After if that is longer.
func (c *Client) backoff(attempt int, err error) time.Duration {
	d := c.baseBackoff << (attempt - 2)
	d = d/2 + rand.N(d/2+1) // jitter in [d/2, d]
	var se *statusError
	if errors.As(err, &se) && se.retryAfter > d {
		d = se.retryAfter
	}
	return d
}

// retryAfter is how long the server asks us to wait: Retry-After, or else
// football-data's X-RequestCounter-Reset (seconds until its per-minute counter resets).
func retryAfter(h http.Header, now time.Time) time.Duration {
	if d := parseRetryAfter(h.Get("Retry-After"), now); d > 0 {
		return d
	}
	return parseRetryAfter(h.Get("X-RequestCounter-Reset"), now)
}

// parseRetryAfter reads a Retry-After header (seconds or HTTP date), capped at
// maxRetryAfter. It returns 0 if the header is absent or invalid.
func parseRetryAfter(h string, now time.Time) time.Duration {
	if h == "" {
		return 0
	}
	var d time.Duration
	if secs, err := strconv.Atoi(h); err == nil {
		d = time.Duration(secs) * time.Second
	} else if t, err := http.ParseTime(h); err == nil {
		d = t.Sub(now)
	}
	return min(max(d, 0), maxRetryAfter)
}
