package relational

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"
)

type readOnlyConnector struct{ conn *readOnlyConn }

func (c readOnlyConnector) Connect(context.Context) (driver.Conn, error) { return c.conn, nil }
func (c readOnlyConnector) Driver() driver.Driver                        { return nil }

type readOnlyConn struct {
	events []string
	fail   bool
}

func (*readOnlyConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (*readOnlyConn) Close() error              { return nil }
func (*readOnlyConn) Begin() (driver.Tx, error) { return nil, errors.New("unexpected begin") }
func (c *readOnlyConn) BeginTx(_ context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if opts.ReadOnly {
		c.events = append(c.events, "native readonly")
	} else {
		c.events = append(c.events, "begin")
	}
	return c, nil
}
func (c *readOnlyConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.events = append(c.events, query)
	if c.fail {
		return nil, errors.New("read-only not supported")
	}
	return driver.RowsAffected(0), nil
}
func (*readOnlyConn) Commit() error     { return errors.New("unexpected commit") }
func (c *readOnlyConn) Rollback() error { c.events = append(c.events, "rollback"); return nil }

func TestReadOnlyTransactionSetup(t *testing.T) {
	for _, tc := range []struct {
		dialect  SQLDialect
		fail     bool
		expected []string
	}{
		{Oracle, false, []string{"begin", "SET TRANSACTION READ ONLY", "SELECT 1 FROM dual", "rollback"}},
		{Oracle, true, []string{"begin", "SET TRANSACTION READ ONLY", "rollback"}},
		{MySQL, false, []string{"native readonly", "SELECT 1 FROM dual", "rollback"}},
	} {
		conn := &readOnlyConn{fail: tc.fail}
		db := sql.OpenDB(readOnlyConnector{conn})
		tx, err := BeginReadOnlyTx(context.Background(), db, tc.dialect)
		if (err != nil) != tc.fail {
			t.Fatalf("%s: %v", tc.dialect, err)
		}
		if err == nil {
			if _, err := tx.ExecContext(context.Background(), "SELECT 1 FROM dual"); err != nil {
				t.Fatal(err)
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal(err)
			}
		} else if tx != nil {
			t.Fatal("unsafe transaction returned after failed protection")
		}
		if !reflect.DeepEqual(conn.events, tc.expected) {
			t.Fatalf("%s: %v, want %v", tc.dialect, conn.events, tc.expected)
		}
		_ = db.Close()
	}
}
