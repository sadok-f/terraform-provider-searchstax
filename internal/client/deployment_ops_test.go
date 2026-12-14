package client

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type restartTestTransport func(*http.Request) (*http.Response, error)

func (f restartTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRollingRestartWaitTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{5 * time.Millisecond, 20 * time.Millisecond} {
		t.Run(timeout.String(), func(t *testing.T) {
			healthRequests := 0
			c := &Client{
				HostURL: "https://searchstax.test",
				HTTPClient: &http.Client{Transport: restartTestTransport(func(req *http.Request) (*http.Response, error) {
					body := `{"message":"Restart queued"}`
					if req.Method == http.MethodGet {
						healthRequests++
						body = `{"status":"Restarting"}`
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
				})},
			}

			start := time.Now()
			_, err := c.RollingRestart("account", "ss123", RollingRestartRequest{Solr: true}, timeout)
			elapsed := time.Since(start)
			if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("timed out after %s", timeout)) {
				t.Fatalf("expected configured timeout %s, got %v", timeout, err)
			}
			if elapsed < timeout || elapsed > time.Second {
				t.Fatalf("waited %s for timeout %s", elapsed, timeout)
			}
			if healthRequests < 3 {
				t.Fatalf("expected health polling through recovery phase, got %d requests", healthRequests)
			}
		})
	}
}

func TestRollingRestartRecovers(t *testing.T) {
	healthRequests := 0
	c := &Client{
		HostURL: "https://searchstax.test",
		HTTPClient: &http.Client{Transport: restartTestTransport(func(req *http.Request) (*http.Response, error) {
			body := `{"message":"Restart queued"}`
			if req.Method == http.MethodGet {
				healthRequests++
				body = `{"status":"Restarting"}`
				if healthRequests > 1 {
					body = `{"status":"OK"}`
				}
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		})},
	}
	out, err := c.RollingRestart("account", "ss123", RollingRestartRequest{Solr: true}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if out.Message != "Restart queued" || healthRequests != 2 {
		t.Fatalf("unexpected result: response=%+v, health requests=%d", out, healthRequests)
	}
}
