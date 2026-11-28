package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/astaxie/beego/httplib"
	"github.com/msys/go-common/trace"
	"transaction_service/internal/observability"
)

type Client struct {
	Request *Request
	Type_   string
}

// Keep the existing httplib encoder, redirects and zero-retry default. Only
// attach a bounded context and a transport-level correlation policy.
func (c *Client) SendRequest(ctx context.Context) (*http.Response, error) {
	mutating := c.Request.Method != GET && c.Request.Method != HEAD
	ctx, cancel := observability.OutboundContext(ctx, mutating)
	fullURL := c.Request.BaseURL + c.Request.Path
	b := httplib.NewBeegoRequest(fullURL, c.Request.Method.String())
	for key, value := range c.Request.HeaderField {
		b.Header(key, value)
	}
	for key, value := range c.Request.FileField {
		b.PostFile(key, value)
	}
	if c.Type_ == "params" {
		for key, value := range c.Request.Params {
			b.Param(key, value)
		}
	} else if c.Type_ == "body" {
		if c.Request.InterfaceParams == nil {
			_, _ = b.JSONBody(c.Request.Params)
		} else {
			_, _ = b.JSONBody(c.Request.InterfaceParams)
		}
	}
	b.Debug(false)
	transport := &http.Transport{DialContext: (&net.Dialer{Timeout: 60 * time.Second}).DialContext, MaxIdleConnsPerHost: 100}
	cleanup := func() { cancel(); transport.CloseIdleConnections() }
	b.SetTransport(&traceTransport{ctx: ctx, base: transport, allowed: internalHosts()})
	// Preserve the net/http default redirect limit. The transport strips or sets
	// IDs independently for *every* hop, even when net/http copies old headers.
	b.SetCheckRedirect(func(_ *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errRedirectLimit
		}
		return nil
	})
	res, err := b.Response()
	if err != nil {
		cleanup()
		observability.Logger(ctx).Error("outbound_completed", "outcome", "failure")
		return nil, err
	}
	observability.Logger(ctx).Info("outbound_completed", "status", res.StatusCode, "outcome", "response")
	res.Body = &cancelBody{ReadCloser: res.Body, cancel: cleanup}
	return res, nil
}

// No provider URL, username path, query value, header or error string is logged.
var errRedirectLimit = errors.New("stopped after 10 redirects")

type traceTransport struct {
	ctx     context.Context
	base    http.RoundTripper
	allowed map[string]bool
}

func (t *traceTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(t.ctx)
	// Strip before applying allowlist, including stale or manually supplied IDs.
	for header := range req.Header {
		if strings.EqualFold(header, trace.RequestHeader) || strings.EqualFold(header, trace.TraceHeader) || strings.EqualFold(header, trace.SessionHeader) {
			delete(req.Header, header)
		}
	}
	if (req.URL.Scheme == "http" || req.URL.Scheme == "https") && t.allowed[canonicalHost(req.URL)] {
		trace.Forward(t.ctx, req)
	}
	return t.base.RoundTrip(req)
}
func canonicalHost(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" {
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return host + ":" + port
}
func internalHosts() map[string]bool {
	return parseHosts(observability.Config("INTERNAL_TRACE_HOSTS", "internal_trace_hosts", "localhost:5083,localhost:5082,localhost:5880"))
}
func parseHosts(value string) map[string]bool {
	allowed := map[string]bool{}
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		// Exact authority entries only; no wildcards, paths, credentials or suffix matches.
		u, err := url.Parse("http://" + entry)
		if err == nil && entry != "" && u.Hostname() != "" && u.Port() != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !strings.ContainsAny(entry, "*\\") {
			allowed[canonicalHost(u)] = true
		}
	}
	return allowed
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
	once   sync.Once
}

func (b *cancelBody) Close() error { err := b.ReadCloser.Close(); b.once.Do(b.cancel); return err }
