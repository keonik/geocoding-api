package middleware

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

// The upload progress stream commits with WriteHeader and flushes through a
// ResponseController while a Before hook (session headers) is registered.
func TestFlushedStreamKeepsBeforeHeadersOnTheWire(t *testing.T) {
	calls := 0
	e := echo.New()
	e.GET("/stream", func(c *echo.Context) error {
		echoResponse(c).Before(func() {
			calls++
			c.Response().Header().Set("X-Session-Billed", "1")
		})
		c.Response().Header().Set("Content-Type", "text/event-stream")
		c.Response().WriteHeader(http.StatusOK)
		for _, ev := range []string{"one", "two"} {
			if _, err := c.Response().Write([]byte("data: " + ev + "\n\n")); err != nil {
				return err
			}
			if err := http.NewResponseController(c.Response()).Flush(); err != nil {
				return err
			}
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

	var events []string
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		if line := sc.Text(); strings.HasPrefix(line, "data: ") {
			events = append(events, strings.TrimPrefix(line, "data: "))
		}
	}
	if strings.Join(events, ",") != "one,two" {
		t.Errorf("events = %v, want [one two]", events)
	}
	if calls != 1 {
		t.Errorf("Before ran %d times, want 1", calls)
	}
}
