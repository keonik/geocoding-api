package middleware

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
)

// Each case blocks the handler until the client has seen what was flushed, so
// a Flush that does nothing fails by timeout instead of passing at close.
func waitFor(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(3 * time.Second):
		t.Errorf("handler never saw %s: the flush did not reach the client", what)
	}
}

func ack(ch chan<- struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// The upload progress stream: WriteHeader, then Write and Flush per event,
// with a Before hook (session headers) registered.
func TestFlushedEventsReachTheClientBeforeTheHandlerContinues(t *testing.T) {
	calls := 0
	seen := make(chan struct{}, 1)
	e := echo.New()
	e.GET("/stream", func(c *echo.Context) error {
		echoResponse(c).Before(func() {
			calls++
			c.Response().Header().Set("X-Session-Billed", "1")
		})
		c.Response().Header().Set("Content-Type", "text/event-stream")
		c.Response().WriteHeader(http.StatusOK)
		rc := http.NewResponseController(c.Response())
		for _, ev := range []string{"one", "two"} {
			if _, err := c.Response().Write([]byte("data: " + ev + "\n\n")); err != nil {
				return err
			}
			if err := rc.Flush(); err != nil {
				return err
			}
			waitFor(t, seen, "the client read of "+ev)
		}
		return nil
	})

	srv := httptest.NewServer(e)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/stream")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := resp.Header.Get("X-Session-Billed"); got != "1" {
		t.Errorf("X-Session-Billed = %q, want 1", got)
	}
	if got := resp.Header.Get("Content-Type"); got != "text/event-stream" {
		t.Errorf("Content-Type = %q", got)
	}

	sc := bufio.NewScanner(resp.Body)
	for _, want := range []string{"data: one", "data: two"} {
		if !sc.Scan() {
			t.Fatalf("stream ended before %q: %v", want, sc.Err())
		}
		if got := sc.Text(); got != want {
			t.Fatalf("event = %q, want %q", got, want)
		}
		sc.Scan() // blank line closing the event
		ack(seen)
	}
	if calls != 1 {
		t.Errorf("Before ran %d times, want 1", calls)
	}
}

// Flushing from inside a Before hook commits the headers once and does not
// run the hook again.
func TestFlushInsideBeforeCommitsHeadersOnce(t *testing.T) {
	calls := 0
	seen := make(chan struct{}, 1)
	e := echo.New()
	e.GET("/early", func(c *echo.Context) error {
		echoResponse(c).Before(func() {
			calls++
			c.Response().Header().Set("X-Session-Billed", "1")
			_ = http.NewResponseController(c.Response()).Flush()
		})
		if _, err := c.Response().Write([]byte("body")); err != nil {
			return err
		}
		waitFor(t, seen, "the response headers")
		return nil
	})

	srv := httptest.NewServer(e)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/early")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	ack(seen)

	if got := resp.Header.Get("X-Session-Billed"); got != "1" {
		t.Errorf("X-Session-Billed = %q, want 1", got)
	}
	if calls != 1 {
		t.Errorf("Before ran %d times, want 1", calls)
	}
}
