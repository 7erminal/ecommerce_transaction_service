package observability

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/filter/cors"
	"github.com/msys/go-common/trace"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	b := new(bytes.Buffer)
	if err := ConfigureLogging(b, "DEBUG"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ConfigureLogging(os.Stdout, "INFO") })
	return b
}
func records(t *testing.T, b *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(b.Bytes()), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var r map[string]any
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatalf("non-JSON log %q: %v", line, err)
		}
		for _, key := range []string{"service", "session_id", "trace_id", "request_id"} {
			if _, ok := r[key]; !ok {
				t.Fatalf("missing %s: %v", key, r)
			}
		}
		out = append(out, r)
	}
	return out
}
func testRouter(wrapped bool) *beego.ControllerRegister {
	cfg := *beego.BConfig
	cfg.RunMode = "dev"
	cfg.CopyRequestBody = true
	cfg.Log.AccessLogs = false
	cfg.WebConfig.StaticDir = map[string]string{}
	r := beego.NewControllerRegisterWithCfg(&cfg)
	if wrapped {
		Install(&cfg, r)
	}
	r.InsertFilter("/*", beego.BeforeRouter, cors.Allow(&cors.Options{AllowOrigins: []string{"http://localhost:3000"}, AllowMethods: []string{"GET", "POST"}, AllowHeaders: []string{"Origin", "Content-Type", "X-Requested-With"}, ExposeHeaders: []string{"Content-Length"}, AllowCredentials: true}))
	r.InsertFilter("/early", beego.BeforeRouter, func(c *beecontext.Context) {
		c.Output.Header("X-Legacy", "early")
		c.Output.SetStatus(202)
		_ = c.Output.Body([]byte("early"))
	})
	r.Get("/success", func(c *beecontext.Context) { c.Output.Header("X-Legacy", "yes"); _ = c.Output.Body([]byte("ok")) })
	r.Get("/error", func(c *beecontext.Context) {
		c.Output.SetStatus(409)
		c.Output.Header("Content-Type", "application/json")
		_ = c.Output.Body([]byte(`{"error":"legacy conflict"}`))
	})
	r.Get("/panic", func(c *beecontext.Context) { panic("secret-body-token") })
	r.Get("/abort", func(c *beecontext.Context) {
		c.Output.SetStatus(204)
		c.ResponseWriter.WriteHeader(204)
		panic(beego.ErrAbort)
	})
	r.Get("/mapped-abort", func(c *beecontext.Context) { controller := &beego.Controller{Ctx: c}; controller.Abort("404") })
	r.Get("/committed-panic", func(c *beecontext.Context) {
		c.ResponseWriter.WriteHeader(202)
		_, _ = c.ResponseWriter.Write([]byte("committed"))
		panic("secret-after-write")
	})
	r.Init()
	return r
}

func TestHeaderContract(t *testing.T) {
	b := capture(t)
	r := testRouter(true)
	tests := []struct {
		name   string
		values []string
		valid  bool
	}{
		{"valid", []string{"Abc_1234-X"}, true}, {"min", []string{"12345678"}, true}, {"max", []string{strings.Repeat("a", 64)}, true},
		{"missing", nil, false}, {"short", []string{"short"}, false}, {"long", []string{strings.Repeat("a", 65)}, false},
		{"newline", []string{"abc12345\r\nInjected: secret"}, false}, {"comma", []string{"abc12345,other123"}, false}, {"unicode", []string{"abcdé12345"}, false},
		{"duplicate", []string{"valid123", "other123"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b.Reset()
			req := httptest.NewRequest("GET", "/success?password=secret-query", nil)
			for _, key := range []string{trace.RequestHeader, trace.TraceHeader, trace.SessionHeader} {
				for _, v := range tt.values {
					req.Header.Add(key, v)
				}
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			id, tid := w.Header().Get(trace.RequestHeader), w.Header().Get(trace.TraceHeader)
			if id == "" || trace.Sanitize(id) != id || tid == "" {
				t.Fatalf("missing/invalid IDs: %v", w.Header())
			}
			lines := records(t, b)
			if len(lines) != 1 || lines[0]["msg"] != "access" {
				t.Fatalf("not one access line: %s", b.String())
			}
			if lines[0]["request_id"] != id || lines[0]["trace_id"] != tid {
				t.Fatal(lines)
			}
			if tt.valid {
				if id != tt.values[0] || tid != id || lines[0]["session_id"] != id {
					t.Fatal(lines)
				}
			} else {
				if tid != id || lines[0]["session_id"] != "" {
					t.Fatal(lines)
				}
			}
			if strings.Contains(b.String(), "secret") || strings.Contains(b.String(), "Injected") {
				t.Fatalf("sensitive log: %s", b.String())
			}
		})
	}
	// A valid trace ID is retained even when a new request ID is necessary.
	req := httptest.NewRequest("GET", "/success", nil)
	req.Header.Set(trace.TraceHeader, "trace-separate")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Header().Get(trace.TraceHeader) != "trace-separate" || w.Header().Get(trace.RequestHeader) == "trace-separate" {
		t.Fatal(w.Header())
	}
}

func TestLifecycleCompatibility(t *testing.T) {
	b := capture(t)
	// Static serving uses Beego's global static configuration, not the register's cfg.
	old := beego.BConfig.WebConfig.StaticDir
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("static bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	beego.BConfig.WebConfig.StaticDir = map[string]string{"/assets": dir}
	t.Cleanup(func() { beego.BConfig.WebConfig.StaticDir = old })
	plain, wrapped := testRouter(false), testRouter(true)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/"}, {"CUSTOM", "/success"}, {"GET", "/success"}, {"GET", "/error"}, {"GET", "/not-found?token=secret-query"}, {"OPTIONS", "/success"}, {"GET", "/assets/file.txt"}, {"GET", "/early"}, {"GET", "/abort"}, {"GET", "/mapped-abort"},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			makeRequest := func() *http.Request {
				q := httptest.NewRequest(tc.method, tc.path, nil)
				q.Header.Set("Origin", "http://localhost:3000")
				q.Header.Set("Access-Control-Request-Method", "POST")
				return q
			}
			before, after := httptest.NewRecorder(), httptest.NewRecorder()
			plain.ServeHTTP(before, makeRequest())
			b.Reset()
			wrapped.ServeHTTP(after, makeRequest())
			if before.Code != after.Code || before.Body.String() != after.Body.String() {
				t.Fatalf("response changed: %d %q -> %d %q", before.Code, before.Body.String(), after.Code, after.Body.String())
			}
			a, z := before.Result().Header, after.Result().Header.Clone()
			z.Del(trace.RequestHeader)
			z.Del(trace.TraceHeader)
			aj, _ := json.Marshal(a)
			zj, _ := json.Marshal(z)
			if string(aj) != string(zj) {
				t.Fatalf("legacy headers changed: %s -> %s", aj, zj)
			}
			if after.Header().Get(trace.RequestHeader) == "" || after.Header().Get(trace.TraceHeader) == "" {
				t.Fatal(after.Header())
			}
			lines := records(t, b)
			if len(lines) != 1 || lines[0]["msg"] != "access" || lines[0]["status"] != float64(after.Code) || lines[0]["bytes"] != float64(after.Body.Len()) {
				t.Fatalf("access mismatch: %s", b.String())
			}
		})
	}
}

func TestPanicAndCommittedPanic(t *testing.T) {
	b := capture(t)
	r := testRouter(true)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/panic?token=secret-query", nil))
	if w.Code != 500 {
		t.Fatal(w.Code, w.Body.String())
	}
	var body struct {
		Error struct {
			Code, Message string
			RequestID     string `json:"request_id"`
		}
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "internal_error" || body.Error.RequestID != w.Header().Get(trace.RequestHeader) || w.Header().Get(trace.TraceHeader) == "" {
		t.Fatal(w.Body.String(), w.Header())
	}
	lines := records(t, b)
	if len(lines) != 2 || lines[0]["msg"] != "request_panic" || lines[1]["msg"] != "access" || lines[0]["stack"] == "" {
		t.Fatal(b.String())
	}
	if strings.Contains(w.Body.String(), "stack") || strings.Contains(b.String(), "secret") {
		t.Fatal(w.Body.String(), b.String())
	}
	b.Reset()
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/committed-panic", nil))
	if w.Code != 202 || w.Body.String() != "committed" {
		t.Fatal(w.Code, w.Body.String())
	}
	if len(records(t, b)) != 2 {
		t.Fatal(b.String())
	}
}

func TestLegacyShapesAndSafeAdapter(t *testing.T) {
	b := capture(t)
	for _, value := range []any{"legacy error", nil, []any{1}, map[string]string{"error": "legacy"}, struct {
		StatusCode int
		RequestID  string `json:"request_id"`
	}{608, "business-id"}} {
		before, _ := json.Marshal(value)
		after, _ := json.Marshal(LegacyBody(value, "tracing-id", false))
		if !bytes.Equal(before, after) {
			t.Fatal(string(before), string(after))
		}
	}
	got := LegacyBody(map[string]string{"request_id": "business-id"}, "tracing-id", true)
	data, _ := json.Marshal(got)
	if !strings.Contains(string(data), `"request_id":"business-id"`) || !strings.Contains(string(data), `"trace_request_id":"tracing-id"`) {
		t.Fatal(string(data))
	}
	for _, value := range []any{"legacy", []string{"array"}, nil} {
		a, _ := json.Marshal(value)
		z, _ := json.Marshal(LegacyBody(value, "tracing-id", true))
		if !bytes.Equal(a, z) {
			t.Fatal(string(a), string(z))
		}
	}
	logs.Info("Authorization: secret-token; cookie=secret-cookie; SQL param=secret-phone")
	logs.Debug("duplicate built-in dev access")
	if strings.Contains(b.String(), "secret") || strings.Contains(b.String(), "duplicate") {
		t.Fatal(b.String())
	}
	if len(records(t, b)) != 1 {
		t.Fatal(b.String())
	}
}

func TestCallbackIDsAreFresh(t *testing.T) {
	capture(t)
	r := testRouter(true)
	r.Post("/v2/callback/process", func(c *beecontext.Context) { _ = c.Output.Body([]byte("ok")) })
	var previous string
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("POST", "/v2/callback/process", nil)
		req.Header.Set(trace.RequestHeader, "provider-untrusted")
		req.Header.Set(trace.TraceHeader, "provider-untrusted")
		req.Header.Set(trace.SessionHeader, "provider-untrusted")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		id := w.Header().Get(trace.RequestHeader)
		if id == "provider-untrusted" || id == previous || w.Header().Get(trace.TraceHeader) != id {
			t.Fatal(w.Header())
		}
		previous = id
	}
}

func TestAccessIsMandatoryAtErrorLevel(t *testing.T) {
	b := capture(t)
	if err := ConfigureLogging(b, "ERROR"); err != nil {
		t.Fatal(err)
	}
	r := testRouter(true)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/success", nil))
	rows := records(t, b)
	if len(rows) != 1 || rows[0]["msg"] != "access" || rows[0]["level"] != "INFO" {
		t.Fatal(b.String())
	}
}
