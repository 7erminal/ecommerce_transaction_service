package models

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"transaction_service/internal/observability"

	"github.com/beego/beego/v2/client/orm"
	"github.com/msys/go-common/trace"
)

// A tiny in-process SQL driver verifies the context reaching the driver, not
// merely the context constructed by the HTTP/controller layer. No live DB.
type contextDriver struct{}
type contextConn struct{}
type contextTx struct{}

var blockWrites atomic.Bool
var seenContexts = make(chan context.Context, 16)
var registerContextDB sync.Once

func (contextDriver) Open(string) (driver.Conn, error)  { return contextConn{}, nil }
func (contextConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unexpected prepare") }
func (contextConn) Close() error                        { return nil }
func (contextConn) Begin() (driver.Tx, error)           { return contextTx{}, nil }
func (contextConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	seenContexts <- ctx
	return contextTx{}, ctx.Err()
}
func (contextTx) Commit() error   { return nil }
func (contextTx) Rollback() error { return nil }
func (contextConn) ExecContext(ctx context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	seenContexts <- ctx
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if blockWrites.Load() {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return contextResult{}, nil
}
func (contextConn) QueryContext(ctx context.Context, q string, _ []driver.NamedValue) (driver.Rows, error) {
	if q == "SELECT TIMEDIFF(NOW(), UTC_TIMESTAMP)" {
		return &contextRows{columns: []string{"tz"}, values: []driver.Value{"00:00:00"}}, nil
	}
	if q == "SELECT ENGINE, TRANSACTIONS FROM information_schema.engines WHERE SUPPORT = 'DEFAULT'" {
		return &contextRows{columns: []string{"engine", "transactions"}, values: []driver.Value{"InnoDB", true}}, nil
	}
	seenContexts <- ctx
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return &contextRows{columns: []string{"count"}, values: []driver.Value{int64(0)}}, nil
}

type contextResult struct{}

func (contextResult) LastInsertId() (int64, error) { return 42, nil }
func (contextResult) RowsAffected() (int64, error) { return 1, nil }

type contextRows struct {
	columns []string
	values  []driver.Value
	done    bool
}

func (r *contextRows) Columns() []string { return r.columns }
func (r *contextRows) Close() error      { return nil }
func (r *contextRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	copy(dest, r.values)
	r.done = true
	return nil
}
func contextDB(t *testing.T) {
	t.Helper()
	registerContextDB.Do(func() {
		sql.Register("context-test", contextDriver{})
		if err := orm.RegisterDriver("context-test", orm.DRMySQL); err != nil {
			t.Fatal(err)
		}
		if err := orm.RegisterDataBase("default", "context-test", ""); err != nil {
			t.Fatal(err)
		}
	})
}
func TestDBWritesDetachReadsCancelAndTransactionContext(t *testing.T) {
	contextDB(t)
	t.Setenv("WRITE_TIMEOUT", "1s")
	ids := trace.IDs{RequestID: "request-123", TraceID: "trace-12345", SessionID: "session-123"}
	parent, cancel := context.WithCancel(trace.With(context.Background(), ids))
	cancel()
	order := &Orders{}
	if _, err := AddOrders(parent, order); err != nil {
		t.Fatal(err)
	}
	insertctx := <-seenContexts
	if trace.From(insertctx) != ids || order.OrderId != 42 {
		t.Fatal("ORM insert lost context or business ID")
	}
	// A raw SQL write also exercises the same policy as insert/update/delete.
	if err := UpdateUserTransactionStatusAndResponse(parent, "transaction-123", &Status_codes{StatusId: 1}, "provider-123", "00", 0); err != nil {
		t.Fatal(err)
	}
	write := <-seenContexts
	if trace.From(write) != ids {
		t.Fatal("DB lost correlation", trace.From(write))
	}
	// The function cancelled its own timeout on return; test cancellation inside
	// the driver rather than inspecting Err after return (recorded below).
	if d, ok := write.Deadline(); !ok || time.Until(d) > time.Second {
		t.Fatal("unbounded DB write")
	}
	if _, err := GetOrderCount(parent, map[string]string{}); !errors.Is(err, context.Canceled) {
		t.Fatal("read must respect request cancellation", err)
	}
	// No production DB transactions currently exist. Verify future transactions
	// can use the same bounded detached policy through the real ORM Begin API.
	txctx, stop := observability.WriteContext(parent)
	defer stop()
	tx, err := orm.NewOrm().BeginWithCtx(txctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	for len(seenContexts) > 0 {
		ctx := <-seenContexts
		if trace.From(ctx) != ids {
			t.Fatal("transaction lost IDs")
		}
	}
}

func TestDBWriteTimeout(t *testing.T) {
	contextDB(t)
	t.Setenv("WRITE_TIMEOUT", "20ms")
	blockWrites.Store(true)
	defer blockWrites.Store(false)
	err := UpdateUserTransactionStatusAndResponse(context.Background(), "transaction-123", &Status_codes{StatusId: 1}, "provider-123", "00", 0)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("DB write was not bounded", err)
	}
	<-seenContexts
}
