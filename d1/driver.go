//go:build js && wasm

// Package d1 is a Laravel database driver for Cloudflare D1, a SQLite
// database the Worker reaches through a binding: DATABASE_URL=d1://DB names
// the binding. It wraps workers-go's D1 connector, which passes arguments to
// JavaScript as they are, so this package writes times as SQLite text and
// reads *_at columns back as times. D1 has no transactions.
package d1

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"time"

	cfd1 "github.com/syumai/workers-go/cloudflare/d1"

	"go.laravel.com/db"
)

// Driver is the [db.Driver] for d1:// URLs.
var Driver db.Driver = laravelDriver{}

// timeFormat is how times are stored: SQLite's own, in UTC.
const timeFormat = "2006-01-02 15:04:05"

type laravelDriver struct{}

func (laravelDriver) Schemes() []string { return []string{"d1"} }

func (laravelDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	binding := strings.TrimPrefix(strings.TrimPrefix(cfg.URL, "d1:"), "//")
	inner, err := cfd1.OpenConnector(binding)
	if err != nil {
		return nil, 0, err
	}
	pool := sql.OpenDB(cfg.WrapConnector(connector{inner}))
	cfg.Apply(pool)

	return pool, db.SQLite, nil
}

func (laravelDriver) Failure(err error) db.Failure {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return db.UniqueViolation
	}

	return db.OtherFailure
}

func (laravelDriver) Code(error) string { return "" }

type connector struct{ inner driver.Connector }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	inner, err := c.inner.Connect(ctx)
	if err != nil {
		return nil, err
	}

	return conn{inner.(*cfd1.Conn)}, nil
}

func (c connector) Driver() driver.Driver { return c.inner.Driver() }

type conn struct{ inner *cfd1.Conn }

func (c conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

func (c conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	inner, err := c.inner.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}

	return stmt{inner}, nil
}

func (c conn) Close() error { return c.inner.Close() }

func (c conn) Begin() (driver.Tx, error) { return nil, errNoTransactions }

func (c conn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return nil, errNoTransactions
}

var errNoTransactions = errors.New("d1: transactions aren't supported; use a batch")

// CheckNamedValue turns the values JavaScript can't take into ones it can.
func (conn) CheckNamedValue(value *driver.NamedValue) error {
	switch v := value.Value.(type) {
	case time.Time:
		value.Value = v.UTC().Format(timeFormat)
	case bool:
		value.Value = 0
		if v {
			value.Value = 1
		}
	default:
		converted, err := driver.DefaultParameterConverter.ConvertValue(v)
		if err != nil {
			return err
		}
		value.Value = converted
		if t, ok := converted.(time.Time); ok {
			value.Value = t.UTC().Format(timeFormat)
		}
	}

	return nil
}

type stmt struct{ inner driver.Stmt }

func (s stmt) Close() error  { return s.inner.Close() }
func (s stmt) NumInput() int { return s.inner.NumInput() }

func (s stmt) Exec(args []driver.Value) (driver.Result, error) { return s.inner.Exec(args) }

func (s stmt) Query(args []driver.Value) (driver.Rows, error) { return s.inner.Query(args) }

func (s stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	return s.inner.(driver.StmtExecContext).ExecContext(ctx, args)
}

func (s stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	inner, err := s.inner.(driver.StmtQueryContext).QueryContext(ctx, args)
	if err != nil {
		return nil, err
	}

	return &rows{inner: inner}, nil
}

// rows reads the text of a column named created_at, updated_at or any other
// *_at as a time, which is what a model's time.Time field scans.
type rows struct {
	inner   driver.Rows
	columns []string
}

func (r *rows) Columns() []string {
	if r.columns == nil {
		r.columns = r.inner.Columns()
	}

	return r.columns
}

func (r *rows) Close() error { return r.inner.Close() }

func (r *rows) Next(dest []driver.Value) error {
	if err := r.inner.Next(dest); err != nil {
		return err
	}
	for i, column := range r.Columns() {
		text, ok := dest[i].(string)
		if !ok || !strings.HasSuffix(column, "_at") {
			continue
		}
		for _, layout := range []string{timeFormat, time.RFC3339Nano, "2006-01-02 15:04:05.999999999-07:00"} {
			if t, err := time.Parse(layout, text); err == nil {
				dest[i] = t
				break
			}
		}
	}

	return nil
}

var _ io.Closer = (*rows)(nil)
