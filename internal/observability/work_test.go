package observability

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/msys/go-common/trace"
)

func TestDetachedContextsAreBounded(t *testing.T) {
	t.Setenv("WRITE_TIMEOUT", "30ms")
	t.Setenv("OUTBOUND_TIMEOUT", "30ms")
	ids := trace.IDs{RequestID: "request-123", TraceID: "trace-123", SessionID: "session-123"}
	parent, cancel := context.WithCancel(trace.With(context.Background(), ids))
	cancel()
	write, done := WriteContext(parent)
	defer done()
	mutation, stop := OutboundContext(parent, true)
	defer stop()
	read, end := OutboundContext(parent, false)
	defer end()
	for _, ctx := range []context.Context{write, mutation} {
		if ctx.Err() != nil || trace.From(ctx) != ids {
			t.Fatal(ctx.Err(), trace.From(ctx))
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded work")
		}
	}
	if read.Err() != context.Canceled {
		t.Fatal("read ignored cancellation")
	}
	for _, ctx := range []context.Context{write, mutation} {
		select {
		case <-ctx.Done():
			if ctx.Err() != context.DeadlineExceeded {
				t.Fatal(ctx.Err())
			}
		case <-time.After(time.Second):
			t.Fatal("work timeout missing")
		}
	}
}

func TestBackgroundBoundCancellationAndPanic(t *testing.T) {
	b := capture(t)
	ids := trace.IDs{RequestID: "request-123", TraceID: "trace-123"}
	parent, cancel := context.WithCancel(trace.With(context.Background(), ids))
	cancel()
	r := NewRunner(2, 50*time.Millisecond)
	var active, peak atomic.Int32
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	task := func(ctx context.Context) {
		n := active.Add(1)
		defer active.Add(-1)
		for {
			old := peak.Load()
			if n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		if ctx.Err() != nil || trace.From(ctx) != ids {
			panic("lost-context")
		}
		started <- struct{}{}
		<-release
	}
	r.Go(parent, task)
	r.Go(parent, task)
	<-started
	<-started
	admitted := make(chan struct{})
	go func() { r.Go(parent, func(ctx context.Context) { panic("secret-job-body") }); close(admitted) }()
	select {
	case <-admitted:
		t.Fatal("concurrency limit bypassed")
	case <-time.After(10 * time.Millisecond):
	}
	close(release)
	<-admitted
	r.Wait()
	if peak.Load() != 2 {
		t.Fatal(peak.Load())
	}
	if strings.Contains(b.String(), "secret-job-body") || !strings.Contains(b.String(), "background_panic") {
		t.Fatal(b.String())
	}
	records(t, b)
	finished := make(chan error, 1)
	r.Go(parent, func(ctx context.Context) { <-ctx.Done(); finished <- ctx.Err() })
	r.Wait()
	if <-finished != context.DeadlineExceeded {
		t.Fatal("background timeout ignored")
	}
	// A panic released its slot: a later task can run normally.
	var ran atomic.Bool
	r.Go(parent, func(context.Context) { ran.Store(true) })
	r.Wait()
	if !ran.Load() {
		t.Fatal("panic leaked slot")
	}
}

func TestBusinessIdentifiers(t *testing.T) {
	for _, bad := range []string{"name with spaces", "1234\nAuthorization: secret", strings.Repeat("x", 129), "123/secret"} {
		if BusinessID(bad) != "" {
			t.Fatal(bad)
		}
	}
	if BusinessID("260725.abcdef1.130525") != "260725.abcdef1.130525" || BusinessID(int64(42)) != "42" {
		t.Fatal("business ID rejected")
	}
}
