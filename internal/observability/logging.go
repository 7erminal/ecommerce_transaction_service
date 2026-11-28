// Package observability integrates the pinned go-common/trace helpers with Beego.
// It deliberately does not implement a second tracing-ID format or context key.
package observability

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/beego/beego/v2/client/orm"
	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/msys/go-common/trace"
)

const Service = "transaction_service"

func Logger(ctx context.Context) *slog.Logger { return trace.Logger(ctx, Service) }

// ConfigureLogging writes JSON lines exclusively to out (stdout in production).
func ConfigureLogging(out io.Writer, level string) error {
	var l slog.Level
	if err := l.UnmarshalText([]byte(strings.ToUpper(level))); err != nil {
		return err
	}
	orm.Debug = false
	orm.DebugLog = orm.NewLog(io.Discard)
	output := &lockedWriter{writer: out}
	slog.SetDefault(slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: l})))
	accessBase = slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelInfo}))
	log.SetFlags(0)
	log.SetOutput(safeStandardWriter{})
	registerAdapter.Do(func() { logs.Register("slog", func() logs.Logger { return &beegoAdapter{} }) })
	logs.Reset()
	// Beego dev-mode access lines use Debug. Application debug events use slog
	// directly, so suppressing Beego debug does not suppress application debugging.
	logs.SetLevel(logs.LevelInformational)
	logs.EnableFuncCallDepth(false)
	return logs.SetLogger("slog")
}

var registerAdapter sync.Once
var accessBase *slog.Logger

type lockedWriter struct {
	sync.Mutex
	writer io.Writer
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.Lock()
	defer w.Unlock()
	return w.writer.Write(p)
}

// Access logs are mandatory even when application severity is WARN or ERROR.
func accessLogger(ctx context.Context) *slog.Logger {
	ids := trace.From(ctx)
	return accessBase.With("service", Service, "session_id", ids.SessionID, "trace_id", ids.TraceID, "request_id", ids.RequestID)
}

type beegoAdapter struct{}

func (*beegoAdapter) Init(string) error              { return nil }
func (*beegoAdapter) Destroy()                       {}
func (*beegoAdapter) Flush()                         {}
func (*beegoAdapter) SetFormatter(logs.LogFormatter) {}
func (*beegoAdapter) WriteMsg(m *logs.LogMsg) error {
	level := slog.LevelInfo
	if m.Level <= logs.LevelError {
		level = slog.LevelError
	} else if m.Level == logs.LevelWarning {
		level = slog.LevelWarn
	}
	// Framework messages have no request context and can interpolate bodies,
	// query strings or DB errors. Never forward their free-form text/arguments.
	Logger(context.Background()).Log(context.Background(), level, "framework_log")
	return nil
}

type safeStandardWriter struct{}

func (safeStandardWriter) Write(p []byte) (int, error) {
	Logger(context.Background()).Error("runtime_log")
	return len(p), nil
}

// Config gives environment variables precedence over Beego configuration.
func Config(env, key, fallback string) string {
	if value, ok := os.LookupEnv(env); ok {
		return value
	}
	value, err := beego.AppConfig.String(key)
	if err != nil || value == "" {
		return fallback
	}
	return value
}

func init() {
	// Configure before importing controllers can emit application log events.
	if err := ConfigureLogging(os.Stdout, Config("LOG_LEVEL", "log_level", "INFO")); err != nil {
		_ = ConfigureLogging(os.Stdout, "INFO")
		Logger(context.Background()).Warn("invalid_log_level")
	}
}
