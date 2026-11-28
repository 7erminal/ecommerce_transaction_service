package observability

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
	"github.com/msys/go-common/trace"
)

// BeforeRouter is also called by the outer chain: Beego can serve static files,
// reject methods, or exit before BeforeRouter. It is idempotent per request.
func BeforeRouter(c *beecontext.Context) {
	ids := trace.From(c.Request.Context())
	if ids.RequestID == "" {
		// Direct provider callbacks are untrusted. The shared helper validates all
		// supplied values (including duplicate values) just as it does gateway IDs.
		if strings.HasPrefix(c.Request.URL.Path, "/v2/callback/") {
			ids = trace.FromHeaders(http.Header{})
		} else {
			ids = trace.FromHeaders(c.Request.Header)
		}
		c.Request = c.Request.WithContext(trace.With(c.Request.Context(), ids))
	}
	c.Output.Header(trace.RequestHeader, ids.RequestID)
	c.Output.Header(trace.TraceHeader, ids.TraceID)
}

func Install(cfg *beego.Config, routes *beego.ControllerRegister) {
	cfg.Log.AccessLogs = false
	cfg.RecoverPanic = true
	cfg.RecoverFunc = Recover
	routes.InsertFilterChain("/*", Chain)
	routes.InsertFilter("/*", beego.BeforeRouter, BeforeRouter)
}

// Chain is write-through: it never buffers, rewrites or reparses legacy bodies.
func Chain(next beego.FilterFunc) beego.FilterFunc {
	return func(c *beecontext.Context) {
		start := time.Now()
		BeforeRouter(c)
		w := &countingWriter{ResponseWriter: c.ResponseWriter.ResponseWriter}
		c.ResponseWriter.ResponseWriter = w
		defer func() {
			if v := recover(); v != nil && v != beego.ErrAbort {
				panicResponse(c, w)
			}
			status := w.status
			if status == 0 {
				status = http.StatusOK
			}
			route, _ := c.Input.GetData("RouterPattern").(string)
			// Do not log dynamic path segments (e.g. usernames) or unrecognised paths.
			// The matched template represents path without query values safely.
			path := route
			if path == "" {
				path = "[unmatched-or-static]"
			}
			accessLogger(c.Request.Context()).Info("access", "method", safeMethod(c.Request.Method), "path", path, "route", route, "status", status, "duration_ms", float64(time.Since(start).Microseconds())/1000, "bytes", w.bytes)
		}()
		next(c)
	}
}

func safeMethod(method string) string {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return method
	}
	return "OTHER"
}

// Recover replaces Beego's diagnostic renderer. ErrAbort is normal flow control.
func Recover(c *beecontext.Context, cfg *beego.Config) {
	if v := recover(); v != nil && v != beego.ErrAbort {
		// CustomAbort with a registered numeric error page is legacy control flow,
		// not a crashed handler. Preserve its status/body without logging panic text.
		if code, ok := v.(string); ok && cfg.EnableErrorsShow {
			status, err := strconv.Atoi(code)
			if _, registered := beego.ErrorMaps[code]; registered && err == nil && status >= 100 && status <= 599 && c.Output.Status == status {
				beego.Exception(uint64(status), c)
				return
			}
		}
		w, _ := c.ResponseWriter.ResponseWriter.(*countingWriter)
		panicResponse(c, w)
	}
}
func panicResponse(c *beecontext.Context, w *countingWriter) {
	Logger(c.Request.Context()).Error("request_panic", "stack", Stack())
	if w != nil && w.status != 0 {
		// HTTP cannot replace an already committed response without buffering every
		// legacy response. Preserve committed bytes/status; report the panic only.
		return
	}
	c.Output.Status = 0
	c.ResponseWriter.Status = 0
	c.ResponseWriter.Started = false
	c.ResponseWriter.Header().Del("Content-Length")
	c.ResponseWriter.Header().Del("Content-Encoding")
	RespondError(c, http.StatusInternalServerError, "internal_error", "Internal server error")
}

// RespondError is only for new errors and panic recovery, never legacy paths.
func RespondError(c *beecontext.Context, status int, code, message string) {
	BeforeRouter(c)
	c.ResponseWriter.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.ResponseWriter.WriteHeader(status)
	_ = json.NewEncoder(c.ResponseWriter).Encode(map[string]any{"error": map[string]string{"code": code, "message": message, "request_id": trace.From(c.Request.Context()).RequestID}})
}

type countingWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *countingWriter) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	// Informational headers do not commit the final response.
	if code >= 100 && code < 200 && code != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *countingWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	// Let the underlying writer sniff Content-Type, exactly as before wrapping.
	n, err := w.ResponseWriter.Write(p)
	w.bytes += int64(n)
	return n, err
}
func (w *countingWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *countingWriter) Flush() {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
func (w *countingWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("hijacking unsupported")
	}
	return h.Hijack()
}
func (w *countingWriter) Push(target string, opts *http.PushOptions) error {
	if p, ok := w.ResponseWriter.(http.Pusher); ok {
		return p.Push(target, opts)
	}
	return http.ErrNotSupported
}
func (w *countingWriter) CloseNotify() <-chan bool {
	if n, ok := w.ResponseWriter.(http.CloseNotifier); ok {
		return n.CloseNotify()
	}
	return make(chan bool)
}

// LegacyBody is opt-in and object-only. It never changes scalar/array/null
// shapes, and never overwrites a field already supplied by business code.
func LegacyBody(value any, requestID string, enabled bool) any {
	if !enabled {
		return value
	}
	data, err := json.Marshal(value)
	if err != nil || !strings.HasPrefix(strings.TrimSpace(string(data)), "{") {
		return value
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(data, &object) != nil {
		return value
	}
	if _, exists := object["trace_request_id"]; !exists {
		object["trace_request_id"], _ = json.Marshal(requestID)
	}
	return object
}
