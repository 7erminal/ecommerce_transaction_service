package observability

import (
	"context"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WriteContext protects a mutation (including its read-before-write operations)
// from request cancellation, but never permits unbounded work. Future DB
// transactions must use this context for BeginWithCtx and every operation.
func WriteContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), timeout("WRITE_TIMEOUT", "write_timeout", 15*time.Second))
}
func OutboundContext(ctx context.Context, mutating bool) (context.Context, context.CancelFunc) {
	if mutating {
		ctx = context.WithoutCancel(ctx)
	}
	return context.WithTimeout(ctx, timeout("OUTBOUND_TIMEOUT", "outbound_timeout", 15*time.Second))
}
func timeout(env, key string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(Config(env, key, fallback.String()))
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

// Stack includes symbols and line numbers, not argument values or panic text.
// debug.Stack can include raw machine-word arguments; don't use it here.
func Stack() string {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var b strings.Builder
	for {
		f, more := frames.Next()
		b.WriteString(f.Function)
		b.WriteString(":")
		b.WriteString(strconv.Itoa(f.Line))
		b.WriteByte('\n')
		if !more {
			break
		}
	}
	return b.String()
}

// Runner bounds outstanding jobs. Admission blocks rather than dropping a
// customer update or introducing retries when the bound is reached.
type Runner struct {
	slots   chan struct{}
	wg      sync.WaitGroup
	timeout time.Duration
}

func NewRunner(limit int, timeout time.Duration) *Runner {
	if limit < 1 {
		limit = 1
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Runner{slots: make(chan struct{}, limit), timeout: timeout}
}
func (r *Runner) Go(ctx context.Context, task func(context.Context)) {
	r.slots <- struct{}{}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.timeout)
	r.wg.Add(1)
	go func() {
		defer r.wg.Done()
		defer func() { <-r.slots; cancel() }()
		defer func() {
			if recover() != nil {
				Logger(ctx).Error("background_panic", "stack", Stack())
			}
		}()
		task(ctx)
	}()
}
func (r *Runner) Wait() { r.wg.Wait() }
