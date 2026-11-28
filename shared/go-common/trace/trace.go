// Package trace contains dependency-free request correlation helpers intended
// for use by gateways and backend services. IDs are labels, not credentials.
package trace

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
)

const (
	SessionHeader = "X-Session-Id"
	TraceHeader   = "X-Trace-Id"
	RequestHeader = "X-Request-Id"
)

type IDs struct {
	SessionID string
	TraceID   string
	RequestID string
}

type contextKey struct{}

// Sanitize returns an ID only if it meets the untrusted-input contract.
func Sanitize(value string) string {
	if len(value) < 8 || len(value) > 64 {
		return ""
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == '-') {
			return ""
		}
	}
	return value
}

// NewID returns a cryptographically random RFC 4122 version 4 UUID.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Without randomness there is no safe way to produce a unique ID.
		panic("trace: cannot generate request ID")
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])
	return string(out[:])
}

// FromHeaders validates untrusted headers. Multiple values are rejected rather
// than choosing one of potentially conflicting values.
func FromHeaders(h http.Header) IDs {
	one := func(key string) string {
		values := h.Values(key)
		if len(values) != 1 {
			return ""
		}
		return Sanitize(values[0])
	}
	ids := IDs{SessionID: one(SessionHeader), TraceID: one(TraceHeader), RequestID: one(RequestHeader)}
	if ids.RequestID == "" {
		ids.RequestID = NewID()
	}
	if ids.TraceID == "" {
		ids.TraceID = ids.RequestID
	}
	return ids
}

func With(ctx context.Context, ids IDs) context.Context {
	return context.WithValue(ctx, contextKey{}, ids)
}
func From(ctx context.Context) IDs {
	if ctx == nil {
		return IDs{}
	}
	ids, _ := ctx.Value(contextKey{}).(IDs)
	return ids
}

// Logger adds correlation attributes to the currently configured default logger.
func Logger(ctx context.Context, service string) *slog.Logger {
	ids := From(ctx)
	return slog.Default().With("service", service, "session_id", ids.SessionID, "trace_id", ids.TraceID, "request_id", ids.RequestID)
}

// Forward replaces any existing correlation headers, including removing a
// stale session ID when the current request has no valid session.
func Forward(ctx context.Context, req *http.Request) {
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	ids := From(ctx)
	for _, pair := range []struct{ key, value string }{
		{SessionHeader, ids.SessionID}, {TraceHeader, ids.TraceID}, {RequestHeader, ids.RequestID},
	} {
		req.Header.Del(pair.key)
		if pair.value != "" {
			req.Header.Set(pair.key, pair.value)
		}
	}
}

// StripInternal removes untrusted identity and tracing metadata. Forwarded
// client IP headers are handled separately by the gateway's trust policy.
func StripInternal(h http.Header) {
	for key := range h {
		k := strings.ToLower(key)
		if k == "forwarded" || k == "x-forwarded-port" || k == "x-forwarded-prefix" || k == "traceparent" || k == "tracestate" || k == "true-client-ip" || k == "cf-connecting-ip" || k == "refreshtoken" || strings.HasPrefix(k, "x-b3-") || strings.HasPrefix(k, "x-internal-") || strings.HasPrefix(k, "x-user-") || strings.HasPrefix(k, "x-auth-") {
			delete(h, key)
		}
	}
}
