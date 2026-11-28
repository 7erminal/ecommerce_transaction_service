package controllers

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"transaction_service/internal/observability"

	beego "github.com/beego/beego/v2/server/web"
	beecontext "github.com/beego/beego/v2/server/web/context"
	"github.com/msys/go-common/trace"
)

func TestActualCallbacksKeepLegacyErrorShape(t *testing.T) {
	var log bytes.Buffer
	_ = observability.ConfigureLogging(&log, "INFO")
	t.Cleanup(func() { _ = observability.ConfigureLogging(os.Stdout, "INFO") })
	t.Setenv("INCLUDE_REQUEST_ID_IN_LEGACY_BODY", "false")
	cfg := *beego.BConfig
	cfg.CopyRequestBody = true
	cfg.RunMode = "prod"
	r := beego.NewControllerRegisterWithCfg(&cfg)
	observability.Install(&cfg, r)
	c := &CallbackController{}
	r.Add("/v2/callback/process", c, beego.WithRouterMethods(c, "post:Post"))
	r.Add("/v2/callback/tx/process", c, beego.WithRouterMethods(c, "post:UserTransactionCallback"))
	r.Init()
	for _, path := range []string{"/v2/callback/process", "/v2/callback/tx/process"} {
		log.Reset()
		q := httptest.NewRequest("POST", path, strings.NewReader(`{"secret_payload":`))
		q.Header.Set("Authorization", "secret-token")
		q.Header.Set("Cookie", "secret-cookie")
		q.Header.Set(trace.RequestHeader, "provider-untrusted")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, q)
		var result map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if w.Code != 400 || len(result) != 1 || result["error"] != "Invalid request body" {
			t.Fatal(w.Code, w.Body.String())
		}
		if w.Header().Get(trace.RequestHeader) == "" || w.Header().Get(trace.TraceHeader) == "" || w.Header().Get(trace.RequestHeader) == "provider-untrusted" {
			t.Fatal(w.Header())
		}
		if bytes.Count(bytes.TrimSpace(log.Bytes()), []byte("\n")) != 0 || !strings.Contains(log.String(), `"msg":"access"`) {
			t.Fatal(log.String())
		}
		if strings.Contains(log.String(), "secret") || strings.Contains(log.String(), "provider-untrusted") {
			t.Fatal(log.String())
		}
	}
}

func TestServeLegacyFlag(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{map[string]string{"error": "Invalid request body"}, `{"error":"Invalid request body"}`},
		{"legacy error", `"legacy error"`},
		{struct {
			StatusCode int
			RequestID  string `json:"request_id"`
		}{608, "business-id"}, `{"StatusCode":608,"request_id":"business-id"}`},
	}
	for _, enabled := range []bool{false, true} {
		if enabled {
			t.Setenv("INCLUDE_REQUEST_ID_IN_LEGACY_BODY", "true")
		} else {
			t.Setenv("INCLUDE_REQUEST_ID_IN_LEGACY_BODY", "false")
		}
		for _, tc := range cases {
			ctx := beecontext.NewContext()
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/legacy", nil)
			ctx.Reset(w, req)
			observability.BeforeRouter(ctx)
			c := &beego.Controller{}
			c.Init(ctx, "test", "test", nil)
			c.Data["json"] = tc.value
			if err := serveLegacy(c); err != nil {
				t.Fatal(err)
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, w.Body.Bytes()); err != nil {
				t.Fatal(err)
			}
			if !enabled || tc.want == `"legacy error"` {
				if compact.String() != tc.want {
					t.Fatal(compact.String(), tc.want)
				}
			} else {
				var obj map[string]any
				_ = json.Unmarshal(w.Body.Bytes(), &obj)
				if obj["trace_request_id"] != w.Header().Get(trace.RequestHeader) {
					t.Fatal(obj, w.Header())
				}
				if _, ok := obj["request_id"]; ok && obj["request_id"] != "business-id" {
					t.Fatal("business ID overwritten")
				}
			}
		}
	}
}
