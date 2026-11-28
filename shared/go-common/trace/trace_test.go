package trace

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

func TestIDsFromHeaders(t *testing.T) {
	valid := "12345678-abcd-EFGH_1234"
	for _, invalid := range []string{"", "short", strings.Repeat("x", 65), "12345678\nInjected: yes", "bad.value", "ümlaut123"} {
		h := http.Header{http.CanonicalHeaderKey(RequestHeader): {invalid}, http.CanonicalHeaderKey(TraceHeader): {invalid}, http.CanonicalHeaderKey(SessionHeader): {invalid}}
		ids := FromHeaders(h)
		if Sanitize(ids.RequestID) != ids.RequestID || len(ids.RequestID) != 36 || ids.TraceID != ids.RequestID || ids.SessionID != "" {
			t.Fatalf("invalid headers produced invalid IDs: %+v", ids)
		}
	}
	h := http.Header{}
	for _, k := range []string{RequestHeader, TraceHeader, SessionHeader} {
		h.Set(k, valid)
	}
	ids := FromHeaders(h)
	if ids != (IDs{valid, valid, valid}) {
		t.Fatalf("got %+v", ids)
	}
	h.Add(RequestHeader, "different-valid-id")
	if FromHeaders(h).RequestID == valid {
		t.Fatal("ambiguous request ID accepted")
	}
}

func TestForwardAndStrip(t *testing.T) {
	ctx := With(context.Background(), IDs{TraceID: "trace-123", RequestID: "request-123"})
	req, _ := http.NewRequest(http.MethodGet, "http://example.test/", nil)
	for _, k := range []string{SessionHeader, TraceHeader, RequestHeader, "Forwarded", "X-B3-TraceId", "X-User-Role", "RefreshToken"} {
		req.Header.Set(k, "untrusted-value")
	}
	StripInternal(req.Header)
	Forward(ctx, req)
	if req.Header.Get(SessionHeader) != "" || req.Header.Get(TraceHeader) != "trace-123" || req.Header.Get(RequestHeader) != "request-123" {
		t.Fatal(req.Header)
	}
	for _, k := range []string{"Forwarded", "X-B3-TraceId", "X-User-Role", "RefreshToken"} {
		if req.Header.Get(k) != "" {
			t.Fatal(k)
		}
	}
}

func TestNewIDAndLogger(t *testing.T) {
	first, second := NewID(), NewID()
	if first == second || len(first) != 36 || first[14] != '4' || !strings.ContainsRune("89ab", rune(first[19])) || Sanitize(first) != first {
		t.Fatalf("invalid UUIDs: %q %q", first, second)
	}
	var out bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	ctx := With(context.Background(), IDs{SessionID: "session-123", TraceID: "trace-123", RequestID: "request-123"})
	Logger(ctx, "gateway").Info("request")
	var record map[string]any
	if err := json.Unmarshal(out.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"service": "gateway", "session_id": "session-123", "trace_id": "trace-123", "request_id": "request-123"} {
		if record[key] != want {
			t.Fatalf("%s: got %v, want %s", key, record[key], want)
		}
	}
}

func TestForwardNilHeader(t *testing.T) {
	req := &http.Request{}
	Forward(With(context.Background(), IDs{RequestID: "request-123", TraceID: "trace-123"}), req)
	if req.Header.Get(RequestHeader) != "request-123" {
		t.Fatal(req.Header)
	}
}
