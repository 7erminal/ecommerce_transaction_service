package api

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/msys/go-common/trace"
	"transaction_service/internal/observability"
)

func requestContext() context.Context {
	return trace.With(context.Background(), trace.IDs{RequestID: "request-123", TraceID: "trace-12345", SessionID: "session-123"})
}
func TestForwardAllowlistAndRedirects(t *testing.T) {
	var log bytes.Buffer
	_ = observability.ConfigureLogging(&log, "DEBUG")
	t.Cleanup(func() { _ = observability.ConfigureLogging(os.Stdout, "INFO") })
	var internalCalls, externalCalls atomic.Int32
	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		externalCalls.Add(1)
		for _, h := range []string{trace.RequestHeader, trace.TraceHeader, trace.SessionHeader} {
			if r.Header.Get(h) != "" {
				t.Errorf("tracing leaked externally: %s", h)
			}
		}
		_, _ = w.Write([]byte("secret-response-phone"))
	}))
	defer external.Close()
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		internalCalls.Add(1)
		want := trace.From(requestContext())
		if r.Header.Get(trace.RequestHeader) != want.RequestID || r.Header.Get(trace.TraceHeader) != want.TraceID || r.Header.Get(trace.SessionHeader) != want.SessionID {
			t.Error("IDs changed", r.Header)
		}
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, external.URL+"/target?token=secret-query", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer internal.Close()
	t.Setenv("INTERNAL_TRACE_HOSTS", strings.TrimPrefix(internal.URL, "http://"))
	for _, target := range []string{internal.URL + "/normal", internal.URL + "/redirect", external.URL + "/direct?token=secret-query"} {
		c := Client{Request: NewRequest(target, "", GET), Type_: "params"}
		for _, h := range []string{trace.RequestHeader, trace.TraceHeader, trace.SessionHeader} {
			c.Request.HeaderField[h] = "stale-untrusted"
		}
		c.Request.HeaderField["Authorization"] = "secret-token"
		c.Request.HeaderField["Cookie"] = "secret-cookie"
		res, err := c.SendRequest(requestContext())
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(res.Body)
		_ = res.Body.Close()
	}
	if internalCalls.Load() != 2 || externalCalls.Load() != 2 {
		t.Fatal(internalCalls.Load(), externalCalls.Load())
	}
	if strings.Contains(log.String(), "secret") || strings.Contains(log.String(), "stale") {
		t.Fatal(log.String())
	}
}

func TestOutboundCancellationAndTimeout(t *testing.T) {
	// Reads must not run after cancellation; mutations must still arrive exactly once.
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); _, _ = w.Write([]byte("ok")) }))
	defer server.Close()
	t.Setenv("INTERNAL_TRACE_HOSTS", strings.TrimPrefix(server.URL, "http://"))
	t.Setenv("OUTBOUND_TIMEOUT", "1s")
	ctx, cancel := context.WithCancel(requestContext())
	cancel()
	read := Client{Request: NewRequest(server.URL, "/read", GET)}
	if res, err := read.SendRequest(ctx); err == nil {
		res.Body.Close()
		t.Fatal("read ignored cancellation")
	}
	write := Client{Request: NewRequest(server.URL, "/change", POST), Type_: "body"}
	write.Request.Params["secret-body"] = "secret-value"
	write.Request.InterfaceParams = nil
	res, err := write.SendRequest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if calls.Load() != 1 {
		t.Fatal("mutation was retried, or cancelled", calls.Load())
	}
	// Non-cancelled hung provider calls are still bounded, even for writes.
	t.Setenv("OUTBOUND_TIMEOUT", "30ms")
	blocking := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer blocking.Close()
	slow := Client{Request: NewRequest(blocking.URL, "", PUT)}
	start := time.Now()
	if res, err := slow.SendRequest(ctx); err == nil {
		res.Body.Close()
		t.Fatal("timeout not applied")
	}
	if time.Since(start) > time.Second {
		t.Fatal("timeout unbounded")
	}
}

func TestAllowlistExactAuthoritiesAndStaleSession(t *testing.T) {
	for _, bad := range []string{"*.example.test:80", "example.test", "user:pass@example.test:80", "example.test:80/path", "example.test:80?x=1"} {
		if len(parseHosts(bad)) != 0 {
			t.Fatal("unsafe allowlist", bad)
		}
	}
	allowed := parseHosts("EXAMPLE.test:80, example.test:443")
	if !allowed["example.test:80"] || allowed["evil-example.test:80"] {
		t.Fatal(allowed)
	}
	ctx := trace.With(context.Background(), trace.IDs{RequestID: "request-123", TraceID: "trace-12345"})
	transport := &traceTransport{ctx: ctx, allowed: map[string]bool{"example.test:80": true}, base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get(trace.SessionHeader) != "" || r.Header.Get(trace.RequestHeader) != "request-123" {
			t.Fatal(r.Header)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("")), Header: http.Header{}}, nil
	})}
	req, _ := http.NewRequest("GET", "http://example.test/", nil)
	req.Header.Set(trace.SessionHeader, "old-session")
	res, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
